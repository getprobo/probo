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
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const viewQuery = `
query AccessReviewSourceView($id: ID!) {
  node(id: $id) {
    __typename
    ... on AccessReviewSource {
      id
      name
      connectorId
      connectionStatus
      lastSuccessfulSyncAt
      nextSyncAt
      syncConsecutiveFailures
      latestSyncRun {
        id
        status
        grantsUpsertedCount
        error
        startedAt
        completedAt
        createdAt
      }
      createdAt
      updatedAt
      connectorAccount {
        name
      }
    }
  }
}
`

type sourceNode struct {
	Typename                string  `json:"__typename"`
	ID                      string  `json:"id"`
	Name                    string  `json:"name"`
	ConnectorID             *string `json:"connectorId"`
	ConnectionStatus        *string `json:"connectionStatus"`
	LastSuccessfulSyncAt    *string `json:"lastSuccessfulSyncAt"`
	NextSyncAt              *string `json:"nextSyncAt"`
	SyncConsecutiveFailures int     `json:"syncConsecutiveFailures"`
	LatestSyncRun           *struct {
		ID                  string  `json:"id"`
		Status              string  `json:"status"`
		GrantsUpsertedCount int     `json:"grantsUpsertedCount"`
		Error               *string `json:"error"`
		StartedAt           *string `json:"startedAt"`
		CompletedAt         *string `json:"completedAt"`
		CreatedAt           string  `json:"createdAt"`
	} `json:"latestSyncRun"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
	ConnectorAccount *struct {
		Name string `json:"name"`
	} `json:"connectorAccount"`
}

type viewResponse struct {
	Node *sourceNode `json:"node"`
}

func NewCmdView(f *cmdutil.Factory) *cobra.Command {
	var flagOutput *string

	cmd := &cobra.Command{
		Use:   "view <id>",
		Short: "View an access source",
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

			data, err := client.Do(
				viewQuery,
				map[string]any{"id": args[0]},
			)
			if err != nil {
				return err
			}

			var resp viewResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			if resp.Node == nil {
				return fmt.Errorf("access source %s not found", args[0])
			}

			if resp.Node.Typename != "AccessReviewSource" {
				return fmt.Errorf("expected AccessReviewSource node, got %s", resp.Node.Typename)
			}

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, resp.Node)
			}

			s := resp.Node
			out := f.IOStreams.Out

			bold := lipgloss.NewStyle().Bold(true)
			label := lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Width(22)

			_, _ = fmt.Fprintf(out, "%s\n\n", bold.Render("Access Source"))

			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("ID:"), s.ID)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Name:"), sourceLabel(s))

			if s.ConnectorID != nil {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Connector:"), *s.ConnectorID)
			}

			connectionStatus := "unknown"
			if s.ConnectionStatus != nil {
				connectionStatus = *s.ConnectionStatus
			}

			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Connection:"), connectionStatus)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Last successful sync:"), formatOptionalTime(s.LastSuccessfulSyncAt))
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Next sync:"), formatOptionalTime(s.NextSyncAt))
			_, _ = fmt.Fprintf(out, "%s%d\n", label.Render("Sync failures:"), s.SyncConsecutiveFailures)

			if s.LatestSyncRun != nil {
				run := s.LatestSyncRun
				_, _ = fmt.Fprintf(
					out,
					"%s%s [%s]\n",
					label.Render("Latest run:"),
					run.ID,
					run.Status,
				)
				_, _ = fmt.Fprintf(out, "%s%d\n", label.Render("Grants upserted:"), run.GrantsUpsertedCount)

				if run.Error != nil {
					_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Run error:"), *run.Error)
				}

				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Run started:"), formatOptionalTime(run.StartedAt))
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Run completed:"), formatOptionalTime(run.CompletedAt))
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Run created:"), cmdutil.FormatTime(run.CreatedAt))
			}

			_, _ = fmt.Fprintln(out)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Created:"), cmdutil.FormatTime(s.CreatedAt))
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Updated:"), cmdutil.FormatTime(s.UpdatedAt))

			return nil
		},
	}

	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}

func sourceLabel(node *sourceNode) string {
	if node.ConnectorAccount != nil {
		return node.ConnectorAccount.Name
	}

	return node.Name
}

func formatOptionalTime(value *string) string {
	if value == nil {
		return "-"
	}

	return cmdutil.FormatTime(*value)
}
