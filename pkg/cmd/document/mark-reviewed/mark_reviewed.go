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

package markreviewed

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const markReviewedMutation = `
mutation DocumentMarkReviewed($input: MarkDocumentReviewedInput!) {
  markDocumentReviewed(input: $input) {
    documentReviewEdge {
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
        createdAt
        updatedAt
      }
    }
  }
}
`

type (
	documentReview struct {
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
		CreatedAt string `json:"createdAt"`
		UpdatedAt string `json:"updatedAt"`
	}

	markReviewedResponse struct {
		MarkDocumentReviewed struct {
			DocumentReviewEdge struct {
				Node documentReview `json:"node"`
			} `json:"documentReviewEdge"`
		} `json:"markDocumentReviewed"`
	}
)

// outcomes maps the --outcome values to DocumentReviewOutcome. UPDATED is
// left out: publishing a version records it.
var outcomes = map[string]string{
	"no-changes":     "NO_CHANGES",
	"changes-needed": "CHANGES_NEEDED",
}

// parseOutcome reads --outcome. The enum spelling (NO_CHANGES) is accepted
// as well as the flag spelling (no-changes).
func parseOutcome(value string) (string, error) {
	outcome, ok := outcomes[strings.ToLower(strings.ReplaceAll(value, "_", "-"))]
	if !ok {
		return "", fmt.Errorf(
			"invalid --outcome value %q: valid values are no-changes, changes-needed",
			value,
		)
	}

	return outcome, nil
}

func NewCmdMarkReviewed(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOutcome        string
		flagComment        string
		flagNextReviewDate string
		flagOutput         *string
	)

	cmd := &cobra.Command{
		Use:   "mark-reviewed <document-id>",
		Short: "Record a periodic review of a document",
		Long: `Record that the current published version of a document was reviewed.

No version is created, and approvals and signatures stay as they are.
Publishing a version records an UPDATED review by itself.

Without --next-review-date, a no-changes review of a document with a review
frequency moves the next review date one period after today. Otherwise the
next review date stays as it is.`,
		Example: `  # Confirm that the published version is still accurate
  prb document mark-reviewed <document-id> --outcome no-changes

  # Record that the document needs a new version
  prb document mark-reviewed <document-id> --outcome changes-needed --comment "Add the new vendors"

  # Choose the next review date
  prb document mark-reviewed <document-id> --outcome no-changes --next-review-date 2027-06-30`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			outcome, err := parseOutcome(flagOutcome)
			if err != nil {
				return err
			}

			input := map[string]any{
				"documentId": args[0],
				"outcome":    outcome,
			}

			if flagComment != "" {
				input["comment"] = flagComment
			}

			if flagNextReviewDate != "" {
				nextReviewDate, err := cmdutil.NormalizeDay(flagNextReviewDate)
				if err != nil {
					return fmt.Errorf("invalid --next-review-date: %w", err)
				}

				input["nextReviewDate"] = nextReviewDate
			}

			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			data, err := client.Do(
				markReviewedMutation,
				map[string]any{"input": input},
			)
			if err != nil {
				return err
			}

			var resp markReviewedResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			review := resp.MarkDocumentReviewed.DocumentReviewEdge.Node

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, review)
			}

			if review.NextReviewDate == nil {
				_, _ = fmt.Fprintf(
					f.IOStreams.Out,
					"Recorded review %s (%s) on document %s\n",
					review.ID,
					review.Outcome,
					args[0],
				)

				return nil
			}

			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Recorded review %s (%s) on document %s, next review %s\n",
				review.ID,
				review.Outcome,
				args[0],
				cmdutil.FormatUTCDay(*review.NextReviewDate),
			)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagOutcome, "outcome", "", "Review outcome: no-changes, changes-needed")
	_ = cmd.MarkFlagRequired("outcome")
	cmd.Flags().StringVar(&flagComment, "comment", "", "Review comment")
	cmd.Flags().StringVar(&flagNextReviewDate, "next-review-date", "", "Next review date (YYYY-MM-DD or RFC3339)")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
