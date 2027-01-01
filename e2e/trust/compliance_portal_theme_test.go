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

package trust_test

import (
	"io"
	"net/http"
	"net/url"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/testutil"
)

var themeCSSLinkPattern = regexp.MustCompile(`<link rel="stylesheet" href="(/brand/theme\.css\?v=[0-9a-f]+)">`)

func TestCompliancePortal_ThemeCSS(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	compliancePortalID := lookupCompliancePortalID(t, owner)
	trustHost := lookupTrustHost(t, owner, compliancePortalID)
	testutil.WaitForCompliancePortalHTTPS(t, trustHost)

	client := testutil.TrustHTTPClient(trustHost)
	baseURL := url.URL{Scheme: "https", Host: trustHost}

	// Initially default: /brand/theme.css returns 404.
	cssEndpointURL := baseURL
	cssEndpointURL.Path = "/brand/theme.css"

	resp, err := client.Get(cssEndpointURL.String())
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	const updateMutation = `
		mutation UpdateCompliancePortal($input: UpdateCompliancePortalInput!) {
			updateCompliancePortal(input: $input) {
				compliancePortal {
					id
					theme {
						neutralPalette
						accentColor
						primaryButtonStyle
						headerStyle
						activeNavAccent
						accentFocusRing
					}
					customCss
				}
			}
		}
	`

	customCSS := "header { letter-spacing: -0.01em; }"

	var updateResult struct {
		UpdateCompliancePortal struct {
			CompliancePortal struct {
				ID    string `json:"id"`
				Theme struct {
					NeutralPalette     string  `json:"neutralPalette"`
					AccentColor        *string `json:"accentColor"`
					PrimaryButtonStyle string  `json:"primaryButtonStyle"`
					HeaderStyle        string  `json:"headerStyle"`
					ActiveNavAccent    bool    `json:"activeNavAccent"`
					AccentFocusRing    bool    `json:"accentFocusRing"`
				} `json:"theme"`
				CustomCSS *string `json:"customCss"`
			} `json:"compliancePortal"`
		} `json:"updateCompliancePortal"`
	}

	err = owner.Execute(
		updateMutation,
		map[string]any{
			"input": map[string]any{
				"compliancePortalId": compliancePortalID,
				"theme": map[string]any{
					"neutralPalette":     "SLATE",
					"accentColor":        "#2563eb",
					"primaryButtonStyle": "ACCENT",
					"headerStyle":        "BORDERED",
					"activeNavAccent":    true,
					"accentFocusRing":    true,
				},
				"customCss": customCSS,
			},
		},
		&updateResult,
	)
	require.NoError(t, err)
	assert.Equal(t, "SLATE", updateResult.UpdateCompliancePortal.CompliancePortal.Theme.NeutralPalette)

	// Index HTML links the versioned theme stylesheet.
	indexURL := baseURL
	indexURL.Path = "/"

	indexResp, err := client.Get(indexURL.String())
	require.NoError(t, err)

	defer func() { _ = indexResp.Body.Close() }()

	require.Equal(t, http.StatusOK, indexResp.StatusCode)

	htmlBytes, err := io.ReadAll(indexResp.Body)
	require.NoError(t, err)

	matches := themeCSSLinkPattern.FindSubmatch(htmlBytes)
	require.Len(t, matches, 2, "index HTML must link the versioned theme stylesheet")

	href := string(matches[1])
	parsedHref, err := url.Parse(href)
	require.NoError(t, err)

	versionedURL := baseURL.ResolveReference(parsedHref)

	cssResp, err := client.Get(versionedURL.String())
	require.NoError(t, err)

	defer func() { _ = cssResp.Body.Close() }()

	require.Equal(t, http.StatusOK, cssResp.StatusCode)
	assert.Equal(t, "text/css; charset=utf-8", cssResp.Header.Get("Content-Type"))
	assert.Equal(t, "nosniff", cssResp.Header.Get("X-Content-Type-Options"))
	assert.Contains(t, cssResp.Header.Get("Cache-Control"), "immutable")

	cssBody, err := io.ReadAll(cssResp.Body)
	require.NoError(t, err)
	assert.Contains(t, string(cssBody), "--sand-2: #f6f8fc;")
	assert.Contains(t, string(cssBody), "--gold-9: #2563eb;")
	assert.Contains(t, string(cssBody), customCSS)

	etag := cssResp.Header.Get("ETag")
	require.NotEmpty(t, etag)

	revalidateReq, err := http.NewRequest(http.MethodGet, versionedURL.String(), nil)
	require.NoError(t, err)
	revalidateReq.Header.Set("If-None-Match", etag)

	revalidateResp, err := client.Do(revalidateReq)
	require.NoError(t, err)

	defer func() { _ = revalidateResp.Body.Close() }()

	assert.Equal(t, http.StatusNotModified, revalidateResp.StatusCode)

	// Resetting to default restores 404.
	err = owner.Execute(
		updateMutation,
		map[string]any{
			"input": map[string]any{
				"compliancePortalId": compliancePortalID,
				"theme": map[string]any{
					"neutralPalette":     "SAND",
					"accentColor":        nil,
					"primaryButtonStyle": "DEFAULT",
					"headerStyle":        "DEFAULT",
					"activeNavAccent":    false,
					"accentFocusRing":    false,
				},
				"customCss": nil,
			},
		},
		&updateResult,
	)
	require.NoError(t, err)

	afterResetResp, err := client.Get(cssEndpointURL.String())
	require.NoError(t, err)
	_ = afterResetResp.Body.Close()
	assert.Equal(t, http.StatusNotFound, afterResetResp.StatusCode)
}
