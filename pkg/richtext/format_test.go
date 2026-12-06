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

func TestToProseMirrorJSON(t *testing.T) {
	t.Parallel()

	t.Run(
		"markdown bullet list",
		func(t *testing.T) {
			t.Parallel()

			got, err := richtext.ToProseMirrorJSON("- Rotate keys\n- Review access\n", richtext.FormatMarkdown)
			require.NoError(t, err)
			require.NoError(t, richtext.DocumentSchema.ValidateJSON(got))

			node, err := prosemirror.Parse(got)
			require.NoError(t, err)
			require.Len(t, node.Content, 1)
			assert.Equal(t, prosemirror.NodeBulletList, node.Content[0].Type)
			assert.Len(t, node.Content[0].Content, 2)
		},
	)

	t.Run(
		"markdown heading and table",
		func(t *testing.T) {
			t.Parallel()

			got, err := richtext.ToProseMirrorJSON(
				"# Access policy\n\n| Role | Review |\n| --- | --- |\n| Admin | Quarterly |\n",
				richtext.FormatMarkdown,
			)
			require.NoError(t, err)
			require.NoError(t, richtext.DocumentSchema.ValidateJSON(got))

			node, err := prosemirror.Parse(got)
			require.NoError(t, err)
			require.Len(t, node.Content, 2)
			assert.Equal(t, prosemirror.NodeHeading, node.Content[0].Type)
			assert.Equal(t, prosemirror.NodeTable, node.Content[1].Type)
		},
	)

	t.Run(
		"plain text keeps line breaks",
		func(t *testing.T) {
			t.Parallel()

			got, err := richtext.ToProseMirrorJSON("First line\n# not a heading", richtext.FormatPlainText)
			require.NoError(t, err)
			assert.Equal(
				t,
				`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"First line"}]},{"type":"paragraph","content":[{"type":"text","text":"# not a heading"}]}]}`,
				got,
			)
		},
	)

	t.Run(
		"prosemirror json is returned unchanged",
		func(t *testing.T) {
			t.Parallel()

			content := `{"type":"doc","content":[{"type":"paragraph"}]}`

			got, err := richtext.ToProseMirrorJSON(content, richtext.FormatProseMirrorJSON)
			require.NoError(t, err)
			assert.Equal(t, content, got)
		},
	)

	t.Run(
		"whitespace only content is returned unchanged",
		func(t *testing.T) {
			t.Parallel()

			for _, format := range []richtext.Format{
				richtext.FormatProseMirrorJSON,
				richtext.FormatMarkdown,
				richtext.FormatPlainText,
			} {
				got, err := richtext.ToProseMirrorJSON(" \n", format)
				require.NoError(t, err)
				assert.Equal(t, " \n", got, "format %s", format)
			}
		},
	)

	t.Run(
		"unsupported format",
		func(t *testing.T) {
			t.Parallel()

			_, err := richtext.ToProseMirrorJSON("text", richtext.Format("HTML"))
			require.Error(t, err)
			assert.Contains(t, err.Error(), `unsupported rich text format "HTML"`)
		},
	)
}
