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

package complianceportal_v1_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/server/api/complianceportal"
	complianceportal_v1 "go.probo.inc/probo/pkg/server/api/complianceportal/v1"
)

func TestThemeCSSHandler(t *testing.T) {
	t.Parallel()

	handler := complianceportal_v1.NewThemeCSSHandler()

	t.Run(
		"returns 404 when no compliance portal in context",
		func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, complianceportal.BrandThemeCSSPath, nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusNotFound, rec.Code)
		},
	)

	t.Run(
		"returns 404 when theme is default and custom CSS is unset",
		func(t *testing.T) {
			t.Parallel()

			portal := &coredata.CompliancePortal{
				EntityName: "Acme",
				Theme:      coredata.DefaultCompliancePortalTheme(),
			}
			req := httptest.NewRequest(http.MethodGet, complianceportal.BrandThemeCSSPath, nil)
			req = req.WithContext(complianceportal.ContextWithCompliancePortal(req.Context(), portal))
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusNotFound, rec.Code)
		},
	)

	t.Run(
		"serves compiled CSS from theme choices and custom CSS with cache headers",
		func(t *testing.T) {
			t.Parallel()

			custom := "header { letter-spacing: -0.01em; }"
			portal := &coredata.CompliancePortal{
				EntityName: "Acme",
				Theme: coredata.CompliancePortalTheme{
					NeutralPalette:     coredata.CompliancePortalNeutralPaletteSlate,
					AccentColor:        new("#2563eb"),
					PrimaryButtonStyle: coredata.CompliancePortalButtonStyleAccent,
					HeaderStyle:        coredata.CompliancePortalHeaderStyleBordered,
					ActiveNavAccent:    true,
					AccentFocusRing:    true,
					Radius:             coredata.CompliancePortalRadiusDefault,
				},
				CustomCSS: &custom,
			}

			req := httptest.NewRequest(http.MethodGet, complianceportal.BrandThemeCSSPath, nil)
			req = req.WithContext(complianceportal.ContextWithCompliancePortal(req.Context(), portal))
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			require.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, "text/css; charset=utf-8", rec.Header().Get("Content-Type"))
			assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
			assert.Contains(t, rec.Body.String(), "--gold-9: #2563eb;")
			assert.Contains(t, rec.Body.String(), "--sand-2: #f6f8fc;")
			assert.Contains(t, rec.Body.String(), custom)
			assert.Equal(t, "public, max-age=60, must-revalidate", rec.Header().Get("Cache-Control"))

			etag := rec.Header().Get("ETag")
			require.NotEmpty(t, etag)

			revalidateReq := httptest.NewRequest(http.MethodGet, complianceportal.BrandThemeCSSPath, nil)
			revalidateReq = revalidateReq.WithContext(complianceportal.ContextWithCompliancePortal(revalidateReq.Context(), portal))
			revalidateReq.Header.Set("If-None-Match", etag)
			revalidateRec := httptest.NewRecorder()

			handler.ServeHTTP(revalidateRec, revalidateReq)
			assert.Equal(t, http.StatusNotModified, revalidateRec.Code)
			assert.Empty(t, revalidateRec.Body.String())

			version := strings.Trim(etag, `"`)
			versionedURL := url.URL{
				Path:     complianceportal.BrandThemeCSSPath,
				RawQuery: url.Values{"v": []string{version}}.Encode(),
			}
			versionedReq := httptest.NewRequest(http.MethodGet, versionedURL.String(), nil)
			versionedReq = versionedReq.WithContext(complianceportal.ContextWithCompliancePortal(versionedReq.Context(), portal))
			versionedRec := httptest.NewRecorder()

			handler.ServeHTTP(versionedRec, versionedReq)
			require.Equal(t, http.StatusOK, versionedRec.Code)
			assert.Equal(t, "public, max-age=31536000, immutable", versionedRec.Header().Get("Cache-Control"))
		},
	)

	t.Run(
		"isolates compiled themes across independent portals",
		func(t *testing.T) {
			t.Parallel()

			portalA := &coredata.CompliancePortal{
				EntityName: "Alpha",
				Theme: coredata.CompliancePortalTheme{
					NeutralPalette: coredata.CompliancePortalNeutralPaletteSlate,
					AccentColor:    new("#2563eb"),
				},
			}
			portalB := &coredata.CompliancePortal{
				EntityName: "Beta",
				Theme: coredata.CompliancePortalTheme{
					NeutralPalette: coredata.CompliancePortalNeutralPaletteZinc,
					AccentColor:    new("#047857"),
				},
			}

			reqA := httptest.NewRequest(http.MethodGet, complianceportal.BrandThemeCSSPath, nil)
			reqA = reqA.WithContext(complianceportal.ContextWithCompliancePortal(reqA.Context(), portalA))
			recA := httptest.NewRecorder()
			handler.ServeHTTP(recA, reqA)

			reqB := httptest.NewRequest(http.MethodGet, complianceportal.BrandThemeCSSPath, nil)
			reqB = reqB.WithContext(complianceportal.ContextWithCompliancePortal(reqB.Context(), portalB))
			recB := httptest.NewRecorder()
			handler.ServeHTTP(recB, reqB)

			require.Equal(t, http.StatusOK, recA.Code)
			require.Equal(t, http.StatusOK, recB.Code)
			assert.Contains(t, recA.Body.String(), "--gold-9: #2563eb;")
			assert.NotContains(t, recA.Body.String(), "#047857")
			assert.Contains(t, recB.Body.String(), "--gold-9: #047857;")
			assert.NotContains(t, recB.Body.String(), "#2563eb")
			assert.NotEqual(t, recA.Header().Get("ETag"), recB.Header().Get("ETag"))
		},
	)
}
