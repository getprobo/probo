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

package settings

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const settingsQuery = `
query AccessInventorySettings($id: ID!) {
  node(id: $id) {
    __typename
    ... on Organization {
      accessInventorySettings {
        id
        hideAfterMissingSyncs
        createdAt
        updatedAt
      }
    }
  }
}
`

type settingsNode struct {
	ID                    string `json:"id"`
	HideAfterMissingSyncs int    `json:"hideAfterMissingSyncs"`
	CreatedAt             string `json:"createdAt"`
	UpdatedAt             string `json:"updatedAt"`
}

func NewCmdSettings(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg    string
		flagOutput *string
	)

	cmd := &cobra.Command{
		Use:   "settings",
		Short: "Show live inventory hide-after settings",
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

			data, err := client.Do(settingsQuery, map[string]any{"id": flagOrg})
			if err != nil {
				return err
			}

			var result struct {
				Node *struct {
					Settings *settingsNode `json:"accessInventorySettings"`
				} `json:"node"`
			}
			if err := json.Unmarshal(data, &result); err != nil {
				return fmt.Errorf("cannot decode response: %w", err)
			}

			if result.Node == nil || result.Node.Settings == nil {
				return fmt.Errorf("access inventory settings are not set")
			}

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, result.Node.Settings)
			}

			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Hide after missing syncs: %d\n",
				result.Node.Settings.HideAfterMissingSyncs,
			)

			return nil
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
