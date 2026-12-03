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

package list

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const listQuery = `
query AifeatureList($id: ID!) {
  node(id: $id) {
    __typename
    ... on Organization {
      aiFeatureSettings {
        feature
        availableOnServer
        model
        configurable
        enabled
        updatedAt
      }
    }
  }
}
`

type (
	aiFeatureSetting struct {
		Feature           string  `json:"feature"`
		AvailableOnServer bool    `json:"availableOnServer"`
		Model             *string `json:"model"`
		Configurable      bool    `json:"configurable"`
		Enabled           bool    `json:"enabled"`
		UpdatedAt         *string `json:"updatedAt"`
	}

	listResponse struct {
		Node *struct {
			Typename          string             `json:"__typename"`
			AiFeatureSettings []aiFeatureSetting `json:"aiFeatureSettings"`
		} `json:"node"`
	}
)

func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg    string
		flagOutput *string
	)

	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List AI features and whether the organization allows each",
		Aliases: []string{"ls"},
		Example: `  prb ai-feature list`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			client, hc, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			flagOrg, err = cmdutil.ResolveOrganization(flagOrg, hc.Organization)
			if err != nil {
				return err
			}

			data, err := client.Do(listQuery, map[string]any{"id": flagOrg})
			if err != nil {
				return err
			}

			var resp listResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			if resp.Node == nil {
				return fmt.Errorf("organization %s not found", flagOrg)
			}

			if resp.Node.Typename != "Organization" {
				return fmt.Errorf("expected Organization node, got %s", resp.Node.Typename)
			}

			settings := resp.Node.AiFeatureSettings

			return cmdutil.PrintList(
				f.IOStreams,
				*flagOutput,
				settings,
				len(settings),
				cmdutil.ListView[aiFeatureSetting]{
					Empty:   "No AI features found.",
					Noun:    "AI features",
					Headers: []string{"FEATURE", "AVAILABLE", "MODEL", "CONFIGURABLE", "ENABLED", "UPDATED"},
					Row: func(s aiFeatureSetting) ([]string, error) {
						model := ""
						if s.Model != nil {
							model = *s.Model
						}

						updated := ""
						if s.UpdatedAt != nil {
							updated = cmdutil.FormatTime(*s.UpdatedAt)
						}

						return []string{
							s.Feature,
							strconv.FormatBool(s.AvailableOnServer),
							model,
							strconv.FormatBool(s.Configurable),
							strconv.FormatBool(s.Enabled),
							updated,
						}, nil
					},
				},
			)
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
