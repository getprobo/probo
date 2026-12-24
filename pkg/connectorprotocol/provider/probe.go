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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"go.probo.inc/probo/pkg/accessreview/drivers"
	"go.probo.inc/probo/pkg/cloud"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/coredata"
)

// Non-URL request metadata the probe closures need. Every host-bearing URL a
// probe emits comes from the registration's Endpoints or from the connector's
// own settings, never from a literal here, so an APIBase override moves the
// connection check along with the driver.
const (
	anthropicAPIVersion = "2023-06-01"
	crispTierHeader     = "X-Crisp-Tier"
	crispTierValue      = "plugin"
	squareVersion       = "2026-05-20"
)

// ProbeConnection verifies that the connector credential, and for some
// providers its settings, are accepted by the provider. It dispatches to a
// provider-specific Probe closure when registered, otherwise issues a
// lightweight GET against ProbeURL or BuildProbeURL. An empty probe URL means
// the check is skipped.
func (r *Registry) ProbeConnection(
	ctx context.Context,
	httpClient *http.Client,
	conn *coredata.Connector,
) error {
	reg, ok := r.Get(conn.Provider)
	if !ok {
		return nil
	}

	if reg.Probe != nil {
		return classifyRejection(reg, reg.Probe(ctx, httpClient, conn, reg.Endpoints))
	}

	probeURL := reg.Endpoints.Probe
	if reg.BuildProbeURL != nil {
		built, err := reg.BuildProbeURL(conn, reg.Endpoints)
		if err != nil {
			return fmt.Errorf("cannot build probe URL: %w", err)
		}

		probeURL = built
	}

	return classifyRejection(reg, probeGET(ctx, httpClient, probeURL))
}

// classifyRejection lets a registration read the provider's own explanation of
// a rejection the status alone cannot settle. Only a 403 is ambiguous: 401 is
// always the credential, and an extra status a provider rejects on is one it
// chose precisely because it is unambiguous. The error is refined in place so
// that whatever a provider's Probe wrapped it in survives, and the body is
// dropped either way — no caller past this point may read provider text.
func classifyRejection(reg *Registration, err error) error {
	rejected, ok := errors.AsType[*CredentialRejectedError](err)
	if !ok || rejected == nil {
		return err
	}

	if reg.ClassifyRejection != nil && rejected.StatusCode == http.StatusForbidden {
		rejected.OperationRefused = reg.ClassifyRejection(rejected.body)
	}

	rejected.body = nil

	return err
}

// ProbeCloudConnection is ProbeConnection for a workload identity connector,
// whose credential is a cloud SDK credential rather than an *http.Client. A
// provider that registers no ProbeCloud skips the check, matching the empty
// probe URL contract above.
func (r *Registry) ProbeCloudConnection(
	ctx context.Context,
	session cloud.Session,
	conn *coredata.Connector,
) error {
	reg, ok := r.Get(conn.Provider)
	if !ok || reg.WorkloadIdentity == nil || reg.WorkloadIdentity.Probe == nil {
		return nil
	}

	return reg.WorkloadIdentity.Probe(ctx, session, conn)
}

// DiscoverAccounts lists the vendor accounts a connector can enable.
// A provider that does not support organization install returns an empty list.
func (r *Registry) DiscoverAccounts(
	ctx context.Context,
	session cloud.Session,
	conn *coredata.Connector,
) ([]DiscoveredAccount, error) {
	reg, ok := r.Get(conn.Provider)
	if !ok || !reg.SupportsOrganizationInstall() {
		return []DiscoveredAccount{}, nil
	}

	accounts, err := reg.WorkloadIdentity.DiscoverAccounts(ctx, session, conn)
	if err != nil {
		return nil, err
	}

	if accounts == nil {
		return []DiscoveredAccount{}, nil
	}

	return accounts, nil
}

func probeGET(ctx context.Context, httpClient *http.Client, probeURL string) error {
	if probeURL == "" {
		return nil
	}

	req, err := newProbeGET(ctx, probeURL)
	if err != nil {
		return err
	}

	return doProbeRequest(httpClient, req)
}

func newProbeGET(ctx context.Context, probeURL string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, probeURL, nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create probe request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	return req, nil
}

func probePOSTJSON(
	ctx context.Context,
	httpClient *http.Client,
	probeURL string,
	payload any,
	extraHeaders map[string]string,
	extraReject ...int,
) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("cannot marshal probe request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, probeURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("cannot create probe request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	for key, value := range extraHeaders {
		req.Header.Set(key, value)
	}

	return doProbeRequest(httpClient, req, extraReject...)
}

// CredentialRejectedError reports that the provider refused the credential,
// carrying the status separately so callers can log it without the message.
//
// OperationRefused separates the two rejections a customer fixes differently: a
// credential the provider will not accept at all (a dead key, the wrong kind
// of key) from one it accepts before refusing what was asked of it (a plan
// that excludes the endpoint, a role without the permission). The status
// decides it — 401 is the credential, 403 is the refusal — unless the provider
// explains itself in the body and its registration reads that explanation.
//
// Deliberately not named for HTTP's own word: 401 is the status called
// Unauthorized, and this is the bit that is true for 403.
type CredentialRejectedError struct {
	StatusCode       int
	OperationRefused bool

	// body is the provider's own explanation, held only until ProbeConnection
	// has run the registration's ClassifyRejection over it. Provider-controlled
	// text, so it stays unexported and out of Error().
	body []byte
}

func (e *CredentialRejectedError) Error() string {
	return fmt.Sprintf("credential rejected: status %d", e.StatusCode)
}

// newCredentialRejected builds the rejection a status implies, so that the
// "403 is the authorization, everything else is the credential" rule lives in
// one place rather than at each site that answers a provider's refusal.
func newCredentialRejected(statusCode int) *CredentialRejectedError {
	return &CredentialRejectedError{
		StatusCode:       statusCode,
		OperationRefused: statusCode == http.StatusForbidden,
	}
}

// NotAnAPIEndpointError reports that the probe reached a server that is not
// this provider's API: it answered with markup instead of JSON, or it answered
// that nothing lives at the host the customer named. Either way the credential
// was never the problem, so it must not be reported as one.
//
// It carries no response body: the page is the customer's and may hold
// anything. Detail is Probo's own words, never the provider's.
type NotAnAPIEndpointError struct {
	StatusCode int

	// Detail replaces the default explanation for a provider that can say
	// something more useful than "this answered with a page". Empty keeps the
	// markup wording.
	Detail string
}

func (e *NotAnAPIEndpointError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("%s (status %d)", e.Detail, e.StatusCode)
	}

	return fmt.Sprintf(
		"endpoint returned an HTML page instead of JSON (status %d): check the instance URL points at the API",
		e.StatusCode,
	)
}

// rejectionBodyLimit caps what a provider's explanation of a rejection can
// cost: enough for the one-line JSON error a rejection carries, never enough
// for a page.
const rejectionBodyLimit = 4 << 10

// doProbeRequest executes a probe request and maps the status to a verdict:
// 401/403 always mean the credential is rejected, any 2xx/other status means
// connected. extraReject lets a provider add statuses that also mean a hard
// rejection (e.g. OpenRouter's 404 for a non-organization key); pass none for
// the default 401/403-only contract. A rejection is the credential's fault
// unless the status is 403, which means the provider got far enough to refuse
// the operation instead.
//
// A 2xx that answers with an HTML document is rejected: only there does the
// status lie.
// A customer-supplied base URL can reach a single-page app serving its index
// for any unknown path, or an SSO portal, and both answer 200. Other statuses
// keep their existing verdict, so a provider's 5xx maintenance page stays a
// transient failure rather than flipping a working connector to disconnected.
func doProbeRequest(httpClient *http.Client, req *http.Request, extraReject ...int) error {
	return sendProbe(
		httpClient,
		req,
		func(resp *http.Response) error {
			return probeVerdict(resp, extraReject...)
		},
	)
}

// sendProbe executes a probe request and returns what verdict makes of the
// response, draining and closing the body either way.
func sendProbe(httpClient *http.Client, req *http.Request, verdict func(*http.Response) error) error {
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("probe request failed: %w", err)
	}

	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	return verdict(resp)
}

func probeVerdict(resp *http.Response, extraReject ...int) error {
	if resp.StatusCode == http.StatusUnauthorized ||
		resp.StatusCode == http.StatusForbidden ||
		slices.Contains(extraReject, resp.StatusCode) {
		rejected := newCredentialRejected(resp.StatusCode)

		// Only a 403 is ever reclassified, so only a 403 body is worth keeping.
		if resp.StatusCode == http.StatusForbidden {
			rejected.body, _ = io.ReadAll(io.LimitReader(resp.Body, rejectionBodyLimit))
		}

		return rejected
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 && respondsWithHTML(resp.Body) {
		return &NotAnAPIEndpointError{StatusCode: resp.StatusCode}
	}

	return nil
}

// respondsWithHTML reports whether the body opens an HTML document. It matches
// HTML specifically rather than any '<': an XML API is a legitimate thing for a
// probe to reach, and a false positive here retires a working connector.
//
// Leading whitespace is skipped over a bounded number of reads, so a page
// padded ahead of its doctype is still recognised without letting a slow or
// endless body hold the probe open.
func respondsWithHTML(body io.Reader) bool {
	// The byte order mark some servers prepend to an HTML page.
	const utf8BOM = "\xef\xbb\xbf"

	prefixes := [][]byte{
		[]byte("<!doctype"),
		[]byte("<html"),
		[]byte("<head"),
		[]byte("<body"),
	}

	var (
		buf     [512]byte
		scanned []byte
	)

	for range 8 {
		n, err := io.ReadFull(body, buf[:])
		if n > 0 {
			scanned = append(scanned, buf[:n]...)
			scanned = bytes.TrimLeft(bytes.TrimPrefix(scanned, []byte(utf8BOM)), " \t\r\n\v\f")
		}

		// Keep reading only while everything seen so far is whitespace; the
		// longest prefix below decides how much is enough to classify.
		if len(scanned) >= 9 || err != nil {
			break
		}
	}

	lowered := bytes.ToLower(scanned)

	for _, prefix := range prefixes {
		if bytes.HasPrefix(lowered, prefix) {
			return true
		}
	}

	return false
}

func buildDatadogProbeURL(conn *coredata.Connector, _ Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.DatadogConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read datadog connector settings: %w", err)
	}

	if !connectorprotocol.IsValidDatadogDomain(s.Domain) {
		return "", fmt.Errorf("invalid or missing datadog domain")
	}

	q := url.Values{}
	q.Set("page[size]", "1")
	q.Set("page[number]", "0")

	endpoint := url.URL{
		Scheme:   "https",
		Host:     "api." + s.Domain,
		Path:     "/api/v2/users",
		RawQuery: q.Encode(),
	}

	return endpoint.String(), nil
}

func buildZendeskProbeURL(conn *coredata.Connector, _ Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.ZendeskConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read zendesk connector settings: %w", err)
	}

	if !connectorprotocol.IsValidZendeskSubdomain(s.Subdomain) {
		return "", fmt.Errorf("invalid or missing zendesk subdomain")
	}

	q := url.Values{}
	q.Set("page[size]", "1")
	q.Add("role[]", "agent")
	q.Add("role[]", "admin")

	endpoint := url.URL{
		Scheme:   "https",
		Host:     s.Subdomain + ".zendesk.com",
		Path:     "/api/v2/users.json",
		RawQuery: q.Encode(),
	}

	return endpoint.String(), nil
}

func buildOktaProbeURL(conn *coredata.Connector, _ Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.OktaConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read okta connector settings: %w", err)
	}

	if !connectorprotocol.IsValidOktaDomain(s.Domain) {
		return "", fmt.Errorf("invalid or missing okta domain")
	}

	endpoint := url.URL{
		Scheme:   "https",
		Host:     s.Domain,
		Path:     "/api/v1/users",
		RawQuery: url.Values{"limit": {"1"}}.Encode(),
	}

	return endpoint.String(), nil
}

func buildNeonProbeURL(conn *coredata.Connector, ep Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.NeonConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read neon connector settings: %w", err)
	}

	if s.OrganizationID == "" {
		return "", fmt.Errorf("missing neon organization_id")
	}

	endpoint, err := url.JoinPath(
		ep.APIBase,
		"organizations",
		url.PathEscape(s.OrganizationID),
		"members",
	)
	if err != nil {
		return "", fmt.Errorf("cannot build neon probe URL: %w", err)
	}

	q := url.Values{"limit": {"1"}}

	return endpoint + "?" + q.Encode(), nil
}

// probeSupabase asks for the configured organization's members, as the driver
// does. A refused slug is blamed on the slug; an organization the token cannot
// reach is left unassigned, for the key.
func probeSupabase(
	ctx context.Context,
	httpClient *http.Client,
	conn *coredata.Connector,
	ep Endpoints,
) error {
	s, err := coredata.ConnectorSettings[coredata.SupabaseConnectorSettings](conn)
	if err != nil {
		return fmt.Errorf("cannot read supabase connector settings: %w", err)
	}

	if s.OrganizationSlug == "" {
		return fmt.Errorf("missing supabase organization_slug")
	}

	endpoint, err := drivers.SupabaseMembersURL(ep.APIBase, s.OrganizationSlug)
	if err != nil {
		return fmt.Errorf("cannot build supabase probe URL: %w", err)
	}

	req, err := newProbeGET(ctx, endpoint)
	if err != nil {
		return err
	}

	return sendProbe(
		httpClient,
		req,
		func(resp *http.Response) error {
			rejected := drivers.SupabaseMembersRejection(resp)
			if rejected == nil {
				return probeVerdict(resp)
			}

			if rejected.Code == drivers.SupabaseOrganizationNotFound {
				rejected.Setting = supabaseOrganizationSlugSetting
			}

			return rejected
		},
	)
}

// probeBetterStack asks for the configured team's members, as the driver does.
func probeBetterStack(
	ctx context.Context,
	httpClient *http.Client,
	conn *coredata.Connector,
	ep Endpoints,
) error {
	s, err := coredata.ConnectorSettings[coredata.BetterStackConnectorSettings](conn)
	if err != nil {
		return fmt.Errorf("cannot read better stack connector settings: %w", err)
	}

	teamName := strings.TrimSpace(s.TeamName)
	if teamName == "" {
		return fmt.Errorf("missing better stack team_name")
	}

	endpoint, err := drivers.BetterStackTeamMembersURL(ep.APIBase, teamName, 1)
	if err != nil {
		return fmt.Errorf("cannot build better stack probe URL: %w", err)
	}

	req, err := newProbeGET(ctx, endpoint)
	if err != nil {
		return err
	}

	return sendProbe(
		httpClient,
		req,
		func(resp *http.Response) error {
			rejected := drivers.BetterStackTeamMembersRejection(resp)
			if rejected == nil {
				return probeVerdict(resp)
			}

			rejected.Setting = betterStackTeamNameSetting

			return rejected
		},
	)
}

// probeUniFi reads the console's Network administrators, the list the driver
// reads first. The connector refuses a console the key cannot reach with its
// own 403 or 400, which the check blames on the Console ID.
func probeUniFi(
	ctx context.Context,
	httpClient *http.Client,
	conn *coredata.Connector,
	ep Endpoints,
) error {
	s, err := coredata.ConnectorSettings[coredata.UniFiConnectorSettings](conn)
	if err != nil {
		return fmt.Errorf("cannot read unifi connector settings: %w", err)
	}

	networkURL, err := drivers.UniFiNetworkURL(ep.APIBase, s.ConsoleID)
	if err != nil {
		return fmt.Errorf("cannot build unifi probe URL: %w", err)
	}

	endpoint, err := drivers.UniFiAdminsURL(networkURL)
	if err != nil {
		return fmt.Errorf("cannot build unifi probe URL: %w", err)
	}

	req, err := newProbeGET(ctx, endpoint)
	if err != nil {
		return err
	}

	return sendProbe(
		httpClient,
		req,
		func(resp *http.Response) error {
			if rejected := drivers.UniFiConnectorRejection(resp); rejected != nil {
				rejected.Setting = unifiConsoleIDSetting

				return rejected
			}

			// The console's own 400 fails the sync just as the connector's does.
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return probeVerdict(resp, http.StatusBadRequest)
			}

			body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
			if err != nil {
				return fmt.Errorf("cannot read unifi probe response: %w", err)
			}

			if respondsWithHTML(bytes.NewReader(body)) {
				return &NotAnAPIEndpointError{StatusCode: resp.StatusCode}
			}

			// The legacy API can refuse with a 200, and the sync needs its ok flag and list.
			if drivers.UniFiLegacyRefused(body) {
				return newCredentialRejected(http.StatusForbidden)
			}

			return nil
		},
	)
}

func buildScalewayProbeURL(conn *coredata.Connector, ep Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.ScalewayConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read scaleway connector settings: %w", err)
	}

	if s.OrganizationID == "" {
		return "", fmt.Errorf("missing scaleway organization_id")
	}

	endpoint, err := url.JoinPath(ep.APIBase, "users")
	if err != nil {
		return "", fmt.Errorf("cannot build scaleway probe URL: %w", err)
	}

	q := url.Values{
		"organization_id": {s.OrganizationID},
		"page_size":       {"1"},
	}

	return endpoint + "?" + q.Encode(), nil
}

func buildRenderProbeURL(conn *coredata.Connector, ep Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.RenderConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read render connector settings: %w", err)
	}

	if s.OwnerID == "" {
		return "", fmt.Errorf("missing render owner_id")
	}

	return url.JoinPath(
		ep.APIBase,
		"owners",
		url.PathEscape(s.OwnerID),
		"members",
	)
}

func buildQoveryProbeURL(conn *coredata.Connector, ep Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.QoveryConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read qovery connector settings: %w", err)
	}

	if s.OrganizationID == "" {
		return "", fmt.Errorf("missing qovery organization_id")
	}

	return url.JoinPath(
		ep.APIBase,
		"organization",
		url.PathEscape(s.OrganizationID),
		"member",
	)
}

func buildGrafanaProbeURL(conn *coredata.Connector, _ Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.GrafanaConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read grafana connector settings: %w", err)
	}

	baseURL, err := normalizeSelfHostedBaseURL(s.BaseURL)
	if err != nil {
		return "", err
	}

	u, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("cannot parse grafana base URL: %w", err)
	}

	u = u.JoinPath("api", "org", "users")
	q := u.Query()
	q.Set("limit", "1")
	u.RawQuery = q.Encode()

	return u.String(), nil
}

func buildMetabaseProbeURL(conn *coredata.Connector, _ Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.MetabaseConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read metabase connector settings: %w", err)
	}

	instanceURL := strings.TrimSpace(s.InstanceURL)
	if instanceURL == "" {
		return "", fmt.Errorf("missing metabase instance_url")
	}

	if err := validateMetabaseInstanceURL(instanceURL); err != nil {
		return "", err
	}

	u, err := url.Parse(instanceURL)
	if err != nil {
		return "", fmt.Errorf("cannot parse metabase instance URL: %w", err)
	}

	endpoint := u.JoinPath("api", "user")
	q := endpoint.Query()
	q.Set("status", "all")
	q.Set("limit", "1")
	q.Set("offset", "0")
	endpoint.RawQuery = q.Encode()

	return endpoint.String(), nil
}

func buildLangfuseProbeURL(conn *coredata.Connector, _ Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.LangfuseConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read langfuse connector settings: %w", err)
	}

	baseURL, err := normalizeSelfHostedBaseURL(s.BaseURL)
	if err != nil {
		return "", err
	}

	u, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("cannot parse langfuse base URL: %w", err)
	}

	return u.JoinPath("api", "public", "organizations", "memberships").String(), nil
}

func buildSigNozProbeURL(conn *coredata.Connector, _ Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.SigNozConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read signoz connector settings: %w", err)
	}

	baseURL, err := normalizeSelfHostedBaseURL(s.BaseURL)
	if err != nil {
		return "", err
	}

	u, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("cannot parse signoz base URL: %w", err)
	}

	return u.JoinPath("api", "v2", "users").String(), nil
}

func buildAuthentikProbeURL(conn *coredata.Connector, _ Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.AuthentikConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read authentik connector settings: %w", err)
	}

	baseURL, err := normalizeSelfHostedBaseURL(s.BaseURL)
	if err != nil {
		return "", err
	}

	u, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("cannot parse authentik base URL: %w", err)
	}

	return u.JoinPath("api", "v3", "core", "users", "me/").String(), nil
}

func buildPostHogProbeURL(conn *coredata.Connector) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.PostHogConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read posthog connector settings: %w", err)
	}

	baseURL := strings.TrimSpace(s.BaseURL)
	if baseURL == "" {
		return "", nil
	}

	return url.JoinPath(baseURL, drivers.PostHogOrganizationPath)
}

func probeLinear(
	ctx context.Context,
	httpClient *http.Client,
	_ *coredata.Connector,
	ep Endpoints,
) error {
	return probePOSTJSON(
		ctx,
		httpClient,
		ep.APIBase,
		map[string]string{"query": "{ viewer { id } }"},
		nil,
	)
}

func probeMonday(
	ctx context.Context,
	httpClient *http.Client,
	_ *coredata.Connector,
	ep Endpoints,
) error {
	return probePOSTJSON(
		ctx,
		httpClient,
		ep.APIBase,
		map[string]string{"query": "query { users(limit: 1) { id } }"},
		nil,
	)
}

// probeRailway verifies a Railway account token. Railway returns HTTP 200 with
// a populated errors array (and data.me null) for a rejected token rather than
// 401/403, so the generic probe would falsely pass — this closure inspects the
// response body instead.
func probeRailway(
	ctx context.Context,
	httpClient *http.Client,
	_ *coredata.Connector,
	ep Endpoints,
) error {
	body, err := json.Marshal(map[string]string{"query": "query { me { id } }"})
	if err != nil {
		return fmt.Errorf("cannot marshal railway probe request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep.APIBase, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("cannot create railway probe request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("railway probe request failed: %w", err)
	}

	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return newCredentialRejected(resp.StatusCode)
	}

	// The errors-array rule below is Railway's documented rejection, and it
	// only means that on a 2xx. Checked before the decode so an outage that
	// answers with an HTML error page reports its status rather than a
	// decode failure.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("railway probe returned unexpected status %d", resp.StatusCode)
	}

	var parsed struct {
		Data struct {
			Me *struct {
				ID string `json:"id"`
			} `json:"me"`
		} `json:"data"`
		Errors []json.RawMessage `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return fmt.Errorf("cannot decode railway probe response: %w", err)
	}

	// Railway answers 200 with an errors array rather than a 401, so this is
	// a rejection too and must classify the same way.
	if len(parsed.Errors) > 0 || parsed.Data.Me == nil {
		return newCredentialRejected(resp.StatusCode)
	}

	return nil
}

// probeCrisp verifies a Crisp plugin token against the configured website.
// Every Crisp request needs the non-auth X-Crisp-Tier header, which the default
// probeGET does not set, so this closure builds the request itself; the Basic
// credential is attached by the connection transport. Beyond the usual 401/403,
// it treats 404 as a rejection too: a valid token whose website_id is wrong or
// unbound returns 404 on operators/list — a permanent misconfiguration that
// would otherwise pass the probe and fail every later access review, so it
// surfaces at connection time instead.
func probeCrisp(
	ctx context.Context,
	httpClient *http.Client,
	conn *coredata.Connector,
	ep Endpoints,
) error {
	s, err := coredata.ConnectorSettings[coredata.CrispConnectorSettings](conn)
	if err != nil {
		return fmt.Errorf("cannot read crisp connector settings: %w", err)
	}

	if s.WebsiteID == "" {
		return fmt.Errorf("missing crisp website_id")
	}

	endpoint, err := url.JoinPath(ep.APIBase, "website", url.PathEscape(s.WebsiteID), "operators", "list")
	if err != nil {
		return fmt.Errorf("cannot build crisp probe URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("cannot create crisp probe request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set(crispTierHeader, crispTierValue)

	return doProbeRequest(httpClient, req, http.StatusNotFound)
}

func probeAnthropic(
	ctx context.Context,
	httpClient *http.Client,
	_ *coredata.Connector,
	ep Endpoints,
) error {
	endpoint, err := url.JoinPath(ep.APIBase, "organizations", "users")
	if err != nil {
		return fmt.Errorf("cannot build anthropic probe URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("cannot create probe request: %w", err)
	}

	req.URL.RawQuery = url.Values{"limit": {"1"}}.Encode()

	req.Header.Set("Accept", "application/json")
	req.Header.Set("anthropic-version", anthropicAPIVersion)

	return doProbeRequest(httpClient, req)
}

// probeMongoDBAtlas lists the organizations the service account reaches, the
// same call the driver and the name resolver open with.
//
// The closure exists for the versioned Accept header. Without it Atlas answers
// 406, which doProbeRequest does not reject, so a healthy verdict would rest on
// a content-negotiation failure rather than on having reached anything. A
// revoked credential still surfaces as 401 either way, since Atlas
// authenticates before it negotiates content.
func probeMongoDBAtlas(
	ctx context.Context,
	httpClient *http.Client,
	_ *coredata.Connector,
	ep Endpoints,
) error {
	endpoint, err := url.JoinPath(ep.APIBase, "orgs")
	if err != nil {
		return fmt.Errorf("cannot build mongodb atlas probe URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("cannot create probe request: %w", err)
	}

	req.Header.Set("Accept", drivers.MongoDBAtlasAcceptHeader)

	return doProbeRequest(httpClient, req)
}

func probeHeroku(
	ctx context.Context,
	httpClient *http.Client,
	_ *coredata.Connector,
	ep Endpoints,
) error {
	endpoint, err := url.JoinPath(ep.APIBase, "account")
	if err != nil {
		return fmt.Errorf("cannot build heroku probe URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("cannot create probe request: %w", err)
	}

	// Heroku negotiates the API version through the Accept media type; the
	// generic "application/json" the default probe sends yields 400 (not
	// 401/403), which doProbeRequest would read as "connected" and mask a
	// dead token. Send the versioned Accept so a revoked token surfaces as
	// 401 (verified live: 400 with application/json, 401 with this header).
	req.Header.Set("Accept", "application/vnd.heroku+json; version=3")

	return doProbeRequest(httpClient, req)
}

// probeOpenRouter verifies an OpenRouter management key. Beyond the usual
// 401/403, it treats 404 as a rejection too: a personal (non-organization)
// key authenticates but the members endpoint returns 404 "This endpoint is
// only available for organization accounts" (verified live) — a permanent,
// not transient, signal that the connector can never list anyone, so it
// surfaces at connection time instead of failing a campaign later.
func probeOpenRouter(
	ctx context.Context,
	httpClient *http.Client,
	_ *coredata.Connector,
	ep Endpoints,
) error {
	endpoint, err := url.JoinPath(ep.APIBase, "organization", "members")
	if err != nil {
		return fmt.Errorf("cannot build openrouter probe URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("cannot create probe request: %w", err)
	}

	req.URL.RawQuery = url.Values{"limit": {"1"}}.Encode()

	req.Header.Set("Accept", "application/json")

	return doProbeRequest(httpClient, req, http.StatusNotFound)
}

// probePostHog ignores Endpoints because PostHog's APIBase is deliberately
// empty: the data host is per-connection (an API-key region or a self-hosted
// instance URL) or discovered at runtime, so it comes from the connector
// settings below, never from the registration.
func probePostHog(
	ctx context.Context,
	httpClient *http.Client,
	conn *coredata.Connector,
	_ Endpoints,
) error {
	probeURL, err := buildPostHogProbeURL(conn)
	if err != nil {
		return err
	}

	// Explicit host (API-key region or self-hosted): probe it directly.
	if probeURL != "" {
		return probeGET(ctx, httpClient, probeURL)
	}

	// Cloud OAuth (empty BaseURL): reuse the driver's region resolver so the
	// probe and the campaign never drift. Only a credential every region
	// rejected is disconnected; a transient failure on the token's own region
	// stays connected rather than flapping the badge.
	if _, err := drivers.ResolvePostHogRegion(ctx, httpClient); err != nil {
		if errors.Is(err, drivers.ErrPostHogCredentialRejected) {
			return fmt.Errorf("cannot probe posthog: %w", err)
		}

		return nil
	}

	return nil
}

// buildSegmentProbeURL builds the Segment users probe URL from the connector's
// stored base URL (the region-resolved host). GET /users returns 401 on a dead
// or under-scoped Public API token.
func buildSegmentProbeURL(conn *coredata.Connector, _ Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.SegmentConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read segment connector settings: %w", err)
	}

	if s.BaseURL == "" {
		return "", fmt.Errorf("missing segment base URL")
	}

	u, err := url.Parse(s.BaseURL)
	if err != nil {
		return "", fmt.Errorf("cannot parse segment base URL: %w", err)
	}

	q := url.Values{}
	q.Set("pagination.count", "1")

	u.Path = "/users"
	u.RawQuery = q.Encode()

	return u.String(), nil
}

// buildGoogleAnalyticsProbeURL targets the selected account's accessBindings,
// the driver's first call, so the probe fails for a connection that can list
// accounts but cannot read access bindings.
func buildGoogleAnalyticsProbeURL(conn *coredata.Connector, ep Endpoints) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.GoogleAnalyticsConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read google analytics connector settings: %w", err)
	}

	if s.AccountID == "" {
		return "", fmt.Errorf("missing google analytics account ID")
	}

	return drivers.GoogleAnalyticsAccountBindingsProbeURL(s.AccountID, ep.APIBase)
}

// probeSquare checks a Square credential (OAuth Bearer token or Personal Access
// Token) with a GET /v2/merchants/me, sending the required Square-Version
// header. The endpoint returns 401 on a dead token and works for both OAuth and
// PAT connections, which are always scoped to a single merchant.
func probeSquare(
	ctx context.Context,
	httpClient *http.Client,
	_ *coredata.Connector,
	ep Endpoints,
) error {
	endpoint, err := url.JoinPath(ep.APIBase, "merchants", "me")
	if err != nil {
		return fmt.Errorf("cannot build square probe URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("cannot create probe request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Square-Version", squareVersion)

	return doProbeRequest(httpClient, req)
}

func buildGitHubProbeURL(conn *coredata.Connector, ep Endpoints) (string, error) {
	return connectorprotocol.ResolveProbeURLFor(
		conn.Connection,
		connectorprotocol.ProtocolType(conn.Protocol),
		ep.APIBase,
		ep.Probe,
	)
}

func probeGitHub(
	ctx context.Context,
	httpClient *http.Client,
	conn *coredata.Connector,
	ep Endpoints,
) error {
	probeURL, err := buildGitHubProbeURL(conn, ep)
	if err != nil {
		return err
	}

	return probeGET(ctx, httpClient, probeURL)
}

// probeElevenLabs checks the workspace-members endpoint, and treats 400 as a
// rejected credential on top of the usual 401/403.
//
// ElevenLabs answers a key it will not accept with 400 and an
// authentication_error body rather than 401 — verified against the live API
// for both a malformed key and a well-formed one that is simply wrong. Without
// the extra status a dead key would read as connected, which is the failure
// this check exists to catch. The endpoint takes no parameters, so a 400 from
// it cannot mean a bad request of ours. It targets the host of the connector's
// region, like the driver.
func probeElevenLabs(
	ctx context.Context,
	httpClient *http.Client,
	conn *coredata.Connector,
	_ Endpoints,
) error {
	baseURL, err := elevenLabsBaseURL(conn)
	if err != nil {
		return fmt.Errorf("cannot build elevenlabs probe URL: %w", err)
	}

	endpoint, err := drivers.ElevenLabsMembersURL(baseURL)
	if err != nil {
		return fmt.Errorf("cannot build elevenlabs probe URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("cannot create probe request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	return doProbeRequest(httpClient, req, http.StatusBadRequest)
}

// probeNewRelic checks the access the roster actually needs, against the region
// the connector names.
//
// Two things could each pass a lazier check and fail every campaign afterwards.
// A user key belongs to one region and the other answers it with 403, so the
// probe targets the same host the driver will rather than a fixed one. And any
// live user key can answer `actor { user { id } }`, while reading the roster
// needs organization user management, which NerdGraph refuses with 200 and an
// errors array — a status doProbeRequest reads as connected. So this asks for
// the roster's own entry point and treats that array as the refusal it is.
func probeNewRelic(
	ctx context.Context,
	httpClient *http.Client,
	conn *coredata.Connector,
	_ Endpoints,
) error {
	settings, err := coredata.ConnectorSettings[coredata.NewRelicConnectorSettings](conn)
	if err != nil {
		return fmt.Errorf("cannot read new relic connector settings: %w", err)
	}

	endpoint, err := drivers.NewRelicEndpoint(settings.Region)
	if err != nil {
		return fmt.Errorf("cannot build new relic probe URL: %w", err)
	}

	payload, err := json.Marshal(map[string]string{
		"query": "{ actor { organization { userManagement { authenticationDomains { nextCursor } } } } }",
	})
	if err != nil {
		return fmt.Errorf("cannot marshal new relic probe request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("cannot create new relic probe request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("new relic probe request failed: %w", err)
	}

	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return newCredentialRejected(resp.StatusCode)
	}

	// The errors-array rule below is NerdGraph's own rejection and only means
	// that on a 2xx. Checked before the decode so an outage answering with a
	// page reports its status rather than a decode failure.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("new relic probe returned unexpected status %d", resp.StatusCode)
	}

	var parsed struct {
		Errors []json.RawMessage `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return fmt.Errorf("cannot decode new relic probe response: %w", err)
	}

	// The key is live — it reached a 200 — but it may not read the roster.
	// That is the operation being refused, not the credential being dead, and
	// the customer fixes it by granting the role rather than rotating the key.
	if len(parsed.Errors) > 0 {
		return &CredentialRejectedError{
			StatusCode:       resp.StatusCode,
			OperationRefused: true,
		}
	}

	return nil
}

// probePlain checks the access the roster actually needs, against the region
// the connector names.
//
// Any live key can answer a trivial query, while the roster needs to read
// users, their roles, machine users and their API keys. So this asks for the
// same fields the driver reads: Plain answers a missing permission with 403,
// and an errors array on a 200 is treated as the same refusal.
//
// Plain answers a key from another region with the same 401 as a dead key.
// On a 401 the other regions are asked whether the key is theirs, so a wrong
// region is blamed on the region rather than on a key that is fine.
func probePlain(
	ctx context.Context,
	httpClient *http.Client,
	conn *coredata.Connector,
	_ Endpoints,
) error {
	settings, err := coredata.ConnectorSettings[coredata.PlainConnectorSettings](conn)
	if err != nil {
		return fmt.Errorf("cannot read plain connector settings: %w", err)
	}

	endpoint, err := drivers.PlainEndpoint(settings.Region)
	if err != nil {
		return fmt.Errorf("cannot build plain probe URL: %w", err)
	}

	status, hasErrors, err := plainProbeQuery(
		ctx,
		httpClient,
		endpoint,
		"{ users(first: 1) { edges { node { id role { name } } } } machineUsers(first: 1) { edges { node { id apiKeys(first: 1) { edges { node { isDeleted } } } } } } }",
	)
	if err != nil {
		return err
	}

	if status == http.StatusUnauthorized {
		for _, region := range drivers.PlainOtherRegions(settings.Region) {
			other, err := drivers.PlainEndpoint(region)
			if err != nil {
				return fmt.Errorf("cannot build plain probe URL: %w", err)
			}

			// Best effort: a region that cannot be reached leaves the verdict
			// at the refused credential the configured region reported.
			otherStatus, otherHasErrors, err := plainProbeQuery(ctx, httpClient, other, "{ myWorkspace { id } }")
			if err == nil && otherStatus == http.StatusOK && !otherHasErrors {
				rejected := drivers.PlainWrongRegionRejection(region, status)
				rejected.Setting = plainRegionSetting

				return rejected
			}
		}
	}

	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return newCredentialRejected(status)
	}

	if status < 200 || status >= 300 {
		return fmt.Errorf("plain probe returned unexpected status %d", status)
	}

	// The key is live — it reached a 200 — but it may not read the roster.
	// That is the operation being refused, not the credential being dead, and
	// the customer fixes it by granting the permission rather than rotating
	// the key.
	if hasErrors {
		return &CredentialRejectedError{
			StatusCode:       status,
			OperationRefused: true,
		}
	}

	return nil
}

// plainProbeQuery sends one GraphQL query and reports the status and whether
// a 2xx answer carried an errors array. Plain answers a refused key with a
// body that is not a GraphQL envelope, so only a 2xx body is decoded.
//
// A 2xx answer with neither errors nor data is not a GraphQL answer at all,
// and the roster fetch would fail on it, so it is an error here too.
func plainProbeQuery(
	ctx context.Context,
	httpClient *http.Client,
	endpoint string,
	query string,
) (int, bool, error) {
	payload, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		return 0, false, fmt.Errorf("cannot marshal plain probe request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return 0, false, fmt.Errorf("cannot create plain probe request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, false, fmt.Errorf("plain probe request failed: %w", err)
	}

	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, false, nil
	}

	var parsed struct {
		Data   json.RawMessage   `json:"data"`
		Errors []json.RawMessage `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return 0, false, fmt.Errorf("cannot decode plain probe response: %w", err)
	}

	if len(parsed.Errors) > 0 {
		return resp.StatusCode, true, nil
	}

	if len(parsed.Data) == 0 || string(parsed.Data) == "null" {
		return 0, false, fmt.Errorf("plain probe response has no data")
	}

	return resp.StatusCode, false, nil
}

// probeTwingate runs the cheapest authenticated query against the network the
// connector names.
//
// It rejects 404 on top of the usual 401/403. The network name is the one thing
// the customer types that a credential check cannot vet — a wrong token is 401,
// but a wrong network is a host that answers 404 "Unable to find shard for
// domain", which the default contract reads as connected. The connector would
// then save as healthy and fail on every campaign fetch instead. The endpoint
// takes no path parameters, so a 404 from it can only mean the host is not a
// Twingate network.
func probeTwingate(
	ctx context.Context,
	httpClient *http.Client,
	conn *coredata.Connector,
	_ Endpoints,
) error {
	settings, err := coredata.ConnectorSettings[coredata.TwingateConnectorSettings](conn)
	if err != nil {
		return fmt.Errorf("cannot read twingate connector settings: %w", err)
	}

	endpoint, err := drivers.TwingateEndpoint(settings.Network)
	if err != nil {
		return fmt.Errorf("cannot build twingate probe URL: %w", err)
	}

	// The same shape the driver reads, so the check cannot pass on a field the
	// roster never asks for.
	payload, err := json.Marshal(map[string]string{
		"query": "{ users(first: 1) { edges { node { id } } } }",
	})
	if err != nil {
		return fmt.Errorf("cannot marshal twingate probe request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("cannot create twingate probe request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("twingate probe request failed: %w", err)
	}

	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return newCredentialRejected(resp.StatusCode)
	}

	// A 404 here is the network name, not the token: Twingate serves every
	// tenant its own host and answers "unable to find shard for domain" when no
	// network owns it. Reporting it as a rejected credential would send the
	// customer to rotate a token that is fine.
	if resp.StatusCode == http.StatusNotFound {
		return &NotAnAPIEndpointError{
			StatusCode: resp.StatusCode,
			Detail:     "no twingate network answers at this host: check the network name",
		}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("twingate probe returned unexpected status %d", resp.StatusCode)
	}

	var parsed struct {
		Errors []json.RawMessage `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return fmt.Errorf("cannot decode twingate probe response: %w", err)
	}

	// Twingate answers a refused query with 200 and an errors array, which the
	// status alone cannot show. A token that authenticates but may not read the
	// roster is the operation being refused, not a dead credential.
	if len(parsed.Errors) > 0 {
		return &CredentialRejectedError{
			StatusCode:       resp.StatusCode,
			OperationRefused: true,
		}
	}

	return nil
}

// buildRetoolProbeURL derives the users endpoint from whichever Retool the
// connector points at: a self-hosted instance when the customer named one, and
// otherwise the shared cloud gateway in ep.APIBase, which the token routes to
// its own organization by itself.
//
// A missing users:read scope answers 403 rather than 401, which the framework
// already reports as the operation being refused rather than the token being
// dead — the two are fixed differently and Retool distinguishes them for us.
func buildRetoolProbeURL(conn *coredata.Connector, ep Endpoints) (string, error) {
	apiBase, err := retoolAPIBase(conn, ep)
	if err != nil {
		return "", fmt.Errorf("cannot build retool probe URL: %w", err)
	}

	endpoint, err := drivers.RetoolUsersURL(apiBase)
	if err != nil {
		return "", err
	}

	return endpoint + "?" + url.Values{"limit": {"1"}}.Encode(), nil
}

// buildBitwardenProbeURL lists the policies: a few rows at any organization
// size, where the members endpoint has no page size.
func buildBitwardenProbeURL(conn *coredata.Connector, _ Endpoints) (string, error) {
	baseURL, err := bitwardenAPIBaseURL(conn)
	if err != nil {
		return "", fmt.Errorf("cannot build bitwarden probe URL: %w", err)
	}

	endpoint, err := url.JoinPath(baseURL, "public", "policies")
	if err != nil {
		return "", fmt.Errorf("cannot build bitwarden probe URL: %w", err)
	}

	return endpoint, nil
}

// buildOnePasswordProbeURL asks for one user wherever the connector reads its
// roster: the Users API of its region for client credentials, the customer's
// own SCIM bridge for an API key.
func buildOnePasswordProbeURL(conn *coredata.Connector) (string, error) {
	if isOnePasswordUsersAPI(conn) {
		s, err := coredata.ConnectorSettings[coredata.OnePasswordUsersAPISettings](conn)
		if err != nil {
			return "", fmt.Errorf("cannot read 1password users api settings: %w", err)
		}

		endpoint, err := drivers.OnePasswordUsersURL(drivers.OnePasswordUsersAPIBaseURL(s.Region), s.AccountID)
		if err != nil {
			return "", fmt.Errorf("cannot build 1password probe URL: %w", err)
		}

		endpoint.RawQuery = url.Values{"max_page_size": {"1"}}.Encode()

		return endpoint.String(), nil
	}

	s, err := coredata.ConnectorSettings[coredata.OnePasswordConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read 1password connector settings: %w", err)
	}

	if s.SCIMBridgeURL == "" {
		return "", fmt.Errorf("missing 1password scim bridge url")
	}

	endpoint, err := url.Parse(s.SCIMBridgeURL)
	if err != nil {
		return "", fmt.Errorf("cannot parse 1password scim bridge url: %w", err)
	}

	endpoint = endpoint.JoinPath("scim", "v2", "Users")
	endpoint.RawQuery = url.Values{"count": {"1"}}.Encode()

	return endpoint.String(), nil
}

// probeOnePassword sends the probe with the media type the driver asks for, so
// a SCIM bridge that refuses plain JSON answers 406 to both or to neither.
func probeOnePassword(
	ctx context.Context,
	httpClient *http.Client,
	conn *coredata.Connector,
	_ Endpoints,
) error {
	probeURL, err := buildOnePasswordProbeURL(conn)
	if err != nil {
		return fmt.Errorf("cannot build probe URL: %w", err)
	}

	req, err := newProbeGET(ctx, probeURL)
	if err != nil {
		return err
	}

	if !isOnePasswordUsersAPI(conn) {
		req.Header.Set("Accept", "application/scim+json")
	}

	return doProbeRequest(httpClient, req)
}
