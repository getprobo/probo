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

package listreviews

import (
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const listQuery = `
query DocumentListReviews($id: ID!, $first: Int, $after: CursorKey, $orderBy: DocumentReviewOrder) {
  node(id: $id) {
    __typename
    ... on Document {
      reviews(first: $first, after: $after, orderBy: $orderBy) {
        totalCount
        edges {
          node {
            id
            outcome
            comment
            reviewedAt
            nextReviewDate
            reviewer {
              id
              fullName
            }
            documentVersion {
              id
              major
              minor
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

type documentReview struct {
	ID             string  `json:"id"`
	Outcome        string  `json:"outcome"`
	Comment        *string `json:"comment"`
	ReviewedAt     string  `json:"reviewedAt"`
	NextReviewDate *string `json:"nextReviewDate"`
	Reviewer       *struct {
		ID       string `json:"id"`
		FullName string `json:"fullName"`
	} `json:"reviewer"`
	DocumentVersion *struct {
		ID    string `json:"id"`
		Major int    `json:"major"`
		Minor int    `json:"minor"`
	} `json:"documentVersion"`
}

func NewCmdListReviews(f *cmdutil.Factory) *cobra.Command {
	var (
		flagLimit    int
		flagAfter    string
		flagOrderBy  string
		flagOrderDir string
		flagOutput   *string
	)

	cmd := &cobra.Command{
		Use:   "list-reviews <document-id>",
		Short: "List periodic reviews of a document",
		Long: `List the periodic reviews of a document, the most recent first.

Publishing a version records a review with the UPDATED outcome and no
reviewer.`,
		Example: `  # List the reviews of a document
  prb document list-reviews <document-id>

  # List the oldest reviews first
  prb document list-reviews <document-id> --order-by REVIEWED_AT --order-direction ASC`,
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

			if flagOrderBy != "" {
				if err := cmdutil.ValidateEnum(
					"order-by",
					flagOrderBy,
					[]string{"REVIEWED_AT"},
				); err != nil {
					return err
				}

				variables["orderBy"] = map[string]any{
					"field":     flagOrderBy,
					"direction": flagOrderDir,
				}
			}

			reviews, totalCount, nextCursor, err := api.Paginate(
				client,
				listQuery,
				variables,
				flagLimit,
				flagAfter,
				api.NodeConnection[documentReview]("reviews", "Document", fmt.Sprintf("document %s not found", args[0])),
			)
			if err != nil {
				return err
			}

			return cmdutil.PrintList(
				f.IOStreams,
				*flagOutput,
				reviews,
				totalCount,
				cmdutil.ListView[documentReview]{
					Empty:      "No reviews found.",
					Noun:       "reviews",
					NextCursor: nextCursor,
					Headers:    []string{"ID", "REVIEWED AT", "OUTCOME", "REVIEWER", "VERSION", "NEXT REVIEW", "COMMENT"},
					Row: func(r documentReview) ([]string, error) {
						reviewer := ""
						if r.Reviewer != nil {
							reviewer = r.Reviewer.FullName
						}

						version := ""
						if r.DocumentVersion != nil {
							version = fmt.Sprintf("%d.%d", r.DocumentVersion.Major, r.DocumentVersion.Minor)
						}

						nextReview := ""
						if r.NextReviewDate != nil {
							nextReview = cmdutil.FormatUTCDay(*r.NextReviewDate)
						}

						comment := ""
						if r.Comment != nil {
							comment = *r.Comment
						}

						return []string{
							r.ID,
							cmdutil.FormatTime(r.ReviewedAt),
							r.Outcome,
							reviewer,
							version,
							nextReview,
							comment,
						}, nil
					},
				},
			)
		},
	}

	cmd.Flags().IntVarP(&flagLimit, "limit", "L", 30, "Maximum number of reviews to list")
	cmdutil.AddAfterFlag(cmd, &flagAfter)
	cmd.Flags().StringVar(&flagOrderBy, "order-by", "", "Order by field (REVIEWED_AT)")
	cmdutil.AddOrderDirectionFlag(cmd, &flagOrderDir, "DESC")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
