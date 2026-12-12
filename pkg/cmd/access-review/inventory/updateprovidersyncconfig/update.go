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

package updateprovidersyncconfig

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
	"go.probo.inc/probo/pkg/timespan"
)

const updateMutation = `
mutation UpdateAccessInventoryProviderSyncConfig($input: UpdateAccessInventoryProviderSyncConfigInput!) {
  updateAccessInventoryProviderSyncConfig(input: $input) {
    accessInventoryProviderSyncConfig {
      id
      providerKey
      syncCadence
      updatedAt
    }
  }
}
`

func NewCmdUpdateProviderSyncConfig(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg      string
		flagProvider string
		flagCadence  string
		flagOutput   *string
	)

	cmd := &cobra.Command{
		Use:   "update-provider-sync-config",
		Short: "Set a provider sync cadence override",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			if flagProvider == "" {
				return fmt.Errorf("--provider-key is required")
			}

			span, err := timespan.Parse(flagCadence)
			if err != nil {
				return fmt.Errorf("sync-cadence: %w", err)
			}

			client, hc, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			if flagOrg == "" {
				flagOrg = hc.Organization
			}

			if flagOrg == "" {
				return fmt.Errorf("cannot determine organization, use --org or 'prb auth login'")
			}

			data, err := client.Do(
				updateMutation,
				map[string]any{
					"input": map[string]any{
						"organizationId": flagOrg,
						"providerKey":    flagProvider,
						"syncCadence":    span.String(),
					},
				},
			)
			if err != nil {
				return err
			}

			var result struct {
				Update struct {
					Config *struct {
						ID          string `json:"id"`
						ProviderKey string `json:"providerKey"`
						SyncCadence string `json:"syncCadence"`
						UpdatedAt   string `json:"updatedAt"`
					} `json:"accessInventoryProviderSyncConfig"`
				} `json:"updateAccessInventoryProviderSyncConfig"`
			}
			if err := json.Unmarshal(data, &result); err != nil {
				return fmt.Errorf("cannot decode response: %w", err)
			}

			if result.Update.Config == nil {
				return fmt.Errorf("cannot update provider sync config")
			}

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, result.Update.Config)
			}

			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"%s cadence: %s\n",
				result.Update.Config.ProviderKey,
				result.Update.Config.SyncCadence,
			)

			return nil
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().StringVar(&flagProvider, "provider-key", "", "Provider key such as CSV or OKTA")
	cmd.Flags().StringVar(&flagCadence, "sync-cadence", "", "Sync cadence as an ISO-8601 duration such as PT1H")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
