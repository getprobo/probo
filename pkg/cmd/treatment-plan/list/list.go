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

const listByOrgQuery = `
query TreatmentPlanListByOrganization($id: ID!, $first: Int, $after: CursorKey, $orderBy: TreatmentPlanOrder) {
  node(id: $id) {
    __typename
    ... on Organization {
      treatmentPlans(first: $first, after: $after, orderBy: $orderBy) {
        totalCount
        edges {
          node {
            id
            title
            dueDate
            owner {
              fullName
            }
            findings(first: 0) {
              totalCount
            }
            tasks(first: 0) {
              totalCount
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

const listByFindingQuery = `
query TreatmentPlanListByFinding($id: ID!, $first: Int, $after: CursorKey, $orderBy: TreatmentPlanOrder) {
  node(id: $id) {
    __typename
    ... on Finding {
      treatmentPlans(first: $first, after: $after, orderBy: $orderBy) {
        totalCount
        edges {
          node {
            id
            title
            dueDate
            owner {
              fullName
            }
            findings(first: 0) {
              totalCount
            }
            tasks(first: 0) {
              totalCount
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

const listByTaskQuery = `
query TreatmentPlanListByTask($id: ID!, $first: Int, $after: CursorKey, $orderBy: TreatmentPlanOrder) {
  node(id: $id) {
    __typename
    ... on Task {
      treatmentPlans(first: $first, after: $after, orderBy: $orderBy) {
        totalCount
        edges {
          node {
            id
            title
            dueDate
            owner {
              fullName
            }
            findings(first: 0) {
              totalCount
            }
            tasks(first: 0) {
              totalCount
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

type treatmentPlan struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	DueDate *string `json:"dueDate"`
	Owner   *struct {
		FullName string `json:"fullName"`
	} `json:"owner"`
	Findings struct {
		TotalCount int `json:"totalCount"`
	} `json:"findings"`
	Tasks struct {
		TotalCount int `json:"totalCount"`
	} `json:"tasks"`
}

func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg      string
		flagFinding  string
		flagTask     string
		flagLimit    int
		flagAfter    string
		flagOrderBy  string
		flagOrderDir string
		flagOutput   *string
	)

	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List treatment plans",
		Aliases: []string{"ls"},
		Example: `  # List treatment plans in the default organization
  prb treatment-plan list

  # List treatment plans of a finding
  prb treatment-plan list --finding <id>

  # List treatment plans of a task
  prb treatment-plan list --task <id>`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			if err := cmdutil.ValidateLimit(flagLimit); err != nil {
				return err
			}

			if flagFinding != "" && flagTask != "" {
				return fmt.Errorf("pass only one of --finding and --task")
			}

			client, hc, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			var parentID string

			query := listByOrgQuery
			expectedType := "Organization"

			switch {
			case flagFinding != "":
				query = listByFindingQuery
				parentID = flagFinding
				expectedType = "Finding"
			case flagTask != "":
				query = listByTaskQuery
				parentID = flagTask
				expectedType = "Task"
			default:
				parentID, err = cmdutil.ResolveOrganization(flagOrg, hc.Organization)
				if err != nil {
					return err
				}
			}

			variables := map[string]any{
				"id": parentID,
			}

			if flagOrderBy != "" {
				if err := cmdutil.ValidateEnum(
					"order-by",
					flagOrderBy,
					[]string{"CREATED_AT", "DUE_DATE"},
				); err != nil {
					return err
				}

				variables["orderBy"] = map[string]any{
					"field":     flagOrderBy,
					"direction": flagOrderDir,
				}
			}

			plans, totalCount, nextCursor, err := api.Paginate(
				client,
				query,
				variables,
				flagLimit,
				flagAfter,
				api.NodeConnectionOrMissing[treatmentPlan]("treatmentPlans", expectedType, fmt.Sprintf("%s %s not found", expectedType, parentID)),
			)
			if err != nil {
				return err
			}

			return cmdutil.PrintList(
				f.IOStreams,
				*flagOutput,
				plans,
				totalCount,
				cmdutil.ListView[treatmentPlan]{
					Empty:      "No treatment plans found.",
					Noun:       "treatment plans",
					NextCursor: nextCursor,
					Headers:    []string{"ID", "TITLE", "OWNER", "DUE DATE", "FINDINGS", "TASKS"},
					Row: func(p treatmentPlan) ([]string, error) {
						owner := ""
						if p.Owner != nil {
							owner = p.Owner.FullName
						}

						dueDate := ""
						if p.DueDate != nil {
							dueDate = cmdutil.FormatTime(*p.DueDate)
						}

						return []string{
							p.ID,
							p.Title,
							owner,
							dueDate,
							fmt.Sprintf("%d", p.Findings.TotalCount),
							fmt.Sprintf("%d", p.Tasks.TotalCount),
						}, nil
					},
				},
			)
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().StringVar(&flagFinding, "finding", "", "List plans linked to a finding ID")
	cmd.Flags().StringVar(&flagTask, "task", "", "List plans linked to a task ID")
	cmd.Flags().IntVarP(&flagLimit, "limit", "L", 30, "Maximum number of treatment plans to list")
	cmdutil.AddAfterFlag(cmd, &flagAfter)
	cmd.Flags().StringVar(&flagOrderBy, "order-by", "", "Order by field (CREATED_AT, DUE_DATE)")
	cmdutil.AddOrderDirectionFlag(cmd, &flagOrderDir, "ASC")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
