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

package linktask

import (
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const mutation = `
mutation TreatmentPlanLinkTask($input: CreateTreatmentPlanTaskMappingInput!) {
  createTreatmentPlanTaskMapping(input: $input) {
    treatmentPlanEdge {
      node { id }
    }
    taskEdge {
      node { id }
    }
  }
}
`

func NewCmdLinkTask(f *cmdutil.Factory) *cobra.Command {
	var (
		flagTreatmentPlanID string
		flagTaskID          string
		flagType            string
	)

	cmd := &cobra.Command{
		Use:     "link-task",
		Short:   "Link a task to a treatment plan",
		Example: `  prb treatment-plan link-task --treatment-plan-id <id> --task-id <id> --type CORRECTIVE_ACTION`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			_, err = client.Do(
				mutation,
				map[string]any{
					"input": map[string]any{
						"treatmentPlanId": flagTreatmentPlanID,
						"taskId":          flagTaskID,
						"type":            flagType,
					},
				},
			)
			if err != nil {
				return err
			}

			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Linked task %s to treatment plan %s\n",
				flagTaskID,
				flagTreatmentPlanID,
			)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagTreatmentPlanID, "treatment-plan-id", "", "Treatment plan ID (required)")
	cmd.Flags().StringVar(&flagTaskID, "task-id", "", "Task ID (required)")
	cmd.Flags().StringVar(&flagType, "type", "", "Task type: CORRECTIVE_ACTION or EFFECTIVENESS_CHECK (required)")

	_ = cmd.MarkFlagRequired("treatment-plan-id")
	_ = cmd.MarkFlagRequired("task-id")
	_ = cmd.MarkFlagRequired("type")

	return cmd
}
