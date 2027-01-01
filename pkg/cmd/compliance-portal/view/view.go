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

package view

import (
	"encoding/json"
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const viewQuery = `
query CompliancePortalView($id: ID!) {
  node(id: $id) {
    __typename
    ... on CompliancePortal {
      id
      active
      searchEngineIndexing
      publicUrl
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
      customCss
      logo { fileName downloadUrl }
      darkLogo { fileName downloadUrl }
      nda { fileName downloadUrl }
      customDomain {
        domain
        dnsRecords {
          type
          name
          value
          ttl
          purpose
        }
      }
      canConnectSlack: permission(action: "core:connector:initiate")
      slackbotNotificationChannel {
        channelId
        channelName
      }
      organization {
        slackbotInstallation {
          active
        }
      }
      createdAt
      updatedAt
    }
  }
}
`

type (
	dnsRecord struct {
		Type    string `json:"type"`
		Name    string `json:"name"`
		Value   string `json:"value"`
		TTL     int    `json:"ttl"`
		Purpose string `json:"purpose"`
	}

	portalFile struct {
		FileName    string `json:"fileName"`
		DownloadURL string `json:"downloadUrl"`
	}

	viewResponse struct {
		Node *struct {
			Typename             string `json:"__typename"`
			ID                   string `json:"id"`
			Active               bool   `json:"active"`
			SearchEngineIndexing string `json:"searchEngineIndexing"`
			PublicURL            string `json:"publicUrl"`
			Theme                struct {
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
			CustomCSS    *string     `json:"customCss"`
			Logo         *portalFile `json:"logo"`
			DarkLogo     *portalFile `json:"darkLogo"`
			Nda          *portalFile `json:"nda"`
			CustomDomain *struct {
				Domain     string      `json:"domain"`
				DNSRecords []dnsRecord `json:"dnsRecords"`
			} `json:"customDomain"`
			CanConnectSlack             bool `json:"canConnectSlack"`
			SlackbotNotificationChannel *struct {
				ChannelID   string `json:"channelId"`
				ChannelName string `json:"channelName"`
			} `json:"slackbotNotificationChannel"`
			Organization struct {
				SlackbotInstallation *struct {
					Active bool `json:"active"`
				} `json:"slackbotInstallation"`
			} `json:"organization"`
			CreatedAt string `json:"createdAt"`
			UpdatedAt string `json:"updatedAt"`
		} `json:"node"`
	}
)

func NewCmdView(f *cmdutil.Factory) *cobra.Command {
	var (
		flagPortal string
		flagOutput *string
	)

	cmd := &cobra.Command{
		Use:   "view",
		Short: "View compliance portal settings",
		Example: `  # View a compliance portal
  prb compliance-portal view --portal <compliance-portal-id>`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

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

			data, err := client.Do(
				viewQuery,
				map[string]any{"id": flagPortal},
			)
			if err != nil {
				return err
			}

			var resp viewResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			if resp.Node == nil {
				return fmt.Errorf("compliance portal %s not found", flagPortal)
			}

			if resp.Node.Typename != "CompliancePortal" {
				return fmt.Errorf("expected CompliancePortal node, got %s", resp.Node.Typename)
			}

			tc := resp.Node

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, tc)
			}

			out := f.IOStreams.Out

			bold := lipgloss.NewStyle().Bold(true)
			label := lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Width(28)

			_, _ = fmt.Fprintf(out, "%s\n\n", bold.Render("Compliance Portal"))

			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("ID:"), tc.ID)
			_, _ = fmt.Fprintf(out, "%s%v\n", label.Render("Active:"), tc.Active)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Search Engine Indexing:"), tc.SearchEngineIndexing)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Public URL:"), tc.PublicURL)

			if tc.CustomDomain != nil {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Custom Domain:"), tc.CustomDomain.Domain)

				for _, record := range tc.CustomDomain.DNSRecords {
					_, _ = fmt.Fprintf(
						out,
						"%s%s %s %s (TTL: %d, Purpose: %s)\n",
						label.Render("DNS:"),
						record.Type,
						record.Name,
						record.Value,
						record.TTL,
						record.Purpose,
					)
				}
			}

			if tc.CanConnectSlack {
				slackInstalled := tc.Organization.SlackbotInstallation != nil &&
					tc.Organization.SlackbotInstallation.Active
				_, _ = fmt.Fprintf(out, "%s%v\n", label.Render("Slack Installed:"), slackInstalled)

				if tc.SlackbotNotificationChannel != nil {
					_, _ = fmt.Fprintf(
						out,
						"%s%s (%s)\n",
						label.Render("Slack Channel:"),
						tc.SlackbotNotificationChannel.ChannelName,
						tc.SlackbotNotificationChannel.ChannelID,
					)
				}
			}

			if tc.Nda != nil && tc.Nda.FileName != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("NDA File:"), tc.Nda.FileName)
			}

			if tc.Logo != nil && tc.Logo.DownloadURL != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Logo URL:"), tc.Logo.DownloadURL)
			}

			if tc.DarkLogo != nil && tc.DarkLogo.DownloadURL != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Dark Logo URL:"), tc.DarkLogo.DownloadURL)
			}

			if tc.Theme.NeutralPalette != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Neutral Palette:"), tc.Theme.NeutralPalette)
			}

			if tc.Theme.AccentColor != nil && *tc.Theme.AccentColor != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Accent Color:"), *tc.Theme.AccentColor)
			}

			if tc.Theme.DarkAccentColor != nil && *tc.Theme.DarkAccentColor != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Dark Accent Color:"), *tc.Theme.DarkAccentColor)
			}

			if tc.Theme.LightBackgroundColor != nil && *tc.Theme.LightBackgroundColor != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Light Background:"), *tc.Theme.LightBackgroundColor)
			}

			if tc.Theme.LightSurfaceColor != nil && *tc.Theme.LightSurfaceColor != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Light Surface:"), *tc.Theme.LightSurfaceColor)
			}

			if tc.Theme.LightTextColor != nil && *tc.Theme.LightTextColor != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Light Text:"), *tc.Theme.LightTextColor)
			}

			if tc.Theme.DarkBackgroundColor != nil && *tc.Theme.DarkBackgroundColor != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Dark Background:"), *tc.Theme.DarkBackgroundColor)
			}

			if tc.Theme.DarkSurfaceColor != nil && *tc.Theme.DarkSurfaceColor != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Dark Surface:"), *tc.Theme.DarkSurfaceColor)
			}

			if tc.Theme.DarkTextColor != nil && *tc.Theme.DarkTextColor != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Dark Text:"), *tc.Theme.DarkTextColor)
			}

			if tc.Theme.PrimaryButtonStyle != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Primary Button Style:"), tc.Theme.PrimaryButtonStyle)
			}

			if tc.Theme.HeaderStyle != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Header Style:"), tc.Theme.HeaderStyle)
			}

			if tc.Theme.Radius != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Corner Radius:"), tc.Theme.Radius)
			}

			_, _ = fmt.Fprintf(out, "%s%t\n", label.Render("Active Nav Accent:"), tc.Theme.ActiveNavAccent)
			_, _ = fmt.Fprintf(out, "%s%t\n", label.Render("Accent Focus Ring:"), tc.Theme.AccentFocusRing)

			if tc.CustomCSS != nil && *tc.CustomCSS != "" {
				_, _ = fmt.Fprintf(out, "%s%d bytes\n", label.Render("Custom CSS:"), len(*tc.CustomCSS))
			}

			_, _ = fmt.Fprintln(out)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Created:"), cmdutil.FormatTime(tc.CreatedAt))
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Updated:"), cmdutil.FormatTime(tc.UpdatedAt))

			return nil
		},
	}

	cmd.Flags().StringVar(&flagPortal, "portal", "", "Compliance portal ID")
	_ = cmd.MarkFlagRequired("portal")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
