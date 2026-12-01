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

import { getSchema } from "@tiptap/core";
import type { Node as PmNode } from "@tiptap/pm/model";
import { EditorState, TextSelection } from "@tiptap/pm/state";
import { describe, expect, it } from "vitest";

import { insertPageBreak } from "./PageBreakExtension";
import { richEditorCommentExtensions, richEditorExtensions } from "./RichEditor";

const schema = getSchema(richEditorExtensions);

function paragraph(text = "") {
  return schema.node("paragraph", null, text ? [schema.text(text)] : []);
}

function run(doc: PmNode, caret: number) {
  const state = EditorState.create({
    schema,
    doc,
    selection: TextSelection.create(doc, caret),
  });
  const tr = state.tr;
  const done = insertPageBreak({ state, tr, dispatch: () => {} });
  return { done, doc: tr.doc, selection: tr.selection };
}

function types(doc: PmNode) {
  const names: string[] = [];
  doc.forEach(node => names.push(node.type.name));
  return names;
}

describe("insertPageBreak", () => {
  it("replaces an empty paragraph and keeps a line after the break", () => {
    const result = run(schema.node("doc", null, [paragraph("Intro"), paragraph()]), 8);

    expect(result.done).toBe(true);
    expect(types(result.doc)).toEqual(["paragraph", "pageBreak", "paragraph"]);
    expect(result.selection.$from.parent.type.name).toBe("paragraph");
    expect(result.selection.$from.index(0)).toBe(2);
  });

  it("goes after a paragraph with text and moves the caret to the next block", () => {
    const result = run(schema.node("doc", null, [paragraph("First"), paragraph("Second")]), 2);

    expect(types(result.doc)).toEqual(["paragraph", "pageBreak", "paragraph"]);
    expect(result.selection.$from.parent.textContent).toBe("Second");
  });

  it("adds a line after a break inserted at the end", () => {
    const result = run(schema.node("doc", null, [paragraph("Only")]), 2);

    expect(types(result.doc)).toEqual(["paragraph", "pageBreak", "paragraph"]);
  });

  it("stays at the top level from inside a list", () => {
    const list = schema.node("bulletList", null, [
      schema.node("listItem", null, [paragraph("Item")]),
    ]);
    const result = run(schema.node("doc", null, [list, paragraph("After")]), 3);

    expect(types(result.doc)).toEqual(["bulletList", "pageBreak", "paragraph"]);
  });
});

describe("page break schema", () => {
  it("rejects a page break inside a blockquote", () => {
    const pageBreak = schema.node("pageBreak");
    expect(() => schema.node("blockquote", null, [pageBreak]).check()).toThrow();
  });

  it("is not part of the comment schema", () => {
    expect(getSchema(richEditorCommentExtensions).nodes.pageBreak).toBeUndefined();
  });
});
