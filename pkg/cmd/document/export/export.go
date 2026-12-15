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

package export

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const exportMutation = `
mutation DocumentExportPDF($input: ExportDocumentPDFInput!) {
  exportDocumentPDF(input: $input) {
    data
  }
}
`

const pdfDataURLPrefix = "data:application/pdf;base64,"

type exportResponse struct {
	ExportDocumentPDF struct {
		Data string `json:"data"`
	} `json:"exportDocumentPDF"`
}

type exportedDocument struct {
	ID   string `json:"id"`
	Path string `json:"path"`
	Size int64  `json:"size"`
}

func NewCmdExport(f *cmdutil.Factory) *cobra.Command {
	var (
		flagWatermark     bool
		flagWatermarkText string
		flagOutput        *string
	)

	cmd := &cobra.Command{
		Use:   "export <document-id> [path]",
		Short: "Export a document as a PDF",
		Long: `Render a document as a PDF and save it.

The live content is exported as it stands, so a document in Draft or Pending
Approval can be exported, and a published document exports its unpublished
edits too. The file is numbered as the next major version and has no
signatures.

Pass --watermark to stamp every page. The watermark text defaults to your
email address; set it with --watermark-text.

The default path is <document-id>.pdf in the current directory. Pass a
directory to save into it, or - to write the PDF to stdout. An existing file
is never overwritten.`,
		Example: `  # Export a document into the current directory
  prb document export <document-id>

  # Export with a watermark that names the reviewer
  prb document export <document-id> --watermark --watermark-text "Reviewer copy"

  # Write the PDF to stdout
  prb document export <document-id> -`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return fmt.Errorf("cannot validate output: %w", err)
			}

			if cmd.Flags().Changed("watermark-text") && !flagWatermark {
				return fmt.Errorf("--watermark-text requires --watermark")
			}

			dest := ""
			if len(args) == 2 {
				dest = args[1]
			}

			if dest == cmdutil.SaveToStdout && *flagOutput == cmdutil.OutputJSON {
				return fmt.Errorf("cannot export document: --json writes metadata and cannot share stdout with the PDF")
			}

			fileName := args[0] + ".pdf"

			if _, err := cmdutil.ResolveSavePath(dest, fileName); err != nil {
				return fmt.Errorf("cannot export document: %w", err)
			}

			cfg, err := f.Config()
			if err != nil {
				return fmt.Errorf("cannot load config: %w", err)
			}

			host, hc, err := cfg.DefaultHost()
			if err != nil {
				return fmt.Errorf("cannot load default host: %w", err)
			}

			client := api.NewClient(
				host,
				hc.Token,
				"/api/console/v1/graphql",
				cfg.HTTPTimeoutDuration(),
				cmdutil.TokenRefreshOption(cfg, host, hc),
			)

			input := map[string]any{
				"documentId":    args[0],
				"withWatermark": flagWatermark,
			}

			if flagWatermark && cmd.Flags().Changed("watermark-text") {
				input["watermarkText"] = flagWatermarkText
			}

			data, err := client.Do(
				exportMutation,
				map[string]any{"input": input},
			)
			if err != nil {
				return err
			}

			var resp exportResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			pdf, err := decodePDFDataURL(resp.ExportDocumentPDF.Data)
			if err != nil {
				return err
			}

			path, size, err := cmdutil.SaveFile(dest, fileName, bytes.NewReader(pdf), f.IOStreams.Out)
			if err != nil {
				return fmt.Errorf("cannot export document: %w", err)
			}

			exported := exportedDocument{
				ID:   args[0],
				Path: path,
				Size: size,
			}

			if *flagOutput == cmdutil.OutputJSON {
				if err := cmdutil.PrintJSON(f.IOStreams.Out, exported); err != nil {
					return fmt.Errorf("cannot print document: %w", err)
				}

				return nil
			}

			if dest == cmdutil.SaveToStdout {
				_, _ = fmt.Fprintf(f.IOStreams.ErrOut, "Exported %s\n", args[0])

				return nil
			}

			_, _ = fmt.Fprintf(f.IOStreams.Out, "Exported %s\n", path)

			return nil
		},
	}

	cmd.Flags().BoolVar(&flagWatermark, "watermark", false, "Stamp every page with a watermark")
	cmd.Flags().StringVar(&flagWatermarkText, "watermark-text", "", "Watermark text, at most 64 bytes (defaults to your email address; requires --watermark)")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}

func decodePDFDataURL(dataURL string) ([]byte, error) {
	encoded, ok := strings.CutPrefix(dataURL, pdfDataURLPrefix)
	if !ok {
		return nil, fmt.Errorf("cannot export document: unexpected payload")
	}

	pdf, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("cannot decode document: %w", err)
	}

	return pdf, nil
}
