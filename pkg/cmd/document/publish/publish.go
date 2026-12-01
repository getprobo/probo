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

package publish

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const publishMutation = `
mutation DocumentPublish($input: PublishDocumentInput!) {
  publishDocument(input: $input) {
    documentVersion {
      id
      title
      major
      minor
      status
    }
    approvalQuorum {
      id
      status
    }
  }
}
`

type publishResponse struct {
	PublishDocument struct {
		DocumentVersion struct {
			ID     string `json:"id"`
			Title  string `json:"title"`
			Major  int    `json:"major"`
			Minor  int    `json:"minor"`
			Status string `json:"status"`
		} `json:"documentVersion"`
		ApprovalQuorum *struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"approvalQuorum"`
	} `json:"publishDocument"`
}

func NewCmdPublish(f *cmdutil.Factory) *cobra.Command {
	var (
		flagMinor     bool
		flagApprover  []string
		flagChangelog string
	)

	cmd := &cobra.Command{
		Use:   "publish <document-id>",
		Short: "Publish a document",
		Long: `Publish the latest draft of a document.

By default, the draft is published as a new major version. Pass --minor to
publish as a minor version.
Whether an approval is requested does not depend on the version number. When
--approver is set (one or more profile IDs), an approval is requested from
them instead of publishing immediately, for a minor or a major version.
Without --approver the draft is published immediately. The approvers become
the document's default approvers. A major publish without --approver clears
the default approvers; a minor publish without --approver keeps them.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if flagChangelog == "" {
				return fmt.Errorf("--changelog is required")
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
				"documentId": args[0],
				"minor":      flagMinor,
				"changelog":  flagChangelog,
			}

			// A major publish must choose explicitly: an empty list publishes
			// directly. A minor publish without approvers leaves it unset.
			if len(flagApprover) > 0 {
				input["approverIds"] = flagApprover
			} else if !flagMinor {
				input["approverIds"] = []string{}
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

			v := resp.PublishDocument.DocumentVersion
			if resp.PublishDocument.ApprovalQuorum != nil {
				_, _ = fmt.Fprintf(
					f.IOStreams.Out,
					"Requested approval for %s (%s v%d.%d, status %s)\n",
					v.ID,
					v.Title,
					v.Major,
					v.Minor,
					v.Status,
				)

				return nil
			}

			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Published %s (%s v%d.%d)\n",
				v.ID,
				v.Title,
				v.Major,
				v.Minor,
			)

			return nil
		},
	}

	cmd.Flags().BoolVar(&flagMinor, "minor", false, "Publish as a minor version")
	cmd.Flags().StringArrayVar(&flagApprover, "approver", nil, "Approver profile ID to request approval from (can be repeated)")
	cmd.Flags().StringVar(&flagChangelog, "changelog", "", "Changelog for this version (required)")

	return cmd
}
