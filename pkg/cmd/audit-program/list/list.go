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
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const listQuery = `
query AuditProgramList($id: ID!, $first: Int, $after: CursorKey, $orderBy: [AuditProgramOrder!]) {
  node(id: $id) {
    __typename
    ... on Organization {
      auditPrograms(first: $first, after: $after, orderBy: $orderBy) {
        totalCount
        edges {
          node {
            id
            name
            framework {
              id
              name
            }
            validity {
              start
              end
            }
            cycle {
              nextAuditAt
            }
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

type auditProgram struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Framework struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"framework"`
	Validity *struct {
		Start *string `json:"start"`
		End   *string `json:"end"`
	} `json:"validity"`
	Cycle struct {
		NextAuditAt *string `json:"nextAuditAt"`
	} `json:"cycle"`
}

func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg      string
		flagLimit    int
		flagAfter    string
		flagOrderBy  []string
		flagOrderDir string
		flagOutput   *string
	)

	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List audit programs in an organization",
		Aliases: []string{"ls"},
		Example: `  # List audit programs in the default organization
  prb audit-program list

  # List audit programs sorted by name
  prb audit-program ls --order-by NAME --order-direction ASC --json

  # Sort by validity end, then by name for programs ending the same day
  prb audit-program ls --order-by VALID_UNTIL:ASC,NAME:ASC`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			if err := cmdutil.ValidateLimit(flagLimit); err != nil {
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

			variables := map[string]any{
				"id": flagOrg,
			}

			if len(flagOrderBy) > 0 {
				orderBy, err := cmdutil.OrderByVariable(flagOrderBy, flagOrderDir, []string{"CREATED_AT", "NAME", "VALID_FROM", "VALID_UNTIL"})
				if err != nil {
					return err
				}

				variables["orderBy"] = orderBy
			}

			auditPrograms, totalCount, nextCursor, err := api.Paginate(
				client,
				listQuery,
				variables,
				flagLimit,
				flagAfter,
				api.NodeConnection[auditProgram]("auditPrograms", "Organization", fmt.Sprintf("organization %s not found", flagOrg)),
			)
			if err != nil {
				return err
			}

			return cmdutil.PrintList(
				f.IOStreams,
				*flagOutput,
				auditPrograms,
				totalCount,
				cmdutil.ListView[auditProgram]{
					Empty:      "No audit programs found.",
					Noun:       "audit programs",
					NextCursor: nextCursor,
					Headers:    []string{"ID", "NAME", "FRAMEWORK", "VALID FROM", "VALID UNTIL", "NEXT AUDIT"},
					Row: func(p auditProgram) ([]string, error) {
						validFrom, validUntil := "", ""

						if p.Validity != nil {
							if p.Validity.Start != nil {
								validFrom = *p.Validity.Start
							}

							if p.Validity.End != nil {
								validUntil = *p.Validity.End
							}
						}

						nextAudit := ""
						if p.Cycle.NextAuditAt != nil {
							nextAudit = cmdutil.FormatTime(*p.Cycle.NextAuditAt)
						}

						return []string{
							p.ID,
							p.Name,
							p.Framework.Name,
							validFrom,
							validUntil,
							nextAudit,
						}, nil
					},
				},
			)
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().IntVarP(&flagLimit, "limit", "L", 30, "Maximum number of audit programs to list")
	cmdutil.AddAfterFlag(cmd, &flagAfter)
	cmd.Flags().StringSliceVar(
		&flagOrderBy,
		"order-by",
		nil,
		"Order by field (CREATED_AT, NAME, VALID_FROM, VALID_UNTIL); FIELD:DIR sets a direction and bare fields use --order-direction; repeat or comma-separate for up to 4 levels",
	)
	cmdutil.AddOrderDirectionFlag(cmd, &flagOrderDir, "DESC")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
