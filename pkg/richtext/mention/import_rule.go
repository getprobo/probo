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
	"encoding/json"
	"strings"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/prosemirror/markdown"
)

type importRule struct{}

// ImportRule returns a markdown import rule that rewrites @[Label](profile_id)
// and [@Label](profile_id) links targeting membership-profile GIDs into mention
// nodes. Links with formatting, a hard break, or an image within the label are
// left as links.
func ImportRule() markdown.Rule {
	return importRule{}
}

// Rewrite works on the whole document at once, because an image in a label
// splits the link across paragraphs.
func (importRule) Rewrite(n *prosemirror.Node) {
	if n.Type != prosemirror.NodeDoc {
		return
	}

	sizes := make(map[*byte]int)

	prosemirror.Walk(n, func(node *prosemirror.Node) bool {
		if link, ok := linkMark(*node); ok {
			sizes[linkKey(link)]++
		}

		return true
	})

	if len(sizes) > 0 {
		rewriteLinks(n, sizes)
	}
}

// rewriteLinks converts the links under n. sizes holds the number of text nodes
// of each link in the document.
func rewriteLinks(n *prosemirror.Node, sizes map[*byte]int) {
	if len(n.Content) == 0 {
		return
	}

	out := make([]prosemirror.Node, 0, len(n.Content))

	for i := 0; i < len(n.Content); {
		link, ok := linkMark(n.Content[i])
		if !ok {
			rewriteLinks(&n.Content[i], sizes)
			out = append(out, n.Content[i])
			i++

			continue
		}

		end := i + 1
		for end < len(n.Content) && hasLink(n.Content[end], link) {
			end++
		}

		nodes := n.Content[i:end]
		if len(nodes) == sizes[linkKey(link)] {
			out = appendLink(out, nodes, link)
		} else {
			out = append(out, nodes...)
		}

		i = end
	}

	n.Content = out
}

// appendLink appends the text nodes of one link to out, as a mention when they
// form one.
func appendLink(out []prosemirror.Node, nodes []prosemirror.Node, link prosemirror.Mark) []prosemirror.Node {
	id, ok := profileID(link)
	if !ok {
		return append(out, nodes...)
	}

	label, ok := plainLabel(nodes)
	if !ok {
		return append(out, nodes...)
	}

	if after, ok := strings.CutPrefix(label, "@"); ok {
		if mentionNode, ok := newMentionNode(id, after); ok {
			return append(out, mentionNode)
		}

		return append(out, nodes...)
	}

	if len(out) == 0 || !endsWithAt(out[len(out)-1]) {
		return append(out, nodes...)
	}

	mentionNode, ok := newMentionNode(id, label)
	if !ok {
		return append(out, nodes...)
	}

	prev := &out[len(out)-1]

	prev.Text = strings.TrimSuffix(prev.Text, "@")
	if prev.Text == "" {
		out = out[:len(out)-1]
	}

	return append(out, mentionNode)
}

func linkMark(n prosemirror.Node) (prosemirror.Mark, bool) {
	if n.Type != prosemirror.NodeText {
		return prosemirror.Mark{}, false
	}

	for _, m := range n.Marks {
		if m.Type == prosemirror.MarkLink && len(m.Attrs) > 0 {
			return m, true
		}
	}

	return prosemirror.Mark{}, false
}

func hasLink(n prosemirror.Node, link prosemirror.Mark) bool {
	m, ok := linkMark(n)

	return ok && linkKey(m) == linkKey(link)
}

// linkKey identifies the source link of a mark. The converter shares one Attrs
// slice between the text nodes of a link, so its address tells apart links with
// equal attributes.
func linkKey(link prosemirror.Mark) *byte {
	return &link.Attrs[0]
}

func profileID(link prosemirror.Mark) (gid.GID, bool) {
	attrs, err := link.LinkAttrs()
	if err != nil {
		return gid.Nil, false
	}

	id, err := gid.ParseGID(strings.TrimSpace(attrs.Href))
	if err != nil || id.EntityType() != coredata.MembershipProfileEntityType {
		return gid.Nil, false
	}

	return id, true
}

// plainLabel joins the text of a link. It reports false when the label has
// formatting of its own.
func plainLabel(nodes []prosemirror.Node) (string, bool) {
	var label strings.Builder

	for _, n := range nodes {
		// Marks are ordered outermost first, so marks after the link are
		// inside its label.
		if n.Marks[len(n.Marks)-1].Type != prosemirror.MarkLink {
			return "", false
		}

		label.WriteString(n.Text)
	}

	return label.String(), true
}

// endsWithAt reports whether n ends with an @ that is neither code nor a link.
func endsWithAt(n prosemirror.Node) bool {
	if n.Type != prosemirror.NodeText || !strings.HasSuffix(n.Text, "@") {
		return false
	}

	for _, m := range n.Marks {
		if m.Type == prosemirror.MarkCode || m.Type == prosemirror.MarkLink {
			return false
		}
	}

	return true
}

func newMentionNode(id gid.GID, rawLabel string) (prosemirror.Node, bool) {
	label := strings.TrimSpace(rawLabel)
	if label == "" || len(label) > prosemirror.MaxMentionLabelBytes {
		return prosemirror.Node{}, false
	}

	raw, err := json.Marshal(
		prosemirror.MentionAttrs{
			ID:    id.String(),
			Label: label,
		},
	)
	if err != nil {
		return prosemirror.Node{}, false
	}

	return prosemirror.Node{
		Type:  prosemirror.NodeMention,
		Attrs: raw,
	}, true
}
