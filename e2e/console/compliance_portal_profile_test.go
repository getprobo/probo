// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission to use, copy, modify, and/or distribute this software for any
// purpose with or without fee is hereby granted, provided that the above
// copyright notice and this permission notice appear in all copies.
//
// THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH
// REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY
// AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT,
// INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM
// LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR
// OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR
// PERFORMANCE OF THIS SOFTWARE.

package console_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestCompliancePortal_UpdateProfile(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	compliancePortalID := compliancePortalID(t, owner)

	const updateMutation = `
		mutation UpdateCompliancePortal($input: UpdateCompliancePortalInput!) {
			updateCompliancePortal(input: $input) {
				compliancePortal {
					id
					entityName
					description
					websiteUrl
					email
					headquarterAddress
				}
			}
		}
	`

	var result struct {
		UpdateCompliancePortal struct {
			CompliancePortal struct {
				ID                 string  `json:"id"`
				EntityName         string  `json:"entityName"`
				Description        *string `json:"description"`
				WebsiteURL         *string `json:"websiteUrl"`
				Email              *string `json:"email"`
				HeadquarterAddress *string `json:"headquarterAddress"`
			} `json:"compliancePortal"`
		} `json:"updateCompliancePortal"`
	}

	err := owner.Execute(updateMutation, map[string]any{
		"input": map[string]any{
			"compliancePortalId": compliancePortalID,
			"entityName":         "Acme Security",
			"description":        "We keep your data safe.",
			"websiteUrl":         "https://example.com",
			"email":              "security@example.com",
			"headquarterAddress": "123 Main St, San Francisco, CA 94102",
		},
	}, &result)
	require.NoError(t, err)

	tc := result.UpdateCompliancePortal.CompliancePortal
	assert.Equal(t, compliancePortalID, tc.ID)
	assert.Equal(t, "Acme Security", tc.EntityName)
	require.NotNil(t, tc.Description)
	assert.Equal(t, "We keep your data safe.", *tc.Description)
	require.NotNil(t, tc.WebsiteURL)
	assert.Equal(t, "https://example.com", *tc.WebsiteURL)
	require.NotNil(t, tc.Email)
	assert.Equal(t, "security@example.com", *tc.Email)
	require.NotNil(t, tc.HeadquarterAddress)
	assert.Equal(t, "123 Main St, San Francisco, CA 94102", *tc.HeadquarterAddress)
}

func TestCompliancePortal_UpdateAppearance(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	compliancePortalID := compliancePortalID(t, owner)

	const updateMutation = `
		mutation UpdateCompliancePortal($input: UpdateCompliancePortalInput!) {
			updateCompliancePortal(input: $input) {
				compliancePortal {
					id
					theme {
						neutralPalette
						accentColor
						darkAccentColor
						primaryButtonStyle
						headerStyle
						activeNavAccent
						accentFocusRing
						radius
					}
					customCss
				}
			}
		}
	`

	type updateResponse struct {
		UpdateCompliancePortal struct {
			CompliancePortal struct {
				ID    string `json:"id"`
				Theme struct {
					NeutralPalette     string  `json:"neutralPalette"`
					AccentColor        *string `json:"accentColor"`
					DarkAccentColor    *string `json:"darkAccentColor"`
					PrimaryButtonStyle string  `json:"primaryButtonStyle"`
					HeaderStyle        string  `json:"headerStyle"`
					ActiveNavAccent    bool    `json:"activeNavAccent"`
					AccentFocusRing    bool    `json:"accentFocusRing"`
					Radius             string  `json:"radius"`
				} `json:"theme"`
				CustomCSS *string `json:"customCss"`
			} `json:"compliancePortal"`
		} `json:"updateCompliancePortal"`
	}

	css := "header > div { letter-spacing: -0.01em; }"

	var setResult updateResponse
	err := owner.Execute(
		updateMutation,
		map[string]any{
			"input": map[string]any{
				"compliancePortalId": compliancePortalID,
				"theme": map[string]any{
					"neutralPalette":     "SLATE",
					"accentColor":        "#2563EB",
					"darkAccentColor":    "#609FFA",
					"primaryButtonStyle": "ACCENT",
					"headerStyle":        "BORDERED",
					"activeNavAccent":    true,
					"accentFocusRing":    true,
					"radius":             "SMALL",
				},
				"customCss": css,
			},
		},
		&setResult,
	)
	require.NoError(t, err)

	got := setResult.UpdateCompliancePortal.CompliancePortal
	assert.Equal(t, "SLATE", got.Theme.NeutralPalette)
	require.NotNil(t, got.Theme.AccentColor)
	assert.Equal(t, "#2563eb", *got.Theme.AccentColor)
	require.NotNil(t, got.Theme.DarkAccentColor)
	assert.Equal(t, "#609ffa", *got.Theme.DarkAccentColor)
	assert.Equal(t, "ACCENT", got.Theme.PrimaryButtonStyle)
	assert.Equal(t, "BORDERED", got.Theme.HeaderStyle)
	assert.True(t, got.Theme.ActiveNavAccent)
	assert.True(t, got.Theme.AccentFocusRing)
	assert.Equal(t, "SMALL", got.Theme.Radius)
	require.NotNil(t, got.CustomCSS)
	assert.Equal(t, css, *got.CustomCSS)

	// Invalid hex color is rejected.
	err = owner.Execute(
		updateMutation,
		map[string]any{
			"input": map[string]any{
				"compliancePortalId": compliancePortalID,
				"theme": map[string]any{
					"accentColor": "not-a-hex",
				},
			},
		},
		&setResult,
	)
	require.Error(t, err)
	assert.ErrorContains(t, err, "theme.accent_color")

	// Resetting custom CSS and accent color with null works.
	var clearResult updateResponse
	err = owner.Execute(
		updateMutation,
		map[string]any{
			"input": map[string]any{
				"compliancePortalId": compliancePortalID,
				"theme": map[string]any{
					"neutralPalette":     "SAND",
					"accentColor":        nil,
					"darkAccentColor":    nil,
					"primaryButtonStyle": "DEFAULT",
					"headerStyle":        "DEFAULT",
					"activeNavAccent":    false,
					"accentFocusRing":    false,
					"radius":             "DEFAULT",
				},
				"customCss": nil,
			},
		},
		&clearResult,
	)
	require.NoError(t, err)
	assert.Nil(t, clearResult.UpdateCompliancePortal.CompliancePortal.Theme.AccentColor)
	assert.Nil(t, clearResult.UpdateCompliancePortal.CompliancePortal.CustomCSS)

	// Control characters in customCss are rejected.
	err = owner.Execute(
		updateMutation,
		map[string]any{
			"input": map[string]any{
				"compliancePortalId": compliancePortalID,
				"customCss":          "body { color: red;\x00 }",
			},
		},
		&clearResult,
	)
	require.Error(t, err)
	assert.ErrorContains(t, err, "custom_css")
}
