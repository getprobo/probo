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
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const updateMutation = `
mutation AifeatureUpdate($input: UpdateAiFeatureSettingInput!) {
  updateAiFeatureSetting(input: $input) {
    aiFeatureSetting {
      feature
      enabled
      updatedAt
    }
  }
}
`

// configurableFeatures are the features an organization can turn off. The
// others are configured for the whole server.
var configurableFeatures = []string{"THIRD_PARTY_VETTING", "EVIDENCE_DESCRIPTION"}

type updateResponse struct {
	UpdateAiFeatureSetting struct {
		AiFeatureSetting struct {
			Feature   string  `json:"feature"`
			Enabled   bool    `json:"enabled"`
			UpdatedAt *string `json:"updatedAt"`
		} `json:"aiFeatureSetting"`
	} `json:"updateAiFeatureSetting"`
}

func NewCmdUpdate(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg     string
		flagEnabled bool
		flagOutput  *string
	)

	cmd := &cobra.Command{
		Use:   "update <feature>",
		Short: "Turn an AI feature on or off for the organization",
		Example: `  prb ai-feature update EVIDENCE_DESCRIPTION --enabled=false
  prb ai-feature update THIRD_PARTY_VETTING --enabled`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			if !slices.Contains(configurableFeatures, args[0]) {
				return fmt.Errorf(
					"invalid feature %q: valid values are %s",
					args[0],
					strings.Join(configurableFeatures, ", "),
				)
			}

			if !cmd.Flags().Changed("enabled") {
				return fmt.Errorf("--enabled is required; pass --enabled or --enabled=false")
			}

			client, hc, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			flagOrg, err = cmdutil.ResolveOrganization(flagOrg, hc.Organization)
			if err != nil {
				return err
			}

			data, err := client.Do(
				updateMutation,
				map[string]any{
					"input": map[string]any{
						"organizationId": flagOrg,
						"feature":        args[0],
						"enabled":        flagEnabled,
					},
				},
			)
			if err != nil {
				return err
			}

			var resp updateResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			setting := resp.UpdateAiFeatureSetting.AiFeatureSetting

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, setting)
			}

			state := "off"
			if setting.Enabled {
				state = "on"
			}

			_, _ = fmt.Fprintf(f.IOStreams.Out, "%s is %s for this organization\n", setting.Feature, state)

			return nil
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().BoolVar(&flagEnabled, "enabled", false, "Whether the organization lets the feature send its data")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
