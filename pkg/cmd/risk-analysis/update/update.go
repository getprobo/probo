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

package update

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
	"go.probo.inc/probo/pkg/coredata"
)

const updateMutation = `
mutation RiskAnalysisUpdate($input: UpdateRiskAnalysisInput!) {
  updateRiskAnalysis(input: $input) {
    riskAnalysis {
      id
      name
      description
      period {
        start
        end
      }
      matrixSize {
        rows
        cols
      }
      scoreLevels {
        level
        minScore
      }
      createdAt
      updatedAt
    }
  }
}
`

type updateResponse struct {
	UpdateRiskAnalysis struct {
		RiskAnalysis struct {
			ID          string  `json:"id"`
			Name        string  `json:"name"`
			Description *string `json:"description"`
			Period      *struct {
				Start *string `json:"start"`
				End   *string `json:"end"`
			} `json:"period"`
			MatrixSize struct {
				Rows int `json:"rows"`
				Cols int `json:"cols"`
			} `json:"matrixSize"`
			CreatedAt string `json:"createdAt"`
			UpdatedAt string `json:"updatedAt"`
		} `json:"riskAnalysis"`
	} `json:"updateRiskAnalysis"`
}

func NewCmdUpdate(f *cmdutil.Factory) *cobra.Command {
	var (
		flagName             string
		flagDescription      string
		flagPeriodStart      string
		flagPeriodEnd        string
		flagScoreLevels      string
		flagScenarioRequired bool
	)

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a risk analysis",
		Example: `  # Rename a risk analysis
  prb risk-analysis update <id> --name "Annual Risk Analysis"

  # Let risks get a treatment plan without a scenario link
  prb risk-analysis update <id> --scenario-required=false`,
		Args: cobra.ExactArgs(1),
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

			input := map[string]any{
				"id": args[0],
			}

			if cmd.Flags().Changed("name") {
				input["name"] = flagName
			}

			if cmd.Flags().Changed("description") {
				if flagDescription == "" {
					input["description"] = nil
				} else {
					description, err := cmdutil.CLIContent(flagDescription)
					if err != nil {
						return fmt.Errorf("cannot read description: %w", err)
					}

					input["description"] = description
				}
			}

			if cmd.Flags().Changed("score-levels") {
				levels, err := coredata.ParseScoreLevels(flagScoreLevels)
				if err != nil {
					return fmt.Errorf("invalid --score-levels: %w", err)
				}

				input["scoreLevels"] = graphqlScoreLevels(levels)
			}

			if cmd.Flags().Changed("period-start") || cmd.Flags().Changed("period-end") {
				period := map[string]any{}
				if cmd.Flags().Changed("period-start") {
					period["start"] = flagPeriodStart
				}

				if cmd.Flags().Changed("period-end") {
					period["end"] = flagPeriodEnd
				}

				input["period"] = period
			}

			if cmd.Flags().Changed("scenario-required") {
				input["scenarioRequired"] = flagScenarioRequired
			}

			if len(input) == 1 {
				return fmt.Errorf("at least one field must be specified for update")
			}

			data, err := client.Do(
				updateMutation,
				map[string]any{"input": input},
			)
			if err != nil {
				return err
			}

			var resp updateResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			r := resp.UpdateRiskAnalysis.RiskAnalysis
			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Updated risk analysis %s (%s)\n",
				r.ID,
				r.Name,
			)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagName, "name", "", "Risk analysis name")
	cmd.Flags().StringVar(&flagDescription, "description", "", "Risk analysis description as markdown or ProseMirror JSON. Images and links to /api/files/v1/{id} are kept")
	cmd.Flags().StringVar(&flagPeriodStart, "period-start", "", "Period start date (e.g. 2026-01-01)")
	cmd.Flags().StringVar(&flagPeriodEnd, "period-end", "", "Period end date (e.g. 2026-12-31)")
	cmd.Flags().StringVar(&flagScoreLevels, "score-levels", "", "Score levels as LEVEL=minimum, for example LOW=1,MEDIUM=6,HIGH=13")
	cmd.Flags().BoolVar(&flagScenarioRequired, "scenario-required", false, "Require a scenario link before a risk gets a treatment plan")

	return cmd
}

func graphqlScoreLevels(levels coredata.ScoreLevels) []map[string]any {
	items := make([]map[string]any, len(levels))
	for i, level := range levels {
		items[i] = map[string]any{
			"level":    string(level.Level),
			"minScore": level.MinScore,
		}
	}

	return items
}
