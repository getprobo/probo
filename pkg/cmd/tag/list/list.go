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

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const (
	listOrganizationQuery = `
query TagList($id: ID!, $first: Int, $after: CursorKey, $orderBy: [TagOrder!]) {
  node(id: $id) {
    __typename
    ... on Organization {
      tags(first: $first, after: $after, orderBy: $orderBy) {
        totalCount
        edges {
          node {
            id
            name
            color
            createdAt
          }
        }
        pageInfo {
          hasNextPage
          endCursor
        }
      }
    }
  }
}
`

	listResourceQuery = `
query TagListForResource($id: ID!, $first: Int, $after: CursorKey, $orderBy: [TagOrder!]) {
  node(id: $id) {
    __typename
    ... on Taggable {
      tags(first: $first, after: $after, orderBy: $orderBy) {
        totalCount
        edges {
          node {
            id
            name
            color
            createdAt
          }
        }
        pageInfo {
          hasNextPage
          endCursor
        }
      }
    }
  }
}
`
)

type tag struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Color     *string `json:"color"`
	CreatedAt string  `json:"createdAt"`
}

func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg      string
		flagResource string
		flagLimit    int
		flagAfter    string
		flagOrderBy  []string
		flagOrderDir string
		flagOutput   *string
	)

	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List tags in an organization or on a resource",
		Aliases: []string{"ls"},
		Example: `  # List tags in the default organization
  prb tag list

  # List tags for a specific organization
  prb tag list --org prborg_... --json

  # List tags attached to a resource
  prb tag list --resource prbdoc_...`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			if err := cmdutil.ValidateLimit(flagLimit); err != nil {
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

			variables := map[string]any{}

			if len(flagOrderBy) > 0 {
				orderBy, err := cmdutil.OrderByVariable(flagOrderBy, flagOrderDir, []string{"CREATED_AT", "NAME"})
				if err != nil {
					return err
				}

				variables["orderBy"] = orderBy
			}

			var (
				query   string
				extract func(json.RawMessage) (*api.Connection[tag], error)
			)

			if flagResource != "" {
				query = listResourceQuery
				variables["id"] = flagResource
				extract = extractTaggableTags
			} else {
				if flagOrg == "" {
					flagOrg = hc.Organization
				}

				if f.IOStreams.IsInteractive() {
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

				if flagOrg == "" {
					return fmt.Errorf("organization ID is required; pass --org or set a default with 'prb auth login'")
				}

				query = listOrganizationQuery
				variables["id"] = flagOrg
				extract = api.NodeConnection[tag](
					"tags",
					"Organization",
					fmt.Sprintf("organization %s not found", flagOrg),
				)
			}

			tags, totalCount, nextCursor, err := api.Paginate(
				client,
				query,
				variables,
				flagLimit,
				flagAfter,
				extract,
			)
			if err != nil {
				return err
			}

			return cmdutil.PrintList(
				f.IOStreams,
				*flagOutput,
				tags,
				totalCount,
				cmdutil.ListView[tag]{
					Empty:      "No tags found.",
					Noun:       "tags",
					NextCursor: nextCursor,
					Headers:    []string{"ID", "NAME", "COLOR", "CREATED"},
					Row: func(t tag) ([]string, error) {
						color := ""
						if t.Color != nil {
							color = *t.Color
						}

						return []string{
							t.ID,
							t.Name,
							color,
							cmdutil.FormatTime(t.CreatedAt),
						}, nil
					},
				},
			)
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().StringVar(&flagResource, "resource", "", "Resource ID whose attached tags to list")
	cmd.Flags().IntVarP(&flagLimit, "limit", "L", 30, "Maximum number of tags to list")
	cmd.Flags().StringVar(&flagAfter, "after", "", "Cursor to continue listing from")
	cmd.Flags().StringSliceVar(&flagOrderBy, "order-by", nil, "Order by field (CREATED_AT, NAME); FIELD:DIR sets a direction and bare fields use --order-direction; repeat or comma-separate for up to 4 levels")
	cmdutil.AddOrderDirectionFlag(cmd, &flagOrderDir, "DESC")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}

func extractTaggableTags(data json.RawMessage) (*api.Connection[tag], error) {
	var envelope struct {
		Node *struct {
			Tags *api.Connection[tag] `json:"tags"`
		} `json:"node"`
	}

	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, err
	}

	if envelope.Node == nil {
		return nil, fmt.Errorf("resource not found")
	}

	if envelope.Node.Tags == nil {
		return nil, fmt.Errorf("resource is not taggable")
	}

	return envelope.Node.Tags, nil
}
