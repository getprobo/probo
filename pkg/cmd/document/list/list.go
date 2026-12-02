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
query DocumentList($id: ID!, $first: Int, $after: CursorKey, $orderBy: DocumentOrder, $filter: DocumentFilter) {
  node(id: $id) {
    __typename
    ... on Organization {
      documents(first: $first, after: $after, orderBy: $orderBy, filter: $filter) {
        totalCount
        edges {
          node {
            id
            title
            status
            documentType
            classification
            nextReviewDate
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

type document struct {
	ID             string  `json:"id"`
	Title          string  `json:"title"`
	Status         string  `json:"status"`
	DocumentType   string  `json:"documentType"`
	Classification string  `json:"classification"`
	NextReviewDate *string `json:"nextReviewDate"`
}

func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg              string
		flagLimit            int
		flagAfter            string
		flagOrderBy          string
		flagOrderDir         string
		flagQuery            string
		flagWriteMode        string
		flagDocumentType     string
		flagClassification   string
		flagStatus           string
		flagPublished        bool
		flagNextReviewBefore string
		flagOutput           *string
	)

	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List documents in an organization",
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

			if flagOrderBy != "" {
				if err := cmdutil.ValidateEnum(
					"order-by",
					flagOrderBy,
					[]string{"TITLE", "CREATED_AT", "UPDATED_AT", "DOCUMENT_TYPE"},
				); err != nil {
					return err
				}

				variables["orderBy"] = map[string]any{
					"field":     flagOrderBy,
					"direction": flagOrderDir,
				}
			}

			filter := map[string]any{}
			if flagQuery != "" {
				filter["query"] = flagQuery
			}

			if flagWriteMode != "" {
				if err := cmdutil.ValidateEnum(
					"write-mode",
					flagWriteMode,
					[]string{"AUTHORED", "GENERATED"},
				); err != nil {
					return err
				}

				filter["writeModes"] = []string{flagWriteMode}
			}

			if flagDocumentType != "" {
				if err := cmdutil.ValidateEnum(
					"document-type",
					flagDocumentType,
					[]string{"OTHER", "GOVERNANCE", "POLICY", "PROCEDURE", "PLAN", "REGISTER", "RECORD", "REPORT", "TEMPLATE", "STATEMENT_OF_APPLICABILITY"},
				); err != nil {
					return err
				}

				filter["documentTypes"] = []string{flagDocumentType}
			}

			if flagClassification != "" {
				if err := cmdutil.ValidateEnum(
					"classification",
					flagClassification,
					[]string{"PUBLIC", "INTERNAL", "CONFIDENTIAL", "SECRET"},
				); err != nil {
					return err
				}

				filter["classifications"] = []string{flagClassification}
			}

			if flagStatus != "" {
				if err := cmdutil.ValidateEnum(
					"status",
					flagStatus,
					[]string{"ACTIVE", "ARCHIVED"},
				); err != nil {
					return err
				}

				filter["status"] = []string{flagStatus}
			}

			if cmd.Flags().Changed("published") {
				filter["published"] = flagPublished
			}

			if flagNextReviewBefore != "" {
				nextReviewBefore, err := cmdutil.NormalizeDay(flagNextReviewBefore)
				if err != nil {
					return fmt.Errorf("invalid --next-review-before: %w", err)
				}

				filter["nextReviewBefore"] = nextReviewBefore
			}

			if len(filter) > 0 {
				variables["filter"] = filter
			}

			documents, totalCount, nextCursor, err := api.Paginate(
				client,
				listQuery,
				variables,
				flagLimit,
				flagAfter,
				api.NodeConnection[document]("documents", "Organization", fmt.Sprintf("organization %s not found", flagOrg)),
			)
			if err != nil {
				return err
			}

			return cmdutil.PrintList(
				f.IOStreams,
				*flagOutput,
				documents,
				totalCount,
				cmdutil.ListView[document]{
					Empty:      "No documents found.",
					Noun:       "documents",
					NextCursor: nextCursor,
					Headers:    []string{"ID", "TITLE", "TYPE", "CLASSIFICATION", "STATUS", "NEXT REVIEW"},
					Row: func(doc document) ([]string, error) {
						nextReview := ""
						if doc.NextReviewDate != nil {
							nextReview = cmdutil.FormatUTCDay(*doc.NextReviewDate)
						}

						return []string{
							doc.ID,
							doc.Title,
							doc.DocumentType,
							doc.Classification,
							doc.Status,
							nextReview,
						}, nil
					},
				},
			)
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().IntVarP(&flagLimit, "limit", "L", 30, "Maximum number of documents to list")
	cmdutil.AddAfterFlag(cmd, &flagAfter)
	cmd.Flags().StringVar(&flagOrderBy, "order-by", "", "Order by field (TITLE, CREATED_AT, UPDATED_AT, DOCUMENT_TYPE)")
	cmdutil.AddOrderDirectionFlag(cmd, &flagOrderDir, "DESC")
	cmd.Flags().StringVarP(&flagQuery, "query", "q", "", "Search query")
	cmd.Flags().StringVar(&flagWriteMode, "write-mode", "", "Filter by write mode (AUTHORED, GENERATED)")
	cmd.Flags().StringVar(&flagDocumentType, "document-type", "", "Filter by document type (OTHER, GOVERNANCE, POLICY, PROCEDURE, PLAN, REGISTER, RECORD, REPORT, TEMPLATE, STATEMENT_OF_APPLICABILITY)")
	cmd.Flags().StringVar(&flagClassification, "classification", "", "Filter by classification (PUBLIC, INTERNAL, CONFIDENTIAL, SECRET)")
	cmd.Flags().StringVar(&flagStatus, "status", "", "Filter by status (ACTIVE, ARCHIVED)")
	cmd.Flags().BoolVar(&flagPublished, "published", false, "Filter by whether a document has a published version")
	cmd.Flags().StringVar(&flagNextReviewBefore, "next-review-before", "", "Filter by documents whose next review is before this date (YYYY-MM-DD or RFC3339)")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
