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
	"go.probo.inc/probo/pkg/richtext/printhtml"
)

// The expected markup mirrors the editor's node views in
// packages/ui/src/RichEditor; @probo/document-style styles both.
func TestDocumentPrintHTML(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		block string
		want  string
	}{
		{
			name:  "image with a width",
			block: `{"type":"image","attrs":{"src":"https://example.com/a.png","alt":"Diagram","width":50}}`,
			want:  `<div class="rich-image-slot"><div><div class="rich-image-frame" style="width: 50%"><img class="rich-image rich-image-sized" src="https://example.com/a.png" alt="Diagram"></div></div></div>`,
		},
		{
			name:  "image at its natural width",
			block: `{"type":"image","attrs":{"src":"https://example.com/a.png"}}`,
			want:  `<div class="rich-image-slot"><div><div class="rich-image-frame"><img class="rich-image" style="width: auto" src="https://example.com/a.png"></div></div></div>`,
		},
		{
			name:  "file",
			block: `{"type":"file","attrs":{"fileId":"file-1","fileName":"policy.pdf","mimeType":"application/pdf","size":4911}}`,
			want:  `<span class="rich-file-name">policy.pdf</span><span class="rich-file-size">4.8 KB</span></a></div>`,
		},
		{
			name:  "mermaid diagram",
			block: `{"type":"codeBlock","attrs":{"language":"mermaid"},"content":[{"type":"text","text":"flowchart LR\n  A --> B"}]}`,
			want:  `<div class="mermaid-block"><div class="mermaid-preview mermaid">flowchart LR` + "\n" + `  A --&gt; B</div></div>`,
		},
		{
			name:  "code block",
			block: `{"type":"codeBlock","attrs":{"language":"go"},"content":[{"type":"text","text":"x := 1"}]}`,
			want:  `<pre><code class="language-go">x := 1</code></pre>`,
		},
		{
			name:  "table with a resized column",
			block: `{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableHeader","attrs":{"colwidth":[120]},"content":[{"type":"paragraph"}]},{"type":"tableCell","content":[{"type":"paragraph"}]}]}]}`,
			want:  `<div class="tableWrapper"><table style="min-width: 145px"><colgroup><col style="width: 120px"><col style="min-width: 25px"></colgroup><tbody><tr><th><p></p></th><td><p></p></td></tr></tbody></table></div>`,
		},
		{
			name:  "table with every column resized",
			block: `{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","attrs":{"colspan":2,"colwidth":[100,10]},"content":[{"type":"paragraph"}]}]}]}`,
			want:  `<div class="tableWrapper"><table style="width: 110px"><colgroup><col style="width: 100px"><col style="width: 25px"></colgroup><tbody><tr><td colspan="2"><p></p></td></tr></tbody></table></div>`,
		},
		{
			name:  "task item",
			block: `{"type":"taskList","content":[{"type":"taskItem","attrs":{"checked":true},"content":[{"type":"paragraph","content":[{"type":"text","text":"Done"}]}]}]}`,
			want:  `<ul data-type="taskList"><li data-type="taskItem" data-checked="true"><label><input type="checkbox" disabled checked><span></span></label><div><p>Done</p></div></li></ul>`,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				node, err := prosemirror.Parse(`{"type":"doc","content":[` + tt.block + `]}`)
				require.NoError(t, err)

				got, err := richtext.DocumentPrintHTML.Render(node)
				require.NoError(t, err)
				assert.Contains(t, got, tt.want)
			},
		)
	}
}

func TestDocumentHTMLKeepsPlainMarkup(t *testing.T) {
	t.Parallel()

	node, err := prosemirror.Parse(`{"type":"doc","content":[{"type":"image","attrs":{"src":"https://example.com/a.png","width":50}}]}`)
	require.NoError(t, err)

	got, err := richtext.DocumentHTML.Render(node)
	require.NoError(t, err)
	assert.Equal(t, `<img src="https://example.com/a.png" width="50%">`, got)
}

func TestFileSize(t *testing.T) {
	t.Parallel()

	// Same values as fileSize in packages/i18n/index.test.ts.
	assert.Equal(t, "4.8 KB", printhtml.FileSize(4911))
	assert.Equal(t, "20 B", printhtml.FileSize(20))
	assert.Equal(t, "1.5 MB", printhtml.FileSize(1572864))
}
