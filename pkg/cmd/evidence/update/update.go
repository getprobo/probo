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

package update

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const updateMutation = `
mutation EvidenceUpdate($input: UpdateEvidenceInput!) {
  updateEvidence(input: $input) {
    evidence {
      id
      period {
        start
        end
      }
      validUntil
      updatedAt
    }
  }
}
`

type updateResponse struct {
	UpdateEvidence struct {
		Evidence struct {
			ID     string `json:"id"`
			Period *struct {
				Start *string `json:"start"`
				End   *string `json:"end"`
			} `json:"period"`
			ValidUntil *string `json:"validUntil"`
			UpdatedAt  string  `json:"updatedAt"`
		} `json:"evidence"`
	} `json:"updateEvidence"`
}

func NewCmdUpdate(f *cmdutil.Factory) *cobra.Command {
	var (
		flagPeriodStart string
		flagPeriodEnd   string
		flagValidUntil  string
		flagOutput      *string
	)

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update the period an evidence covers and its validity",
		Long: `Update the period an evidence covers and the date it stops counting for
its internal control. Only the flags you pass are changed. An empty value
clears the field. A YYYY-MM-DD value is midnight UTC on that day.`,
		Example: `  # Set the period an evidence covers
  prb evidence update <id> --period-start 2026-01-01 --period-end 2026-06-30

  # Keep the evidence valid until a date
  prb evidence update <id> --valid-until 2027-01-01

  # Remove the end date so the evidence keeps counting
  prb evidence update <id> --valid-until ""`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			input := map[string]any{
				"id": args[0],
			}

			period := map[string]any{}

			if cmd.Flags().Changed("period-start") {
				start, err := datetimeInput(flagPeriodStart)
				if err != nil {
					return fmt.Errorf("invalid --period-start: %w", err)
				}

				period["start"] = start
			}

			if cmd.Flags().Changed("period-end") {
				end, err := datetimeInput(flagPeriodEnd)
				if err != nil {
					return fmt.Errorf("invalid --period-end: %w", err)
				}

				period["end"] = end
			}

			if len(period) > 0 {
				input["period"] = period
			}

			if cmd.Flags().Changed("valid-until") {
				validUntil, err := datetimeInput(flagValidUntil)
				if err != nil {
					return fmt.Errorf("invalid --valid-until: %w", err)
				}

				input["validUntil"] = validUntil
			}

			if len(input) == 1 {
				return fmt.Errorf("at least one field must be specified for update")
			}

			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			data, err := client.Do(
				updateMutation,
				map[string]any{"input": input},
			)
			if err != nil {
				return err
			}

			var resp updateResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			e := resp.UpdateEvidence.Evidence

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, e)
			}

			_, _ = fmt.Fprintf(f.IOStreams.Out, "Updated evidence %s\n", e.ID)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagPeriodStart, "period-start", "", "Start of the period the evidence covers (YYYY-MM-DD or RFC3339). Empty value clears it.")
	cmd.Flags().StringVar(&flagPeriodEnd, "period-end", "", "End of the period the evidence covers (YYYY-MM-DD or RFC3339). Empty value clears it.")
	cmd.Flags().StringVar(&flagValidUntil, "valid-until", "", "Date the evidence stops counting (YYYY-MM-DD or RFC3339). Empty value removes the end date.")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}

// datetimeInput returns nil for an empty value, which the API reads as
// clearing the field.
func datetimeInput(value string) (any, error) {
	if value == "" {
		return nil, nil
	}

	if _, err := time.Parse(time.RFC3339, value); err == nil {
		return value, nil
	}

	day, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return nil, fmt.Errorf("use YYYY-MM-DD or RFC3339")
	}

	return day.Format(time.RFC3339), nil
}
