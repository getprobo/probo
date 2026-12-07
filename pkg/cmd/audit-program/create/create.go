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

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const createMutation = `
mutation AuditProgramCreate($input: CreateAuditProgramInput!) {
  createAuditProgram(input: $input) {
    auditProgramEdge {
      node {
        id
        name
      }
    }
  }
}
`

type createResponse struct {
	CreateAuditProgram struct {
		AuditProgramEdge struct {
			Node struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"node"`
		} `json:"auditProgramEdge"`
	} `json:"createAuditProgram"`
}

func NewCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg        string
		flagFramework  string
		flagName       string
		flagValidFrom  string
		flagValidUntil string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an audit program",
		Example: `  # Create an ISO 27001 certificate cycle
  prb audit-program create --framework <framework-id> --name "ISO 27001" --valid-from 2026-01-01 --valid-until 2028-12-31`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, hc, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			flagOrg, err = cmdutil.ResolveOrganization(flagOrg, hc.Organization)
			if err != nil {
				return err
			}

			if flagFramework == "" {
				return fmt.Errorf("framework is required; pass --framework")
			}

			if f.IOStreams.IsInteractive() && flagName == "" {
				err := huh.NewInput().
					Title("Audit program name").
					Value(&flagName).
					Run()
				if err != nil {
					return err
				}
			}

			if flagName == "" {
				return fmt.Errorf("name is required; pass --name or run interactively")
			}

			input := map[string]any{
				"organizationId": flagOrg,
				"frameworkId":    flagFramework,
				"name":           flagName,
			}

			if flagValidFrom != "" || flagValidUntil != "" {
				validFrom, err := cmdutil.ParseDateFlag("valid-from", flagValidFrom)
				if err != nil {
					return err
				}

				validUntil, err := cmdutil.ParseDateFlag("valid-until", flagValidUntil)
				if err != nil {
					return err
				}

				input["validity"] = map[string]any{
					"start": validFrom,
					"end":   validUntil,
				}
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

			p := resp.CreateAuditProgram.AuditProgramEdge.Node
			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Created audit program %s (%s)\n",
				p.ID,
				p.Name,
			)

			return nil
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().StringVar(&flagFramework, "framework", "", "Framework ID (required)")
	cmd.Flags().StringVar(&flagName, "name", "", "Audit program name (required)")
	cmd.Flags().StringVar(&flagValidFrom, "valid-from", "", "Certificate valid from date (e.g. 2026-01-01)")
	cmd.Flags().StringVar(&flagValidUntil, "valid-until", "", "Certificate valid until date (e.g. 2028-12-31)")

	return cmd
}
