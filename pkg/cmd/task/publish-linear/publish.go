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

package publishlinear

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const publishMutation = `
mutation TaskPublishLinear($input: PublishTaskToLinearInput!) {
  publishTaskToLinear(input: $input) {
    task {
      id
      externalLink {
        identifier
        url
      }
    }
  }
}
`

type publishResponse struct {
	PublishTaskToLinear struct {
		Task struct {
			ID           string `json:"id"`
			ExternalLink *struct {
				Identifier string `json:"identifier"`
				URL        string `json:"url"`
			} `json:"externalLink"`
		} `json:"task"`
	} `json:"publishTaskToLinear"`
}

func NewCmdPublishLinear(f *cmdutil.Factory) *cobra.Command {
	var (
		flagTeamID    string
		flagProjectID string
		flagNoProject bool
	)

	cmd := &cobra.Command{
		Use:   "publish-linear <id>",
		Short: "Publish a task as a new Linear issue",
		Long:  "Publish a task as a new Linear issue. The Probo task status and content are left unchanged.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if flagNoProject && flagProjectID != "" {
				return fmt.Errorf("--no-project and --project-id cannot be used together")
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

			input := map[string]any{
				"taskId": args[0],
				"teamId": flagTeamID,
			}

			if flagNoProject {
				input["projectId"] = nil
			} else if flagProjectID != "" {
				input["projectId"] = flagProjectID
			}

			data, err := client.Do(
				publishMutation,
				map[string]any{"input": input},
			)
			if err != nil {
				return err
			}

			var resp publishResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			task := resp.PublishTaskToLinear.Task
			if task.ExternalLink != nil {
				_, _ = fmt.Fprintf(
					f.IOStreams.Out,
					"%s %s\n",
					task.ExternalLink.Identifier,
					task.ExternalLink.URL,
				)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&flagTeamID, "team-id", "", "Linear team ID")
	_ = cmd.MarkFlagRequired("team-id")
	cmd.Flags().StringVar(&flagProjectID, "project-id", "", "Linear project ID of the team. Omit to use the organization's default Linear project when the team is the default team")
	cmd.Flags().BoolVar(&flagNoProject, "no-project", false, "Create the Linear issue with no project")

	return cmd
}
