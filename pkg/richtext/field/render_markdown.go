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

package field

import (
	"fmt"

	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/prosemirror/markdown"
)

type (
	documentFieldMarkdownRenderer    struct{}
	organizationLogoMarkdownRenderer struct{}
)

// MarkdownNodes returns the Markdown renderers for field nodes. Each writes
// its placeholder, such as {{pageNumber}}.
func MarkdownNodes() []markdown.NodeRenderer {
	return []markdown.NodeRenderer{documentFieldMarkdownRenderer{}, organizationLogoMarkdownRenderer{}}
}

func (documentFieldMarkdownRenderer) Node() prosemirror.NodeType {
	return prosemirror.NodeDocumentField
}

func (documentFieldMarkdownRenderer) Render(w *markdown.Writer, n prosemirror.Node) error {
	attrs, err := n.DocumentFieldAttrs()
	if err != nil {
		return fmt.Errorf("cannot render document field node: %w", err)
	}

	w.EnsurePrefix()
	w.WriteEscaped(Placeholder(Name(attrs.Name)))

	return nil
}

func (organizationLogoMarkdownRenderer) Node() prosemirror.NodeType {
	return prosemirror.NodeOrganizationLogo
}

func (organizationLogoMarkdownRenderer) Render(w *markdown.Writer, _ prosemirror.Node) error {
	w.EnsurePrefix()
	w.WriteEscaped("{{organizationLogo}}")

	return nil
}
