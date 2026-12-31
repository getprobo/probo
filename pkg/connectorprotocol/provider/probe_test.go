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

package provider

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.probo.inc/probo/pkg/accessreview/drivers"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/coredata"
)

// probeRoundTripFunc lets a test capture the probe request and return a
// canned response without touching the network.
type probeRoundTripFunc func(*http.Request) (*http.Response, error)

func (f probeRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestBuiltinRegistry_ProbeCoverage(t *testing.T) {
	t.Parallel()

	r := NewBuiltinRegistry()

	for _, reg := range r.All() {
		// A workload identity provider's credential is a cloud SDK
		// credential, so its probe is a cloud call rather than an HTTP one and
		// none of the three HTTP forms can express it.
		hasProbe := reg.Probe != nil || reg.Endpoints.Probe != "" || reg.BuildProbeURL != nil
		if reg.SupportsWorkloadIdentity() {
			hasProbe = reg.WorkloadIdentity.Probe != nil
		}

		assert.True(t, hasProbe, "provider %s has no connection probe configured", reg.Provider)
	}
}

func TestBuildDatadogProbeURL(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderDatadog}
	require.NoError(t, conn.SetSettings(&coredata.DatadogConnectorSettings{
		Domain: "us3.datadoghq.com",
		Region: "US3",
	}))

	probeURL, err := buildDatadogProbeURL(conn, Endpoints{})
	require.NoError(t, err)
	assert.Equal(
		t,
		"https://api.us3.datadoghq.com/api/v2/users?page%5Bnumber%5D=0&page%5Bsize%5D=1",
		probeURL,
	)
}

func TestBuildSigNozProbeURL(t *testing.T) {
	t.Parallel()

	// A trailing slash is how the console form commonly submits it.
	conn := &coredata.Connector{Provider: coredata.ConnectorProviderSigNoz}
	require.NoError(t, conn.SetSettings(&coredata.SigNozConnectorSettings{
		BaseURL: "https://acme.us.signoz.cloud/",
	}))

	probeURL, err := buildSigNozProbeURL(conn, Endpoints{})
	require.NoError(t, err)
	assert.Equal(t, "https://acme.us.signoz.cloud/api/v2/users", probeURL)
}

func TestBuildGrafanaProbeURL(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderGrafana}
	require.NoError(
		t,
		conn.SetSettings(
			&coredata.GrafanaConnectorSettings{
				BaseURL: "https://grafana.example.com/",
			},
		),
	)

	probeURL, err := buildGrafanaProbeURL(conn, Endpoints{})
	require.NoError(t, err)
	assert.Equal(t, "https://grafana.example.com/api/org/users?limit=1", probeURL)
}

func TestBuildZendeskProbeURL(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderZendesk}
	require.NoError(t, conn.SetSettings(&coredata.ZendeskConnectorSettings{
		Subdomain: "acme",
	}))

	probeURL, err := buildZendeskProbeURL(conn, Endpoints{})
	require.NoError(t, err)
	assert.Contains(t, probeURL, "https://acme.zendesk.com/api/v2/users.json")
}

func TestProbeGitHub_UsesProtocolEndpoint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		protocol coredata.ConnectorProtocol
		wantPath string
	}{
		{
			name:     "oauth uses authenticated user",
			protocol: coredata.ConnectorProtocolOAuth2,
			wantPath: "/user",
		},
		{
			name:     "install protocol uses installation repositories",
			protocol: coredata.ConnectorProtocolGitHubApp,
			wantPath: "/installation/repositories",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				client := &http.Client{
					Transport: probeRoundTripFunc(func(req *http.Request) (*http.Response, error) {
						assert.Equal(t, tt.wantPath, req.URL.Path)

						return &http.Response{
							StatusCode: http.StatusOK,
							Body:       io.NopCloser(strings.NewReader(`{}`)),
							Header:     make(http.Header),
						}, nil
					}),
				}

				err := probeGitHub(
					context.Background(),
					client,
					&coredata.Connector{Protocol: tt.protocol},
					Endpoints{
						Probe:   "https://api.github.com/user",
						APIBase: "https://api.github.com",
					},
				)
				require.NoError(t, err)
			},
		)
	}
}

func TestBuildOktaProbeURL(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderOkta}
	require.NoError(t, conn.SetSettings(&coredata.OktaConnectorSettings{
		Domain: "acme.okta.com",
	}))

	probeURL, err := buildOktaProbeURL(conn, Endpoints{})
	require.NoError(t, err)
	assert.Equal(t, "https://acme.okta.com/api/v1/users?limit=1", probeURL)
}

func TestBuildLangfuseProbeURL(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderLangfuse}
	require.NoError(t, conn.SetSettings(&coredata.LangfuseConnectorSettings{
		BaseURL: "https://us.cloud.langfuse.com",
	}))

	probeURL, err := buildLangfuseProbeURL(conn, Endpoints{})
	require.NoError(t, err)
	assert.Equal(t, "https://us.cloud.langfuse.com/api/public/organizations/memberships", probeURL)
}

func TestBuildPostHogProbeURL(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderPostHog}
	require.NoError(t, conn.SetSettings(&coredata.PostHogConnectorSettings{
		BaseURL: "https://us.posthog.com",
	}))

	probeURL, err := buildPostHogProbeURL(conn)
	require.NoError(t, err)
	assert.Equal(t, "https://us.posthog.com/api/organizations/@current/", probeURL)
}

func TestBuildBitwardenProbeURL(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderBitwarden}
	require.NoError(t, conn.SetSettings(&coredata.BitwardenConnectorSettings{Region: "EU"}))

	probeURL, err := buildBitwardenProbeURL(conn, Endpoints{})
	require.NoError(t, err)
	assert.Equal(t, "https://api.bitwarden.eu/public/policies", probeURL)

	require.NoError(t, conn.SetSettings(&coredata.BitwardenConnectorSettings{}))

	_, err = buildBitwardenProbeURL(conn, Endpoints{})
	assert.Error(t, err, "a connector without a region has no host to probe")
}

func TestBuildOnePasswordProbeURL(t *testing.T) {
	t.Parallel()

	t.Run(
		"client credentials ask the users api of their region",
		func(t *testing.T) {
			t.Parallel()

			conn := &coredata.Connector{
				Provider: coredata.ConnectorProviderOnePassword,
				Connection: &connectorprotocol.OAuth2Connection{
					GrantType: connectorprotocol.OAuth2GrantTypeClientCredentials,
				},
			}
			require.NoError(
				t,
				conn.SetSettings(
					&coredata.OnePasswordUsersAPISettings{
						AccountID: "WX52YXL2MVEPBK43P3R4XMWKXI",
						Region:    "ENT",
					},
				),
			)

			probeURL, err := buildOnePasswordProbeURL(conn)
			require.NoError(t, err)
			assert.Equal(t, "https://api.ent.1password.com/v1/accounts/WX52YXL2MVEPBK43P3R4XMWKXI/users?max_page_size=1", probeURL)
		},
	)

	t.Run(
		"api key asks the scim bridge",
		func(t *testing.T) {
			t.Parallel()

			conn := &coredata.Connector{
				Provider:   coredata.ConnectorProviderOnePassword,
				Connection: &connectorprotocol.APIKeyConnection{APIKey: "scim-token"},
			}
			require.NoError(t, conn.SetSettings(&coredata.OnePasswordConnectorSettings{SCIMBridgeURL: "https://scim.example.test"}))

			probeURL, err := buildOnePasswordProbeURL(conn)
			require.NoError(t, err)
			assert.Equal(t, "https://scim.example.test/scim/v2/Users?count=1", probeURL)
		},
	)

	t.Run(
		"api key without a scim bridge",
		func(t *testing.T) {
			t.Parallel()

			conn := &coredata.Connector{
				Provider:   coredata.ConnectorProviderOnePassword,
				Connection: &connectorprotocol.APIKeyConnection{APIKey: "scim-token"},
			}

			_, err := buildOnePasswordProbeURL(conn)
			require.Error(t, err)
		},
	)
}

func TestProbeOnePassword(t *testing.T) {
	t.Parallel()

	usersAPI := &coredata.Connector{
		Provider: coredata.ConnectorProviderOnePassword,
		Connection: &connectorprotocol.OAuth2Connection{
			GrantType: connectorprotocol.OAuth2GrantTypeClientCredentials,
		},
	}
	require.NoError(
		t,
		usersAPI.SetSettings(
			&coredata.OnePasswordUsersAPISettings{
				AccountID: "WX52YXL2MVEPBK43P3R4XMWKXI",
				Region:    "US",
			},
		),
	)

	scimBridge := &coredata.Connector{
		Provider:   coredata.ConnectorProviderOnePassword,
		Connection: &connectorprotocol.APIKeyConnection{APIKey: "scim-token"},
	}
	require.NoError(t, scimBridge.SetSettings(&coredata.OnePasswordConnectorSettings{SCIMBridgeURL: "https://scim.example.test"}))

	cases := []struct {
		name       string
		conn       *coredata.Connector
		status     int
		wantAccept string
		wantReject bool
	}{
		{"users api accepts", usersAPI, http.StatusOK, "application/json", false},
		{"users api rejects", usersAPI, http.StatusUnauthorized, "application/json", true},
		{"scim bridge accepts", scimBridge, http.StatusOK, "application/scim+json", false},
		{"scim bridge rejects", scimBridge, http.StatusUnauthorized, "application/scim+json", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var gotAccept string

			client := &http.Client{Transport: probeRoundTripFunc(func(r *http.Request) (*http.Response, error) {
				gotAccept = r.Header.Get("Accept")

				return &http.Response{StatusCode: tc.status, Body: http.NoBody, Header: make(http.Header)}, nil
			})}

			err := NewBuiltinRegistry().ProbeConnection(t.Context(), client, tc.conn)

			assert.Equal(t, tc.wantAccept, gotAccept)

			if !tc.wantReject {
				require.NoError(t, err)
				return
			}

			rejected, ok := errors.AsType[*CredentialRejectedError](err)
			require.True(t, ok)
			assert.Equal(t, tc.status, rejected.StatusCode)
		})
	}

	t.Run("scim bridge missing", func(t *testing.T) {
		t.Parallel()

		conn := &coredata.Connector{
			Provider:   coredata.ConnectorProviderOnePassword,
			Connection: &connectorprotocol.APIKeyConnection{APIKey: "scim-token"},
		}

		client := &http.Client{Transport: probeRoundTripFunc(func(r *http.Request) (*http.Response, error) {
			t.Errorf("unexpected probe request to %s", r.URL)

			return nil, errors.New("unexpected probe request")
		})}

		err := NewBuiltinRegistry().ProbeConnection(t.Context(), client, conn)
		require.ErrorContains(t, err, "cannot build probe URL")
	})
}

func TestProbePostHog(t *testing.T) {
	t.Parallel()

	// A cloud OAuth connection carries no region (empty BaseURL): the token is
	// valid on exactly one PostHog region and the other rejects it with
	// 401/403. The probe must try every region and only report the credential
	// rejected when none accept it — mirroring the access-review driver — so an
	// EU token hitting us.posthog.com (probed first) does not falsely mark the
	// source disconnected while its access reviews keep working. A transient
	// 5xx on the token's own region is inconclusive, not a rejection.
	cases := []struct {
		name         string
		baseURL      string
		hostStatus   map[string]int
		wantErr      bool
		wantRejected bool
	}{
		{
			name:       "explicit region accepts",
			baseURL:    "https://us.posthog.com",
			hostStatus: map[string]int{"us.posthog.com": http.StatusOK},
			wantErr:    false,
		},
		{
			name:       "explicit region rejects",
			baseURL:    "https://us.posthog.com",
			hostStatus: map[string]int{"us.posthog.com": http.StatusUnauthorized},
			wantErr:    true,
		},
		{
			name:       "oauth EU token: US refuses, EU accepts",
			baseURL:    "",
			hostStatus: map[string]int{"us.posthog.com": http.StatusUnauthorized, "eu.posthog.com": http.StatusOK},
			wantErr:    false,
		},
		{
			name:       "oauth transient: US refuses, EU errors",
			baseURL:    "",
			hostStatus: map[string]int{"us.posthog.com": http.StatusUnauthorized, "eu.posthog.com": http.StatusInternalServerError},
			wantErr:    false,
		},
		{
			name:         "oauth dead token: every region refuses",
			baseURL:      "",
			hostStatus:   map[string]int{"us.posthog.com": http.StatusForbidden, "eu.posthog.com": http.StatusForbidden},
			wantErr:      true,
			wantRejected: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := &http.Client{Transport: probeRoundTripFunc(func(r *http.Request) (*http.Response, error) {
				status, ok := tc.hostStatus[r.URL.Host]
				if !ok {
					status = http.StatusNotFound
				}

				return &http.Response{StatusCode: status, Body: http.NoBody, Header: make(http.Header)}, nil
			})}

			conn := &coredata.Connector{Provider: coredata.ConnectorProviderPostHog}
			require.NoError(t, conn.SetSettings(&coredata.PostHogConnectorSettings{BaseURL: tc.baseURL}))

			err := probePostHog(context.Background(), client, conn, posthogRegistration().Endpoints)

			if !tc.wantErr {
				require.NoError(t, err)

				return
			}

			require.Error(t, err)

			// A credential every region refused must surface the sentinel so the
			// probe distinguishes it from an inconclusive/transient failure.
			if tc.wantRejected {
				require.ErrorIs(t, err, drivers.ErrPostHogCredentialRejected)
			}
		})
	}
}

func TestBuildScalewayProbeURL(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderScaleway}
	require.NoError(t, conn.SetSettings(&coredata.ScalewayConnectorSettings{
		OrganizationID: "11111111-2222-3333-4444-555555555555",
	}))

	probeURL, err := buildScalewayProbeURL(conn, Endpoints{APIBase: "https://api.scaleway.com/iam/v1alpha1"})
	require.NoError(t, err)
	assert.Equal(
		t,
		"https://api.scaleway.com/iam/v1alpha1/users?organization_id=11111111-2222-3333-4444-555555555555&page_size=1",
		probeURL,
	)
}

func TestBuildSegmentProbeURL(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderSegment}
	require.NoError(t, conn.SetSettings(&coredata.SegmentConnectorSettings{
		BaseURL: "https://eu1.api.segmentapis.com",
	}))

	probeURL, err := buildSegmentProbeURL(conn, Endpoints{})
	require.NoError(t, err)
	assert.Equal(t, "https://eu1.api.segmentapis.com/users?pagination.count=1", probeURL)
}

func TestProbeOpenRouter(t *testing.T) {
	t.Parallel()

	// probeOpenRouter must reject 401/403 (bad key) and 404 (a valid but
	// personal/non-organization key, which the members endpoint rejects with
	// 404), while letting 2xx pass.
	cases := []struct {
		name       string
		status     int
		wantReject bool
	}{
		{"valid management key", http.StatusOK, false},
		{"revoked key", http.StatusUnauthorized, true},
		{"forbidden key", http.StatusForbidden, true},
		{"personal (non-org) key", http.StatusNotFound, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var gotURL string

			client := &http.Client{Transport: probeRoundTripFunc(func(r *http.Request) (*http.Response, error) {
				gotURL = r.URL.String()

				return &http.Response{StatusCode: tc.status, Body: http.NoBody, Header: make(http.Header)}, nil
			})}

			err := probeOpenRouter(context.Background(), client, &coredata.Connector{Provider: coredata.ConnectorProviderOpenRouter}, openrouterRegistration().Endpoints)

			assert.Equal(t, "https://openrouter.ai/api/v1/organization/members?limit=1", gotURL)

			if tc.wantReject {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestProbeHeroku(t *testing.T) {
	t.Parallel()

	// The fix's contract: probeHeroku must send Heroku's versioned Accept
	// header — a plain "application/json" returns 400, which doProbeRequest
	// reads as connected and masks a dead token — and it must map 401/403 to
	// a rejection while letting 2xx pass.
	cases := []struct {
		name       string
		status     int
		wantReject bool
	}{
		{"valid credential", http.StatusOK, false},
		{"revoked credential", http.StatusUnauthorized, true},
		{"forbidden credential", http.StatusForbidden, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var gotAccept, gotURL string

			client := &http.Client{Transport: probeRoundTripFunc(func(r *http.Request) (*http.Response, error) {
				gotAccept = r.Header.Get("Accept")
				gotURL = r.URL.String()

				return &http.Response{StatusCode: tc.status, Body: http.NoBody, Header: make(http.Header)}, nil
			})}

			err := probeHeroku(context.Background(), client, &coredata.Connector{Provider: coredata.ConnectorProviderHeroku}, herokuRegistration().Endpoints)

			assert.Equal(t, "application/vnd.heroku+json; version=3", gotAccept)
			assert.Equal(t, "https://api.heroku.com/account", gotURL)

			if tc.wantReject {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestProbeRailway(t *testing.T) {
	t.Parallel()

	// Railway returns HTTP 200 with a populated errors array (data.me null) for
	// a rejected token instead of 401/403, so the probe must inspect the body —
	// the generic 401/403-only contract would falsely accept a dead token.
	cases := []struct {
		name       string
		status     int
		body       string
		wantReject bool
		// wantCredentialRejected separates a token Railway refused from an
		// outage. Both are errors, but only the first may reach the caller as
		// a credential rejection: reporting a 502 that way would tell a
		// customer to reconnect a working token.
		wantCredentialRejected bool
		// wantRefused holds Railway to the same reading of a 403 as
		// every provider probed through doProbeRequest: the credential was
		// taken and the operation refused.
		wantRefused bool
	}{
		{"valid token", http.StatusOK, `{"data":{"me":{"id":"u-1"}}}`, false, false, false},
		{"rejected token (200 + errors)", http.StatusOK, `{"errors":[{"message":"Not Authorized"}],"data":null}`, true, true, false},
		{"null me", http.StatusOK, `{"data":{"me":null}}`, true, true, false},
		{"unauthorized status", http.StatusUnauthorized, ``, true, true, false},
		{"forbidden status", http.StatusForbidden, ``, true, true, true},
		{"upstream outage", http.StatusBadGateway, `<html>502 Bad Gateway</html>`, true, false, false},
		{"rate limited", http.StatusTooManyRequests, `{"errors":[{"message":"rate limited"}]}`, true, false, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var gotURL, gotContentType string

			client := &http.Client{Transport: probeRoundTripFunc(func(r *http.Request) (*http.Response, error) {
				gotURL = r.URL.String()
				gotContentType = r.Header.Get("Content-Type")

				return &http.Response{
					StatusCode: tc.status,
					Body:       io.NopCloser(strings.NewReader(tc.body)),
					Header:     make(http.Header),
				}, nil
			})}

			err := probeRailway(context.Background(), client, &coredata.Connector{Provider: coredata.ConnectorProviderRailway}, railwayRegistration().Endpoints)

			assert.Equal(t, "https://backboard.railway.com/graphql/v2", gotURL)
			assert.Equal(t, "application/json", gotContentType)

			if !tc.wantReject {
				require.NoError(t, err)

				return
			}

			require.Error(t, err)

			rejected, isCredentialRejected := errors.AsType[*CredentialRejectedError](err)
			assert.Equal(t, tc.wantCredentialRejected, isCredentialRejected)

			if isCredentialRejected {
				assert.Equal(t, tc.wantRefused, rejected.OperationRefused)
			}
		})
	}
}

func TestProbeCrisp(t *testing.T) {
	t.Parallel()

	// probeCrisp must send the non-auth X-Crisp-Tier header (the generic
	// probeGET does not) and hit the configured website's operators/list
	// endpoint; 401/403 mean a rejected credential, and 404 means a valid token
	// pointed at a wrong/unbound website_id — a permanent misconfiguration that
	// must be rejected at connect time rather than fail every later review.
	cases := []struct {
		name       string
		status     int
		wantReject bool
	}{
		{"valid token", http.StatusOK, false},
		{"revoked token", http.StatusUnauthorized, true},
		{"forbidden token", http.StatusForbidden, true},
		{"wrong or unbound website (404)", http.StatusNotFound, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn := &coredata.Connector{Provider: coredata.ConnectorProviderCrisp}
			require.NoError(t, conn.SetSettings(&coredata.CrispConnectorSettings{WebsiteID: "abc-123"}))

			var gotURL, gotTier string

			client := &http.Client{Transport: probeRoundTripFunc(func(r *http.Request) (*http.Response, error) {
				gotURL = r.URL.String()
				gotTier = r.Header.Get("X-Crisp-Tier")

				return &http.Response{StatusCode: tc.status, Body: http.NoBody, Header: make(http.Header)}, nil
			})}

			err := probeCrisp(context.Background(), client, conn, crispRegistration().Endpoints)

			assert.Equal(t, "https://api.crisp.chat/v1/website/abc-123/operators/list", gotURL)
			assert.Equal(t, "plugin", gotTier)

			if tc.wantReject {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// TestBuildProbeURLFromAPIBase pins the URL of the three probe builders whose
// host is a compile-time constant and now comes from the registration's
// Endpoints.APIBase. Register can only check the agreement between APIBase and
// the STATIC Endpoints.Probe, so these assertions are what keeps a built probe
// URL on the same host as the driver.
func TestBuildProbeURLFromAPIBase(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		reg      *Registration
		settings any
		wantURL  string
	}{
		{
			name:     "neon",
			reg:      neonRegistration(),
			settings: &coredata.NeonConnectorSettings{OrganizationID: "org-cool-breeze-12345678"},
			wantURL:  "https://console.neon.tech/api/v2/organizations/org-cool-breeze-12345678/members?limit=1",
		},
		{
			name:     "render",
			reg:      renderRegistration(),
			settings: &coredata.RenderConnectorSettings{OwnerID: "tea-csp8nlbgbbvc73a8nn9g"},
			wantURL:  "https://api.render.com/v1/owners/tea-csp8nlbgbbvc73a8nn9g/members",
		},
		{
			name:     "qovery",
			reg:      qoveryRegistration(),
			settings: &coredata.QoveryConnectorSettings{OrganizationID: "c4f2de4d-3e50-4f98-bf00-065778f7f5b5"},
			wantURL:  "https://api.qovery.com/organization/c4f2de4d-3e50-4f98-bf00-065778f7f5b5/member",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn := &coredata.Connector{Provider: tc.reg.Provider}
			require.NoError(t, conn.SetSettings(tc.settings))
			require.NotNil(t, tc.reg.BuildProbeURL)

			probeURL, err := tc.reg.BuildProbeURL(conn, tc.reg.Endpoints)
			require.NoError(t, err)
			assert.Equal(t, tc.wantURL, probeURL)
		})
	}
}

// TestProbeClosureURL pins the URL each of these Probe closures emits now that
// it composes from Endpoints.APIBase instead of a hardcoded literal. The other
// closures (Crisp, Heroku, OpenRouter, Railway, PostHog) assert their own URL
// in the dedicated tests above.
func TestProbeClosureURL(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		reg     *Registration
		wantURL string
	}{
		{"linear", linearRegistration(), "https://api.linear.app/graphql"},
		{"linear_sync", linearSyncRegistration(), "https://api.linear.app/graphql"},
		{"monday", mondayRegistration(), "https://api.monday.com/v2"},
		{"anthropic", anthropicRegistration(), "https://api.anthropic.com/v1/organizations/users?limit=1"},
		{"square", squareRegistration(), "https://connect.squareup.com/v2/merchants/me"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var gotURL string

			client := &http.Client{Transport: probeRoundTripFunc(func(r *http.Request) (*http.Response, error) {
				gotURL = r.URL.String()

				return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Header: make(http.Header)}, nil
			})}

			require.NotNil(t, tc.reg.Probe)

			conn := &coredata.Connector{Provider: tc.reg.Provider}
			require.NoError(t, tc.reg.Probe(context.Background(), client, conn, tc.reg.Endpoints))
			assert.Equal(t, tc.wantURL, gotURL)
		})
	}
}

func TestDoProbeRequest_RejectsHTMLBody(t *testing.T) {
	t.Parallel()

	// A base URL the customer supplies can reach a server that is not the
	// provider's API: a single-page app serving its index for any unknown
	// path, an SSO portal, a proxy error page. Those answer 200, so the
	// status alone reports a healthy connector against which no request will
	// ever work — and the failure only surfaces much later, in a worker.
	cases := []struct {
		name       string
		status     int
		body       string
		wantReject bool
	}{
		{"json object", http.StatusOK, `{"site-name":"Acme"}`, false},
		{"json array", http.StatusOK, `[{"id":1}]`, false},
		{"empty body", http.StatusOK, "", false},
		{"no content", http.StatusNoContent, "", false},
		{"leading whitespace then json", http.StatusOK, "\n  {\"ok\":true}", false},
		{"html index page", http.StatusOK, "<!doctype html><html><body>Metabase</body></html>", true},
		{"uppercase doctype", http.StatusOK, "<!DOCTYPE html>\n<html lang=\"en\">", true},
		{"bare html element", http.StatusOK, "<html>\r\n<head><title>502</title></head>", true},
		{"html with leading whitespace", http.StatusOK, "\n\t<html></html>", true},
		{"html behind a byte order mark", http.StatusOK, "\xef\xbb\xbf<!doctype html>", true},
		{"html padded past the first read", http.StatusOK, strings.Repeat(" ", 600) + "<!doctype html>", true},
		{"proxy maintenance page on 5xx stays transient", http.StatusBadGateway, "<html><h1>502 Bad Gateway</h1></html>", false},
		{"not found html page stays a pass", http.StatusNotFound, "<html>404</html>", false},
		// An XML API is a legitimate thing to reach. Rejecting it would retire
		// a working connector, which is worse than missing a misconfiguration.
		{"xml declaration", http.StatusOK, `<?xml version="1.0"?><Error/>`, false},
		{"bare xml element", http.StatusOK, "<soap:Envelope><soap:Body/></soap:Envelope>", false},
		{"whitespace only", http.StatusOK, strings.Repeat(" ", 2000), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := &http.Client{Transport: probeRoundTripFunc(func(_ *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: tc.status,
					Body:       io.NopCloser(strings.NewReader(tc.body)),
					Header:     make(http.Header),
				}, nil
			})}

			req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://example.test/api/user", nil)
			require.NoError(t, err)

			err = doProbeRequest(client, req)

			if !tc.wantReject {
				require.NoError(t, err)

				return
			}

			var notAPI *NotAnAPIEndpointError

			require.ErrorAs(t, err, &notAPI)
			assert.Equal(t, tc.status, notAPI.StatusCode)
		})
	}
}

func TestDoProbeRequest_RefusalVerdict(t *testing.T) {
	t.Parallel()

	// The two rejections a customer fixes in different places: a credential
	// the provider will not take at all, and one it takes before refusing the
	// operation. An extra status a provider opts into is the former — it
	// opted in precisely because the status is unambiguous there.
	cases := []struct {
		name        string
		status      int
		extraReject []int
		wantRefused bool
	}{
		{name: "unauthorized status is the credential", status: http.StatusUnauthorized},
		{name: "forbidden status is the authorization", status: http.StatusForbidden, wantRefused: true},
		{
			name:        "opted-in status stays the credential",
			status:      http.StatusNotFound,
			extraReject: []int{http.StatusNotFound},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := &http.Client{Transport: probeRoundTripFunc(func(_ *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: tc.status,
					Body:       io.NopCloser(strings.NewReader(`{"error":"nope"}`)),
					Header:     make(http.Header),
				}, nil
			})}

			req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://example.test/api/user", nil)
			require.NoError(t, err)

			var rejected *CredentialRejectedError

			require.ErrorAs(t, doProbeRequest(client, req, tc.extraReject...), &rejected)
			assert.Equal(t, tc.status, rejected.StatusCode)
			assert.Equal(t, tc.wantRefused, rejected.OperationRefused)

			// Only a 403 is ever reclassified, so only a 403 pays to keep the
			// provider's explanation.
			if tc.status == http.StatusForbidden {
				assert.Equal(t, `{"error":"nope"}`, string(rejected.body))
			} else {
				assert.Nil(t, rejected.body)
			}
		})
	}

	t.Run("a talkative provider is cut off at the limit", func(t *testing.T) {
		t.Parallel()

		// The hosts this reads from are customer-supplied for Langfuse,
		// Metabase and SigNoz, so the body is bounded rather than trusted.
		client := &http.Client{Transport: probeRoundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusForbidden,
				Body:       io.NopCloser(strings.NewReader(strings.Repeat("a", rejectionBodyLimit*3))),
				Header:     make(http.Header),
			}, nil
		})}

		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://example.test/api/user", nil)
		require.NoError(t, err)

		var rejected *CredentialRejectedError

		require.ErrorAs(t, doProbeRequest(client, req), &rejected)
		assert.Len(t, rejected.body, rejectionBodyLimit)
	})
}

func TestClassifyRejection(t *testing.T) {
	t.Parallel()

	// The classifier only ever sees a 403, and its verdict replaces the one
	// the status gave. Anything else — a 401, a failure that is not a
	// rejection, a provider that registers no classifier — is left alone.
	// Every case carries a body, so the assertion that classification drops it
	// has something to drop, and a classifier can prove it was handed one.
	const explanation = `{"error":"this feature is not available on your plan"}`

	forbidden := func() *CredentialRejectedError {
		return &CredentialRejectedError{
			StatusCode:       http.StatusForbidden,
			OperationRefused: true,
			body:             []byte(explanation),
		}
	}

	cases := []struct {
		name           string
		reg            *Registration
		err            error
		wantRefused    bool
		wantClassified bool
	}{
		{
			name:        "no classifier leaves the status verdict",
			reg:         &Registration{},
			err:         forbidden(),
			wantRefused: true,
		},
		{
			name:           "classifier can demote a forbidden to a bad credential",
			reg:            &Registration{ClassifyRejection: func([]byte) bool { return false }},
			err:            forbidden(),
			wantRefused:    false,
			wantClassified: true,
		},
		{
			name: "classifier is not consulted on a 401",
			reg:  &Registration{ClassifyRejection: func([]byte) bool { return true }},
			err: &CredentialRejectedError{
				StatusCode: http.StatusUnauthorized,
				body:       []byte(explanation),
			},
			wantRefused: false,
		},
		{
			name:           "a wrapped rejection is still refined",
			reg:            &Registration{ClassifyRejection: func([]byte) bool { return false }},
			err:            fmt.Errorf("probe: %w", forbidden()),
			wantRefused:    false,
			wantClassified: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var classified []byte

			if inner := tc.reg.ClassifyRejection; inner != nil {
				tc.reg.ClassifyRejection = func(body []byte) bool {
					classified = body

					return inner(body)
				}
			}

			var rejected *CredentialRejectedError

			require.ErrorAs(t, classifyRejection(tc.reg, tc.err), &rejected)
			assert.Equal(t, tc.wantRefused, rejected.OperationRefused)
			assert.Nil(t, rejected.body, "provider text must not outlive classification")

			if tc.wantClassified {
				assert.Equal(t, explanation, string(classified), "the classifier reads the provider's explanation")
			} else {
				assert.Nil(t, classified)
			}
		})
	}

	// Seven providers answer through a custom Probe closure, and that branch of
	// ProbeConnection is the only other place a rejection carrying provider
	// text can escape. Driven through the registry, not classifyRejection, so
	// removing the call at either branch fails here.
	t.Run("a custom Probe closure is classified too", func(t *testing.T) {
		t.Parallel()

		r := NewRegistry()
		require.NoError(t, r.Register(&Registration{
			Provider:    coredata.ConnectorProviderSlack,
			DisplayName: "Slack",
			Probe: func(_ context.Context, httpClient *http.Client, _ *coredata.Connector, _ Endpoints) error {
				req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://example.test/api/user", nil)
				if err != nil {
					return err
				}

				return fmt.Errorf("slack probe: %w", doProbeRequest(httpClient, req))
			},
			ClassifyRejection: func([]byte) bool { return false },
		}))

		client := &http.Client{Transport: probeRoundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusForbidden,
				Body:       io.NopCloser(strings.NewReader(`{"error":"go away"}`)),
				Header:     make(http.Header),
			}, nil
		})}

		err := r.ProbeConnection(
			context.Background(),
			client,
			&coredata.Connector{Provider: coredata.ConnectorProviderSlack},
		)

		var rejected *CredentialRejectedError

		require.ErrorAs(t, err, &rejected)
		assert.False(t, rejected.OperationRefused, "the registration's classifier must reach a custom Probe's rejection")
		assert.Nil(t, rejected.body, "provider text must not outlive classification")
	})

	t.Run("passes a non-rejection through untouched", func(t *testing.T) {
		t.Parallel()

		notAPI := &NotAnAPIEndpointError{StatusCode: http.StatusOK}
		assert.Same(t, notAPI, classifyRejection(&Registration{}, notAPI))
		assert.NoError(t, classifyRejection(&Registration{}, nil))
	})
}

func TestDoProbeRequest_CredentialRejectionWinsOverMarkup(t *testing.T) {
	t.Parallel()

	// A 401 that renders a login page is still a rejected credential, which
	// is the more actionable verdict of the two.
	client := &http.Client{Transport: probeRoundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusUnauthorized,
			Body:       io.NopCloser(strings.NewReader("<html>sign in</html>")),
			Header:     make(http.Header),
		}, nil
	})}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://example.test/api/user", nil)
	require.NoError(t, err)

	var rejected *CredentialRejectedError

	require.ErrorAs(t, doProbeRequest(client, req), &rejected)
	assert.Equal(t, http.StatusUnauthorized, rejected.StatusCode)
}

func TestBuildRetoolProbeURL(t *testing.T) {
	t.Parallel()

	endpoints := Endpoints{APIBase: "https://api.retool.com/api/v2"}

	// Retool Cloud: the token routes to its own organization through the
	// shared gateway, so an empty setting is the cloud case and the probe must
	// compose from ep.APIBase rather than a literal — an APIBase override has
	// to move the check along with the driver.
	cloud := &coredata.Connector{Provider: coredata.ConnectorProviderRetool}
	require.NoError(t, cloud.SetSettings(&coredata.RetoolConnectorSettings{}))

	probeURL, err := buildRetoolProbeURL(cloud, endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://api.retool.com/api/v2/users?limit=1", probeURL)

	// Self-hosted: the instance origin plus Retool's own /api/v2 prefix.
	selfHosted := &coredata.Connector{Provider: coredata.ConnectorProviderRetool}
	require.NoError(t, selfHosted.SetSettings(&coredata.RetoolConnectorSettings{
		BaseURL: "https://retool.acme.internal",
	}))

	probeURL, err = buildRetoolProbeURL(selfHosted, endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://retool.acme.internal/api/v2/users?limit=1", probeURL)

	// Retool's own docs write a base URL as https://retool.example.com/api/v2,
	// so the prefix arriving already attached is the likeliest paste of all.
	// Appending unconditionally would build /api/v2/api/v2/users.
	withPrefix := &coredata.Connector{Provider: coredata.ConnectorProviderRetool}
	require.NoError(t, withPrefix.SetSettings(&coredata.RetoolConnectorSettings{
		BaseURL: "https://retool.acme.internal/api/v2",
	}))

	probeURL, err = buildRetoolProbeURL(withPrefix, endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://retool.acme.internal/api/v2/users?limit=1", probeURL)

	// A trailing slash is the shape a pasted URL arrives in and must not
	// double up in the path.
	trailing := &coredata.Connector{Provider: coredata.ConnectorProviderRetool}
	require.NoError(t, trailing.SetSettings(&coredata.RetoolConnectorSettings{
		BaseURL: "https://retool.acme.internal/",
	}))

	probeURL, err = buildRetoolProbeURL(trailing, endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://retool.acme.internal/api/v2/users?limit=1", probeURL)

	// Shapes a person really does paste, each of which slipped past a plain
	// suffix comparison: a dot segment kept the prefix and got a second one,
	// and a bare "?" survived as ForceQuery and swallowed the prefix into the
	// query string. Percent-encoding hides the same suffix from a raw compare.
	for _, raw := range []string{
		"https://retool.acme.internal/api/v2/.",
		"https://retool.acme.internal/?",
		"https://retool.acme.internal/api/%76%32",
	} {
		conn := &coredata.Connector{Provider: coredata.ConnectorProviderRetool}
		require.NoError(t, conn.SetSettings(&coredata.RetoolConnectorSettings{BaseURL: raw}))

		probeURL, err := buildRetoolProbeURL(conn, endpoints)
		require.NoErrorf(t, err, "%q", raw)
		assert.Equalf(t, "https://retool.acme.internal/api/v2/users?limit=1", probeURL, "%q", raw)
	}

	// An instance served under a path of its own keeps that path.
	subpath := &coredata.Connector{Provider: coredata.ConnectorProviderRetool}
	require.NoError(t, subpath.SetSettings(&coredata.RetoolConnectorSettings{
		BaseURL: "https://acme.internal/retool",
	}))

	probeURL, err = buildRetoolProbeURL(subpath, endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://acme.internal/retool/api/v2/users?limit=1", probeURL)

	// A setting that is not an http(s) URL is refused rather than reaching one.
	invalid := &coredata.Connector{Provider: coredata.ConnectorProviderRetool}
	require.NoError(t, invalid.SetSettings(&coredata.RetoolConnectorSettings{
		BaseURL: "ftp://retool.acme.internal",
	}))

	_, err = buildRetoolProbeURL(invalid, endpoints)
	require.Error(t, err)
}

func TestNewRelicEndpointFromSettings(t *testing.T) {
	t.Parallel()

	eu := &coredata.Connector{Provider: coredata.ConnectorProviderNewRelic}
	require.NoError(t, eu.SetSettings(&coredata.NewRelicConnectorSettings{Region: "eu"}))

	endpoint, err := newRelicEndpoint(eu)
	require.NoError(t, err)
	assert.Equal(t, "https://api.eu.newrelic.com/graphql", endpoint)

	// An unset region must not silently default to the US endpoint: an EU
	// customer's key answers 403 there, which reads as a permissions problem
	// rather than the misconfiguration it is.
	missing := &coredata.Connector{Provider: coredata.ConnectorProviderNewRelic}
	require.NoError(t, missing.SetSettings(&coredata.NewRelicConnectorSettings{}))

	_, err = newRelicEndpoint(missing)
	require.Error(t, err)
}

func TestTwingateEndpointFromSettings(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderTwingate}
	require.NoError(t, conn.SetSettings(&coredata.TwingateConnectorSettings{Network: "acme"}))

	endpoint, err := twingateEndpoint(conn)
	require.NoError(t, err)
	assert.Equal(t, "https://acme.twingate.com/api/graphql/", endpoint)

	// The network becomes the host label, so a value that is not a DNS label
	// is refused before it can reach a URL.
	hostile := &coredata.Connector{Provider: coredata.ConnectorProviderTwingate}
	require.NoError(t, hostile.SetSettings(&coredata.TwingateConnectorSettings{
		Network: "acme.evil.example",
	}))

	_, err = twingateEndpoint(hostile)
	require.Error(t, err)
}

// probeStubClient returns a client whose every request is answered by the
// canned status and body, recording the request it saw.
func probeStubClient(seen *[]*http.Request, status int, body string) *http.Client {
	return &http.Client{
		Transport: probeRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			*seen = append(*seen, req)

			return &http.Response{
				StatusCode: status,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     http.Header{"Content-Type": []string{"application/json"}},
			}, nil
		}),
	}
}

func TestSlackNeedsReconnect(t *testing.T) {
	t.Parallel()

	withToken := func(tokenType string, channelID string) *coredata.Connector {
		conn := &connectorprotocol.SlackConnection{TokenType: tokenType}
		conn.Settings.ChannelID = channelID

		return &coredata.Connector{Provider: coredata.ConnectorProviderSlack, Connection: conn}
	}

	missing := []string{"users:read"}
	needsReconnect := slackRegistration().NeedsReconnect

	assert.True(t, needsReconnect(withToken("bot", ""), nil))
	assert.False(t, needsReconnect(withToken(connectorprotocol.SlackTokenTypeUser, ""), nil))
	assert.True(t, needsReconnect(withToken(connectorprotocol.SlackTokenTypeUser, ""), missing))
	// A reconnect would swap the token that posts legacy messages, whatever
	// scopes that bot token misses.
	assert.False(t, needsReconnect(withToken("bot", "C123"), missing))
}

func TestProbeSlack(t *testing.T) {
	t.Parallel()

	newServer := func(t *testing.T, authTest string, usersInfo string) (*httptest.Server, func() []string) {
		t.Helper()

		var (
			mu    sync.Mutex
			paths []string
		)

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()

			paths = append(paths, r.URL.Path)
			mu.Unlock()

			switch r.URL.Path {
			case "/auth.test":
				_, _ = w.Write([]byte(authTest))
			case "/users.info", "/users.list":
				_, _ = w.Write([]byte(usersInfo))
			default:
				http.NotFound(w, r)
			}
		}))
		t.Cleanup(server.Close)

		requested := func() []string {
			mu.Lock()
			defer mu.Unlock()

			return append([]string(nil), paths...)
		}

		return server, requested
	}

	probe := func(server *httptest.Server, tokenType string) error {
		conn := &coredata.Connector{
			Provider:   coredata.ConnectorProviderSlack,
			Connection: &connectorprotocol.SlackConnection{TokenType: tokenType},
		}

		return slackRegistration().Probe(context.Background(), server.Client(), conn, Endpoints{APIBase: server.URL})
	}

	t.Run("admin user token", func(t *testing.T) {
		t.Parallel()

		server, requested := newServer(t, `{"ok":true,"user_id":"U1"}`, `{"ok":true,"user":{"id":"U1","is_admin":true}}`)
		require.NoError(t, probe(server, connectorprotocol.SlackTokenTypeUser))
		assert.Equal(t, []string{"/auth.test", "/users.info"}, requested())
	})

	t.Run("demoted installer", func(t *testing.T) {
		t.Parallel()

		server, _ := newServer(t, `{"ok":true,"user_id":"U1"}`, `{"ok":true,"user":{"id":"U1"}}`)
		rejected, ok := errors.AsType[*CredentialRejectedError](probe(server, connectorprotocol.SlackTokenTypeUser))
		require.True(t, ok)
		assert.True(t, rejected.OperationRefused)
	})

	t.Run("live bot token", func(t *testing.T) {
		t.Parallel()

		server, requested := newServer(t, "", `{"ok":true,"members":[]}`)
		require.NoError(t, probe(server, "bot"))
		// A bot is never an admin, so its probe skips the installer check.
		assert.Equal(t, []string{"/users.list"}, requested())
	})

	t.Run("revoked bot token", func(t *testing.T) {
		t.Parallel()

		server, _ := newServer(t, "", `{"ok":false,"error":"invalid_auth"}`)
		_, ok := errors.AsType[*CredentialRejectedError](probe(server, "bot"))
		assert.True(t, ok)
	})

	legacyProbe := func(server *httptest.Server) error {
		conn := &connectorprotocol.SlackConnection{TokenType: "bot"}
		conn.Settings.ChannelID = "C123"

		return slackRegistration().Probe(
			context.Background(),
			server.Client(),
			&coredata.Connector{Provider: coredata.ConnectorProviderSlack, Connection: conn},
			Endpoints{APIBase: server.URL},
		)
	}

	t.Run("live legacy messaging row", func(t *testing.T) {
		t.Parallel()

		// users.list would answer missing_scope, which must not show up.
		server, requested := newServer(t, `{"ok":true,"user_id":"B1"}`, `{"ok":false,"error":"missing_scope"}`)
		require.NoError(t, legacyProbe(server))
		assert.Equal(t, []string{"/auth.test"}, requested())
	})

	t.Run("revoked legacy messaging row", func(t *testing.T) {
		t.Parallel()

		server, _ := newServer(t, `{"ok":false,"error":"token_revoked"}`, "")
		_, ok := errors.AsType[*CredentialRejectedError](legacyProbe(server))
		assert.True(t, ok)
	})

	t.Run("bot token without users:read", func(t *testing.T) {
		t.Parallel()

		server, _ := newServer(t, "", `{"ok":false,"error":"missing_scope"}`)
		rejected, ok := errors.AsType[*CredentialRejectedError](probe(server, "bot"))
		require.True(t, ok)
		assert.True(t, rejected.OperationRefused)
	})
}

func TestSlackProbeVerdict(t *testing.T) {
	t.Parallel()

	rejections := []struct {
		name    string
		err     error
		status  int
		refused bool
	}{
		{"revoked token", &drivers.SlackAPIError{Method: "/auth.test", Code: "token_revoked"}, http.StatusUnauthorized, false},
		{"installer lost admin", &drivers.InstallRejectedError{Message: "not an admin"}, http.StatusForbidden, true},
		{"missing scope", &drivers.SlackAPIError{Method: "/users.info", Code: "missing_scope"}, http.StatusForbidden, true},
		{"2FA setup required", &drivers.SlackAPIError{Method: "/auth.test", Code: "two_factor_setup_required"}, http.StatusForbidden, true},
		{"HTTP 401", &drivers.SlackStatusError{Method: "/auth.test", StatusCode: http.StatusUnauthorized}, http.StatusUnauthorized, false},
	}

	for _, tc := range rejections {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rejected, ok := errors.AsType[*CredentialRejectedError](slackProbeVerdict(tc.err))
			require.True(t, ok)
			assert.Equal(t, tc.status, rejected.StatusCode)
			assert.Equal(t, tc.refused, rejected.OperationRefused)
		})
	}

	// Throttling, outages and migrations say nothing about the credential.
	for _, err := range []error{
		nil,
		&drivers.SlackAPIError{Method: "/auth.test", Code: "ratelimited"},
		&drivers.SlackAPIError{Method: "/auth.test", Code: "team_added_to_org"},
		&drivers.SlackStatusError{Method: "/auth.test", StatusCode: http.StatusTooManyRequests},
		&drivers.SlackStatusError{Method: "/auth.test", StatusCode: http.StatusBadGateway},
	} {
		assert.NoError(t, slackProbeVerdict(err))
	}
}

func TestProbeElevenLabs(t *testing.T) {
	t.Parallel()

	// No settings is elevenlabs.io: every connector created before the region.
	conn := &coredata.Connector{Provider: coredata.ConnectorProviderElevenLabs}
	endpoints := Endpoints{}

	// ElevenLabs refuses a key with 400 and an authentication_error body rather
	// than 401. Without that status in the reject set the badge would stay
	// green on a dead key, which is the whole reason this probe is a closure.
	for _, status := range []int{
		http.StatusBadRequest,
		http.StatusUnauthorized,
		http.StatusForbidden,
	} {
		var seen []*http.Request

		client := probeStubClient(&seen, status, `{"detail":{"type":"authentication_error"}}`)

		err := probeElevenLabs(t.Context(), client, conn, endpoints)

		rejected, ok := errors.AsType[*CredentialRejectedError](err)
		require.Truef(t, ok, "status %d should reject the credential, got %v", status, err)
		assert.Equal(t, status, rejected.StatusCode)
		// Only a 403 means the provider took the key and refused the call.
		assert.Equal(t, status == http.StatusForbidden, rejected.OperationRefused)

		require.Len(t, seen, 1)
		assert.Equal(t, "https://api.elevenlabs.io/v1/workspace/members", seen[0].URL.String())
	}

	// A live key answers with the roster.
	var seen []*http.Request

	require.NoError(t, probeElevenLabs(t.Context(), probeStubClient(&seen, http.StatusOK, `[]`), conn, endpoints))
	require.Len(t, seen, 1)

	// A residency key only works on its own region's host.
	eu := &coredata.Connector{Provider: coredata.ConnectorProviderElevenLabs}
	require.NoError(t, eu.SetSettings(&coredata.ElevenLabsConnectorSettings{Region: "eu"}))

	seen = nil

	require.NoError(t, probeElevenLabs(t.Context(), probeStubClient(&seen, http.StatusOK, `[]`), eu, endpoints))
	require.Len(t, seen, 1)
	assert.Equal(t, "https://api.eu.residency.elevenlabs.io/v1/workspace/members", seen[0].URL.String())

	// An unknown region sends nothing rather than a key to the wrong host.
	unknown := &coredata.Connector{Provider: coredata.ConnectorProviderElevenLabs}
	require.NoError(t, unknown.SetSettings(&coredata.ElevenLabsConnectorSettings{Region: "us"}))

	seen = nil

	require.Error(t, probeElevenLabs(t.Context(), probeStubClient(&seen, http.StatusOK, `[]`), unknown, endpoints))
	assert.Empty(t, seen)
}

func TestElevenLabsDriverFollowsRegion(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderElevenLabs}
	require.NoError(t, conn.SetSettings(&coredata.ElevenLabsConnectorSettings{Region: "sg"}))

	reg := elevenLabsRegistration()

	var seen []*http.Request

	driver, err := reg.NewDriver(t.Context(), probeStubClient(&seen, http.StatusOK, `[]`), conn, nil, reg.Endpoints)
	require.NoError(t, err)

	_, err = driver.ListAccounts(t.Context())
	require.NoError(t, err)

	// The driver and the probe resolve the same host, so the badge cannot
	// read healthy for a region the fetch never reaches.
	require.Len(t, seen, 1)
	assert.Equal(t, "https://api.sg.residency.elevenlabs.io/v1/workspace/members", seen[0].URL.String())
}

func TestProbeTwingate(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderTwingate}
	require.NoError(t, conn.SetSettings(&coredata.TwingateConnectorSettings{Network: "acme"}))

	// A dead token is the credential.
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		var seen []*http.Request

		err := probeTwingate(t.Context(), probeStubClient(&seen, status, `{}`), conn, Endpoints{})

		rejected, ok := errors.AsType[*CredentialRejectedError](err)
		require.Truef(t, ok, "status %d should reject the credential, got %v", status, err)
		assert.Equal(t, status, rejected.StatusCode)

		require.Len(t, seen, 1)
		assert.Equal(t, "https://acme.twingate.com/api/graphql/", seen[0].URL.String())
		assert.Equal(t, http.MethodPost, seen[0].Method)
	}

	// A network that does not exist answers 404, and that is the one thing the
	// customer types that a credential check cannot vet. It must not report as
	// a dead token, or they go and rotate a key that was fine.
	var missingSeen []*http.Request

	err := probeTwingate(
		t.Context(),
		probeStubClient(&missingSeen, http.StatusNotFound, `{"status":404}`),
		conn,
		Endpoints{},
	)

	notAPI, ok := errors.AsType[*NotAnAPIEndpointError](err)
	require.Truef(t, ok, "a 404 should report a wrong endpoint, got %v", err)
	assert.Equal(t, http.StatusNotFound, notAPI.StatusCode)
	assert.Contains(t, notAPI.Error(), "network name")

	_, isCredential := errors.AsType[*CredentialRejectedError](err)
	assert.False(t, isCredential, "a wrong network must not read as a rejected credential")

	// Twingate answers a refused query with 200 and an errors array, which the
	// status alone cannot show: a token that authenticates but cannot read the
	// roster would otherwise probe healthy and fail every campaign after.
	var refusedSeen []*http.Request

	err = probeTwingate(
		t.Context(),
		probeStubClient(&refusedSeen, http.StatusOK, `{"data":null,"errors":[{"message":"x"}]}`),
		conn,
		Endpoints{},
	)

	rejected, ok := errors.AsType[*CredentialRejectedError](err)
	require.Truef(t, ok, "a graphql errors array should reject, got %v", err)
	assert.True(t, rejected.OperationRefused)

	var seen []*http.Request

	body := `{"data":{"users":{"edges":[]}}}`
	require.NoError(t, probeTwingate(t.Context(), probeStubClient(&seen, http.StatusOK, body), conn, Endpoints{}))
	require.Len(t, seen, 1)
}

func TestProbeNewRelic(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderNewRelic}
	require.NoError(t, conn.SetSettings(&coredata.NewRelicConnectorSettings{Region: "eu"}))

	// Any live user key can answer a trivial query, but reading the roster
	// needs organization user management, which NerdGraph refuses with 200 and
	// an errors array. Reported as the operation being refused: the key is
	// good, the role is not, and those are fixed differently.
	var seen []*http.Request

	err := probeNewRelic(
		t.Context(),
		probeStubClient(&seen, http.StatusOK, `{"data":{"actor":{"organization":null}},"errors":[{"message":"x"}]}`),
		conn,
		Endpoints{},
	)

	rejected, ok := errors.AsType[*CredentialRejectedError](err)
	require.Truef(t, ok, "a graphql errors array should reject, got %v", err)
	assert.True(t, rejected.OperationRefused)

	require.Len(t, seen, 1)
	// The region setting, not a fixed host: a key from the other region is
	// answered with 403 there.
	assert.Equal(t, "https://api.eu.newrelic.com/graphql", seen[0].URL.String())

	// A dead key is refused outright.
	var deadSeen []*http.Request

	err = probeNewRelic(t.Context(), probeStubClient(&deadSeen, http.StatusUnauthorized, `{}`), conn, Endpoints{})
	rejected, ok = errors.AsType[*CredentialRejectedError](err)
	require.True(t, ok)
	assert.Equal(t, http.StatusUnauthorized, rejected.StatusCode)

	// A key that can read the roster passes.
	var okSeen []*http.Request

	body := `{"data":{"actor":{"organization":{"userManagement":{"authenticationDomains":{"nextCursor":null}}}}}}`
	require.NoError(t, probeNewRelic(t.Context(), probeStubClient(&okSeen, http.StatusOK, body), conn, Endpoints{}))
}

func TestPlainEndpointFromSettings(t *testing.T) {
	t.Parallel()

	us := &coredata.Connector{Provider: coredata.ConnectorProviderPlain}
	require.NoError(t, us.SetSettings(&coredata.PlainConnectorSettings{Region: "us"}))

	endpoint, err := plainEndpoint(us)
	require.NoError(t, err)
	assert.Equal(t, "https://core-api.us.plain.com/graphql/v1", endpoint)

	// An unset region must not silently default to one host: a key from the
	// other region is refused there, which reads as a dead credential rather
	// than the misconfiguration it is.
	missing := &coredata.Connector{Provider: coredata.ConnectorProviderPlain}
	require.NoError(t, missing.SetSettings(&coredata.PlainConnectorSettings{}))

	_, err = plainEndpoint(missing)
	require.Error(t, err)
}

func TestProbePlain(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderPlain}
	require.NoError(t, conn.SetSettings(&coredata.PlainConnectorSettings{Region: "uk"}))

	// A key missing a permission the roster needs is answered with 403: the
	// key is good, the permission is not, and those are fixed differently.
	var seen []*http.Request

	err := probePlain(
		t.Context(),
		probeStubClient(&seen, http.StatusForbidden, `{"errors":[{"message":"x"}],"data":null}`),
		conn,
		Endpoints{},
	)

	rejected, ok := errors.AsType[*CredentialRejectedError](err)
	require.Truef(t, ok, "a 403 should reject, got %v", err)
	assert.True(t, rejected.OperationRefused)

	require.Len(t, seen, 1)
	// The region setting, not a fixed host.
	assert.Equal(t, "https://core-api.uk.plain.com/graphql/v1", seen[0].URL.String())

	// The same refusal delivered as 200 with an errors array.
	var softSeen []*http.Request

	err = probePlain(
		t.Context(),
		probeStubClient(&softSeen, http.StatusOK, `{"errors":[{"message":"x"}],"data":null}`),
		conn,
		Endpoints{},
	)

	rejected, ok = errors.AsType[*CredentialRejectedError](err)
	require.Truef(t, ok, "a graphql errors array should reject, got %v", err)
	assert.True(t, rejected.OperationRefused)

	// A dead key is refused by every region, so the credential is blamed. The
	// other region is asked before saying so.
	var deadSeen []*http.Request

	err = probePlain(t.Context(), probeStubClient(&deadSeen, http.StatusUnauthorized, `{"message":"Unauthorized"}`), conn, Endpoints{})
	rejected, ok = errors.AsType[*CredentialRejectedError](err)
	require.True(t, ok)
	assert.Equal(t, http.StatusUnauthorized, rejected.StatusCode)
	assert.False(t, rejected.OperationRefused)

	require.Len(t, deadSeen, 2)
	assert.Equal(t, "core-api.uk.plain.com", deadSeen[0].URL.Host)
	assert.Equal(t, "core-api.us.plain.com", deadSeen[1].URL.Host)

	// A key the configured region refuses and the other accepts is a wrong
	// region, not a dead key: the setting is blamed and the key is left alone.
	wrongRegion := &http.Client{
		Transport: probeRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			status, body := http.StatusUnauthorized, `{"message":"Unauthorized"}`
			if req.URL.Host == "core-api.us.plain.com" {
				status, body = http.StatusOK, `{"data":{"myWorkspace":{"id":"w_1"}}}`
			}

			return &http.Response{
				StatusCode: status,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     http.Header{"Content-Type": []string{"application/json"}},
			}, nil
		}),
	}

	err = probePlain(t.Context(), wrongRegion, conn, Endpoints{})
	setting, ok := errors.AsType[*drivers.SettingRejectedError](err)
	require.Truef(t, ok, "a key from the other region should blame the region, got %v", err)
	assert.Equal(t, drivers.PlainWrongRegion, setting.Code)
	assert.Equal(t, plainRegionSetting, setting.Setting)
	assert.Contains(t, setting.Message, "us")

	// A key that can read the roster passes.
	var okSeen []*http.Request

	body := `{"data":{"users":{"edges":[]},"machineUsers":{"edges":[]}}}`
	require.NoError(t, probePlain(t.Context(), probeStubClient(&okSeen, http.StatusOK, body), conn, Endpoints{}))

	// A 200 with neither errors nor data is not a roster the driver could
	// read, so it must not report the connector as connected.
	for _, empty := range []string{`{}`, `{"data":null}`} {
		var emptySeen []*http.Request

		err = probePlain(t.Context(), probeStubClient(&emptySeen, http.StatusOK, empty), conn, Endpoints{})
		require.Errorf(t, err, "body %s should not pass", empty)

		_, ok = errors.AsType[*CredentialRejectedError](err)
		assert.Falsef(t, ok, "body %s is not a rejected credential", empty)
	}
}

func TestProbeSupabase(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderSupabase}
	require.NoError(t, conn.SetSettings(&coredata.SupabaseConnectorSettings{OrganizationSlug: "acmeorgslug"}))

	probe := func(client *http.Client) error {
		return NewBuiltinRegistry().ProbeConnection(t.Context(), client, conn)
	}

	t.Run("asks for the configured organization's members", func(t *testing.T) {
		t.Parallel()

		var seen []*http.Request

		require.NoError(t, probe(probeStubClient(&seen, http.StatusOK, `[]`)))
		require.Len(t, seen, 1)
		assert.Equal(t, "https://api.supabase.com/v1/organizations/acmeorgslug/members", seen[0].URL.String())
	})

	t.Run("dead token is the credential", func(t *testing.T) {
		t.Parallel()

		var seen []*http.Request

		err := probe(probeStubClient(&seen, http.StatusUnauthorized, `{}`))

		rejected, ok := errors.AsType[*CredentialRejectedError](err)
		require.Truef(t, ok, "401 should reject the credential, got %v", err)
		assert.Equal(t, http.StatusUnauthorized, rejected.StatusCode)
	})

	// A 404 is the slug's fault; a 403 is the token's reach, left for the key.
	for status, tc := range map[int]struct {
		code    string
		setting string
	}{
		http.StatusForbidden: {code: drivers.SupabaseOrganizationNotAccessible, setting: ""},
		http.StatusNotFound:  {code: drivers.SupabaseOrganizationNotFound, setting: "organizationSlug"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			t.Parallel()

			var seen []*http.Request

			err := probe(probeStubClient(&seen, status, `{"message":"x"}`))

			rejected, ok := errors.AsType[*drivers.SettingRejectedError](err)
			require.Truef(t, ok, "status %d should be a refused setting, got %v", status, err)
			assert.Equal(t, tc.code, rejected.Code)
			assert.Equal(t, tc.setting, rejected.Setting)

			_, isCredential := errors.AsType[*CredentialRejectedError](err)
			assert.False(t, isCredential)
		})
	}

	t.Run("edge page is not a refused setting", func(t *testing.T) {
		t.Parallel()

		client := &http.Client{
			Transport: probeRoundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusForbidden,
					Body:       io.NopCloser(strings.NewReader("<!doctype html><title>Attention Required</title>")),
					Header:     http.Header{"Content-Type": []string{"text/html; charset=UTF-8"}},
				}, nil
			}),
		}

		err := probe(client)

		_, isSetting := errors.AsType[*drivers.SettingRejectedError](err)
		assert.False(t, isSetting)

		rejected, ok := errors.AsType[*CredentialRejectedError](err)
		require.Truef(t, ok, "an edge 403 keeps the credential verdict, got %v", err)
		assert.Equal(t, http.StatusForbidden, rejected.StatusCode)
	})

	t.Run("provider outage keeps the connected verdict", func(t *testing.T) {
		t.Parallel()

		var seen []*http.Request

		require.NoError(t, probe(probeStubClient(&seen, http.StatusBadGateway, `{}`)))
	})

	t.Run("escapes the slug", func(t *testing.T) {
		t.Parallel()

		slashed := &coredata.Connector{Provider: coredata.ConnectorProviderSupabase}
		require.NoError(t, slashed.SetSettings(&coredata.SupabaseConnectorSettings{OrganizationSlug: "a/../b"}))

		var seen []*http.Request

		require.NoError(t, NewBuiltinRegistry().ProbeConnection(t.Context(), probeStubClient(&seen, http.StatusOK, `[]`), slashed))
		require.Len(t, seen, 1)
		assert.Equal(t, "https://api.supabase.com/v1/organizations/a%2F..%2Fb/members", seen[0].URL.String())
	})
}

func TestSettingChecksBeforeSave(t *testing.T) {
	t.Parallel()

	for _, prvdr := range []coredata.ConnectorProvider{
		coredata.ConnectorProviderSupabase,
		coredata.ConnectorProviderBetterStack,
		coredata.ConnectorProviderUniFi,
	} {
		reg, ok := NewBuiltinRegistry().Get(prvdr)
		require.True(t, ok)
		assert.Truef(t, reg.ChecksSettingsBeforeSave(), "%s must check its settings before save", prvdr)
	}
}

func TestProbeBetterStack(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderBetterStack}
	require.NoError(t, conn.SetSettings(&coredata.BetterStackConnectorSettings{TeamName: " Your team "}))

	probe := func(client *http.Client) error {
		return NewBuiltinRegistry().ProbeConnection(t.Context(), client, conn)
	}

	t.Run("asks for the configured team's members", func(t *testing.T) {
		t.Parallel()

		var seen []*http.Request

		require.NoError(t, probe(probeStubClient(&seen, http.StatusOK, `{"data":[]}`)))
		require.Len(t, seen, 1)
		assert.Equal(t, "betterstack.com", seen[0].URL.Host)
		assert.Equal(t, "/api/v2/team-members", seen[0].URL.Path)
		assert.Equal(t, "Your team", seen[0].URL.Query().Get("team_name"))
		assert.Equal(t, "1", seen[0].URL.Query().Get("page"))
	})

	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			t.Parallel()

			var seen []*http.Request

			err := probe(probeStubClient(&seen, status, `{}`))

			rejected, ok := errors.AsType[*CredentialRejectedError](err)
			require.Truef(t, ok, "status %d should reject the credential, got %v", status, err)
			assert.Equal(t, status, rejected.StatusCode)
		})
	}

	t.Run("unknown team rejects the team name", func(t *testing.T) {
		t.Parallel()

		var seen []*http.Request

		err := probe(probeStubClient(&seen, http.StatusUnprocessableEntity, `{"errors":"Team not found"}`))

		rejected, ok := errors.AsType[*drivers.SettingRejectedError](err)
		require.Truef(t, ok, "422 should reject the team name, got %v", err)
		assert.Equal(t, drivers.BetterStackTeamNotFound, rejected.Code)
		assert.Equal(t, "teamName", rejected.Setting)
	})
}

func TestProbeUniFi(t *testing.T) {
	t.Parallel()

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderUniFi}
	require.NoError(t, conn.SetSettings(&coredata.UniFiConnectorSettings{ConsoleID: "ABCDEF0123:1234567890"}))

	probe := func(client *http.Client) error {
		return NewBuiltinRegistry().ProbeConnection(t.Context(), client, conn)
	}

	t.Run("reads the console's network admins", func(t *testing.T) {
		t.Parallel()

		var seen []*http.Request

		require.NoError(t, probe(probeStubClient(&seen, http.StatusOK, `{"meta":{"rc":"ok"},"data":[]}`)))
		require.Len(t, seen, 1)
		assert.Equal(
			t,
			"https://api.ui.com/v1/connector/consoles/ABCDEF0123:1234567890/proxy/network/api/stat/admin",
			seen[0].URL.String(),
		)
	})

	for name, body := range map[string]string{
		"legacy error flag":  `{"meta":{"rc":"error","msg":"api.err.NoPermission"},"data":[]}`,
		"missing ok flag":    `{"status":"ok"}`,
		"missing admin list": `{"meta":{"rc":"ok"}}`,
	} {
		t.Run(name+" refuses the operation", func(t *testing.T) {
			t.Parallel()

			var seen []*http.Request

			err := probe(probeStubClient(&seen, http.StatusOK, body))

			rejected, ok := errors.AsType[*CredentialRejectedError](err)
			require.Truef(t, ok, "%s should refuse the operation, got %v", name, err)
			assert.True(t, rejected.OperationRefused)
		})
	}

	t.Run("console 400 rejects", func(t *testing.T) {
		t.Parallel()

		var seen []*http.Request

		err := probe(probeStubClient(&seen, http.StatusBadRequest, `{"meta":{"rc":"error","msg":"api.err.Invalid"},"data":[]}`))

		rejected, ok := errors.AsType[*CredentialRejectedError](err)
		require.Truef(t, ok, "a console 400 should reject, got %v", err)
		assert.Equal(t, http.StatusBadRequest, rejected.StatusCode)
	})

	t.Run("bad key rejects the credential", func(t *testing.T) {
		t.Parallel()

		var seen []*http.Request

		err := probe(probeStubClient(&seen, http.StatusUnauthorized, `{"code":"unauthorized","httpStatusCode":401}`))

		rejected, ok := errors.AsType[*CredentialRejectedError](err)
		require.Truef(t, ok, "401 should reject the credential, got %v", err)
		assert.Equal(t, http.StatusUnauthorized, rejected.StatusCode)
	})

	for _, tc := range []struct {
		status int
		code   string
	}{
		{http.StatusForbidden, drivers.UniFiConsoleUnreachable},
		{http.StatusBadRequest, drivers.UniFiConsoleUnsupported},
	} {
		t.Run(http.StatusText(tc.status)+" rejects the console id", func(t *testing.T) {
			t.Parallel()

			var seen []*http.Request

			err := probe(probeStubClient(&seen, tc.status, fmt.Sprintf(`{"code":"x","httpStatusCode":%d}`, tc.status)))

			rejected, ok := errors.AsType[*drivers.SettingRejectedError](err)
			require.Truef(t, ok, "%d should reject the console id, got %v", tc.status, err)
			assert.Equal(t, tc.code, rejected.Code)
			assert.Equal(t, "consoleId", rejected.Setting)
		})
	}
}
