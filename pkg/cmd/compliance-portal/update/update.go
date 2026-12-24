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

package update

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const updateMutation = `
mutation CompliancePortalUpdate($input: UpdateCompliancePortalInput!) {
  updateCompliancePortal(input: $input) {
    compliancePortal {
      id
      active
      searchEngineIndexing
      capabilities {
        rightsRequests
      }
      theme {
        neutralPalette
        accentColor
        darkAccentColor
        lightBackgroundColor
        lightSurfaceColor
        lightTextColor
        darkBackgroundColor
        darkSurfaceColor
        darkTextColor
        primaryButtonStyle
        headerStyle
        activeNavAccent
        accentFocusRing
        radius
      }
      entityName
      description
      websiteUrl
      email
      headquarterAddress
      customCss
    }
  }
}
`

type updateResponse struct {
	UpdateCompliancePortal struct {
		CompliancePortal struct {
			ID                   string `json:"id"`
			Active               bool   `json:"active"`
			SearchEngineIndexing string `json:"searchEngineIndexing"`
			Capabilities         struct {
				RightsRequests bool `json:"rightsRequests"`
			} `json:"capabilities"`
			Theme struct {
				NeutralPalette       string  `json:"neutralPalette"`
				AccentColor          *string `json:"accentColor"`
				DarkAccentColor      *string `json:"darkAccentColor"`
				LightBackgroundColor *string `json:"lightBackgroundColor"`
				LightSurfaceColor    *string `json:"lightSurfaceColor"`
				LightTextColor       *string `json:"lightTextColor"`
				DarkBackgroundColor  *string `json:"darkBackgroundColor"`
				DarkSurfaceColor     *string `json:"darkSurfaceColor"`
				DarkTextColor        *string `json:"darkTextColor"`
				PrimaryButtonStyle   string  `json:"primaryButtonStyle"`
				HeaderStyle          string  `json:"headerStyle"`
				ActiveNavAccent      bool    `json:"activeNavAccent"`
				AccentFocusRing      bool    `json:"accentFocusRing"`
				Radius               string  `json:"radius"`
			} `json:"theme"`
			EntityName         string  `json:"entityName"`
			Description        *string `json:"description"`
			WebsiteURL         *string `json:"websiteUrl"`
			Email              *string `json:"email"`
			HeadquarterAddress *string `json:"headquarterAddress"`
			CustomCSS          *string `json:"customCss"`
		} `json:"compliancePortal"`
	} `json:"updateCompliancePortal"`
}

func NewCmdUpdate(f *cmdutil.Factory) *cobra.Command {
	var (
		flagPortal                string
		flagActive                bool
		flagSearchEngineIndexing  string
		flagRightsRequestsEnabled bool
		flagDescription           string
		flagWebsiteURL            string
		flagEmail                 string
		flagHeadquarterAddress    string
		flagCustomCSS             string
		flagEntityName            string
		flagNeutralPalette        string
		flagAccentColor           string
		flagDarkAccentColor       string
		flagLightBackgroundColor  string
		flagLightSurfaceColor     string
		flagLightTextColor        string
		flagDarkBackgroundColor   string
		flagDarkSurfaceColor      string
		flagDarkTextColor         string
		flagPrimaryButtonStyle    string
		flagHeaderStyle           string
		flagActiveNavAccent       bool
		flagAccentFocusRing       bool
		flagRadius                string
	)

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update compliance portal settings",
		Example: `  # Enable the compliance portal
  prb compliance-portal update --active

  # Disable search engine indexing
  prb compliance-portal update --search-engine-indexing NOT_INDEXABLE

  # Disable rights requests on the portal
  prb compliance-portal update --rights-requests-enabled=false`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := f.Config()
			if err != nil {
				return err
			}

			host, hc, err := cfg.DefaultHost()
			if err != nil {
				return err
			}

			client := api.NewClient(
				host,
				hc.Token,
				"/api/console/v1/graphql",
				cfg.HTTPTimeoutDuration(),
				cmdutil.TokenRefreshOption(cfg, host, hc),
			)

			input := map[string]any{
				"compliancePortalId": flagPortal,
			}

			if cmd.Flags().Changed("active") {
				input["active"] = flagActive
			}

			if cmd.Flags().Changed("search-engine-indexing") {
				if err := cmdutil.ValidateEnum("search-engine-indexing", flagSearchEngineIndexing, []string{"INDEXABLE", "NOT_INDEXABLE"}); err != nil {
					return err
				}

				input["searchEngineIndexing"] = flagSearchEngineIndexing
			}

			if cmd.Flags().Changed("rights-requests-enabled") {
				input["capabilities"] = map[string]any{
					"rightsRequests": flagRightsRequestsEnabled,
				}
			}

			if cmd.Flags().Changed("description") {
				input["description"] = flagDescription
			}

			if cmd.Flags().Changed("website-url") {
				input["websiteUrl"] = flagWebsiteURL
			}

			if cmd.Flags().Changed("email") {
				if flagEmail == "" {
					input["email"] = nil
				} else {
					input["email"] = flagEmail
				}
			}

			if cmd.Flags().Changed("headquarter-address") {
				input["headquarterAddress"] = flagHeadquarterAddress
			}

			if cmd.Flags().Changed("custom-css") {
				if flagCustomCSS == "" {
					input["customCss"] = nil
				} else {
					input["customCss"] = flagCustomCSS
				}
			}

			if cmd.Flags().Changed("entity-name") {
				input["entityName"] = flagEntityName
			}

			theme := map[string]any{}

			if cmd.Flags().Changed("neutral-palette") {
				if err := cmdutil.ValidateEnum("neutral-palette", flagNeutralPalette, []string{"SAND", "SLATE", "GRAY", "ZINC"}); err != nil {
					return err
				}

				theme["neutralPalette"] = flagNeutralPalette
			}

			if cmd.Flags().Changed("accent-color") {
				if flagAccentColor == "" {
					theme["accentColor"] = nil
				} else {
					theme["accentColor"] = flagAccentColor
				}
			}

			if cmd.Flags().Changed("dark-accent-color") {
				if flagDarkAccentColor == "" {
					theme["darkAccentColor"] = nil
				} else {
					theme["darkAccentColor"] = flagDarkAccentColor
				}
			}

			if cmd.Flags().Changed("light-background-color") {
				if flagLightBackgroundColor == "" {
					theme["lightBackgroundColor"] = nil
				} else {
					theme["lightBackgroundColor"] = flagLightBackgroundColor
				}
			}

			if cmd.Flags().Changed("light-surface-color") {
				if flagLightSurfaceColor == "" {
					theme["lightSurfaceColor"] = nil
				} else {
					theme["lightSurfaceColor"] = flagLightSurfaceColor
				}
			}

			if cmd.Flags().Changed("light-text-color") {
				if flagLightTextColor == "" {
					theme["lightTextColor"] = nil
				} else {
					theme["lightTextColor"] = flagLightTextColor
				}
			}

			if cmd.Flags().Changed("dark-background-color") {
				if flagDarkBackgroundColor == "" {
					theme["darkBackgroundColor"] = nil
				} else {
					theme["darkBackgroundColor"] = flagDarkBackgroundColor
				}
			}

			if cmd.Flags().Changed("dark-surface-color") {
				if flagDarkSurfaceColor == "" {
					theme["darkSurfaceColor"] = nil
				} else {
					theme["darkSurfaceColor"] = flagDarkSurfaceColor
				}
			}

			if cmd.Flags().Changed("dark-text-color") {
				if flagDarkTextColor == "" {
					theme["darkTextColor"] = nil
				} else {
					theme["darkTextColor"] = flagDarkTextColor
				}
			}

			if cmd.Flags().Changed("primary-button-style") {
				if err := cmdutil.ValidateEnum("primary-button-style", flagPrimaryButtonStyle, []string{"DEFAULT", "ACCENT"}); err != nil {
					return err
				}

				theme["primaryButtonStyle"] = flagPrimaryButtonStyle
			}

			if cmd.Flags().Changed("header-style") {
				if err := cmdutil.ValidateEnum("header-style", flagHeaderStyle, []string{"DEFAULT", "BORDERED", "ELEVATED"}); err != nil {
					return err
				}

				theme["headerStyle"] = flagHeaderStyle
			}

			if cmd.Flags().Changed("active-nav-accent") {
				theme["activeNavAccent"] = flagActiveNavAccent
			}

			if cmd.Flags().Changed("accent-focus-ring") {
				theme["accentFocusRing"] = flagAccentFocusRing
			}

			if cmd.Flags().Changed("radius") {
				if err := cmdutil.ValidateEnum("radius", flagRadius, []string{"DEFAULT", "NONE", "SMALL", "LARGE"}); err != nil {
					return err
				}

				theme["radius"] = flagRadius
			}

			if len(theme) > 0 {
				input["theme"] = theme
			}

			if len(input) == 1 {
				return fmt.Errorf("at least one field must be specified for update")
			}

			data, err := client.Do(
				updateMutation,
				map[string]any{"input": input},
			)
			if err != nil {
				return err
			}

			var resp updateResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			tc := resp.UpdateCompliancePortal.CompliancePortal
			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Updated compliance portal %s\n",
				tc.ID,
			)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagPortal, "portal", "", "Compliance portal ID")
	_ = cmd.MarkFlagRequired("portal")
	cmd.Flags().BoolVar(&flagActive, "active", false, "Enable or disable the compliance portal")
	cmd.Flags().StringVar(&flagSearchEngineIndexing, "search-engine-indexing", "", "Search engine indexing: INDEXABLE, NOT_INDEXABLE")
	cmd.Flags().BoolVar(&flagRightsRequestsEnabled, "rights-requests-enabled", false, "Enable or disable rights requests on the compliance portal")
	cmd.Flags().StringVar(&flagDescription, "description", "", "Compliance page description")
	cmd.Flags().StringVar(&flagWebsiteURL, "website-url", "", "Compliance page website URL")
	cmd.Flags().StringVar(&flagEmail, "email", "", "Compliance page contact email")
	cmd.Flags().StringVar(&flagHeadquarterAddress, "headquarter-address", "", "Compliance page headquarter address")
	cmd.Flags().StringVar(&flagCustomCSS, "custom-css", "", "Custom CSS applied to the public compliance page (pass empty string to clear)")
	cmd.Flags().StringVar(&flagEntityName, "entity-name", "", "Entity name shown on the public compliance page")
	cmd.Flags().StringVar(&flagNeutralPalette, "neutral-palette", "", "Neutral surface palette: SAND, SLATE, GRAY, ZINC")
	cmd.Flags().StringVar(&flagAccentColor, "accent-color", "", "Brand accent hex color (#RRGGBB, pass empty string to reset)")
	cmd.Flags().StringVar(&flagDarkAccentColor, "dark-accent-color", "", "Dark mode accent hex color (#RRGGBB, pass empty string to auto-derive)")
	cmd.Flags().StringVar(&flagLightBackgroundColor, "light-background-color", "", "Light mode page background hex color (#RRGGBB, pass empty string to reset)")
	cmd.Flags().StringVar(&flagLightSurfaceColor, "light-surface-color", "", "Light mode card/header surface hex color (#RRGGBB, pass empty string to reset)")
	cmd.Flags().StringVar(&flagLightTextColor, "light-text-color", "", "Light mode primary text hex color (#RRGGBB, pass empty string to reset)")
	cmd.Flags().StringVar(&flagDarkBackgroundColor, "dark-background-color", "", "Dark mode page background hex color (#RRGGBB, pass empty string to reset)")
	cmd.Flags().StringVar(&flagDarkSurfaceColor, "dark-surface-color", "", "Dark mode card/header surface hex color (#RRGGBB, pass empty string to reset)")
	cmd.Flags().StringVar(&flagDarkTextColor, "dark-text-color", "", "Dark mode primary text hex color (#RRGGBB, pass empty string to reset)")
	cmd.Flags().StringVar(&flagPrimaryButtonStyle, "primary-button-style", "", "Primary button style: DEFAULT, ACCENT")
	cmd.Flags().StringVar(&flagHeaderStyle, "header-style", "", "Header style: DEFAULT, BORDERED, ELEVATED")
	cmd.Flags().BoolVar(&flagActiveNavAccent, "active-nav-accent", false, "Highlight active nav items with accent color")
	cmd.Flags().BoolVar(&flagAccentFocusRing, "accent-focus-ring", false, "Use brand accent color for focus outlines")
	cmd.Flags().StringVar(&flagRadius, "radius", "", "Corner radius scale: DEFAULT, NONE, SMALL, LARGE")

	return cmd
}
