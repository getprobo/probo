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

package richtext_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/richtext"
)

const pageBreakDocument = `{"type":"doc","content":[` +
	`{"type":"paragraph","content":[{"type":"text","text":"First"}]},` +
	`{"type":"pageBreak"},` +
	`{"type":"paragraph","content":[{"type":"text","text":"Second"}]}` +
	`]}`

func TestPageBreakSchema(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		schema  *prosemirror.Schema
		in      string
		wantErr string
	}{
		{
			name:   "top level in a document",
			schema: richtext.DocumentSchema,
			in:     pageBreakDocument,
		},
		{
			name:    "inside a blockquote",
			schema:  richtext.DocumentSchema,
			in:      `{"type":"doc","content":[{"type":"blockquote","content":[{"type":"pageBreak"}]}]}`,
			wantErr: `invalid child type "pageBreak" in blockquote (expected block)`,
		},
		{
			name:    "inside a list item",
			schema:  richtext.DocumentSchema,
			in:      `{"type":"doc","content":[{"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph"},{"type":"pageBreak"}]}]}]}`,
			wantErr: `invalid child type "pageBreak" in listItem (expected block)`,
		},
		{
			name:    "with content",
			schema:  richtext.DocumentSchema,
			in:      `{"type":"doc","content":[{"type":"pageBreak","content":[{"type":"text","text":"x"}]}]}`,
			wantErr: "pageBreak",
		},
		{
			name:    "in a comment",
			schema:  richtext.CommentSchema,
			in:      `{"type":"doc","content":[{"type":"pageBreak"}]}`,
			wantErr: `pageBreak node is not allowed in this schema`,
		},
		{
			name:    "empty document keeps its message",
			schema:  richtext.DocumentSchema,
			in:      `{"type":"doc","content":[]}`,
			wantErr: `doc must contain at least 1 block`,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				err := tt.schema.ValidateJSON(tt.in)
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

func TestPageBreakHTML(t *testing.T) {
	t.Parallel()

	node, err := prosemirror.Parse(pageBreakDocument)
	require.NoError(t, err)

	got, err := richtext.DocumentHTML.Render(node)
	require.NoError(t, err)
	assert.Equal(
		t,
		`<p>First</p><div class="page-break" data-type="page-break"></div><p>Second</p>`,
		got,
	)
}

func TestPageBreakMarkdownRoundTrip(t *testing.T) {
	t.Parallel()

	node, err := prosemirror.Parse(pageBreakDocument)
	require.NoError(t, err)

	md, err := richtext.DocumentMarkdown.Render(node)
	require.NoError(t, err)
	assert.Contains(t, md, `<div class="page-break" data-type="page-break"></div>`)

	parsed, err := richtext.ParseMarkdown(md)
	require.NoError(t, err)

	types := make([]prosemirror.NodeType, 0, len(parsed.Content))
	for _, child := range parsed.Content {
		types = append(types, child.Type)
	}

	assert.Equal(
		t,
		[]prosemirror.NodeType{
			prosemirror.NodeParagraph,
			prosemirror.NodePageBreak,
			prosemirror.NodeParagraph,
		},
		types,
	)
}

func TestHorizontalRuleMarkdownStaysARule(t *testing.T) {
	t.Parallel()

	parsed, err := richtext.ParseMarkdown("First\n\n---\n\nSecond\n")
	require.NoError(t, err)
	require.Len(t, parsed.Content, 3)
	assert.Equal(t, prosemirror.NodeHorizontalRule, parsed.Content[1].Type)
}
