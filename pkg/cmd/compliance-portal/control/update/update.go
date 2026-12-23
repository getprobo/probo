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
mutation CompliancePortalControlUpdate($input: UpdateCompliancePortalControlPublishedInput!) {
  updateCompliancePortalControlPublished(input: $input) {
    catalogControl {
      id
      control {
        id
        name
      }
    }
  }
}
`

type updateResponse struct {
	UpdateCompliancePortalControlPublished struct {
		CatalogControl *struct {
			ID      string `json:"id"`
			Control struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"control"`
		} `json:"catalogControl"`
	} `json:"updateCompliancePortalControlPublished"`
}

func NewCmdUpdate(f *cmdutil.Factory) *cobra.Command {
	var (
		flagPortal            string
		flagPublished         bool
		flagPublicDescription string
	)

	cmd := &cobra.Command{
		Use:   "update <control-id>",
		Short: "Publish a framework control on a compliance portal",
		Example: `  # Publish a framework control on a compliance portal
  prb compliance-portal control update <control-id> --portal <compliance-portal-id> --published --public-description "Access is limited to authorized personnel."`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !flagPublished {
				return fmt.Errorf("published must be true; use the delete command to remove a framework control")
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

			input := map[string]any{
				"compliancePortalId": flagPortal,
				"controlId":          args[0],
				"published":          flagPublished,
			}
			if cmd.Flags().Changed("public-description") {
				input["publicDescription"] = flagPublicDescription
			}

			data, err := client.Do(updateMutation, map[string]any{"input": input})
			if err != nil {
				return err
			}

			var resp updateResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			payload := resp.UpdateCompliancePortalControlPublished
			if payload.CatalogControl == nil {
				return fmt.Errorf("unexpected empty response")
			}

			entry := payload.CatalogControl
			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Published framework control %s (%s) on compliance portal %s (catalog link %s)\n",
				entry.Control.ID,
				entry.Control.Name,
				flagPortal,
				entry.ID,
			)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagPortal, "portal", "", "Compliance portal ID (required)")
	cmd.Flags().BoolVar(&flagPublished, "published", false, "Publish the framework control on the compliance portal")
	cmd.Flags().StringVar(&flagPublicDescription, "public-description", "", "Public description for this portal (omit to preserve, empty to clear)")
	_ = cmd.MarkFlagRequired("portal")

	return cmd
}
