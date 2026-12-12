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
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const viewQuery = `
query AuditView($id: ID!, $first: Int, $after: CursorKey) {
  node(id: $id) {
    __typename
    ... on Audit {
      id
      name
      firm
      state
      frameworks(first: $first, after: $after) {
        totalCount
        edges {
          node {
            id
            name
          }
        }
        pageInfo {
          hasNextPage
          endCursor
        }
      }
      validity {
        start
        end
      }
      auditDates {
        start
        end
      }
      auditProgram {
        id
        name
      }
      auditProgramRole
      createdAt
      updatedAt
    }
  }
}
`

type (
	frameworkNode struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	frameworkEdge struct {
		Node frameworkNode `json:"node"`
	}

	period struct {
		Start *string `json:"start"`
		End   *string `json:"end"`
	}

	auditNode struct {
		Typename   string `json:"__typename"`
		ID         string `json:"id"`
		Name       string `json:"name"`
		Firm       string `json:"firm"`
		State      string `json:"state"`
		Frameworks struct {
			Edges []frameworkEdge `json:"edges"`
		} `json:"frameworks"`
		Validity     *period `json:"validity"`
		AuditDates   *period `json:"auditDates"`
		AuditProgram *struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"auditProgram"`
		AuditProgramRole *string `json:"auditProgramRole"`
		CreatedAt        string  `json:"createdAt"`
		UpdatedAt        string  `json:"updatedAt"`
	}
)

func NewCmdView(f *cmdutil.Factory) *cobra.Command {
	var flagOutput *string

	cmd := &cobra.Command{
		Use:   "view <id>",
		Short: "View an audit",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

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

			var viewed *auditNode

			frameworks, _, _, err := api.Paginate(
				client,
				viewQuery,
				map[string]any{"id": args[0]},
				math.MaxInt32,
				"",
				func(data json.RawMessage) (*api.Connection[frameworkNode], error) {
					var resp struct {
						Node *struct {
							auditNode

							Frameworks api.Connection[frameworkNode] `json:"frameworks"`
						} `json:"node"`
					}

					if err := json.Unmarshal(data, &resp); err != nil {
						return nil, err
					}

					if resp.Node == nil {
						return nil, fmt.Errorf("audit %s not found", args[0])
					}

					if resp.Node.Typename != "Audit" {
						return nil, fmt.Errorf("expected Audit node, got %s", resp.Node.Typename)
					}

					if viewed == nil {
						node := resp.Node.auditNode
						viewed = &node
					}

					return &resp.Node.Frameworks, nil
				},
			)
			if err != nil {
				return err
			}

			if viewed == nil {
				return fmt.Errorf("audit %s not found", args[0])
			}

			edges := make([]frameworkEdge, len(frameworks))

			for i, framework := range frameworks {
				edges[i] = frameworkEdge{Node: framework}
			}

			viewed.Frameworks.Edges = edges

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, viewed)
			}

			a := viewed
			out := f.IOStreams.Out

			bold := lipgloss.NewStyle().Bold(true)
			label := lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Width(22)

			_, _ = fmt.Fprintf(out, "%s\n\n", bold.Render(a.Name))

			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("ID:"), a.ID)
			if a.Firm != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Firm:"), a.Firm)
			}

			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("State:"), a.State)

			names := make([]string, 0, len(a.Frameworks.Edges))

			for _, edge := range a.Frameworks.Edges {
				if edge.Node.Name != "" {
					names = append(names, edge.Node.Name)
				}
			}

			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Frameworks:"), strings.Join(names, ", "))

			if a.AuditProgram != nil {
				_, _ = fmt.Fprintf(out, "%s%s (%s)\n", label.Render("Program:"), a.AuditProgram.Name, a.AuditProgram.ID)
			}

			if a.AuditProgramRole != nil {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Program Role:"), *a.AuditProgramRole)
			}

			if a.Validity != nil && a.Validity.Start != nil && *a.Validity.Start != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Valid From:"), *a.Validity.Start)
			}

			if a.Validity != nil && a.Validity.End != nil && *a.Validity.End != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Valid Until:"), *a.Validity.End)
			}

			if a.AuditDates != nil && a.AuditDates.Start != nil && *a.AuditDates.Start != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Audit Start:"), *a.AuditDates.Start)
			}

			if a.AuditDates != nil && a.AuditDates.End != nil && *a.AuditDates.End != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Audit End:"), *a.AuditDates.End)
			}

			_, _ = fmt.Fprintln(out)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Created:"), cmdutil.FormatTime(a.CreatedAt))
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Updated:"), cmdutil.FormatTime(a.UpdatedAt))

			return nil
		},
	}

	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
