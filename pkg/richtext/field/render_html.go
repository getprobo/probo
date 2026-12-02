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
	"strconv"

	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/prosemirror/html"
)

type (
	documentFieldHTMLRenderer    struct{}
	organizationLogoHTMLRenderer struct{}
)

// HTMLNodes returns the HTML renderers for field nodes. They write the
// unresolved markup the editor parses back; values are filled in by the
// renderer of printed documents.
func HTMLNodes() []html.NodeRenderer {
	return []html.NodeRenderer{documentFieldHTMLRenderer{}, organizationLogoHTMLRenderer{}}
}

func (documentFieldHTMLRenderer) Node() prosemirror.NodeType {
	return prosemirror.NodeDocumentField
}

func (documentFieldHTMLRenderer) Render(w *html.Writer, n prosemirror.Node) error {
	attrs, err := n.DocumentFieldAttrs()
	if err != nil {
		return fmt.Errorf("cannot render document field node: %w", err)
	}

	w.WriteString(`<span class="document-field" data-type="document-field"`)
	w.WriteAttr("data-name", attrs.Name)
	w.WriteString(">")
	w.WriteEscaped(Placeholder(Name(attrs.Name)))
	w.WriteString("</span>")

	return nil
}

func (organizationLogoHTMLRenderer) Node() prosemirror.NodeType {
	return prosemirror.NodeOrganizationLogo
}

func (organizationLogoHTMLRenderer) Render(w *html.Writer, n prosemirror.Node) error {
	attrs, err := n.OrganizationLogoAttrs()
	if err != nil {
		return fmt.Errorf("cannot render organization logo node: %w", err)
	}

	w.WriteString(`<span class="organization-logo" data-type="organization-logo"`)

	if attrs.Height != nil {
		w.WriteAttr("data-height", strconv.Itoa(*attrs.Height))
	}

	w.WriteString("></span>")

	return nil
}

// Placeholder is the text an unresolved document field shows.
func Placeholder(name Name) string {
	return "{{" + string(name) + "}}"
}
