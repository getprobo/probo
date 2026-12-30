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

package create

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const createMutation = `
mutation DocumentCreate($input: CreateDocumentInput!) {
  createDocument(input: $input) {
    documentEdge {
      node {
        id
        title
      }
    }
  }
}
`

type createResponse struct {
	CreateDocument struct {
		DocumentEdge struct {
			Node struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"node"`
		} `json:"documentEdge"`
	} `json:"createDocument"`
}

func NewCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg            string
		flagTitle          string
		flagContent        string
		flagDocumentType   string
		flagClassification string
		flagStartingVer    string
		flagEffectiveDate  string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new document",
		Example: `  # Create a policy document
  prb document create --title "Information Security Policy" --document-type POLICY --classification INTERNAL

  # Bring in a document that is already at version 3.2
  prb document create --title "Access Policy" --document-type POLICY --classification INTERNAL --starting-version 3.2

  # Create a document interactively
  prb document create`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := f.Config()
			if err != nil {
				return err
			}

			host, hc, err := cfg.DefaultHost()
			if err != nil {
				return err
			}

			client := api.NewClient(
				host,
				hc.Token,
				"/api/console/v1/graphql",
				cfg.HTTPTimeoutDuration(),
				cmdutil.TokenRefreshOption(cfg, host, hc),
			)

			flagOrg, err = cmdutil.ResolveOrganization(flagOrg, hc.Organization)
			if err != nil {
				return err
			}

			if f.IOStreams.IsInteractive() {
				if flagTitle == "" {
					err := huh.NewInput().
						Title("Document title").
						Value(&flagTitle).
						Run()
					if err != nil {
						return err
					}
				}

				if flagDocumentType == "" {
					err := huh.NewSelect[string]().
						Title("Document type").
						Options(
							huh.NewOption("Policy", "POLICY"),
							huh.NewOption("Procedure", "PROCEDURE"),
							huh.NewOption("Governance", "GOVERNANCE"),
							huh.NewOption("Plan", "PLAN"),
							huh.NewOption("Register", "REGISTER"),
							huh.NewOption("Record", "RECORD"),
							huh.NewOption("Report", "REPORT"),
							huh.NewOption("Template", "TEMPLATE"),
							huh.NewOption("Other", "OTHER"),
						).
						Value(&flagDocumentType).
						Run()
					if err != nil {
						return err
					}
				}

				if flagClassification == "" {
					err := huh.NewSelect[string]().
						Title("Classification").
						Options(
							huh.NewOption("Public", "PUBLIC"),
							huh.NewOption("Internal", "INTERNAL"),
							huh.NewOption("Confidential", "CONFIDENTIAL"),
							huh.NewOption("Secret", "SECRET"),
						).
						Value(&flagClassification).
						Run()
					if err != nil {
						return err
					}
				}
			}

			if flagTitle == "" {
				return fmt.Errorf("title is required; pass --title or run interactively")
			}

			if flagDocumentType == "" {
				return fmt.Errorf("document type is required; pass --document-type or run interactively")
			}

			if flagClassification == "" {
				return fmt.Errorf("classification is required; pass --classification or run interactively")
			}

			if err := cmdutil.ValidateEnum(
				"document-type",
				flagDocumentType,
				[]string{"OTHER", "GOVERNANCE", "POLICY", "PROCEDURE", "PLAN", "REGISTER", "RECORD", "REPORT", "TEMPLATE"},
			); err != nil {
				return err
			}

			if err := cmdutil.ValidateEnum(
				"classification",
				flagClassification,
				[]string{"PUBLIC", "INTERNAL", "CONFIDENTIAL", "SECRET"},
			); err != nil {
				return err
			}

			input := map[string]any{
				"organizationId": flagOrg,
				"title":          flagTitle,
				"documentType":   flagDocumentType,
				"classification": flagClassification,
			}

			if flagContent != "" {
				content, err := cmdutil.CLIContent(flagContent)
				if err != nil {
					return fmt.Errorf("cannot read content: %w", err)
				}

				input["content"] = content
			}

			if flagStartingVer != "" {
				major, minor, err := parseStartingVersion(flagStartingVer)
				if err != nil {
					return err
				}

				input["startingMajor"] = major
				input["startingMinor"] = minor
			}

			if flagEffectiveDate != "" {
				effectiveDate, err := cmdutil.ParseDateFlag("effective-date", flagEffectiveDate)
				if err != nil {
					return err
				}

				input["effectiveDate"] = effectiveDate
			}

			data, err := client.Do(
				createMutation,
				map[string]any{"input": input},
			)
			if err != nil {
				return err
			}

			var resp createResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			doc := resp.CreateDocument.DocumentEdge.Node
			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Created document %s (%s)\n",
				doc.ID,
				doc.Title,
			)

			return nil
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().StringVar(&flagTitle, "title", "", "Document title")
	cmd.Flags().StringVar(&flagContent, "content", "", "Document content as markdown or ProseMirror JSON. Images and links to probo://{id} are kept. Mention a membership profile with @[Full Name](probo://profile_id). Use prb user list to look up profile IDs")
	cmd.Flags().StringVar(&flagDocumentType, "document-type", "", "Document type: OTHER, GOVERNANCE, POLICY, PROCEDURE, PLAN, REGISTER, RECORD, REPORT, TEMPLATE")
	cmd.Flags().StringVar(&flagClassification, "classification", "", "Classification: PUBLIC, INTERNAL, CONFIDENTIAL, SECRET")
	cmd.Flags().StringVar(&flagStartingVer, "starting-version", "", "Version number the first publish takes, as <major>.<minor> (for example 3.2), for a document that already has a version history")
	cmd.Flags().StringVar(&flagEffectiveDate, "effective-date", "", "Effective date (YYYY-MM-DD or RFC3339)")

	return cmd
}

func parseStartingVersion(value string) (int, int, error) {
	majorText, minorText, ok := strings.Cut(value, ".")
	if !ok {
		return 0, 0, fmt.Errorf("invalid --starting-version %q: use <major>.<minor>, for example 3.2", value)
	}

	major, majorOK := parseDigits(majorText)
	minor, minorOK := parseDigits(minorText)

	if !majorOK || !minorOK {
		return 0, 0, fmt.Errorf("invalid --starting-version %q: use <major>.<minor>, for example 3.2", value)
	}

	return major, minor, nil
}

// parseDigits accepts only an unsigned decimal number, so a sign such as
// "-0" or "+1" is rejected rather than read as a number.
func parseDigits(text string) (int, bool) {
	if text == "" || strings.TrimLeft(text, "0123456789") != "" {
		return 0, false
	}

	number, err := strconv.Atoi(text)
	if err != nil {
		return 0, false
	}

	return number, true
}
