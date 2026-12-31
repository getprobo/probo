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

package exportcalendar

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const (
	exportCalendarMutation = `
mutation AuditProgramExportCalendar($input: ExportAuditProgramCalendarInput!) {
  exportAuditProgramCalendar(input: $input) {
    data
    filename
  }
}
`
	createCalendarFeedMutation = `
mutation AuditProgramCreateCalendarFeed($input: CreateAuditProgramCalendarFeedInput!) {
  createAuditProgramCalendarFeed(input: $input) {
    webcalUrl
  }
}
`
)

type (
	exportCalendarResponse struct {
		ExportAuditProgramCalendar struct {
			Data     string `json:"data"`
			Filename string `json:"filename"`
		} `json:"exportAuditProgramCalendar"`
	}

	createCalendarFeedResponse struct {
		CreateAuditProgramCalendarFeed struct {
			WebcalURL string `json:"webcalUrl"`
		} `json:"createAuditProgramCalendarFeed"`
	}
)

func NewCmdExportCalendar(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOutput string
		flagURL    bool
	)

	cmd := &cobra.Command{
		Use:   "export-calendar <id>",
		Short: "Export an audit program schedule as an iCalendar (.ics) file or WebCal URL",
		Example: `  # Print the .ics calendar to stdout
  prb audit-program export-calendar <id>

  # Write the .ics calendar to a file
  prb audit-program export-calendar <id> -o iso27001.ics

  # Print the live WebCal subscription URL
  prb audit-program export-calendar <id> --url`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return fmt.Errorf("cannot create GraphQL client: %w", err)
			}

			variables := map[string]any{
				"input": map[string]any{
					"auditProgramId": args[0],
				},
			}

			if flagURL {
				data, err := client.Do(createCalendarFeedMutation, variables)
				if err != nil {
					return fmt.Errorf("cannot create calendar feed: %w", err)
				}

				var resp createCalendarFeedResponse
				if err := json.Unmarshal(data, &resp); err != nil {
					return fmt.Errorf("cannot parse calendar feed response: %w", err)
				}

				if _, err := fmt.Fprintln(f.IOStreams.Out, resp.CreateAuditProgramCalendarFeed.WebcalURL); err != nil {
					return fmt.Errorf("cannot write calendar feed URL to stdout: %w", err)
				}

				return nil
			}

			data, err := client.Do(exportCalendarMutation, variables)
			if err != nil {
				return fmt.Errorf("cannot request calendar export: %w", err)
			}

			var resp exportCalendarResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse calendar export response: %w", err)
			}

			_, encoded, ok := strings.Cut(resp.ExportAuditProgramCalendar.Data, ",")
			if !ok {
				return fmt.Errorf("cannot parse calendar data URI: missing separator")
			}

			ics, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				return fmt.Errorf("cannot decode calendar data: %w", err)
			}

			if flagOutput == "" || flagOutput == cmdutil.SaveToStdout {
				if _, err := f.IOStreams.Out.Write(ics); err != nil {
					return fmt.Errorf("cannot write calendar to stdout: %w", err)
				}

				return nil
			}

			path, _, err := cmdutil.SaveFile(
				flagOutput,
				resp.ExportAuditProgramCalendar.Filename,
				bytes.NewReader(ics),
				f.IOStreams.Out,
			)
			if err != nil {
				return fmt.Errorf("cannot write calendar file: %w", err)
			}

			if _, err := fmt.Fprintf(f.IOStreams.Out, "Exported calendar to %s\n", path); err != nil {
				return fmt.Errorf("cannot write calendar export confirmation: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&flagOutput, "output", "o", "", "Write the .ics file to this path (defaults to stdout)")
	cmd.Flags().BoolVar(&flagURL, "url", false, "Print the live WebCal subscription URL instead of the .ics file")

	return cmd
}
