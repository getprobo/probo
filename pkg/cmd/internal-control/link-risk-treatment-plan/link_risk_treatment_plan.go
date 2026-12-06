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

package linkrisktreatmentplan

import (
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const linkRiskTreatmentPlanMutation = `
mutation InternalControlLinkRiskTreatmentPlan($input: CreateRiskTreatmentPlanInternalControlMappingInput!) {
  createRiskTreatmentPlanInternalControlMapping(input: $input) {
    internalControlEdge {
      node { id }
    }
    riskTreatmentPlanEdge {
      node { id }
    }
  }
}
`

func NewCmdLinkRiskTreatmentPlan(f *cmdutil.Factory) *cobra.Command {
	var (
		flagInternalControlID   string
		flagRiskTreatmentPlanID string
	)

	cmd := &cobra.Command{
		Use:   "link-risk-treatment-plan",
		Short: "Link a risk treatment plan to an internal control",
		RunE: func(cmd *cobra.Command, args []string) error {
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

			_, err = client.Do(
				linkRiskTreatmentPlanMutation,
				map[string]any{
					"input": map[string]any{
						"internalControlId":   flagInternalControlID,
						"riskTreatmentPlanId": flagRiskTreatmentPlanID,
					},
				},
			)
			if err != nil {
				return err
			}

			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Linked risk treatment plan %s to internal control %s\n",
				flagRiskTreatmentPlanID,
				flagInternalControlID,
			)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagInternalControlID, "internal-control-id", "", "Internal control ID (required)")
	cmd.Flags().StringVar(&flagRiskTreatmentPlanID, "risk-treatment-plan-id", "", "Risk treatment plan ID (required)")

	_ = cmd.MarkFlagRequired("internal-control-id")
	_ = cmd.MarkFlagRequired("risk-treatment-plan-id")

	return cmd
}
