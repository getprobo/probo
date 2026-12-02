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

package docgen

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	documentstyle "go.probo.inc/probo/packages/document-style"
	"go.probo.inc/probo/pkg/html2pdf"
)

func textNode(s string) string {
	encoded, _ := json.Marshal(s)

	return `{"type":"text","text":` + string(encoded) + `}`
}

func paragraphNode(s string) string {
	return `{"type":"paragraph","content":[` + textNode(s) + `]}`
}

// paginatedDocument has a long list, a table longer than a page and a page
// break, so pages start inside the list, inside the table and after the break.
func paginatedDocument() json.RawMessage {
	const sentence = "Access to production systems is granted on a need-to-know basis and reviewed every quarter by the security team."

	blocks := []string{`{"type":"heading","attrs":{"level":1},"content":[` + textNode("Access control") + `]}`}
	for range 6 {
		blocks = append(blocks, paragraphNode(sentence))
	}

	items := make([]string, 0, 15)
	for i := range 15 {
		items = append(items, `{"type":"listItem","content":[`+paragraphNode(fmt.Sprintf("Rule %d: %s", i+1, sentence))+`]}`)
	}

	blocks = append(blocks, `{"type":"bulletList","content":[`+strings.Join(items, ",")+`]}`)

	rows := make([]string, 0, 45)
	for i := range 45 {
		rows = append(rows, `{"type":"tableRow","content":[{"type":"tableCell","content":[`+paragraphNode(fmt.Sprintf("Control %d", i+1))+`]},{"type":"tableCell","content":[`+paragraphNode("Security team")+`]}]}`)
	}

	blocks = append(
		blocks,
		`{"type":"table","content":[`+strings.Join(rows, ",")+`]}`,
		`{"type":"pageBreak"}`,
		paragraphNode(sentence),
	)

	return json.RawMessage(`{"type":"doc","content":[` + strings.Join(blocks, ",") + `]}`)
}

func TestPageGeometryIsA4(t *testing.T) {
	t.Parallel()

	// RenderDocumentPDF prints on html2pdf.PageFormatA4.
	assert.Equal(
		t,
		documentstyle.Geometry{PageWidthMm: 210, PageHeightMm: 297, MarginMm: 25},
		documentstyle.PageGeometry,
	)
}

func TestRenderHTML_DocumentStyle(t *testing.T) {
	t.Parallel()

	t.Run(
		"content uses the document density",
		func(t *testing.T) {
			t.Parallel()

			result, err := RenderHTML(DocumentData{Content: json.RawMessage(`{"type":"doc","content":[` + paragraphNode("Body") + `]}`)})
			require.NoError(t, err)

			html := string(result)
			assert.Contains(t, html, `<div class="prb-richtext" data-density="document">`)
			assert.Contains(t, html, ".prb-richtext[data-density=\"document\"]")
			assert.Contains(t, html, "export function paginateDocument")
			assert.Contains(t, html, "--page-width: 210mm;")
		},
	)

	t.Run(
		"landscape swaps the page width",
		func(t *testing.T) {
			t.Parallel()

			result, err := RenderHTML(DocumentData{Landscape: true})
			require.NoError(t, err)
			assert.Contains(t, string(result), "--page-width: 297mm;")
		},
	)

	t.Run(
		"loads Mermaid only for diagrams",
		func(t *testing.T) {
			t.Parallel()

			if documentstyle.MermaidJS == "" {
				t.Skip("@probo/document-style assets are not built")
			}

			mermaidMarker := documentstyle.MermaidJS[:64]

			plain, err := RenderHTML(DocumentData{Content: json.RawMessage(`{"type":"doc","content":[` + paragraphNode("Body") + `]}`)})
			require.NoError(t, err)
			assert.NotContains(t, string(plain), mermaidMarker)

			diagram, err := RenderHTML(
				DocumentData{
					Content: json.RawMessage(`{"type":"doc","content":[{"type":"codeBlock","attrs":{"language":"mermaid"},"content":[` + textNode("flowchart LR\n  A --> B") + `]}]}`),
				},
			)
			require.NoError(t, err)
			assert.Contains(t, string(diagram), mermaidMarker)
			assert.Contains(t, string(diagram), `<div class="mermaid-block"><div class="mermaid-preview mermaid">`)
		},
	)
}

// TestRenderDocumentPDF_PrintsTheComputedPages checks that Chrome starts
// pages only where the shared page break algorithm does.
func TestRenderDocumentPDF_PrintsTheComputedPages(t *testing.T) {
	t.Parallel()

	chromeAddr := os.Getenv("CHROME_WS_URL")
	if chromeAddr == "" {
		t.Skip("Skipping test: CHROME_WS_URL environment variable not set")
	}

	tests := []struct {
		name string
		data DocumentData
	}{
		{
			name: "portrait",
			data: DocumentData{Title: "Access control", Content: paginatedDocument()},
		},
		{
			name: "taller header",
			data: DocumentData{
				Title:          "Access control",
				Content:        paginatedDocument(),
				Major:          2,
				Classification: ClassificationInternal,
				Approvers:      []string{"Jane Doe", "John Roe"},
			},
		},
		{
			name: "landscape",
			data: DocumentData{Title: "Access control", Content: paginatedDocument(), Landscape: true},
		},
		{
			name: "headings",
			data: DocumentData{Title: "Sections", Content: headingsDocument()},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
				defer cancel()

				pdf, err := RenderDocumentPDF(ctx, html2pdf.NewConverter(chromeAddr), tt.data)
				require.NoError(t, err)

				printed, err := api.PageCount(ctx, bytes.NewReader(pdf), nil)
				require.NoError(t, err)

				htmlContent, err := RenderHTML(tt.data)
				require.NoError(t, err)

				computed := computedPageCount(ctx, t, chromeAddr, string(htmlContent))

				assert.Greater(t, computed, 2)
				assert.Equal(t, computed, printed)
			},
		)
	}
}

// headingsDocument alternates headings and short paragraphs, so pages start
// on blocks with large top margins.
func headingsDocument() json.RawMessage {
	blocks := make([]string, 0, 80)
	for i := range 40 {
		blocks = append(
			blocks,
			fmt.Sprintf(`{"type":"heading","attrs":{"level":%d},"content":[%s]}`, 1+i%3, textNode(fmt.Sprintf("Section %d", i+1))),
			paragraphNode("A short paragraph under the heading."),
		)
	}

	return json.RawMessage(`{"type":"doc","content":[` + strings.Join(blocks, ",") + `]}`)
}

func computedPageCount(ctx context.Context, t *testing.T, chromeAddr string, htmlContent string) int {
	t.Helper()

	if !strings.HasPrefix(chromeAddr, "ws://") {
		chromeAddr = "ws://" + chromeAddr
	}

	allocCtx, cancelAlloc := remote.NewAllocator(ctx, chromeAddr)
	defer cancelAlloc()

	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()

	var pages int

	err := chromedp.Do(
		browserCtx,
		chromedp.Navigate("about:blank"),
		chromedp.Func(
			func(ctx context.Context, target *chromedp.Target) error {
				frameTree, err := cdp.Call(ctx, target, page.GetFrameTree, cdp.Empty{})
				if err != nil {
					return err
				}

				_, err = cdp.Call(
					ctx,
					target,
					page.SetDocumentContent,
					page.SetDocumentContentParams{
						FrameID: frameTree.FrameTree.Frame.ID,
						HTML:    htmlContent,
					},
				)

				return err
			},
		),
		chromedp.WaitReady("body"),
		chromedp.Func(
			func(ctx context.Context, target *chromedp.Target) error {
				for {
					ready, err := chromedp.Evaluate[bool]("window.__documentReady === true")(ctx, target)
					if err == nil && ready {
						break
					}

					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(100 * time.Millisecond):
					}
				}

				var err error
				pages, err = chromedp.Evaluate[int]("window.__pageCount")(ctx, target)

				return err
			},
		),
	)
	require.NoError(t, err)

	return pages
}
