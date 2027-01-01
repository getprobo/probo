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

package visitor_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/complianceportal/visitor"
	"go.probo.inc/probo/pkg/coredata"
)

func TestRenderThemeCSS(t *testing.T) {
	t.Parallel()

	t.Run(
		"returns empty string for default theme and no custom CSS",
		func(t *testing.T) {
			t.Parallel()

			css := visitor.RenderThemeCSS(coredata.DefaultCompliancePortalTheme(), nil)
			assert.Empty(t, css)
		},
	)

	t.Run(
		"renders slate palette, brand accent, header, button, nav, focus, and radius",
		func(t *testing.T) {
			t.Parallel()

			theme := coredata.CompliancePortalTheme{
				NeutralPalette:     coredata.CompliancePortalNeutralPaletteSlate,
				AccentColor:        new("#2563eb"),
				DarkAccentColor:    new("#609ffa"),
				PrimaryButtonStyle: coredata.CompliancePortalButtonStyleAccent,
				HeaderStyle:        coredata.CompliancePortalHeaderStyleBordered,
				ActiveNavAccent:    true,
				AccentFocusRing:    true,
				Radius:             coredata.CompliancePortalRadiusSmall,
			}

			css := visitor.RenderThemeCSS(theme, nil)

			assert.Contains(t, css, ":root, .light, .light-theme {")
			assert.Contains(t, css, "--sand-1: #ffffff;")
			assert.Contains(t, css, "--sand-2: #f6f8fc;")
			assert.Contains(t, css, "--sand-12: #101a2b;")
			assert.Contains(t, css, "--gold-9: #2563eb;")
			assert.Contains(t, css, "--radius-4: 0.375rem;")
			assert.Contains(t, css, ":root.dark, .dark, .dark-theme {")
			assert.Contains(t, css, "--sand-1: #101c30;")
			assert.Contains(t, css, "--sand-2: #091323;")
			assert.Contains(t, css, "--gold-9: #609ffa;")
			assert.Contains(t, css, "header { box-shadow: 0 1px 0 var(--sand-4); }")
			assert.Contains(t, css, "[data-portal-primary-cta] { background: var(--gold-9); color: #ffffff; }")
			assert.Contains(t, css, ":root.dark [data-portal-primary-cta], .dark [data-portal-primary-cta] { color: #090d16; }")
			assert.Contains(t, css, "[data-portal-nav-link][aria-current=\"page\"] { color: var(--gold-11); background: var(--gold-3); }")
			assert.Contains(t, css, ":focus-visible { outline-color: var(--gold-9); --tw-ring-color: var(--gold-9); }")
		},
	)

	t.Run(
		"appends custom CSS after generated theme CSS",
		func(t *testing.T) {
			t.Parallel()

			theme := coredata.DefaultCompliancePortalTheme()
			theme.AccentColor = new("#2563eb")
			custom := ".hero { letter-spacing: -0.02em; }"

			css := visitor.RenderThemeCSS(theme, &custom)
			assert.Contains(t, css, "--gold-9: #2563eb;")
			assert.True(t, len(css) > len(custom))
			assert.Contains(t, css, custom)
		},
	)

	t.Run(
		"selects WCAG-compliant button ink for every built-in preset",
		func(t *testing.T) {
			t.Parallel()

			cases := []struct {
				name             string
				lightAccent      string
				darkAccent       string
				expectedLightInk string
				expectedDarkInk  string
			}{
				{
					name:             "Slate Blue",
					lightAccent:      "#2563eb",
					darkAccent:       "#609ffa",
					expectedLightInk: "#ffffff",
					expectedDarkInk:  "#090d16",
				},
				{
					name:             "Midnight Indigo",
					lightAccent:      "#4f46e5",
					darkAccent:       "#818cf8",
					expectedLightInk: "#ffffff",
					expectedDarkInk:  "#090d16",
				},
				{
					name:             "Emerald Trust",
					lightAccent:      "#047857",
					darkAccent:       "#34d399",
					expectedLightInk: "#ffffff",
					expectedDarkInk:  "#090d16",
				},
				{
					name:             "Mid Gray",
					lightAccent:      "#797979",
					darkAccent:       "#797979",
					expectedLightInk: "#000000",
					expectedDarkInk:  "#000000",
				},
				{
					name:             "Bright Lime",
					lightAccent:      "#d0fc35",
					darkAccent:       "#d0fc35",
					expectedLightInk: "#090d16",
					expectedDarkInk:  "#090d16",
				},
			}

			for _, tc := range cases {
				theme := coredata.DefaultCompliancePortalTheme()
				theme.AccentColor = new(tc.lightAccent)
				theme.DarkAccentColor = new(tc.darkAccent)
				theme.PrimaryButtonStyle = coredata.CompliancePortalButtonStyleAccent

				css := visitor.RenderThemeCSS(theme, nil)
				assert.Contains(
					t,
					css,
					"[data-portal-primary-cta] { background: var(--gold-9); color: "+tc.expectedLightInk+"; }",
					tc.name,
				)
				darkRule := ":root.dark [data-portal-primary-cta], .dark [data-portal-primary-cta] { color: " + tc.expectedDarkInk + "; }"
				if tc.expectedDarkInk != tc.expectedLightInk {
					assert.Contains(t, css, darkRule, tc.name)
				} else {
					assert.NotContains(t, css, ":root.dark [data-portal-primary-cta]", tc.name)
				}
			}
		},
	)
}
