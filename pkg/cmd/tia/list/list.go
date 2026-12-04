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
query TiaList($id: ID!, $first: Int, $after: CursorKey, $orderBy: [TransferImpactAssessmentOrder!]) {
  node(id: $id) {
    __typename
    ... on Organization {
      transferImpactAssessments(first: $first, after: $after, orderBy: $orderBy) {
        totalCount
        edges {
          node {
            id
            dataSubjects
            legalMechanism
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

type transferImpactAssessment struct {
	ID             string  `json:"id"`
	DataSubjects   *string `json:"dataSubjects"`
	LegalMechanism *string `json:"legalMechanism"`
	CreatedAt      string  `json:"createdAt"`
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}

	return s[:max-3] + "..."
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
		Short:   "List transfer impact assessments in an organization",
		Aliases: []string{"ls"},
		Args:    cobra.NoArgs,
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
				orderBy, err := cmdutil.OrderByVariable(flagOrderBy, flagOrderDir, []string{"CREATED_AT"})
				if err != nil {
					return err
				}

				variables["orderBy"] = orderBy
			}

			tias, totalCount, nextCursor, err := api.Paginate(
				client,
				listQuery,
				variables,
				flagLimit,
				flagAfter,
				api.NodeConnection[transferImpactAssessment]("transferImpactAssessments", "Organization", fmt.Sprintf("organization %s not found", flagOrg)),
			)
			if err != nil {
				return err
			}

			return cmdutil.PrintList(
				f.IOStreams,
				*flagOutput,
				tias,
				totalCount,
				cmdutil.ListView[transferImpactAssessment]{
					Empty:      "No transfer impact assessments found.",
					Noun:       "transfer impact assessments",
					NextCursor: nextCursor,
					Headers:    []string{"ID", "DATA SUBJECTS", "LEGAL MECHANISM", "CREATED AT"},
					Row: func(assessment transferImpactAssessment) ([]string, error) {
						dataSubjects := ""
						if assessment.DataSubjects != nil {
							dataSubjects = *assessment.DataSubjects
						}

						legalMechanism := ""
						if assessment.LegalMechanism != nil {
							legalMechanism = *assessment.LegalMechanism
						}

						return []string{
							assessment.ID,
							truncate(dataSubjects, 50),
							truncate(legalMechanism, 50),
							cmdutil.FormatTime(assessment.CreatedAt),
						}, nil
					},
				},
			)
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().IntVarP(&flagLimit, "limit", "L", 30, "Maximum number of transfer impact assessments to list")
	cmdutil.AddAfterFlag(cmd, &flagAfter)
	cmd.Flags().StringSliceVar(&flagOrderBy, "order-by", nil, "Order by field (CREATED_AT); FIELD:DIR sets a direction and bare fields use --order-direction; repeat or comma-separate for up to 4 levels")
	cmdutil.AddOrderDirectionFlag(cmd, &flagOrderDir, "DESC")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
