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
query EvidenceView($id: ID!) {
  node(id: $id) {
    __typename
    ... on Evidence {
      id
      state
      type
      url
      description
      period {
        start
        end
      }
      validUntil
      file {
        id
        fileName
        mimeType
      }
      internalControl {
        id
      }
      task {
        id
      }
      createdAt
      updatedAt
    }
  }
}
`

type viewResponse struct {
	Node *struct {
		Typename    string  `json:"__typename"`
		ID          string  `json:"id"`
		State       string  `json:"state"`
		Type        string  `json:"type"`
		URL         string  `json:"url"`
		Description *string `json:"description"`
		Period      *struct {
			Start *string `json:"start"`
			End   *string `json:"end"`
		} `json:"period"`
		ValidUntil *string `json:"validUntil"`
		File       *struct {
			ID       string `json:"id"`
			FileName string `json:"fileName"`
			MimeType string `json:"mimeType"`
		} `json:"file"`
		InternalControl struct {
			ID string `json:"id"`
		} `json:"internalControl"`
		Task *struct {
			ID string `json:"id"`
		} `json:"task"`
		CreatedAt string `json:"createdAt"`
		UpdatedAt string `json:"updatedAt"`
	} `json:"node"`
}

func NewCmdView(f *cmdutil.Factory) *cobra.Command {
	var flagOutput *string

	cmd := &cobra.Command{
		Use:   "view <id>",
		Short: "View an evidence",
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
				return fmt.Errorf("evidence %s not found", args[0])
			}

			if resp.Node.Typename != "Evidence" {
				return fmt.Errorf("expected Evidence node, got %s", resp.Node.Typename)
			}

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, resp.Node)
			}

			n := resp.Node
			out := f.IOStreams.Out

			bold := lipgloss.NewStyle().Bold(true)
			label := lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Width(22)

			_, _ = fmt.Fprintf(out, "%s\n\n", bold.Render(n.ID))

			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Type:"), n.Type)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("State:"), n.State)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Internal control:"), n.InternalControl.ID)

			if n.File != nil {
				_, _ = fmt.Fprintf(out, "%s%s (%s)\n", label.Render("File:"), n.File.FileName, n.File.MimeType)
			}

			if n.URL != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("URL:"), n.URL)
			}

			if n.Task != nil {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Task:"), n.Task.ID)
			}

			if n.Description != nil && *n.Description != "" {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Description:"), *n.Description)
			}

			if n.Period != nil {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Period covered:"), formatPeriod(n.Period.Start, n.Period.End))
			}

			if n.ValidUntil != nil {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Valid until:"), cmdutil.FormatUTCDay(*n.ValidUntil))
			}

			_, _ = fmt.Fprintln(out)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Created:"), cmdutil.FormatTime(n.CreatedAt))
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Updated:"), cmdutil.FormatTime(n.UpdatedAt))

			return nil
		},
	}

	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}

func formatPeriod(start, end *string) string {
	switch {
	case start != nil && end != nil:
		return cmdutil.FormatUTCDay(*start) + " to " + cmdutil.FormatUTCDay(*end)
	case start != nil:
		return "from " + cmdutil.FormatUTCDay(*start)
	case end != nil:
		return "until " + cmdutil.FormatUTCDay(*end)
	default:
		return "-"
	}
}
