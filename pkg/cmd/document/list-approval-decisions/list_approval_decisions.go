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

package listapprovaldecisions

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const listQuery = `
query DocumentListApprovalDecisions($id: ID!, $first: Int, $after: CursorKey, $orderBy: [DocumentVersionApprovalDecisionOrder!], $filter: DocumentVersionApprovalDecisionFilter) {
  node(id: $id) {
    __typename
    ... on DocumentVersionApprovalQuorum {
      decisions(first: $first, after: $after, orderBy: $orderBy, filter: $filter) {
        totalCount
        edges {
          node {
            id
            approver {
              fullName
            }
            state
            comment
            decidedAt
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

type approvalDecision struct {
	ID       string `json:"id"`
	Approver struct {
		FullName string `json:"fullName"`
	} `json:"approver"`
	State     string  `json:"state"`
	Comment   *string `json:"comment"`
	DecidedAt *string `json:"decidedAt"`
}

func NewCmdListApprovalDecisions(f *cmdutil.Factory) *cobra.Command {
	var (
		flagLimit    int
		flagAfter    string
		flagOrderBy  []string
		flagOrderDir string
		flagQuery    string
		flagOutput   *string
	)

	cmd := &cobra.Command{
		Use:   "list-approval-decisions <quorum-id>",
		Short: "List approval decisions for a quorum",
		Example: `  # List approval decisions for a quorum
  prb document list-approval-decisions <quorum-id>

  # List the decisions of approvers whose name contains "jane"
  prb document list-approval-decisions <quorum-id> --query jane`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			if err := cmdutil.ValidateLimit(flagLimit); err != nil {
				return err
			}

			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			variables := map[string]any{
				"id": args[0],
			}

			if len(flagOrderBy) > 0 {
				orderBy, err := cmdutil.OrderByVariable(flagOrderBy, flagOrderDir, []string{"CREATED_AT"})
				if err != nil {
					return err
				}

				variables["orderBy"] = orderBy
			}

			if query := strings.TrimSpace(flagQuery); query != "" {
				variables["filter"] = map[string]any{
					"query": query,
				}
			}

			decisions, totalCount, nextCursor, err := api.Paginate(
				client,
				listQuery,
				variables,
				flagLimit,
				flagAfter,
				api.NodeConnection[approvalDecision]("decisions", "DocumentVersionApprovalQuorum", fmt.Sprintf("approval quorum %s not found", args[0])),
			)
			if err != nil {
				return err
			}

			return cmdutil.PrintList(
				f.IOStreams,
				*flagOutput,
				decisions,
				totalCount,
				cmdutil.ListView[approvalDecision]{
					Empty:      "No approval decisions found.",
					Noun:       "approval decisions",
					NextCursor: nextCursor,
					Headers:    []string{"ID", "APPROVER", "STATE", "COMMENT", "DECIDED AT"},
					Row: func(d approvalDecision) ([]string, error) {
						comment := ""
						if d.Comment != nil {
							comment = *d.Comment
						}

						decidedAt := ""
						if d.DecidedAt != nil {
							decidedAt = cmdutil.FormatTime(*d.DecidedAt)
						}

						return []string{
							d.ID,
							d.Approver.FullName,
							d.State,
							comment,
							decidedAt,
						}, nil
					},
				},
			)
		},
	}

	cmd.Flags().IntVarP(&flagLimit, "limit", "L", 30, "Maximum number of approval decisions to list")
	cmdutil.AddAfterFlag(cmd, &flagAfter)
	cmd.Flags().StringSliceVar(&flagOrderBy, "order-by", nil, "Order by field (CREATED_AT); FIELD:DIR sets a direction and bare fields use --order-direction; repeat or comma-separate for up to 4 levels")
	cmdutil.AddOrderDirectionFlag(cmd, &flagOrderDir, "DESC")
	cmd.Flags().StringVar(&flagQuery, "query", "", "Search by approver name")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
