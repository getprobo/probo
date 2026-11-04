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

package console_v1

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"go.gearno.de/kit/httpserver"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/accessreview"
	"go.probo.inc/probo/pkg/accessreview/drivers"
	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/connector"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/saferedirect"
)

func handleConnectorComplete(
	logger *log.Logger,
	baseURL *baseurl.BaseURL,
	proboSvc *probo.Service,
	accessReviewSvc *accessreview.Service,
	connectorRegistry *connectorprotocol.Registry,
	safeRedirect *saferedirect.SafeRedirect,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()

		if oauthErr := query.Get("error"); oauthErr != "" {
			provider := redirectConnectorCallbackError(
				w,
				r,
				baseURL,
				connectorRegistry,
				safeRedirect,
				oauthErr,
			)
			logger.WarnCtx(r.Context(), "connector callback returned error",
				log.String("provider", provider),
				log.String("error", oauthErr),
			)

			return
		}

		completion, err := connectorRegistry.CompleteFromState(r.Context(), r)
		if err != nil {
			if redirectToGitHubAppInstall(w, r, logger, connectorRegistry, err) {
				return
			}

			provider := redirectConnectorCallbackError(
				w,
				r,
				baseURL,
				connectorRegistry,
				safeRedirect,
				connectorCompleteFailedMessage,
			)
			logger.ErrorCtx(r.Context(), "cannot complete connector",
				log.String("provider", provider),
				log.Error(err),
			)

			return
		}

		rawSettings, ok := connectorRawSettings(
			logger,
			w,
			r,
			completion,
			query,
		)
		if !ok {
			return
		}

		finishConnectorCompletion(
			w,
			r,
			logger,
			baseURL,
			proboSvc,
			accessReviewSvc,
			safeRedirect,
			completion,
			rawSettings,
		)
	}
}

func handleConnectorGitHubAppComplete(
	logger *log.Logger,
	baseURL *baseurl.BaseURL,
	proboSvc *probo.Service,
	accessReviewSvc *accessreview.Service,
	connectorRegistry *connectorprotocol.Registry,
	safeRedirect *saferedirect.SafeRedirect,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if callbackErr := query.Get("error"); callbackErr != "" {
			provider := redirectConnectorCallbackError(
				w,
				r,
				baseURL,
				connectorRegistry,
				safeRedirect,
				callbackErr,
			)
			logger.WarnCtx(r.Context(), "connector callback returned error",
				log.String("provider", provider),
				log.String("error", callbackErr),
			)

			return
		}

		completion, err := connectorRegistry.CompleteGitHubAppFromRequest(r.Context(), r)
		if err != nil {
			if redirectToGitHubAppInstall(w, r, logger, connectorRegistry, err) {
				return
			}

			redirectConnectorCallbackError(
				w,
				r,
				baseURL,
				connectorRegistry,
				safeRedirect,
				connectorCompleteFailedMessage,
			)
			logger.ErrorCtx(r.Context(), "cannot complete github app connector", log.Error(err))

			return
		}

		rawSettings, ok := githubAppConnectorRawSettings(logger, w, r, completion)
		if !ok {
			return
		}

		finishConnectorCompletion(
			w,
			r,
			logger,
			baseURL,
			proboSvc,
			accessReviewSvc,
			safeRedirect,
			completion,
			rawSettings,
		)
	}
}

func connectorRawSettings(
	logger *log.Logger,
	w http.ResponseWriter,
	r *http.Request,
	completion *connectorprotocol.CompletionState,
	query url.Values,
) (json.RawMessage, bool) {
	if completion.Protocol == connectorprotocol.ProtocolGitHubApp {
		return githubAppConnectorRawSettings(logger, w, r, completion)
	}

	return oauthConnectorRawSettings(logger, w, r, completion, query)
}

func githubAppConnectorRawSettings(
	logger *log.Logger,
	w http.ResponseWriter,
	r *http.Request,
	completion *connectorprotocol.CompletionState,
) (json.RawMessage, bool) {
	org := completion.ProviderMetadata[connectorprotocol.CompletionMetadataGitHubOrganization]

	raw, err := json.Marshal(&coredata.GitHubConnectorSettings{
		Organization: org,
	})
	if err != nil {
		logger.ErrorCtx(r.Context(), "cannot marshal github app settings", log.Error(err))
		httpserver.RenderError(w, http.StatusInternalServerError, fmt.Errorf("internal error"))

		return nil, false
	}

	return raw, true
}

func oauthConnectorRawSettings(
	logger *log.Logger,
	w http.ResponseWriter,
	r *http.Request,
	completion *connectorprotocol.CompletionState,
	query url.Values,
) (json.RawMessage, bool) {
	var connectorProvider coredata.ConnectorProvider
	if err := connectorProvider.UnmarshalText([]byte(completion.Provider)); err != nil {
		httpserver.RenderError(w, http.StatusBadRequest, fmt.Errorf("unsupported provider: %q", completion.Provider))
		return nil, false
	}

	var rawSettings json.RawMessage

	if connectorProvider == coredata.ConnectorProviderDatadog {
		domain := query.Get("domain")
		if !connectorprotocol.IsValidDatadogDomain(domain) {
			logger.WarnCtx(r.Context(), "rejecting invalid datadog domain",
				log.String("provider", string(connectorProvider)),
			)
			httpserver.RenderError(w, http.StatusBadRequest, fmt.Errorf("invalid domain"))

			return nil, false
		}

		region, _ := connectorprotocol.DatadogSiteForDomain(domain)

		raw, err := json.Marshal(&coredata.DatadogConnectorSettings{
			Region: region,
			Domain: domain,
		})
		if err != nil {
			logger.ErrorCtx(r.Context(), "cannot marshal datadog settings", log.Error(err))
			httpserver.RenderError(w, http.StatusInternalServerError, fmt.Errorf("internal error"))

			return nil, false
		}

		rawSettings = raw
	}

	if connectorProvider == coredata.ConnectorProviderZendesk {
		if !connectorprotocol.IsValidZendeskSubdomain(completion.Site) {
			logger.WarnCtx(r.Context(), "rejecting invalid zendesk subdomain",
				log.String("provider", string(connectorProvider)),
			)
			httpserver.RenderError(w, http.StatusBadRequest, fmt.Errorf("invalid subdomain"))

			return nil, false
		}

		raw, err := json.Marshal(&coredata.ZendeskConnectorSettings{
			Subdomain: completion.Site,
		})
		if err != nil {
			logger.ErrorCtx(r.Context(), "cannot marshal zendesk settings", log.Error(err))
			httpserver.RenderError(w, http.StatusInternalServerError, fmt.Errorf("internal error"))

			return nil, false
		}

		rawSettings = raw
	}

	if connectorProvider == coredata.ConnectorProviderPagerDuty {
		subdomain := query.Get("subdomain")
		if subdomain == "" {
			subdomain = completion.ProviderMetadata["subdomain"]
		}

		if subdomain != "" && !isValidPagerDutySubdomain(subdomain) {
			logger.WarnCtx(r.Context(), "rejecting invalid pagerduty subdomain",
				log.String("provider", string(connectorProvider)),
			)
			httpserver.RenderError(w, http.StatusBadRequest, fmt.Errorf("invalid subdomain"))

			return nil, false
		}

		if subdomain != "" {
			raw, err := json.Marshal(&coredata.PagerDutyConnectorSettings{
				Subdomain: subdomain,
			})
			if err != nil {
				logger.ErrorCtx(r.Context(), "cannot marshal pagerduty settings", log.Error(err))
				httpserver.RenderError(w, http.StatusInternalServerError, fmt.Errorf("internal error"))

				return nil, false
			}

			rawSettings = raw
		}
	}

	if connectorProvider == coredata.ConnectorProviderVercel {
		teamID := vercelCallbackTeamID(query)
		if teamID == "" {
			if oauth2Conn, ok := completion.Connection.(*connectorprotocol.OAuth2Connection); ok && oauth2Conn.AccessToken != "" {
				if uid, err := connectorprotocol.FetchVercelUserID(r.Context(), oauth2Conn.AccessToken); err == nil {
					teamID = uid
				} else {
					logger.WarnCtx(r.Context(), "cannot fetch vercel user id for personal-account fallback", log.Error(err))
				}
			}
		}

		if teamID == "" {
			httpserver.RenderError(w, http.StatusBadGateway, fmt.Errorf("cannot determine the Vercel team, connect Vercel again"))

			return nil, false
		}

		raw, err := json.Marshal(
			&coredata.VercelConnectorSettings{
				TeamID: teamID,
			},
		)
		if err != nil {
			logger.ErrorCtx(r.Context(), "cannot marshal vercel settings", log.Error(err))
			httpserver.RenderError(w, http.StatusInternalServerError, fmt.Errorf("internal error"))

			return nil, false
		}

		rawSettings = raw
	}

	return rawSettings, true
}

// continueRedirectURL parses the OAuth state's continue URL, falling
// back to the organization page when it is absent or unparsable.
func continueRedirectURL(
	ctx context.Context,
	logger *log.Logger,
	baseURL *baseurl.BaseURL,
	continueURL string,
	organizationID gid.GID,
) *url.URL {
	redirectURL := continueURL
	if redirectURL == "" {
		redirectURL = baseURL.WithPath("/organizations/" + organizationID.String()).MustString()
	}

	parsedURL, err := url.Parse(redirectURL)
	if err != nil {
		logger.ErrorCtx(ctx, "cannot parse redirect URL", log.Error(err))

		parsedURL, _ = url.Parse(baseURL.WithPath("/organizations/" + organizationID.String()).MustString())
	}

	return parsedURL
}

const (
	// connectorInstallCheckFailedMessage is shown when an install check fails
	// for a reason other than a rejection the provider explains.
	connectorInstallCheckFailedMessage = "Cannot verify the connection, please try again."

	// connectorCompleteFailedMessage is shown when the callback cannot be
	// completed, for example when the provider refuses the code exchange.
	connectorCompleteFailedMessage = "Cannot complete the connection, please try again."
)

func finishConnectorCompletion(
	w http.ResponseWriter,
	r *http.Request,
	logger *log.Logger,
	baseURL *baseurl.BaseURL,
	proboSvc *probo.Service,
	accessReviewSvc *accessreview.Service,
	safeRedirect *saferedirect.SafeRedirect,
	completion *connectorprotocol.CompletionState,
	rawSettings json.RawMessage,
) {
	var connectorProvider coredata.ConnectorProvider
	if err := connectorProvider.UnmarshalText([]byte(completion.Provider)); err != nil {
		httpserver.RenderError(w, http.StatusBadRequest, fmt.Errorf("unsupported provider: %q", completion.Provider))
		return
	}

	connection := completion.Connection

	organizationID, err := gid.ParseGID(completion.OrganizationID)
	if err != nil {
		httpserver.RenderError(w, http.StatusBadRequest, fmt.Errorf("cannot parse organization ID from state: %w", err))
		return
	}

	scope := coredata.NewScopeFromObjectID(organizationID)

	if err := accessReviewSvc.ValidateConnectorInstall(r.Context(), connectorProvider, connection); err != nil {
		message := connectorInstallCheckFailedMessage

		if rejected, ok := errors.AsType[*drivers.InstallRejectedError](err); ok && rejected != nil {
			message = rejected.Message

			logger.WarnCtx(r.Context(), "connector install rejected", log.String("provider", string(connectorProvider)))
		} else {
			logger.ErrorCtx(
				r.Context(),
				"cannot validate connector install",
				log.String("provider", string(connectorProvider)),
				log.String("failure", accessreview.ProbeFailureCode(err)),
			)
		}

		parsedURL := continueRedirectURL(r.Context(), logger, baseURL, completion.ContinueURL, organizationID)
		q := parsedURL.Query()
		q.Set("error", message)
		parsedURL.RawQuery = q.Encode()

		safeRedirect.Redirect(w, r, parsedURL.String(), "/", http.StatusSeeOther)

		return
	}

	var cnnctr *coredata.Connector

	if completion.ConnectorID != "" {
		connectorID, err := gid.ParseGID(completion.ConnectorID)
		if err != nil {
			httpserver.RenderError(w, http.StatusBadRequest, fmt.Errorf("cannot parse connector ID from state: %w", err))
			return
		}

		cnnctr, err = proboSvc.Connectors.Reconnect(
			r.Context(),
			scope,
			connector.ReconnectConnectorRequest{
				ConnectorID:    connectorID,
				OrganizationID: organizationID,
				Provider:       connectorProvider,
				Connection:     connection,
				RawSettings:    rawSettings,
			},
		)
		if err != nil {
			logger.ErrorCtx(r.Context(), "cannot reconnect connector", log.Error(err))
			httpserver.RenderError(w, http.StatusInternalServerError, fmt.Errorf("internal error"))

			return
		}
	} else {
		createReq := connector.CreateConnectorRequest{
			OrganizationID: organizationID,
			Name:           completion.Name,
			Provider:       connectorProvider,
			Protocol:       coredata.ConnectorProtocol(connection.Type()),
			Connection:     connection,
		}

		if rawSettings != nil {
			createReq.RawSettings = rawSettings
		}

		cnnctr, err = proboSvc.Connectors.Create(r.Context(), scope, createReq)
		if err != nil {
			logger.ErrorCtx(r.Context(), "cannot create connector", log.Error(err))
			httpserver.RenderError(w, http.StatusInternalServerError, fmt.Errorf("internal error"))

			return
		}

		accessReviewSvc.SelectSoleOrganization(r.Context(), scope, cnnctr.ID)
	}

	parsedURL := continueRedirectURL(r.Context(), logger, baseURL, completion.ContinueURL, organizationID)

	q := parsedURL.Query()
	q.Set("connector_id", cnnctr.ID.String())
	q.Set("provider", string(connectorProvider))

	if strings.Contains(completion.ContinueURL, "/access-reviews/sources") ||
		strings.Contains(completion.ContinueURL, "/settings/integrations") {
		missing, err := accessReviewSvc.SourceMissingOAuthScopes(r.Context(), scope, cnnctr.ID)
		if err != nil {
			logger.WarnCtx(r.Context(), "cannot determine missing OAuth scopes after connector callback", log.Error(err))
		} else if len(missing) > 0 {
			q.Set("error", accessreview.NewMissingOAuthScopesError(missing).Error())
		}
	}

	parsedURL.RawQuery = q.Encode()

	safeRedirect.Redirect(w, r, parsedURL.String(), "/", http.StatusSeeOther)
}

func redirectToGitHubAppInstall(
	w http.ResponseWriter,
	r *http.Request,
	logger *log.Logger,
	connectorRegistry *connectorprotocol.Registry,
	err error,
) bool {
	if !errors.Is(err, connectorprotocol.ErrGitHubAppInstallationRequired) {
		return false
	}

	installURL, urlErr := connectorRegistry.GitHubAppInstallationURL(r.URL.Query().Get("state"))
	if urlErr != nil {
		logger.ErrorCtx(r.Context(), "cannot build github app installation URL", log.Error(urlErr))
		httpserver.RenderError(w, http.StatusInternalServerError, fmt.Errorf("internal error"))

		return true
	}

	http.Redirect(w, r, installURL, http.StatusSeeOther)

	return true
}

// redirectConnectorCallbackError sends the browser back to the continue URL
// the state names, carrying message, and returns the state's provider.
func redirectConnectorCallbackError(
	w http.ResponseWriter,
	r *http.Request,
	baseURL *baseurl.BaseURL,
	connectorRegistry *connectorprotocol.Registry,
	safeRedirect *saferedirect.SafeRedirect,
	message string,
) string {
	provider := "unknown"
	redirectURL := baseURL.String()

	if stateToken := r.URL.Query().Get("state"); stateToken != "" {
		if connectorprotocol.IsGitHubAppState(stateToken) {
			if state, err := connectorRegistry.ValidateGitHubAppStateAllowExpired(stateToken); err == nil {
				provider = connectorprotocol.GitHubProvider

				if state.ContinueURL != "" {
					redirectURL = state.ContinueURL
				}
			}
		} else if payload, err := connectorprotocol.DecodeOAuth2StatePayload(stateToken); err == nil {
			if p := coredata.ConnectorProvider(payload.Data.Provider); p.IsValid() {
				provider = string(p)
			}

			if payload.Data.ContinueURL != "" {
				redirectURL = payload.Data.ContinueURL
			}
		}
	}

	parsedURL, err := url.Parse(redirectURL)
	if err != nil {
		parsedURL, _ = url.Parse(baseURL.String())
	}

	q := parsedURL.Query()
	q.Set("error", message)
	parsedURL.RawQuery = q.Encode()

	safeRedirect.Redirect(w, r, parsedURL.String(), "/", http.StatusSeeOther)

	return provider
}

// vercelCallbackTeamID returns the team identifier from Vercel's OAuth
// callback. Vercel uses the camelCase `teamId` query param (not snake_case
// `team_id`); the name is pinned by a test so it cannot silently regress.
func vercelCallbackTeamID(query url.Values) string {
	return query.Get("teamId")
}

// isValidPagerDutySubdomain reports whether s is a single DNS label
// (RFC 1035 §2.3.1). PagerDuty subdomains are tenant identifiers that
// will be embedded in API URLs; the OAuth callback is the only place
// where a malformed value can enter the system.
func isValidPagerDutySubdomain(s string) bool {
	if s == "" || len(s) > 63 {
		return false
	}

	for _, c := range s {
		switch {
		case c >= 'a' && c <= 'z':
		case c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9':
		case c == '-':
		default:
			return false
		}
	}

	return true
}
