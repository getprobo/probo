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

package health

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const healthQuery = `
query ConnectorHealth($id: ID!) {
  node(id: $id) {
    __typename
    ... on Connector {
      id
      name
      provider
      health {
        latestCheck {
          id
          status
          failureReason
          startedAt
          completedAt
        }
        lastHealthyAt
        lastFailedAt
        consecutiveFailures
        nextCheckAt
      }
    }
  }
}
`

type (
	healthCheck struct {
		ID            string  `json:"id"`
		Status        string  `json:"status"`
		FailureReason *string `json:"failureReason"`
		StartedAt     string  `json:"startedAt"`
		CompletedAt   *string `json:"completedAt"`
	}

	connectorHealth struct {
		LatestCheck         *healthCheck `json:"latestCheck"`
		LastHealthyAt       *string      `json:"lastHealthyAt"`
		LastFailedAt        *string      `json:"lastFailedAt"`
		ConsecutiveFailures int          `json:"consecutiveFailures"`
		NextCheckAt         string       `json:"nextCheckAt"`
	}

	healthResponse struct {
		Node *struct {
			Typename string          `json:"__typename"`
			ID       string          `json:"id"`
			Name     string          `json:"name"`
			Provider string          `json:"provider"`
			Health   connectorHealth `json:"health"`
		} `json:"node"`
	}
)

func NewCmdHealth(f *cmdutil.Factory) *cobra.Command {
	var flagOutput *string

	cmd := &cobra.Command{
		Use:     "health <connector-id>",
		Short:   "View what the scheduled checks recorded about a connector",
		Example: `  prb connector health <connector-id>`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			data, err := client.Do(healthQuery, map[string]any{"id": args[0]})
			if err != nil {
				return err
			}

			var resp healthResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			if resp.Node == nil {
				return fmt.Errorf("connector %s not found", args[0])
			}

			if resp.Node.Typename != "Connector" {
				return fmt.Errorf("expected Connector node, got %s", resp.Node.Typename)
			}

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, resp.Node.Health)
			}

			h := resp.Node.Health
			out := f.IOStreams.Out

			bold := lipgloss.NewStyle().Bold(true)
			label := lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Width(22)

			_, _ = fmt.Fprintf(out, "%s\n\n", bold.Render("Connector health"))
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Connector:"), resp.Node.ID)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Name:"), resp.Node.Name)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Provider:"), resp.Node.Provider)

			status := "Not checked yet"
			if h.LatestCheck != nil {
				status = h.LatestCheck.Status
				if h.LatestCheck.FailureReason != nil {
					status = fmt.Sprintf("%s (%s)", status, *h.LatestCheck.FailureReason)
				}
			}

			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Status:"), status)

			if h.LatestCheck != nil {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Last checked:"), cmdutil.FormatTime(h.LatestCheck.StartedAt))
			}

			if h.LastHealthyAt != nil {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Last healthy:"), cmdutil.FormatTime(*h.LastHealthyAt))
			}

			if h.LastFailedAt != nil {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Last failed:"), cmdutil.FormatTime(*h.LastFailedAt))
			}

			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Failures in a row:"), strconv.Itoa(h.ConsecutiveFailures))
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Next check:"), cmdutil.FormatTime(h.NextCheckAt))

			return nil
		},
	}

	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
