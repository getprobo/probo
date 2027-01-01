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

package complianceportal

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
)

func strPtr(s string) *string { return &s }

func portalRequest(portal *coredata.CompliancePortal, baseURL string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, TrustCenterJSONPath, nil)

	ctx := r.Context()
	if portal != nil {
		ctx = ContextWithCompliancePortal(ctx, portal)
	}

	if baseURL != "" {
		ctx = ContextWithCompliancePortalBaseURL(ctx, baseURL)
	}

	return r.WithContext(ctx)
}

func TestTrustCenterJSONHandler_DisabledByDefault(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	portal := &coredata.CompliancePortal{EntityName: "Example Corp", Active: true}
	NewTrustCenterJSONHandler(false).ServeHTTP(rec, portalRequest(portal, "https://trust.example.com"))

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestTrustCenterJSONHandler_NoPortal(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	NewTrustCenterJSONHandler(true).ServeHTTP(rec, portalRequest(nil, "https://trust.example.com"))

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestTrustCenterJSONHandler_ServesPortalData(t *testing.T) {
	t.Parallel()

	portal := &coredata.CompliancePortal{
		EntityName: "Example Corp",
		Active:     true,
		WebsiteURL: strPtr("https://example.com"),
		Email:      strPtr("security@example.com"),
		UpdatedAt:  time.Date(2026, time.December, 30, 0, 30, 0, 0, time.FixedZone("IST", 19800)),
	}

	rec := httptest.NewRecorder()
	NewTrustCenterJSONHandler(true).ServeHTTP(rec, portalRequest(portal, "https://trust.example.com"))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.Equal(t, "public, max-age=3600", rec.Header().Get("Cache-Control"))
	assert.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))

	var doc map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &doc))
	assert.Equal(t, "0.1", doc["trust_center_version"])
	assert.Equal(t, map[string]any{"name": "Example Corp", "url": "https://example.com"}, doc["organization"])
	assert.Equal(t, "2026-12-29", doc["last_updated"])
	assert.Equal(t, "https://trust.example.com/", doc["trust_center"])
	assert.Equal(t, "https://trust.example.com/.well-known/trust-center.json", doc["canonical"])
	assert.Equal(t, map[string]any{"email": "security@example.com"}, doc["security_contact"])
}

func TestBuildTrustCenterJSON(t *testing.T) {
	t.Parallel()

	t.Run(
		"omits non-https website and invalid email",
		func(t *testing.T) {
			t.Parallel()

			portal := &coredata.CompliancePortal{
				EntityName: "Example Corp",
				WebsiteURL: strPtr("http://example.com"),
				Email:      strPtr("not an email"),
				UpdatedAt:  time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
			}

			doc, ok := buildTrustCenterJSON(portal, "")
			require.True(t, ok)
			assert.Empty(t, doc.Organization.URL)
			assert.Nil(t, doc.SecurityContact)
			assert.Empty(t, doc.Canonical)
			assert.Empty(t, doc.TrustCenter)
		},
	)

	t.Run(
		"rejects empty entity name",
		func(t *testing.T) {
			t.Parallel()

			_, ok := buildTrustCenterJSON(&coredata.CompliancePortal{EntityName: "  "}, "https://trust.example.com")
			assert.False(t, ok)
		},
	)
}

func TestBuildTrustCenterJSON_ContactEmail(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		email string
		want  *trustCenterJSONSecurityContact
	}{
		{name: "bare address", email: "security@example.com", want: &trustCenterJSONSecurityContact{Email: "security@example.com"}},
		{name: "display name", email: "Security Team <security@example.com>", want: &trustCenterJSONSecurityContact{Email: "security@example.com"}},
		{name: "angle brackets", email: "<security@example.com>", want: &trustCenterJSONSecurityContact{Email: "security@example.com"}},
		{name: "surrounding whitespace", email: "  security@example.com  ", want: &trustCenterJSONSecurityContact{Email: "security@example.com"}},
		{name: "invalid address", email: "not an email"},
		{name: "multiple addresses", email: "a@example.com, b@example.com"},
		{name: "empty address", email: ""},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				doc, ok := buildTrustCenterJSON(
					&coredata.CompliancePortal{EntityName: "Example Corp", Email: strPtr(tt.email)},
					"",
				)
				require.True(t, ok)
				assert.Equal(t, tt.want, doc.SecurityContact)
			},
		)
	}
}

func TestHTTPSURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "https", raw: "https://example.com/security", want: "https://example.com/security"},
		{name: "uppercase scheme", raw: "HTTPS://Example.com/Security", want: "https://Example.com/Security"},
		{name: "mixed case scheme", raw: "HtTpS://example.com", want: "https://example.com"},
		{name: "ipv6", raw: "https://[::1]:443/", want: "https://[::1]:443/"},
		{name: "port without hostname", raw: "https://:443"},
		{name: "port and path without hostname", raw: "https://:443/security"},
		{name: "user and port without hostname", raw: "https://user@:443"},
		{name: "missing host", raw: "https:///security"},
		{name: "http", raw: "http://example.com"},
		{name: "invalid", raw: "https://%zz"},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()
				assert.Equal(t, tt.want, httpsURL(tt.raw))
			},
		)
	}
}
