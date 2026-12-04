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
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const updateMutation = `
mutation ThirdPartyAgreementUpdate($input: UpdateThirdPartyAgreementInput!) {
  updateThirdPartyAgreement(input: $input) {
    thirdPartyAgreement {
      id
      title
      type
      autoRenew
      noticePeriodDays
    }
  }
}
`

func NewCmdUpdate(f *cmdutil.Factory) *cobra.Command {
	var (
		flagTitle      string
		flagType       string
		flagValidFrom  string
		flagValidUntil string
		flagAutoRenew  bool
		flagNotice     string
	)

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a third-party agreement",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("title") &&
				!cmd.Flags().Changed("type") &&
				!cmd.Flags().Changed("valid-from") &&
				!cmd.Flags().Changed("valid-until") &&
				!cmd.Flags().Changed("auto-renew") &&
				!cmd.Flags().Changed("notice-period-days") {
				return fmt.Errorf("nothing to update: set --title, --type, --valid-from, --valid-until, --auto-renew, or --notice-period-days")
			}

			if cmd.Flags().Changed("type") {
				if err := cmdutil.ValidateEnum("type", flagType, []string{
					"AMENDMENT",
					"ANNEX",
					"BUSINESS_ASSOCIATE",
					"DATA_PRIVACY",
					"MASTER_SERVICE",
					"NON_DISCLOSURE",
					"ORDER_FORM",
					"OTHER",
					"SERVICE_LEVEL",
					"STATEMENT_OF_WORK",
					"TERMS",
				}); err != nil {
					return err
				}
			}

			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			input := map[string]any{
				"id": args[0],
			}
			if cmd.Flags().Changed("title") {
				input["title"] = flagTitle
			}

			if cmd.Flags().Changed("type") {
				input["type"] = flagType
			}

			period := map[string]any{}

			if cmd.Flags().Changed("valid-from") {
				if flagValidFrom == "" {
					period["start"] = nil
				} else {
					validFrom, err := normalizeDatetime(flagValidFrom)
					if err != nil {
						return fmt.Errorf("invalid --valid-from: %w", err)
					}

					period["start"] = validFrom
				}
			}

			if cmd.Flags().Changed("valid-until") {
				if flagValidUntil == "" {
					period["end"] = nil
				} else {
					validUntil, err := normalizeDatetime(flagValidUntil)
					if err != nil {
						return fmt.Errorf("invalid --valid-until: %w", err)
					}

					period["end"] = validUntil
				}
			}

			if len(period) > 0 {
				input["validity"] = period
			}

			if cmd.Flags().Changed("auto-renew") {
				input["autoRenew"] = flagAutoRenew
			}

			if cmd.Flags().Changed("notice-period-days") {
				if flagNotice == "" {
					input["noticePeriodDays"] = nil
				} else {
					days, err := strconv.Atoi(flagNotice)
					if err != nil {
						return fmt.Errorf("invalid --notice-period-days: use a whole number of days")
					}

					input["noticePeriodDays"] = days
				}
			}

			if _, err := client.Do(updateMutation, map[string]any{"input": input}); err != nil {
				return err
			}

			_, _ = fmt.Fprintf(f.IOStreams.Out, "Updated agreement %s\n", args[0])

			return nil
		},
	}

	cmd.Flags().StringVar(&flagTitle, "title", "", "Agreement title")
	cmd.Flags().StringVar(&flagType, "type", "", "Agreement type (AMENDMENT, ANNEX, BUSINESS_ASSOCIATE, DATA_PRIVACY, MASTER_SERVICE, NON_DISCLOSURE, ORDER_FORM, OTHER, SERVICE_LEVEL, STATEMENT_OF_WORK, TERMS)")
	cmd.Flags().StringVar(&flagValidFrom, "valid-from", "", "Validity start (YYYY-MM-DD or RFC3339). Empty value clears it.")
	cmd.Flags().StringVar(&flagValidUntil, "valid-until", "", "Validity end (YYYY-MM-DD or RFC3339). Empty value clears it.")
	cmd.Flags().BoolVar(&flagAutoRenew, "auto-renew", false, "The agreement renews at the end of its validity unless notice is given (--auto-renew=false turns it off)")
	cmd.Flags().StringVar(&flagNotice, "notice-period-days", "", "Days of notice needed before the end of the validity. Empty value clears it.")

	return cmd
}

func normalizeDatetime(value string) (string, error) {
	if _, err := time.Parse(time.RFC3339, value); err == nil {
		return value, nil
	}

	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return "", fmt.Errorf("use YYYY-MM-DD or RFC3339")
	}

	return parsed.UTC().Format(time.RFC3339), nil
}
