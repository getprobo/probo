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

package create

import (
	"encoding/json"
	"fmt"
	"math"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const createMutation = `
mutation AuditCreate($input: CreateAuditInput!) {
  createAudit(input: $input) {
    auditEdge {
      node {
        id
        name
        firm
        state
        validity {
          start
          end
        }
        auditDates {
          start
          end
        }
      }
    }
  }
}
`

type createResponse struct {
	CreateAudit struct {
		AuditEdge struct {
			Node struct {
				ID       string `json:"id"`
				Name     string `json:"name"`
				Firm     string `json:"firm"`
				State    string `json:"state"`
				Validity *struct {
					Start *string `json:"start"`
					End   *string `json:"end"`
				} `json:"validity"`
				AuditDates *struct {
					Start *string `json:"start"`
					End   *string `json:"end"`
				} `json:"auditDates"`
			} `json:"node"`
		} `json:"auditEdge"`
	} `json:"createAudit"`
}

func NewCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg            string
		flagFrameworks     []string
		flagName           string
		flagFirm           string
		flagState          string
		flagValidFrom      string
		flagValidUntil     string
		flagAuditStartDate string
		flagAuditEndDate   string
		flagProgram        string
		flagProgramRole    string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new audit",
		Example: `  # Create an audit interactively
  prb audit create

  # Create an audit non-interactively
  prb audit create --name "SOC 2 Type II 2026" --state IN_PROGRESS --valid-from 2026-01-01 --valid-until 2026-12-31`,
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

			flagOrg, err = cmdutil.ResolveOrganization(flagOrg, hc.Organization)
			if err != nil {
				return err
			}

			if flagProgramRole != "" && flagProgram == "" {
				return fmt.Errorf("--program-role requires --program")
			}

			if f.IOStreams.IsInteractive() {
				if flagName == "" {
					err := huh.NewInput().
						Title("Audit name").
						Value(&flagName).
						Run()
					if err != nil {
						return err
					}
				}

				if flagState == "" {
					err := huh.NewSelect[string]().
						Title("Audit state").
						Options(
							huh.NewOption("To Book", "TO_BOOK"),
							huh.NewOption("Audit Booked", "AUDIT_BOOKED"),
							huh.NewOption("Not Started", "NOT_STARTED"),
							huh.NewOption("In Progress", "IN_PROGRESS"),
							huh.NewOption("Completed", "COMPLETED"),
							huh.NewOption("Rejected", "REJECTED"),
							huh.NewOption("Outdated", "OUTDATED"),
						).
						Value(&flagState).
						Run()
					if err != nil {
						return err
					}
				}
			}

			if flagName == "" {
				return fmt.Errorf("name is required; pass --name or run interactively")
			}

			if len(flagFrameworks) == 0 && f.IOStreams.IsInteractive() {
				selected, err := promptFrameworkIDs(client, flagOrg)
				if err != nil {
					return err
				}

				flagFrameworks = selected
			}

			if len(flagFrameworks) == 0 {
				return fmt.Errorf("at least one framework is required; pass --framework")
			}

			input := map[string]any{
				"organizationId": flagOrg,
				"frameworkIds":   flagFrameworks,
				"name":           flagName,
			}

			if flagFirm != "" {
				input["firm"] = flagFirm
			}

			if flagState != "" {
				input["state"] = flagState
			}

			if flagProgram != "" {
				input["auditProgramId"] = flagProgram
			}

			if flagProgramRole != "" {
				input["auditProgramRole"] = flagProgramRole
			}

			if flagValidFrom != "" || flagValidUntil != "" {
				period := map[string]any{}
				if flagValidFrom != "" {
					period["start"] = flagValidFrom
				}

				if flagValidUntil != "" {
					period["end"] = flagValidUntil
				}

				input["validity"] = period
			}

			if flagAuditStartDate != "" || flagAuditEndDate != "" {
				period := map[string]any{}
				if flagAuditStartDate != "" {
					period["start"] = flagAuditStartDate
				}

				if flagAuditEndDate != "" {
					period["end"] = flagAuditEndDate
				}

				input["auditDates"] = period
			}

			data, err := client.Do(
				createMutation,
				map[string]any{"input": input},
			)
			if err != nil {
				return err
			}

			var resp createResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			a := resp.CreateAudit.AuditEdge.Node
			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Created audit %s (%s)\n",
				a.ID,
				a.Name,
			)

			return nil
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().StringArrayVar(&flagFrameworks, "framework", nil, "Framework ID (repeat for each framework)")
	cmd.Flags().StringVar(&flagName, "name", "", "Audit name (required)")
	cmd.Flags().StringVar(&flagFirm, "firm", "", "Audit firm")
	cmd.Flags().StringVar(&flagState, "state", "", "Audit state: TO_BOOK, AUDIT_BOOKED, NOT_STARTED, IN_PROGRESS, COMPLETED, REJECTED, OUTDATED")
	cmd.Flags().StringVar(&flagValidFrom, "valid-from", "", "Valid from date (e.g. 2026-01-01)")
	cmd.Flags().StringVar(&flagValidUntil, "valid-until", "", "Valid until date (e.g. 2026-12-31)")
	cmd.Flags().StringVar(&flagAuditStartDate, "audit-start-date", "", "Audit start date (e.g. 2026-03-01)")
	cmd.Flags().StringVar(&flagAuditEndDate, "audit-end-date", "", "Audit end date (e.g. 2026-03-15)")
	cmd.Flags().StringVar(&flagProgram, "program", "", "Audit program ID; --framework must include its framework")
	cmd.Flags().StringVar(&flagProgramRole, "program-role", "", "Role of the audit in its program cycle (e.g. \"Surveillance 1\"); requires --program")

	return cmd
}

const frameworksQuery = `
query AuditCreateFrameworks($id: ID!, $first: Int, $after: CursorKey) {
  node(id: $id) {
    __typename
    ... on Organization {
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
    }
  }
}
`

type frameworkOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func promptFrameworkIDs(client *api.Client, organizationID string) ([]string, error) {
	frameworks, _, _, err := api.Paginate(
		client,
		frameworksQuery,
		map[string]any{"id": organizationID},
		math.MaxInt32,
		"",
		func(data json.RawMessage) (*api.Connection[frameworkOption], error) {
			var resp struct {
				Node *struct {
					Typename   string                          `json:"__typename"`
					Frameworks api.Connection[frameworkOption] `json:"frameworks"`
				} `json:"node"`
			}

			if err := json.Unmarshal(data, &resp); err != nil {
				return nil, err
			}

			if resp.Node == nil || resp.Node.Typename != "Organization" {
				return nil, fmt.Errorf("organization %s not found", organizationID)
			}

			return &resp.Node.Frameworks, nil
		},
	)
	if err != nil {
		return nil, err
	}

	if len(frameworks) == 0 {
		return nil, fmt.Errorf("organization %s has no frameworks", organizationID)
	}

	options := make([]huh.Option[string], len(frameworks))

	for i, framework := range frameworks {
		label := framework.Name

		if label == "" {
			label = framework.ID
		}

		options[i] = huh.NewOption(label, framework.ID)
	}

	var selected []string

	err = huh.NewMultiSelect[string]().
		Title("Frameworks").
		Description("Select at least one framework").
		Options(options...).
		Validate(func(value []string) error {
			if len(value) == 0 {
				return fmt.Errorf("select at least one framework")
			}

			return nil
		}).
		Value(&selected).
		Run()
	if err != nil {
		return nil, err
	}

	return selected, nil
}
