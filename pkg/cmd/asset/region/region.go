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

package region

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

func NewCmdDeactivateRegion(f *cmdutil.Factory) *cobra.Command {
	return newRegionStatusCmd(
		f,
		"deactivate-region",
		"Deactivate discovered assets in one region",
		"deactivateAssetRegion",
	)
}

func NewCmdRestoreRegion(f *cmdutil.Factory) *cobra.Command {
	return newRegionStatusCmd(
		f,
		"restore-region",
		"Restore discovered assets in one region",
		"restoreAssetRegion",
	)
}

func newRegionStatusCmd(
	f *cmdutil.Factory,
	use string,
	short string,
	mutation string,
) *cobra.Command {
	var (
		organizationID string
		accountID      string
		regionName     string
	)

	cmd := &cobra.Command{
		Use:   use,
		Short: short,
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

			query := fmt.Sprintf(`
mutation AssetRegionStatus($input: SetAssetRegionStatusInput!) {
  %s(input: $input) {
    updatedCount
  }
}
`, mutation)

			data, err := client.Do(query, map[string]any{
				"input": map[string]any{
					"organizationId":     organizationID,
					"connectorAccountId": accountID,
					"region":             regionName,
				},
			})
			if err != nil {
				return err
			}

			var payload map[string]struct {
				UpdatedCount int `json:"updatedCount"`
			}
			if err := json.Unmarshal(data, &payload); err != nil {
				return fmt.Errorf("cannot parse updated count: %w", err)
			}

			_, err = fmt.Fprintf(f.IOStreams.Out, "%d\n", payload[mutation].UpdatedCount)

			return err
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &organizationID, "Organization ID")
	cmd.Flags().StringVar(&accountID, "account", "", "Connector account ID")
	cmd.Flags().StringVar(&regionName, "region", "", "Region code")
	_ = cmd.MarkFlagRequired("org")
	_ = cmd.MarkFlagRequired("account")
	_ = cmd.MarkFlagRequired("region")

	return cmd
}
