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

package plannext

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const planNextMutation = `
mutation AuditProgramPlanNext($input: PlanNextAuditInput!) {
  planNextAudit(input: $input) {
    auditEdge {
      node {
        id
        name
        auditProgramRole
      }
    }
  }
}
`

type planNextResponse struct {
	PlanNextAudit struct {
		AuditEdge struct {
			Node struct {
				ID               string  `json:"id"`
				Name             *string `json:"name"`
				AuditProgramRole *string `json:"auditProgramRole"`
			} `json:"node"`
		} `json:"auditEdge"`
	} `json:"planNextAudit"`
}

func NewCmdPlanNext(f *cmdutil.Factory) *cobra.Command {
	var flagRole string

	cmd := &cobra.Command{
		Use:   "plan-next <id>",
		Short: "Create the next audit of an audit program cycle",
		Long: `Create the next audit of an audit program cycle, linked to the program,
with the program framework, the firm of the latest audit, and the given
role. Refused while another linked audit is still open.`,
		Example: `  # Plan the next audit
  prb audit-program plan-next <id>

  # Plan the next audit as the first surveillance audit
  prb audit-program plan-next <id> --role "Surveillance 1"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			input := map[string]any{"auditProgramId": args[0]}
			if flagRole != "" {
				input["auditProgramRole"] = flagRole
			}

			data, err := client.Do(
				planNextMutation,
				map[string]any{"input": input},
			)
			if err != nil {
				return err
			}

			var resp planNextResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			a := resp.PlanNextAudit.AuditEdge.Node

			name := ""
			if a.Name != nil {
				name = *a.Name
			}

			_, _ = fmt.Fprintf(f.IOStreams.Out, "Planned audit %s (%s)\n", a.ID, name)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagRole, "role", "", "Role of the planned audit in the program cycle (e.g. \"Surveillance 1\")")

	return cmd
}
