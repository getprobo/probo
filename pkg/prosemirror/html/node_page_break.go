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

package html

import "go.probo.inc/probo/pkg/prosemirror"

// PageBreakHTML is the markup of a page break. The editor and the Markdown
// importer read the same markup back.
const PageBreakHTML = `<div class="page-break" data-type="page-break"></div>`

type pageBreakRenderer struct{}

func PageBreak() NodeRenderer { return pageBreakRenderer{} }

func (pageBreakRenderer) Node() prosemirror.NodeType {
	return prosemirror.NodePageBreak
}

func (pageBreakRenderer) Render(w *Writer, _ prosemirror.Node) error {
	w.WriteString(PageBreakHTML)

	return nil
}
