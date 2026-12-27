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

package viewchangeevent

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const viewQuery = `
query AccessInventoryChangeEventView($id: ID!) {
  node(id: $id) {
    __typename
    ... on AccessInventoryChangeEvent {
      id
      changeType
      principalKey
      resourceKey
      entitlementKey
      observedAt
      providerOccurredAt
      effectiveAt
      createdAt
      before {
        entitlementDisplayName
        presence
      }
      after {
        entitlementDisplayName
        presence
      }
    }
  }
}
`

type viewResponse struct {
	Node *struct {
		Typename           string  `json:"__typename"`
		ID                 string  `json:"id"`
		ChangeType         string  `json:"changeType"`
		PrincipalKey       string  `json:"principalKey"`
		ResourceKey        string  `json:"resourceKey"`
		EntitlementKey     string  `json:"entitlementKey"`
		ObservedAt         string  `json:"observedAt"`
		ProviderOccurredAt *string `json:"providerOccurredAt"`
		EffectiveAt        string  `json:"effectiveAt"`
		CreatedAt          string  `json:"createdAt"`
		Before             *struct {
			EntitlementDisplayName *string `json:"entitlementDisplayName"`
			Presence               *string `json:"presence"`
		} `json:"before"`
		After *struct {
			EntitlementDisplayName *string `json:"entitlementDisplayName"`
			Presence               *string `json:"presence"`
		} `json:"after"`
	} `json:"node"`
}

func NewCmdViewChangeEvent(f *cmdutil.Factory) *cobra.Command {
	var flagOutput *string

	cmd := &cobra.Command{
		Use:   "view-change-event <id>",
		Short: "View a live access inventory change event",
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

			data, err := client.Do(viewQuery, map[string]any{"id": args[0]})
			if err != nil {
				return err
			}

			var result viewResponse
			if err := json.Unmarshal(data, &result); err != nil {
				return fmt.Errorf("cannot decode response: %w", err)
			}

			if result.Node == nil {
				return fmt.Errorf("access inventory change event %s not found", args[0])
			}

			if result.Node.Typename != "AccessInventoryChangeEvent" {
				return fmt.Errorf("expected AccessInventoryChangeEvent node, got %s", result.Node.Typename)
			}

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, result.Node)
			}

			out := f.IOStreams.Out
			_, _ = fmt.Fprintf(out, "ID: %s\n", result.Node.ID)
			_, _ = fmt.Fprintf(out, "Change: %s\n", result.Node.ChangeType)
			_, _ = fmt.Fprintf(out, "Principal: %s\n", result.Node.PrincipalKey)
			_, _ = fmt.Fprintf(out, "Resource: %s\n", result.Node.ResourceKey)
			_, _ = fmt.Fprintf(out, "Entitlement: %s\n", result.Node.EntitlementKey)
			_, _ = fmt.Fprintf(out, "Effective at: %s\n", cmdutil.FormatTime(result.Node.EffectiveAt))

			return nil
		},
	}

	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
