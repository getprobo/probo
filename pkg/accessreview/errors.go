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

package accessreview

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/aws/smithy-go"
	"golang.org/x/oauth2"
	"google.golang.org/api/googleapi"

	"go.probo.inc/probo/pkg/accessreview/drivers"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

var (
	ErrNoConnectorAccount            = errors.New("connector has no account; discover and enable accounts on the connector")
	ErrOrganizationPickerUnsupported = errors.New("connector does not support organization picking")
	ErrCampaignMissingSources        = errors.New("access review campaign missing scope sources")
	ErrCampaignNotDraft              = errors.New("access review campaign not draft")
	ErrCampaignNotDeletable          = errors.New("access review campaign not deletable")
	ErrCampaignNotPendingActions     = errors.New("access review campaign not pending actions")
	ErrCampaignCompleted             = errors.New("access review campaign completed")
	ErrCampaignCancelled             = errors.New("access review campaign cancelled")
	ErrCampaignSourceNotFetched      = errors.New("access review campaign source not fetched")
	ErrCampaignSourceFetchNotFailed  = errors.New("access review campaign source fetch not failed")
	ErrCampaignSourceNotConfigured   = errors.New("access review campaign source not configured")
	ErrMissingOAuthScopes            = errors.New("missing required OAuth scopes")
	// ErrMissingPrincipalKey is returned when a roster account has neither a
	// usable email nor an external ID, so no stable principal key can be formed.
	ErrMissingPrincipalKey = errors.New("account has no email or external id")
)

type (
	CampaignMissingSourcesError struct {
		CampaignID gid.GID
	}

	CampaignNotDraftError struct {
		CampaignID gid.GID
	}

	CampaignNotDeletableError struct {
		CampaignID gid.GID
	}

	CampaignNotPendingActionsError struct {
		CampaignID gid.GID
	}

	CampaignCompletedError struct {
		CampaignID gid.GID
	}

	CampaignCancelledError struct {
		CampaignID gid.GID
	}

	CampaignSourceNotFetchedError struct {
		CampaignID gid.GID
		Sources    coredata.AccessReviewCampaignSources
	}

	CampaignSourceNotConfiguredError struct {
		CampaignID gid.GID
		Sources    coredata.AccessReviewCampaignSources
	}

	CampaignSourceFetchNotFailedError struct {
		AccessReviewSourceID gid.GID
	}

	MissingOAuthScopesError struct {
		Scopes []string
	}

	// ProbeError carries the provider a credential probe failed for, so
	// callers log it as a field rather than parse it out of a message.
	ProbeError struct {
		Provider coredata.ConnectorProvider
		Err      error
	}
)

func NewCampaignMissingSourcesError(campaignID gid.GID) error {
	return &CampaignMissingSourcesError{CampaignID: campaignID}
}

func (e *CampaignMissingSourcesError) Error() string {
	return fmt.Sprintf(
		"access review campaign %q cannot be started: no scope sources configured",
		e.CampaignID,
	)
}

func (e *CampaignMissingSourcesError) Is(target error) bool {
	return target == ErrCampaignMissingSources
}

func NewCampaignNotDraftError(campaignID gid.GID) error {
	return &CampaignNotDraftError{CampaignID: campaignID}
}

func (e *CampaignNotDraftError) Error() string {
	return fmt.Sprintf("access review campaign %q is not in draft", e.CampaignID)
}

func (e *CampaignNotDraftError) Is(target error) bool {
	return target == ErrCampaignNotDraft
}

func NewCampaignNotDeletableError(campaignID gid.GID) error {
	return &CampaignNotDeletableError{CampaignID: campaignID}
}

func (e *CampaignNotDeletableError) Error() string {
	return fmt.Sprintf(
		"access review campaign %q cannot be deleted while it is in progress",
		e.CampaignID,
	)
}

func (e *CampaignNotDeletableError) Is(target error) bool {
	return target == ErrCampaignNotDeletable
}

func NewCampaignNotPendingActionsError(campaignID gid.GID) error {
	return &CampaignNotPendingActionsError{CampaignID: campaignID}
}

func (e *CampaignNotPendingActionsError) Error() string {
	return fmt.Sprintf(
		"access review campaign %q is not pending actions",
		e.CampaignID,
	)
}

func (e *CampaignNotPendingActionsError) Is(target error) bool {
	return target == ErrCampaignNotPendingActions
}

func NewCampaignCompletedError(campaignID gid.GID) error {
	return &CampaignCompletedError{CampaignID: campaignID}
}

func (e *CampaignCompletedError) Error() string {
	return fmt.Sprintf("access review campaign %q is already completed", e.CampaignID)
}

func (e *CampaignCompletedError) Is(target error) bool {
	return target == ErrCampaignCompleted
}

func NewCampaignCancelledError(campaignID gid.GID) error {
	return &CampaignCancelledError{CampaignID: campaignID}
}

func (e *CampaignCancelledError) Error() string {
	return fmt.Sprintf("access review campaign %q is already cancelled", e.CampaignID)
}

func (e *CampaignCancelledError) Is(target error) bool {
	return target == ErrCampaignCancelled
}

func NewCampaignSourceNotFetchedError(campaignID gid.GID, sources coredata.AccessReviewCampaignSources) error {
	return &CampaignSourceNotFetchedError{CampaignID: campaignID, Sources: sources}
}

func (e *CampaignSourceNotFetchedError) Error() string {
	return fmt.Sprintf(
		"access review campaign %q cannot be closed while these sources have not been fetched: %s: retry the fetch or cancel the campaign",
		e.CampaignID,
		campaignSourceNames(e.Sources),
	)
}

func (e *CampaignSourceNotFetchedError) Is(target error) bool {
	return target == ErrCampaignSourceNotFetched
}

func NewCampaignSourceNotConfiguredError(campaignID gid.GID, sources coredata.AccessReviewCampaignSources) error {
	return &CampaignSourceNotConfiguredError{CampaignID: campaignID, Sources: sources}
}

func (e *CampaignSourceNotConfiguredError) Error() string {
	return fmt.Sprintf(
		"access review campaign %q cannot be started while these sources have no organization selected on their connector: %s: select the organization on each source; if none is listed, have an owner of that organization grant Probo access, then reconnect the connector",
		e.CampaignID,
		campaignSourceNames(e.Sources),
	)
}

func (e *CampaignSourceNotConfiguredError) Is(target error) bool {
	return target == ErrCampaignSourceNotConfigured
}

func campaignSourceNames(sources coredata.AccessReviewCampaignSources) string {
	names := make([]string, 0, len(sources))
	for _, s := range sources {
		if s.AccessReviewSourceID == nil {
			names = append(names, fmt.Sprintf("%q (source deleted)", s.Name))
		} else {
			names = append(names, fmt.Sprintf("%q (%s)", s.Name, *s.AccessReviewSourceID))
		}
	}

	return strings.Join(names, ", ")
}

func NewCampaignSourceFetchNotFailedError(accessReviewSourceID gid.GID) error {
	return &CampaignSourceFetchNotFailedError{AccessReviewSourceID: accessReviewSourceID}
}

func (e *CampaignSourceFetchNotFailedError) Error() string {
	return fmt.Sprintf(
		"access source %q cannot be retried in this campaign: its last fetch did not fail",
		e.AccessReviewSourceID,
	)
}

func (e *CampaignSourceFetchNotFailedError) Is(target error) bool {
	return target == ErrCampaignSourceFetchNotFailed
}

func NewMissingOAuthScopesError(scopes []string) error {
	return &MissingOAuthScopesError{Scopes: append([]string(nil), scopes...)}
}

func (e *MissingOAuthScopesError) Error() string {
	display := make([]string, len(e.Scopes))
	for i, scope := range e.Scopes {
		display[i] = strings.TrimPrefix(scope, "https://graph.microsoft.com/")
	}

	return "Missing required OAuth scopes: " + strings.Join(display, ", ")
}

func (e *MissingOAuthScopesError) Is(target error) bool {
	return target == ErrMissingOAuthScopes
}

func NewProbeError(prvdr coredata.ConnectorProvider, err error) error {
	return &ProbeError{Provider: prvdr, Err: err}
}

func (e *ProbeError) Error() string {
	return fmt.Sprintf("cannot probe %s connector: %v", e.Provider, e.Err)
}

func (e *ProbeError) Unwrap() error {
	return e.Err
}

// IsProviderVerdict reports whether err is the provider's answer rather than a
// failure on Probo's side. Only a rejected credential, a refused setting, a
// host that answered with a page instead of its API, a transport failure that
// reached the provider, and a refused token refresh qualify. Everything else a
// probe can return (settings that will not decode, a request that could not be
// built, a registry misconfiguration) is ours, so the default is to treat a
// failure as Probo's and report it in full.
//
// Walks the error chain, so a typed nil in it would panic. No caller can build
// one, and guarding it cost more than it saved.
func IsProviderVerdict(err error) bool {
	// Checked before any verdict: our own deadline expiring is never the
	// provider's answer, even when it is joined with one.
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	if _, ok := errors.AsType[*provider.CredentialRejectedError](err); ok {
		return true
	}

	if setting, ok := errors.AsType[*drivers.SettingRejectedError](err); ok && setting != nil {
		return true
	}

	// The server answered, just not with its API: the URL the customer gave
	// points somewhere else. That is their configuration, not our failure.
	if notAPI, ok := errors.AsType[*provider.NotAnAPIEndpointError](err); ok && notAPI != nil {
		return true
	}

	// ok can be true with a nil value when a custom As assigns one, so the
	// dereference below needs its own guard.
	if urlErr, ok := errors.AsType[*url.Error](err); ok {
		if urlErr == nil {
			return false
		}

		// url.Parse failures arrive as a *url.Error too, with nothing sent.
		return urlErr.Op != "parse"
	}

	if _, ok := errors.AsType[*oauth2.RetrieveError](err); ok {
		return true
	}

	// A workload identity connector never makes an HTTP request of its own:
	// STS answers through the AWS SDK, so its API errors are the verdict.
	if _, ok := errors.AsType[smithy.APIError](err); ok {
		return true
	}

	// STS rejects an assertion with 400. The probe's only Google clients
	// are STS Token and IAM GenerateAccessToken, so 400 is their answer.
	if apiErr, ok := errors.AsType[*googleapi.Error](err); ok && apiErr != nil {
		switch apiErr.Code {
		case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
			return true
		}
	}

	return false
}

// IsProbeOperationRefused reports whether a probe failure is the provider
// accepting the credential and then refusing what was asked of it — a plan
// that excludes the endpoint, a role without the permission — rather than
// refusing the credential itself. The two are told apart at the probe, because
// only there is the provider's own explanation still in hand.
func IsProbeOperationRefused(err error) bool {
	rejected, ok := errors.AsType[*provider.CredentialRejectedError](err)
	if ok && rejected != nil && rejected.OperationRefused {
		return true
	}

	// A setting the provider refused comes after the credential was accepted;
	// one missing before any request (no status) says nothing about it.
	if setting, ok := errors.AsType[*drivers.SettingRejectedError](err); ok && setting != nil {
		return setting.StatusCode != 0
	}

	if apiErr, ok := errors.AsType[*googleapi.Error](err); ok && apiErr != nil {
		return apiErr.Code == http.StatusForbidden
	}

	return false
}

// ProbeFailureCode reduces a probe failure to a token safe to log. Probe
// errors wrap text Probo does not control (an OAuth error_description, a
// response body, a customer's self-hosted host), so anything unrecognised
// degrades to its Go type rather than being quoted. Walks the chain on the
// same terms as IsProviderVerdict.
func ProbeFailureCode(err error) string {
	// Guarded against a typed nil: this runs on a logging path, where a panic
	// would cost more than the lost detail.
	if rejected, ok := errors.AsType[*provider.CredentialRejectedError](err); ok && rejected != nil {
		return fmt.Sprintf("credential_rejected_%d", rejected.StatusCode)
	}

	if notAPI, ok := errors.AsType[*provider.NotAnAPIEndpointError](err); ok && notAPI != nil {
		return fmt.Sprintf("not_an_api_endpoint_%d", notAPI.StatusCode)
	}

	if setting, ok := errors.AsType[*drivers.SettingRejectedError](err); ok && setting != nil {
		return "setting_rejected_" + setting.Code
	}

	// RFC 6749 codes and the two codes postTokenForm sets are fixed
	// identifiers; any other code and the description are provider text.
	if retrieve, ok := errors.AsType[*oauth2.RetrieveError](err); ok && retrieve != nil {
		status := 0
		if retrieve.Response != nil {
			status = retrieve.Response.StatusCode
		}

		switch retrieve.ErrorCode {
		case "invalid_request", "invalid_client", "invalid_grant", "unauthorized_client", "unsupported_grant_type", "invalid_scope",
			"invalid_token_response", "missing_access_token":
			return fmt.Sprintf("token_rejected_%d_%s", status, retrieve.ErrorCode)
		}

		return fmt.Sprintf("token_rejected_%d", status)
	}

	if _, ok := errors.AsType[*url.Error](err); ok {
		return "transport_error"
	}

	// An AWS error code is a fixed identifier such as AccessDenied, so it is
	// safe to report where the surrounding message is not.
	if apiErr, ok := errors.AsType[smithy.APIError](err); ok && apiErr != nil {
		return fmt.Sprintf("aws_%s", apiErr.ErrorCode())
	}

	// Status and reason are fixed identifiers; Message and Body can name a
	// service-account email, so they stay out of the token.
	if apiErr, ok := errors.AsType[*googleapi.Error](err); ok && apiErr != nil {
		if len(apiErr.Errors) > 0 && apiErr.Errors[0].Reason != "" {
			return fmt.Sprintf("gcp_%d_%s", apiErr.Code, apiErr.Errors[0].Reason)
		}

		return fmt.Sprintf("gcp_%d", apiErr.Code)
	}

	cause := err
	for {
		unwrapped := errors.Unwrap(cause)
		if unwrapped == nil {
			break
		}

		cause = unwrapped
	}

	return fmt.Sprintf("%T", cause)
}
