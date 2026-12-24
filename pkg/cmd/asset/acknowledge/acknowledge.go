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

package acknowledge

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const acknowledgeMutation = `
mutation AssetAcknowledge($input: AcknowledgeAssetInput!) {
  acknowledgeAsset(input: $input) {
    asset {
      id
      displayName
      acknowledgedAt
    }
  }
}
`

const acknowledgeAllMutation = `
mutation AssetAcknowledgeAll($input: AcknowledgeDiscoveredAssetsInput!) {
  acknowledgeDiscoveredAssets(input: $input) {
    acknowledgedCount
  }
}
`

func NewCmdAcknowledge(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "acknowledge <id>",
		Short: "Acknowledge a discovered asset",
		Args:  cobra.ExactArgs(1),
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

			data, err := client.Do(acknowledgeMutation, map[string]any{
				"input": map[string]any{"assetId": args[0]},
			})
			if err != nil {
				return err
			}

			var payload struct {
				AcknowledgeAsset struct {
					Asset struct {
						ID string `json:"id"`
					} `json:"asset"`
				} `json:"acknowledgeAsset"`
			}
			if err := json.Unmarshal(data, &payload); err != nil {
				return fmt.Errorf("cannot parse acknowledged asset: %w", err)
			}

			_, err = fmt.Fprintf(f.IOStreams.Out, "%s\n", payload.AcknowledgeAsset.Asset.ID)

			return err
		},
	}

	return cmd
}

func NewCmdAcknowledgeAll(f *cmdutil.Factory) *cobra.Command {
	var organizationID string

	cmd := &cobra.Command{
		Use:   "acknowledge-all",
		Short: "Acknowledge every waiting discovered asset",
		Args:  cobra.NoArgs,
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

			data, err := client.Do(acknowledgeAllMutation, map[string]any{
				"input": map[string]any{"organizationId": organizationID},
			})
			if err != nil {
				return err
			}

			var payload struct {
				AcknowledgeDiscoveredAssets struct {
					AcknowledgedCount int `json:"acknowledgedCount"`
				} `json:"acknowledgeDiscoveredAssets"`
			}
			if err := json.Unmarshal(data, &payload); err != nil {
				return fmt.Errorf("cannot parse acknowledged count: %w", err)
			}

			_, err = fmt.Fprintf(
				f.IOStreams.Out,
				"%d\n",
				payload.AcknowledgeDiscoveredAssets.AcknowledgedCount,
			)

			return err
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &organizationID, "Organization ID")
	_ = cmd.MarkFlagRequired("org")

	return cmd
}
