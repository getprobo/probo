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

package updatesettings

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const updateMutation = `
mutation UpdateAccessInventorySettings($input: UpdateAccessInventorySettingsInput!) {
  updateAccessInventorySettings(input: $input) {
    accessInventorySettings {
      id
      hideAfterMissingSyncs
      updatedAt
    }
  }
}
`

func NewCmdUpdateSettings(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg       string
		flagHideAfter int
		flagOutput    *string
	)

	cmd := &cobra.Command{
		Use:   "update-settings",
		Short: "Set live inventory hide-after-X",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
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
						"organizationId":        flagOrg,
						"hideAfterMissingSyncs": flagHideAfter,
					},
				},
			)
			if err != nil {
				return err
			}

			var result struct {
				Update struct {
					Settings *struct {
						ID                    string `json:"id"`
						HideAfterMissingSyncs int    `json:"hideAfterMissingSyncs"`
						UpdatedAt             string `json:"updatedAt"`
					} `json:"accessInventorySettings"`
				} `json:"updateAccessInventorySettings"`
			}
			if err := json.Unmarshal(data, &result); err != nil {
				return fmt.Errorf("cannot decode response: %w", err)
			}

			if result.Update.Settings == nil {
				return fmt.Errorf("cannot update access inventory settings")
			}

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, result.Update.Settings)
			}

			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Hide after missing syncs: %d\n",
				result.Update.Settings.HideAfterMissingSyncs,
			)

			return nil
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().IntVar(&flagHideAfter, "hide-after", 3, "Hide disappeared grants after this many successful missing syncs")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
