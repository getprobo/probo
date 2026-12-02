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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
	"google.golang.org/api/googleapi"

	"go.probo.inc/probo/pkg/accessreview"
	"go.probo.inc/probo/pkg/accessreview/drivers"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
)

func TestConnectorHealthVerdict(t *testing.T) {
	t.Parallel()

	probeErr := func(err error) error {
		return accessreview.NewProbeError(coredata.ConnectorProviderLangfuse, err)
	}

	retrieveErr := func(status int) error {
		return probeErr(&oauth2.RetrieveError{Response: &http.Response{StatusCode: status}})
	}

	awsErr := func(code string) error {
		return probeErr(
			fmt.Errorf(
				"cannot reach aws account: %w",
				&smithy.GenericAPIError{Code: code, Message: "arn:aws:iam::123456789012:role/probo"},
			),
		)
	}

	tests := []struct {
		name       string
		err        error
		wantStatus coredata.ConnectorHealthCheckStatus
		wantReason coredata.ConnectorHealthCheckFailureReason
	}{
		{
			name:       "rejected credential",
			err:        probeErr(&provider.CredentialRejectedError{StatusCode: http.StatusUnauthorized}),
			wantStatus: coredata.ConnectorHealthCheckStatusDisconnected,
			wantReason: coredata.ConnectorHealthCheckFailureReasonCredentialInvalid,
		},
		{
			name:       "refused operation",
			err:        probeErr(&provider.CredentialRejectedError{StatusCode: http.StatusForbidden, OperationRefused: true}),
			wantStatus: coredata.ConnectorHealthCheckStatusNotAuthorized,
			wantReason: coredata.ConnectorHealthCheckFailureReasonPermissionMissing,
		},
		{
			name:       "refused setting",
			err:        probeErr(&drivers.SettingRejectedError{Code: "organization", Message: "unknown organization"}),
			wantStatus: coredata.ConnectorHealthCheckStatusNotAuthorized,
			wantReason: coredata.ConnectorHealthCheckFailureReasonPermissionMissing,
		},
		{
			name:       "refused token refresh",
			err:        retrieveErr(http.StatusBadRequest),
			wantStatus: coredata.ConnectorHealthCheckStatusDisconnected,
			wantReason: coredata.ConnectorHealthCheckFailureReasonCredentialInvalid,
		},
		{
			name:       "rate limited token refresh",
			err:        retrieveErr(http.StatusTooManyRequests),
			wantStatus: coredata.ConnectorHealthCheckStatusDisconnected,
			wantReason: coredata.ConnectorHealthCheckFailureReasonRateLimited,
		},
		{
			name:       "token endpoint server error",
			err:        retrieveErr(http.StatusServiceUnavailable),
			wantStatus: coredata.ConnectorHealthCheckStatusDisconnected,
			wantReason: coredata.ConnectorHealthCheckFailureReasonProviderUnavailable,
		},
		{
			name:       "aws role cannot be assumed",
			err:        awsErr("AccessDenied"),
			wantStatus: coredata.ConnectorHealthCheckStatusDisconnected,
			wantReason: coredata.ConnectorHealthCheckFailureReasonCredentialInvalid,
		},
		{
			name:       "aws throttling",
			err:        awsErr("ThrottlingException"),
			wantStatus: coredata.ConnectorHealthCheckStatusDisconnected,
			wantReason: coredata.ConnectorHealthCheckFailureReasonRateLimited,
		},
		{
			name:       "aws outage",
			err:        awsErr("ServiceUnavailable"),
			wantStatus: coredata.ConnectorHealthCheckStatusDisconnected,
			wantReason: coredata.ConnectorHealthCheckFailureReasonProviderUnavailable,
		},
		{
			name:       "google permission denied",
			err:        probeErr(&googleapi.Error{Code: http.StatusForbidden}),
			wantStatus: coredata.ConnectorHealthCheckStatusNotAuthorized,
			wantReason: coredata.ConnectorHealthCheckFailureReasonPermissionMissing,
		},
		{
			name:       "google rate limit",
			err:        probeErr(&googleapi.Error{Code: http.StatusTooManyRequests}),
			wantStatus: coredata.ConnectorHealthCheckStatusDisconnected,
			wantReason: coredata.ConnectorHealthCheckFailureReasonRateLimited,
		},
		{
			name:       "provider unreachable",
			err:        probeErr(&url.Error{Op: "Get", URL: "https://api.example.com", Err: errors.New("connection refused")}),
			wantStatus: coredata.ConnectorHealthCheckStatusDisconnected,
			wantReason: coredata.ConnectorHealthCheckFailureReasonProviderUnavailable,
		},
		{
			name:       "page instead of an api",
			err:        probeErr(&provider.NotAnAPIEndpointError{StatusCode: http.StatusOK}),
			wantStatus: coredata.ConnectorHealthCheckStatusDisconnected,
			wantReason: coredata.ConnectorHealthCheckFailureReasonUnexpectedResponse,
		},
		{
			name:       "unrecognised provider answer",
			err:        probeErr(errors.New("unexpected payload")),
			wantStatus: coredata.ConnectorHealthCheckStatusDisconnected,
			wantReason: coredata.ConnectorHealthCheckFailureReasonUnexpectedResponse,
		},
		{
			name:       "probe deadline",
			err:        fmt.Errorf("cannot probe connector: %w", context.DeadlineExceeded),
			wantStatus: coredata.ConnectorHealthCheckStatusDisconnected,
			wantReason: coredata.ConnectorHealthCheckFailureReasonProviderUnavailable,
		},
		{
			name:       "probo failure",
			err:        errors.New("cannot decrypt connection"),
			wantStatus: coredata.ConnectorHealthCheckStatusDisconnected,
			wantReason: coredata.ConnectorHealthCheckFailureReasonCheckFailed,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				status, reason := accessreview.ConnectorHealthVerdict(tt.err)

				assert.Equal(t, tt.wantStatus, status)
				require.NotNil(t, reason)
				assert.Equal(t, tt.wantReason, *reason)
			},
		)
	}
}
