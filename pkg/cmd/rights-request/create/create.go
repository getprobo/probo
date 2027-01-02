// Copyright (c) 2026-2027 Probo Inc <hello@probo.com>.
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

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const createMutation = `
mutation RightsRequestCreate($input: CreateRightsRequestInput!) {
  createRightsRequest(input: $input) {
    rightsRequestEdge {
      node {
        id
        requestType
        requestState
        dataSubject
      }
    }
  }
}
`

type createResponse struct {
	CreateRightsRequest struct {
		RightsRequestEdge struct {
			Node struct {
				ID           string `json:"id"`
				RequestType  string `json:"requestType"`
				RequestState string `json:"requestState"`
				DataSubject  string `json:"dataSubject"`
			} `json:"node"`
		} `json:"rightsRequestEdge"`
	} `json:"createRightsRequest"`
}

func NewCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg         string
		flagDataSubject string
		flagType        string
		flagState       string
		flagContact     string
		flagDetails     string
		flagDeadline    string
		flagActionTaken string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new rights request",
		Example: `  # Create a rights request interactively
  prb rights-request create

  # Create a rights request non-interactively
  prb rights-request create --data-subject "John Doe" --type ACCESS --state TODO`,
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

			if f.IOStreams.IsInteractive() {
				if flagDataSubject == "" {
					err := huh.NewInput().
						Title("Data subject").
						Value(&flagDataSubject).
						Run()
					if err != nil {
						return err
					}
				}

				if flagType == "" {
					err := huh.NewSelect[string]().
						Title("Request type").
						Options(huh.NewOptions(cmdutil.RightsRequestTypes()...)...).
						Value(&flagType).
						Run()
					if err != nil {
						return err
					}
				}

				if flagState == "" {
					err := huh.NewSelect[string]().
						Title("Request state").
						Options(huh.NewOptions(cmdutil.RightsRequestStates()...)...).
						Value(&flagState).
						Run()
					if err != nil {
						return err
					}
				}
			}

			if flagDataSubject == "" {
				return fmt.Errorf("data subject is required; pass --data-subject or run interactively")
			}

			if flagType == "" {
				return fmt.Errorf("request type is required; pass --type or run interactively")
			}

			if err := cmdutil.ValidateEnum("type", flagType, cmdutil.RightsRequestTypes()); err != nil {
				return err
			}

			if flagState == "" {
				return fmt.Errorf("request state is required; pass --state or run interactively")
			}

			if err := cmdutil.ValidateEnum("state", flagState, cmdutil.RightsRequestStates()); err != nil {
				return err
			}

			input := map[string]any{
				"organizationId": flagOrg,
				"requestType":    flagType,
				"requestState":   flagState,
				"dataSubject":    flagDataSubject,
			}

			if flagContact != "" {
				input["contact"] = flagContact
			}

			if flagDetails != "" {
				input["details"] = flagDetails
			}

			if flagDeadline != "" {
				input["deadline"] = flagDeadline
			}

			if flagActionTaken != "" {
				input["actionTaken"] = flagActionTaken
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

			r := resp.CreateRightsRequest.RightsRequestEdge.Node
			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Created rights request %s\n",
				r.ID,
			)

			return nil
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().StringVar(&flagDataSubject, "data-subject", "", "Data subject name (required)")
	cmd.Flags().StringVar(&flagType, "type", "", cmdutil.RightsRequestTypeFlagUsage()+" (required)")
	cmd.Flags().StringVar(&flagState, "state", "", cmdutil.RightsRequestStateFlagUsage()+" (required)")
	cmd.Flags().StringVar(&flagContact, "contact", "", "Contact information")
	cmd.Flags().StringVar(&flagDetails, "details", "", "Request details")
	cmd.Flags().StringVar(&flagDeadline, "deadline", "", "Deadline")
	cmd.Flags().StringVar(&flagActionTaken, "action-taken", "", "Action taken")

	return cmd
}
