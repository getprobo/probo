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

package upload

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const uploadMutation = `
mutation ThirdPartyAgreementUpload($input: UploadThirdPartyAgreementInput!) {
  uploadThirdPartyAgreement(input: $input) {
    thirdPartyAgreementEdge {
      node {
        id
        title
        type
      }
    }
  }
}
`

var defaultTitles = map[string]string{
	"AMENDMENT":          "Amendment",
	"ANNEX":              "Annex",
	"BUSINESS_ASSOCIATE": "Business associate agreement",
	"DATA_PRIVACY":       "Data privacy agreement",
	"MASTER_SERVICE":     "Master service agreement",
	"NON_DISCLOSURE":     "Non-disclosure agreement",
	"ORDER_FORM":         "Order form",
	"OTHER":              "Other agreement",
	"SERVICE_LEVEL":      "Service level agreement",
	"STATEMENT_OF_WORK":  "Statement of work",
	"TERMS":              "Terms and conditions",
}

var agreementTypes = []string{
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
}

type uploadResponse struct {
	UploadThirdPartyAgreement struct {
		ThirdPartyAgreementEdge struct {
			Node struct {
				ID    string `json:"id"`
				Title string `json:"title"`
				Type  string `json:"type"`
			} `json:"node"`
		} `json:"thirdPartyAgreementEdge"`
	} `json:"uploadThirdPartyAgreement"`
}

func NewCmdUpload(f *cmdutil.Factory) *cobra.Command {
	var (
		flagThirdParty string
		flagTitle      string
		flagType       string
		flagValidFrom  string
		flagValidUntil string
		flagAutoRenew  bool
		flagNotice     int
	)

	cmd := &cobra.Command{
		Use:   "upload <file>",
		Short: "Upload a PDF third-party agreement",
		Example: `  # Upload an MSA
  prb third-party agreement upload ./msa.pdf \
    --third-party <third-party-id> \
    --type MASTER_SERVICE \
    --title "Master service agreement 2026"

  # Upload a yearly subscription that renews unless cancelled 60 days ahead
  prb third-party agreement upload ./order-form.pdf \
    --third-party <third-party-id> \
    --type ORDER_FORM \
    --valid-until 2027-03-31 \
    --auto-renew \
    --notice-period-days 60`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateEnum("type", flagType, agreementTypes); err != nil {
				return err
			}

			filePath := args[0]
			if !strings.EqualFold(filepath.Ext(filePath), ".pdf") {
				return fmt.Errorf("third party agreements accept PDF files only")
			}

			file, err := os.Open(filePath)
			if err != nil {
				return fmt.Errorf("cannot open file: %w", err)
			}

			defer func() { _ = file.Close() }()

			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			title := flagTitle
			if title == "" {
				title = defaultTitles[flagType]
			}

			input := map[string]any{
				"thirdPartyId": flagThirdParty,
				"title":        title,
				"type":         flagType,
				"file":         nil,
			}

			validFrom, err := normalizeDatetime(flagValidFrom)
			if err != nil {
				return fmt.Errorf("invalid --valid-from: %w", err)
			}

			validUntil, err := normalizeDatetime(flagValidUntil)
			if err != nil {
				return fmt.Errorf("invalid --valid-until: %w", err)
			}

			if period := validityPeriod(validFrom, validUntil); period != nil {
				input["validity"] = period
			}

			if cmd.Flags().Changed("auto-renew") {
				input["autoRenew"] = flagAutoRenew
			}

			if cmd.Flags().Changed("notice-period-days") {
				input["noticePeriodDays"] = flagNotice
			}

			data, err := client.DoUpload(
				uploadMutation,
				map[string]any{"input": input},
				"variables.input.file",
				filepath.Base(filePath),
				file,
			)
			if err != nil {
				return err
			}

			var resp uploadResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			node := resp.UploadThirdPartyAgreement.ThirdPartyAgreementEdge.Node
			_, _ = fmt.Fprintf(f.IOStreams.Out, "Uploaded agreement %s (%s, %s)\n", node.ID, node.Title, node.Type)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagThirdParty, "third-party", "", "Third party ID")
	cmd.Flags().StringVar(&flagTitle, "title", "", "Agreement title (defaults to the English name of the type)")
	cmd.Flags().StringVar(&flagType, "type", "", "Agreement type (AMENDMENT, ANNEX, BUSINESS_ASSOCIATE, DATA_PRIVACY, MASTER_SERVICE, NON_DISCLOSURE, ORDER_FORM, OTHER, SERVICE_LEVEL, STATEMENT_OF_WORK, TERMS)")
	cmd.Flags().StringVar(&flagValidFrom, "valid-from", "", "Validity start (YYYY-MM-DD or RFC3339)")
	cmd.Flags().StringVar(&flagValidUntil, "valid-until", "", "Validity end (YYYY-MM-DD or RFC3339)")
	cmd.Flags().BoolVar(&flagAutoRenew, "auto-renew", false, "The agreement renews at the end of its validity unless notice is given")
	cmd.Flags().IntVar(&flagNotice, "notice-period-days", 0, "Days of notice needed before the end of the validity")
	_ = cmd.MarkFlagRequired("third-party")
	_ = cmd.MarkFlagRequired("type")

	return cmd
}

func normalizeDatetime(value string) (string, error) {
	if value == "" {
		return "", nil
	}

	if _, err := time.Parse(time.RFC3339, value); err == nil {
		return value, nil
	}

	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return "", fmt.Errorf("use YYYY-MM-DD or RFC3339")
	}

	return parsed.UTC().Format(time.RFC3339), nil
}

func validityPeriod(validFrom, validUntil string) map[string]any {
	period := map[string]any{}
	if validFrom != "" {
		period["start"] = validFrom
	}

	if validUntil != "" {
		period["end"] = validUntil
	}

	if len(period) == 0 {
		return nil
	}

	return period
}
