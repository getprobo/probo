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

package view

import (
	"encoding/json"
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const viewQuery = `
query AuditProgramView($id: ID!) {
  node(id: $id) {
    __typename
    ... on AuditProgram {
      id
      name
      framework {
        id
        name
      }
      validity {
        start
        end
      }
      cycle {
        status
        nextAuditDueAt
      }
      audits(first: 0) {
        totalCount
      }
      createdAt
      updatedAt
    }
  }
}
`

type auditProgramNode struct {
	Typename  string `json:"__typename"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	Framework struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"framework"`
	Validity *struct {
		Start *string `json:"start"`
		End   *string `json:"end"`
	} `json:"validity"`
	Cycle struct {
		Status         string  `json:"status"`
		NextAuditDueAt *string `json:"nextAuditDueAt"`
	} `json:"cycle"`
	Audits struct {
		TotalCount int `json:"totalCount"`
	} `json:"audits"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

func NewCmdView(f *cmdutil.Factory) *cobra.Command {
	var flagOutput *string

	cmd := &cobra.Command{
		Use:   "view <id>",
		Short: "View an audit program",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			data, err := client.Do(viewQuery, map[string]any{"id": args[0]})
			if err != nil {
				return err
			}

			var resp struct {
				Node *auditProgramNode `json:"node"`
			}
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			if resp.Node == nil {
				return fmt.Errorf("audit program %s not found", args[0])
			}

			if resp.Node.Typename != "AuditProgram" {
				return fmt.Errorf("expected AuditProgram node, got %s", resp.Node.Typename)
			}

			p := resp.Node

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, p)
			}

			out := f.IOStreams.Out

			bold := lipgloss.NewStyle().Bold(true)
			label := lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Width(22)

			_, _ = fmt.Fprintf(out, "%s\n\n", bold.Render(p.Name))

			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("ID:"), p.ID)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Framework:"), p.Framework.Name)

			if p.Validity != nil && p.Validity.Start != nil {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Valid From:"), *p.Validity.Start)
			}

			if p.Validity != nil && p.Validity.End != nil {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Valid Until:"), *p.Validity.End)
			}

			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Status:"), p.Cycle.Status)

			if p.Cycle.NextAuditDueAt != nil {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Next Audit Due:"), cmdutil.FormatTime(*p.Cycle.NextAuditDueAt))
			}

			_, _ = fmt.Fprintf(out, "%s%d\n", label.Render("Audits:"), p.Audits.TotalCount)

			_, _ = fmt.Fprintln(out)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Created:"), cmdutil.FormatTime(p.CreatedAt))
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Updated:"), cmdutil.FormatTime(p.UpdatedAt))

			return nil
		},
	}

	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
