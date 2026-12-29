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

package mention

import (
	"fmt"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/prosemirror/markdown"
)

type markdownRenderer struct{}

// MarkdownNode returns the Markdown renderer for mention nodes.
func MarkdownNode() markdown.NodeRenderer { return markdownRenderer{} }

func (markdownRenderer) Node() prosemirror.NodeType { return prosemirror.NodeMention }

func (markdownRenderer) Render(w *markdown.Writer, n prosemirror.Node) error {
	attrs, err := n.MentionAttrs()
	if err != nil {
		return fmt.Errorf("cannot render mention node: %w", err)
	}

	w.EnsurePrefix()

	if err := w.WriteByte('@'); err != nil {
		return fmt.Errorf("cannot write mention node: %w", err)
	}

	w.WriteEscaped(attrs.Label)

	return nil
}

// MarkdownNodes returns Markdown renderers for mention nodes.
func MarkdownNodes() []markdown.NodeRenderer {
	return []markdown.NodeRenderer{MarkdownNode()}
}

type markdownIDRenderer struct{}

// MarkdownNodeWithIDs returns a Markdown renderer that keeps the mention
// target so ParseMarkdown can restore the mention node.
func MarkdownNodeWithIDs() markdown.NodeRenderer { return markdownIDRenderer{} }

func (markdownIDRenderer) Node() prosemirror.NodeType { return prosemirror.NodeMention }

func (markdownIDRenderer) Render(w *markdown.Writer, n prosemirror.Node) error {
	attrs, err := n.MentionAttrs()
	if err != nil {
		return fmt.Errorf("cannot render mention node: %w", err)
	}

	w.EnsurePrefix()

	id, err := gid.ParseGID(attrs.ID)
	if err != nil || id.EntityType() != coredata.MembershipProfileEntityType {
		if err := w.WriteByte('@'); err != nil {
			return fmt.Errorf("cannot write mention node: %w", err)
		}

		w.WriteEscaped(attrs.Label)

		return nil
	}

	w.WriteString("@[")
	w.WriteLinkText(attrs.Label)
	w.WriteString("](")
	w.WriteString(id.String())

	if err := w.WriteByte(')'); err != nil {
		return fmt.Errorf("cannot write mention node: %w", err)
	}

	return nil
}

// MarkdownNodesWithIDs returns Markdown renderers that emit mention profile IDs.
func MarkdownNodesWithIDs() []markdown.NodeRenderer {
	return []markdown.NodeRenderer{MarkdownNodeWithIDs()}
}
