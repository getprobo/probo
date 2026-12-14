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

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const updateMutation = `
mutation AuditProgramUpdate($input: UpdateAuditProgramInput!) {
  updateAuditProgram(input: $input) {
    auditProgram {
      id
      name
    }
  }
}
`

type updateResponse struct {
	UpdateAuditProgram struct {
		AuditProgram struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"auditProgram"`
	} `json:"updateAuditProgram"`
}

func NewCmdUpdate(f *cmdutil.Factory) *cobra.Command {
	var (
		flagName       string
		flagValidFrom  string
		flagValidUntil string
		flagFramework  string
	)

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update an audit program",
		Example: `  # Change the covered framework
  prb audit-program update <id> --framework <framework-id>

  # Renew the certificate window
  prb audit-program update <id> --valid-from 2029-01-01 --valid-until 2031-12-31

  # Clear the certificate window end
  prb audit-program update <id> --valid-until ""`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			input := map[string]any{
				"id": args[0],
			}

			if cmd.Flags().Changed("name") {
				input["name"] = flagName
			}

			if cmd.Flags().Changed("valid-from") || cmd.Flags().Changed("valid-until") {
				period := map[string]any{}
				if cmd.Flags().Changed("valid-from") {
					period["start"], err = cmdutil.ParseDateFlag("valid-from", flagValidFrom)
					if err != nil {
						return err
					}
				}

				if cmd.Flags().Changed("valid-until") {
					period["end"], err = cmdutil.ParseDateFlag("valid-until", flagValidUntil)
					if err != nil {
						return err
					}
				}

				input["validity"] = period
			}

			if cmd.Flags().Changed("framework") {
				input["frameworkId"] = flagFramework
			}

			if len(input) == 1 {
				return fmt.Errorf("at least one field must be specified for update")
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

			p := resp.UpdateAuditProgram.AuditProgram
			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Updated audit program %s (%s)\n",
				p.ID,
				p.Name,
			)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagName, "name", "", "Audit program name")
	cmd.Flags().StringVar(&flagValidFrom, "valid-from", "", "Certificate valid from date, YYYY-MM-DD or RFC3339 (empty clears it)")
	cmd.Flags().StringVar(&flagValidUntil, "valid-until", "", "Certificate valid until date, YYYY-MM-DD or RFC3339 (empty clears it)")
	cmd.Flags().StringVar(&flagFramework, "framework", "", "Framework ID; replaces the covered framework")

	return cmd
}
