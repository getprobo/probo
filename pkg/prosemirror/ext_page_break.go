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

package prosemirror

type (
	pageBreakNode struct{}

	pagedDocNode struct{}
)

// PageBreak starts the following blocks on a new page. It belongs to no
// group, so only a PagedDoc root accepts it, and only between top-level blocks.
func PageBreak() NodeSpec {
	return pageBreakNode{}
}

func (pageBreakNode) Name() NodeType {
	return NodePageBreak
}

func (pageBreakNode) Group() Group {
	return GroupNone
}

func (pageBreakNode) Content() ContentRule {
	return ContentRule{}
}

func (pageBreakNode) Check(n *Node, _ CheckMode) error {
	return ValidateLeaf(n)
}

// PagedDoc is a document root that also accepts page breaks between its
// blocks. Use it in place of Doc in schemas for printed documents.
func PagedDoc() NodeSpec {
	return pagedDocNode{}
}

func (pagedDocNode) Name() NodeType {
	return NodeDoc
}

func (pagedDocNode) Group() Group {
	return GroupNone
}

func (pagedDocNode) Content() ContentRule {
	return ContentRule{Groups: []Group{GroupBlock}, Types: []NodeType{NodePageBreak}, Min: 1}
}

func (pagedDocNode) Check(_ *Node, _ CheckMode) error {
	return nil
}
