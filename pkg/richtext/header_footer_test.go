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

package richtext

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/prosemirror/html"
	"go.probo.inc/probo/pkg/prosemirror/markdown"
	"go.probo.inc/probo/pkg/richtext/attachment"
	"go.probo.inc/probo/pkg/richtext/field"
)

func TestHeaderFooterSchemaParity(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(filepath.Join("testdata", "header-footer-schema.json"))
	require.NoError(t, err)

	var ledger struct {
		Nodes []string `json:"nodes"`
		Marks []string `json:"marks"`
	}
	require.NoError(t, json.Unmarshal(raw, &ledger))

	gotNodes := make([]string, 0, len(HeaderFooterSchema.NodeTypes()))
	for _, nodeType := range HeaderFooterSchema.NodeTypes() {
		gotNodes = append(gotNodes, string(nodeType))
	}

	gotMarks := make([]string, 0, len(HeaderFooterSchema.MarkTypes()))
	for _, markType := range HeaderFooterSchema.MarkTypes() {
		gotMarks = append(gotMarks, string(markType))
	}

	assert.ElementsMatch(t, ledger.Nodes, gotNodes)
	assert.ElementsMatch(t, ledger.Marks, gotMarks)
}

func TestHeaderFooterSchema_ValidateJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		wantErr string
	}{
		{
			name: "fields and logo in a line",
			in:   `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"organizationLogo"},{"type":"text","text":" Page "},{"type":"documentField","attrs":{"name":"pageNumber"}}]}]}`,
		},
		{
			name: "every field name",
			in:   `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"documentField","attrs":{"name":"pageNumber"}},{"type":"documentField","attrs":{"name":"totalPages"}},{"type":"documentField","attrs":{"name":"title"}},{"type":"documentField","attrs":{"name":"version"}},{"type":"documentField","attrs":{"name":"classification"}},{"type":"documentField","attrs":{"name":"publishedAt"}}]}]}`,
		},
		{
			name:    "unknown field name",
			in:      `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"documentField","attrs":{"name":"owner"}}]}]}`,
			wantErr: `invalid name "owner"`,
		},
		{
			name:    "missing field name",
			in:      `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"documentField"}]}]}`,
			wantErr: `invalid name ""`,
		},
		{
			name:    "logo too tall",
			in:      `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"organizationLogo","attrs":{"height":500}}]}]}`,
			wantErr: "height must be between 8 and 200",
		},
		{
			name:    "heading",
			in:      `{"type":"doc","content":[{"type":"heading","attrs":{"level":1},"content":[{"type":"text","text":"Title"}]}]}`,
			wantErr: "heading node is not allowed in this schema",
		},
		{
			name:    "page break",
			in:      `{"type":"doc","content":[{"type":"pageBreak"}]}`,
			wantErr: "pageBreak node is not allowed in this schema",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				err := HeaderFooterSchema.ValidateJSON(tt.in)
				if tt.wantErr == "" {
					require.NoError(t, err)

					return
				}

				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
			},
		)
	}
}

func TestDocumentSchemaRejectsFields(t *testing.T) {
	t.Parallel()

	err := DocumentSchema.ValidateJSON(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"documentField","attrs":{"name":"title"}}]}]}`)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "documentField node is not allowed in this schema")
}

func TestHeaderFooterSchema_SanitizeStripsUnknownAttrs(t *testing.T) {
	t.Parallel()

	got, err := HeaderFooterSchema.Sanitize(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"documentField","attrs":{"name":"title","color":"red"}},{"type":"organizationLogo","attrs":{"height":40,"src":"x"}}]}]}`)
	require.NoError(t, err)
	assert.Contains(t, got, `{"type":"documentField","attrs":{"name":"title"}}`)
	assert.Contains(t, got, `{"type":"organizationLogo","attrs":{"height":40}}`)
}

func TestFieldRenderers(t *testing.T) {
	t.Parallel()

	htmlRenderer := html.NewRenderer(
		HeaderFooterSchema,
		append(html.Nodes(), append(attachment.HTMLNodes(), field.HTMLNodes()...)...),
		html.Marks(),
	)
	markdownRenderer := markdown.NewRenderer(
		HeaderFooterSchema,
		htmlRenderer,
		append(markdown.Nodes(), append(attachment.MarkdownNodes(), field.MarkdownNodes()...)...),
		markdown.Marks(),
	)

	node, err := prosemirror.Parse(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"organizationLogo","attrs":{"height":40}},{"type":"text","text":" Page "},{"type":"documentField","attrs":{"name":"pageNumber"}}]}]}`)
	require.NoError(t, err)

	gotHTML, err := htmlRenderer.Render(node)
	require.NoError(t, err)
	assert.Equal(
		t,
		`<p><span class="organization-logo" data-type="organization-logo" data-height="40"></span> Page <span class="document-field" data-type="document-field" data-name="pageNumber">{{pageNumber}}</span></p>`,
		gotHTML,
	)

	gotMarkdown, err := markdownRenderer.Render(node)
	require.NoError(t, err)
	assert.Contains(t, gotMarkdown, "{{organizationLogo}} Page {{pageNumber}}")
}
