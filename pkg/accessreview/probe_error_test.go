// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package accessreview_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/aws/smithy-go"
	"golang.org/x/oauth2"
	"google.golang.org/api/googleapi"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/accessreview"
	"go.probo.inc/probo/pkg/accessreview/drivers"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
)

func TestProbeErrorCarriesProvider(t *testing.T) {
	t.Parallel()

	cause := errors.New("boom")
	err := accessreview.NewProbeError(coredata.ConnectorProviderLangfuse, cause)

	probeErr, ok := errors.AsType[*accessreview.ProbeError](err)
	require.True(t, ok)
	assert.Equal(t, coredata.ConnectorProviderLangfuse, probeErr.Provider)
	// Unwrap keeps errors.Is working through the wrapper, which the resolver
	// relies on to still recognise a missing connector.
	assert.ErrorIs(t, err, cause)
}

func TestProbeFailureCodeIsSafeToLog(t *testing.T) {
	t.Parallel()

	// A provider that refuses the credential is the one case worth reporting
	// precisely, because the status tells an operator whether to reconnect.
	rejected := accessreview.NewProbeError(
		coredata.ConnectorProviderLangfuse,
		&provider.CredentialRejectedError{StatusCode: 403},
	)
	assert.Equal(t, "credential_rejected_403", accessreview.ProbeFailureCode(rejected))

	// A base URL that reaches a page instead of an API is the customer's
	// configuration, and the status is what separates it from a credential
	// they need to reconnect. The page itself is theirs and never quoted.
	notAPI := accessreview.NewProbeError(
		coredata.ConnectorProviderMetabase,
		&provider.NotAnAPIEndpointError{StatusCode: 200},
	)
	assert.Equal(t, "not_an_api_endpoint_200", accessreview.ProbeFailureCode(notAPI))

	// A transport error embeds the customer's self-hosted host, so only the
	// classification survives.
	transport := accessreview.NewProbeError(
		coredata.ConnectorProviderLangfuse,
		&url.Error{
			Op:  "Get",
			URL: "https://langfuse.internal.customer.example/api/public/organizations/memberships",
			Err: errors.New("dial tcp: connection refused"),
		},
	)
	code := accessreview.ProbeFailureCode(transport)
	assert.Equal(t, "transport_error", code)
	assert.NotContains(t, code, "customer.example")

	// Anything unrecognised degrades to its type, which names the failure
	// without quoting provider-controlled text.
	opaque := accessreview.NewProbeError(
		coredata.ConnectorProviderLangfuse,
		fmt.Errorf("cannot refresh token: %w", errors.New(`oauth2: "invalid_grant" "token revoked for user ada@example.com"`)),
	)
	opaqueCode := accessreview.ProbeFailureCode(opaque)
	assert.NotContains(t, opaqueCode, "ada@example.com")
	assert.NotContains(t, opaqueCode, "invalid_grant")

	// An AWS error code is a fixed identifier, so it is reported; the message
	// around it, which can name a role ARN, is not.
	awsCode := accessreview.ProbeFailureCode(
		fmt.Errorf("cannot reach aws account: %w", &smithy.GenericAPIError{
			Code:    "AccessDenied",
			Message: "User: arn:aws:sts::123456789012:assumed-role/probo is not authorized",
		}),
	)
	assert.Equal(t, "aws_AccessDenied", awsCode)
	assert.NotContains(t, awsCode, "123456789012")

	// A GCP status and reason are fixed identifiers, so they are reported;
	// the message around them, which can name a service-account email, is not.
	gcpCode := accessreview.ProbeFailureCode(
		gcpImpersonationDenied(http.StatusForbidden, "forbidden"),
	)
	assert.Equal(t, "gcp_403_forbidden", gcpCode)
	assert.NotContains(t, gcpCode, "iam.gserviceaccount.com")
	assert.Equal(t, "gcp_403", accessreview.ProbeFailureCode(gcpImpersonationDenied(http.StatusForbidden, "")))

	// A token endpoint refusal keeps its status and a standard RFC 6749 code,
	// which separate a revoked grant from our own client or a vendor outage.
	revoked := accessreview.NewProbeError(
		coredata.ConnectorProviderNotion,
		fmt.Errorf("cannot refresh token: %w", &oauth2.RetrieveError{
			Response:         &http.Response{StatusCode: http.StatusBadRequest},
			ErrorCode:        "invalid_grant",
			ErrorDescription: "token revoked for ada@example.com",
		}),
	)
	revokedCode := accessreview.ProbeFailureCode(revoked)
	assert.Equal(t, "token_rejected_400_invalid_grant", revokedCode)
	assert.NotContains(t, revokedCode, "ada@example.com")

	assert.Equal(t, "token_rejected_200_missing_access_token", accessreview.ProbeFailureCode(
		&oauth2.RetrieveError{
			Response:  &http.Response{StatusCode: http.StatusOK},
			ErrorCode: "missing_access_token",
		},
	))

	// Any other code is provider text, so only the status survives.
	assert.Equal(t, "token_rejected_503", accessreview.ProbeFailureCode(
		&oauth2.RetrieveError{
			Response:  &http.Response{StatusCode: http.StatusServiceUnavailable},
			ErrorCode: "temporarily down for ada@example.com",
		},
	))
}

// nilMatchingError reports a match while assigning a nil value, which is what
// a custom As is free to do. errors.AsType then returns ok with a nil pointer,
// so the classifiers guard the dereference that follows.
type nilMatchingError struct{}

func (nilMatchingError) Error() string { return "assigns a nil match" }

func (nilMatchingError) As(target any) bool {
	pointer, ok := target.(**url.Error)
	if !ok {
		return false
	}

	*pointer = nil

	return true
}

func TestIsProviderVerdictGuardsANilMatch(t *testing.T) {
	t.Parallel()

	assert.NotPanics(t, func() { accessreview.IsProviderVerdict(nilMatchingError{}) })
	assert.False(t, accessreview.IsProviderVerdict(nilMatchingError{}))
}

func TestIsProviderVerdictExcludesCancellationJoinedWithAVerdict(t *testing.T) {
	t.Parallel()

	// Our deadline expiring is never the provider's answer, so it wins over a
	// rejection sharing the same chain rather than losing on check order.
	joined := errors.Join(
		&provider.CredentialRejectedError{StatusCode: 403},
		context.Canceled,
	)

	assert.False(t, accessreview.IsProviderVerdict(joined))
}

func TestIsProviderVerdictStillClassifiesAnErrorWrappingNothing(t *testing.T) {
	t.Parallel()

	// A real error whose Unwrap returns nil must not be mistaken for a nil
	// one, or the screen would suppress the classification it exists to guard.
	verdict := accessreview.NewProbeError(coredata.ConnectorProviderLangfuse, nil)

	assert.NotEqual(t, "none", accessreview.ProbeFailureCode(verdict))
	assert.False(t, accessreview.IsProviderVerdict(verdict))

	rejected := &provider.CredentialRejectedError{StatusCode: 403}

	assert.True(t, accessreview.IsProviderVerdict(rejected))
	assert.Equal(t, "credential_rejected_403", accessreview.ProbeFailureCode(rejected))
}

func TestProbeFailureCodeSurvivesTypedNil(t *testing.T) {
	t.Parallel()

	// ProbeFailureCode runs while logging a failure, so a malformed error must
	// not turn a degraded connector into a panicking resolver.
	var rejected *provider.CredentialRejectedError

	assert.NotPanics(t, func() {
		accessreview.ProbeFailureCode(accessreview.NewProbeError(coredata.ConnectorProviderLangfuse, rejected))
	})
}

func TestIsProviderVerdict(t *testing.T) {
	t.Parallel()

	// The provider answered.
	assert.True(t, accessreview.IsProviderVerdict(&provider.CredentialRejectedError{StatusCode: 401}))
	assert.True(t, accessreview.IsProviderVerdict(&provider.NotAnAPIEndpointError{StatusCode: 200}))
	assert.True(t, accessreview.IsProviderVerdict(&url.Error{Op: "Get", URL: "https://x.example", Err: errors.New("refused")}))
	assert.True(t, accessreview.IsProviderVerdict(&oauth2.RetrieveError{ErrorCode: "invalid_grant"}))
	// A workload identity connector is answered by STS through the SDK, so an
	// AWS API error is the provider's verdict, not a Probo failure.
	assert.True(t, accessreview.IsProviderVerdict(fmt.Errorf("cannot reach aws account: %w", &smithy.GenericAPIError{Code: "AccessDenied", Message: "not authorized"})))
	assert.True(t, accessreview.IsProviderVerdict(gcpImpersonationDenied(http.StatusForbidden, "forbidden")))
	assert.True(t, accessreview.IsProviderVerdict(gcpImpersonationDenied(http.StatusBadRequest, "")))
	assert.False(t, accessreview.IsProviderVerdict(gcpImpersonationDenied(http.StatusInternalServerError, "")))

	// Probo never got as far as asking. Defaulting these to "ours" keeps a
	// settings decode or a request we could not build in the error budget,
	// with its message, instead of being blamed on the customer's credential.
	assert.False(t, accessreview.IsProviderVerdict(errors.New("cannot read crisp connector settings: unexpected end of JSON input")))
	assert.False(t, accessreview.IsProviderVerdict(fmt.Errorf("cannot build probe URL: %w", errors.New("missing crisp website_id"))))
	assert.False(t, accessreview.IsProviderVerdict(errors.New("cannot persist refreshed token: connection reset")))

	// http.Client reports a cancelled or timed-out request as a *url.Error,
	// but our deadline expiring is not the provider answering.
	assert.False(t, accessreview.IsProviderVerdict(
		&url.Error{Op: "Get", URL: "https://x.example", Err: context.Canceled},
	))
	assert.False(t, accessreview.IsProviderVerdict(
		&url.Error{Op: "Get", URL: "https://x.example", Err: context.DeadlineExceeded},
	))

	// A URL we could not parse never left the process.
	assert.False(t, accessreview.IsProviderVerdict(
		&url.Error{Op: "parse", URL: "://bad", Err: errors.New("missing protocol scheme")},
	))
}

func TestIsProbeOperationRefused_GCPImpersonationDenied(t *testing.T) {
	t.Parallel()

	denied := accessreview.NewProbeError(
		coredata.ConnectorProviderGCP,
		gcpImpersonationDenied(http.StatusForbidden, "forbidden"),
	)
	assert.True(t, accessreview.IsProbeOperationRefused(denied))

	rejected := accessreview.NewProbeError(
		coredata.ConnectorProviderGCP,
		gcpImpersonationDenied(http.StatusBadRequest, ""),
	)
	assert.False(t, accessreview.IsProbeOperationRefused(rejected))
}

func gcpImpersonationDenied(status int, reason string) error {
	const email = "ci@my-project.iam.gserviceaccount.com"

	message := "Permission 'iam.serviceAccounts.getAccessToken' denied on resource " +
		"'projects/-/serviceAccounts/" + email + "' (or it may not exist)."

	apiErr := &googleapi.Error{
		Code:    status,
		Message: message,
	}
	if reason != "" {
		apiErr.Errors = []googleapi.ErrorItem{{Reason: reason, Message: message}}
	}

	return fmt.Errorf(
		"cannot reach gcp project: %w",
		fmt.Errorf("cannot impersonate gcp service account: %w", apiErr),
	)
}

func TestSettingRejectedIsARefusedOperation(t *testing.T) {
	t.Parallel()

	err := accessreview.NewProbeError(
		coredata.ConnectorProviderBetterStack,
		&drivers.SettingRejectedError{
			Code:       "better_stack_team_not_found",
			Setting:    "teamName",
			StatusCode: http.StatusUnprocessableEntity,
			Message:    "Better Stack has no team with this name for this API token.",
		},
	)

	assert.True(t, accessreview.IsProviderVerdict(err))
	assert.True(t, accessreview.IsProbeOperationRefused(err))
	assert.Equal(t, "setting_rejected_better_stack_team_not_found", accessreview.ProbeFailureCode(err))
}
