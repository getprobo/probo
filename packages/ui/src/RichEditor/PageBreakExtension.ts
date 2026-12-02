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

import { type CommandProps, Node } from "@tiptap/core";
import { Document } from "@tiptap/extension-document";
import { TextSelection } from "@tiptap/pm/state";
import { ReactNodeViewRenderer } from "@tiptap/react";

import { PageBreakNodeView } from "./PageBreakNodeView";

export const pageBreakNodeName = "pageBreak";

// A page break has no group, so only this root accepts it, and only between
// top-level blocks. The Go DocumentSchema has the same rule.
export const PagedDocumentExtension = Document.extend({
  content: `(block | ${pageBreakNodeName})+`,
});

export const PageBreakExtension = Node.create({
  name: pageBreakNodeName,
  atom: true,
  selectable: true,
  draggable: true,
  automerge: () => ({ block: "page-break", structural: true }),
  parseHTML() {
    return [{ tag: "div[data-type=\"page-break\"]" }];
  },
  renderHTML() {
    return ["div", { "class": "page-break", "data-type": "page-break" }];
  },
  addNodeView() {
    return ReactNodeViewRenderer(PageBreakNodeView);
  },
});

// insertPageBreak puts a page break after the top-level block holding the
// selection, or in place of it when it is an empty paragraph, and moves the
// caret to the block that follows.
export function insertPageBreak({
  state,
  tr,
  dispatch,
}: Pick<CommandProps, "state" | "tr" | "dispatch">): boolean {
  const pageBreak = state.schema.nodes[pageBreakNodeName];
  const paragraph = state.schema.nodes.paragraph;
  if (!pageBreak || !paragraph) return false;

  const { selection } = state;
  const { $from } = selection;
  let from = selection.to;
  let to = selection.to;
  if ($from.depth > 0) {
    const block = $from.node(1);
    from = $from.after(1);
    to = from;
    if (block.type === paragraph && block.content.size === 0) {
      from = $from.before(1);
    }
  }

  if (!dispatch) return true;

  const following = tr.doc.resolve(to).nodeAfter;
  const nodes = following == null || from !== to
    ? [pageBreak.create(), paragraph.create()]
    : [pageBreak.create()];
  tr.replaceWith(from, to, nodes);
  tr.setSelection(TextSelection.near(tr.doc.resolve(from + 1)));
  tr.scrollIntoView();

  return true;
}
