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

package list

import (
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const listQuery = `
query ConnectorHealthEventList($id: ID!, $first: Int, $after: CursorKey, $orderBy: [ConnectorHealthEventOrder!]) {
  node(id: $id) {
    __typename
    ... on Connector {
      healthEvents(first: $first, after: $after, orderBy: $orderBy) {
        totalCount
        edges {
          node {
            id
            status
            failureCode
            observedAt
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

type healthEvent struct {
	ID          string  `json:"id"`
	Status      *string `json:"status"`
	FailureCode *string `json:"failureCode"`
	ObservedAt  *string `json:"observedAt"`
}

func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		flagConnector string
		flagLimit     int
		flagAfter     string
		flagOrderDir  string
		flagOutput    *string
	)

	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List health probe results for a connector",
		Aliases: []string{"ls"},
		Example: `  # List health probe results for a connector
  prb connector health list --connector <connector-id>`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			if err := cmdutil.ValidateLimit(flagLimit); err != nil {
				return err
			}

			if flagConnector == "" {
				return fmt.Errorf("connector is required; pass --connector")
			}

			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			variables := map[string]any{
				"id": flagConnector,
				"orderBy": map[string]any{
					"field":     "OBSERVED_AT",
					"direction": flagOrderDir,
				},
			}

			events, totalCount, nextCursor, err := api.Paginate(
				client,
				listQuery,
				variables,
				flagLimit,
				flagAfter,
				api.NodeConnection[healthEvent](
					"healthEvents",
					"Connector",
					fmt.Sprintf("connector %s not found", flagConnector),
				),
			)
			if err != nil {
				return err
			}

			return cmdutil.PrintList(
				f.IOStreams,
				*flagOutput,
				events,
				totalCount,
				cmdutil.ListView[healthEvent]{
					Empty:      "No health probe results found.",
					Noun:       "health probe results",
					NextCursor: nextCursor,
					Headers:    []string{"ID", "STATUS", "CODE", "OBSERVED"},
					Row: func(event healthEvent) ([]string, error) {
						code := ""
						if event.FailureCode != nil {
							code = *event.FailureCode
						}

						status := "unknown"
						if event.Status != nil {
							status = *event.Status
						}

						observedAt := "unknown"
						if event.ObservedAt != nil {
							observedAt = cmdutil.FormatTime(*event.ObservedAt)
						}

						return []string{
							event.ID,
							status,
							code,
							observedAt,
						}, nil
					},
				},
			)
		},
	}

	cmd.Flags().StringVar(&flagConnector, "connector", "", "Connector ID (required)")
	cmd.Flags().IntVarP(&flagLimit, "limit", "L", 30, "Maximum number of health probe results to list")
	cmdutil.AddAfterFlag(cmd, &flagAfter)
	cmdutil.AddOrderDirectionFlag(cmd, &flagOrderDir, "DESC")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
