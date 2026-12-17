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

package apply

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const applyMutation = `
mutation TagApply($input: ApplyTagChangesInput!) {
  applyTagChanges(input: $input) {
    attachedTags { id name }
    detachedTags { id name }
    createdTags { id name }
  }
}
`

type namedTag struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type applyResponse struct {
	ApplyTagChanges struct {
		AttachedTags []namedTag `json:"attachedTags"`
		DetachedTags []namedTag `json:"detachedTags"`
		CreatedTags  []namedTag `json:"createdTags"`
	} `json:"applyTagChanges"`
}

func NewCmdApply(f *cmdutil.Factory) *cobra.Command {
	var (
		flagResourceID string
		flagOrg        string
		flagAttach     []string
		flagDetach     []string
		flagCreate     []string
	)

	cmd := &cobra.Command{
		Use:   "apply",
		Short: "Apply tag changes in one save",
		Long:  "Attach, detach, and create tags for one resource in one call. The asset history records every changed name in a single row.",
		Example: `  # Attach two tags and create one
  prb tag apply --resource-id prbdoc_... --org prborg_... \
    --attach-tag-id prbrtg_... --attach-tag-id prbrtg_... \
    --create-name Internal`,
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

			if flagOrg == "" {
				flagOrg = hc.Organization
			}

			if f.IOStreams.IsInteractive() {
				if flagResourceID == "" {
					err := huh.NewInput().
						Title("Resource ID").
						Value(&flagResourceID).
						Run()
					if err != nil {
						return err
					}
				}

				if flagOrg == "" {
					err := huh.NewInput().
						Title("Organization ID").
						Value(&flagOrg).
						Run()
					if err != nil {
						return err
					}
				}
			}

			if flagResourceID == "" {
				return fmt.Errorf("resource ID is required; pass --resource-id or run interactively")
			}

			if flagOrg == "" {
				return fmt.Errorf("organization ID is required; pass --org or set a default with 'prb auth login'")
			}

			if len(flagAttach) == 0 && len(flagDetach) == 0 && len(flagCreate) == 0 {
				return fmt.Errorf("pass at least one of --attach-tag-id, --detach-tag-id, or --create-name")
			}

			data, err := client.Do(
				applyMutation,
				map[string]any{
					"input": map[string]any{
						"resourceId":     flagResourceID,
						"organizationId": flagOrg,
						"attachTagIds":   flagAttach,
						"detachTagIds":   flagDetach,
						"createNames":    flagCreate,
					},
				},
			)
			if err != nil {
				return err
			}

			var resp applyResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			applied := resp.ApplyTagChanges
			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Applied tag changes on %s: attached %s; detached %s; created %s\n",
				flagResourceID,
				joinTagNames(applied.AttachedTags),
				joinTagNames(applied.DetachedTags),
				joinTagNames(applied.CreatedTags),
			)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagResourceID, "resource-id", "", "ID of the resource to update")
	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID (defaults to the active organization)")
	cmd.Flags().StringArrayVar(&flagAttach, "attach-tag-id", nil, "Tag ID to attach (repeatable)")
	cmd.Flags().StringArrayVar(&flagDetach, "detach-tag-id", nil, "Tag ID to detach (repeatable)")
	cmd.Flags().StringArrayVar(&flagCreate, "create-name", nil, "Tag name to create and attach (repeatable)")

	return cmd
}

func joinTagNames(tags []namedTag) string {
	if len(tags) == 0 {
		return "none"
	}

	names := make([]string, len(tags))
	for i, tag := range tags {
		names[i] = tag.Name
	}

	return strings.Join(names, ", ")
}
