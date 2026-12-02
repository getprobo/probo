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

import { Buffer } from "node:buffer";
import { existsSync, readFileSync, writeFileSync } from "node:fs";
import process from "node:process";
import { fileURLToPath } from "node:url";
import { gunzipSync, gzipSync } from "node:zlib";

import * as Automerge from "@automerge/automerge";
import {
  type DocHandle,
  pmDocFromSpans,
  pmNodeToSpans,
} from "@automerge/prosemirror";
import { getSchema } from "@tiptap/core";
import {
  Fragment,
  type Schema,
} from "@tiptap/pm/model";
import { EditorState } from "@tiptap/pm/state";
import { describe, expect, it } from "vitest";

import { createAutomergeSyncPlugin } from "./AutomergeSyncPlugin";
import {
  createRichEditorAutomergeDocument,
  createSchemaAdapter,
  explicitBlockIdentityPlugin,
  markAutomergeStructuralBlocks,
  type RichEditorAutomergeDocument,
} from "./collaboration";
import { generatedPropertyCorpus } from "./prosemirrorPropertyCorpus";
import { richEditorCollaborationExtensions } from "./RichEditor";

// FTR: The Go renderer in pkg/automerge/prosemirror is a second implementation of the
// span -> ProseMirror-document conversion performed by @automerge/prosemirror's
// pmDocFromSpans. This file is the oracle: for a corpus of realistic documents it
// records the Automerge document bytes together with the canonical ProseMirror
// JSON the official library produces, so the Go differential test can assert byte
// parity against upstream. Run with GEN_PROSEMIRROR_PARITY=1 to (re)write the
// fixture; otherwise the test guards the committed fixture against frontend drift.

type CorpusEntry = { name: string; doc: unknown };

type EditScenario = {
  name: string;
  build: () => Automerge.Doc<RichEditorAutomergeDocument>;
};

type FixtureEntry = {
  name: string;
  document: string;
  expected: unknown;
  spans: unknown;
};

const fixturePath = fileURLToPath(
  new URL(
    "../../../../pkg/automerge/prosemirror/testdata/upstream-render.json.gz",
    import.meta.url,
  ),
);

function tableCell(text: string): unknown {
  return {
    type: "tableCell",
    attrs: { colspan: 1, rowspan: 1, colwidth: null },
    content: [{ type: "paragraph", content: [{ type: "text", text }] }],
  };
}

function tableHeader(text: string): unknown {
  return {
    type: "tableHeader",
    attrs: { colspan: 1, rowspan: 1, colwidth: null },
    content: [{ type: "paragraph", content: [{ type: "text", text }] }],
  };
}

const curatedCorpus: CorpusEntry[] = [
  {
    name: "empty-document",
    doc: { type: "doc", content: [{ type: "paragraph" }] },
  },
  {
    name: "paragraph-plain",
    doc: {
      type: "doc",
      content: [{ type: "paragraph", content: [{ type: "text", text: "Hello world" }] }],
    },
  },
  {
    name: "heading-with-marks",
    doc: {
      type: "doc",
      content: [
        {
          type: "heading",
          attrs: { level: 2 },
          content: [{ type: "text", text: "Policy", marks: [{ type: "bold" }] }],
        },
      ],
    },
  },
  {
    name: "adjacent-mark-runs",
    doc: {
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            { type: "text", text: "A", marks: [{ type: "bold" }, { type: "italic" }] },
            { type: "text", text: "B", marks: [{ type: "italic" }] },
            { type: "text", text: "C" },
          ],
        },
      ],
    },
  },
  {
    name: "all-inline-marks",
    doc: {
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            { type: "text", text: "b", marks: [{ type: "bold" }] },
            { type: "text", text: "i", marks: [{ type: "italic" }] },
            { type: "text", text: "s", marks: [{ type: "strike" }] },
            { type: "text", text: "u", marks: [{ type: "underline" }] },
            { type: "text", text: "c", marks: [{ type: "code" }] },
          ],
        },
      ],
    },
  },
  {
    name: "stacked-marks",
    doc: {
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            {
              type: "text",
              text: "stack",
              marks: [
                { type: "underline" },
                { type: "strike" },
                { type: "italic" },
                { type: "bold" },
                { type: "code" },
              ],
            },
          ],
        },
      ],
    },
  },
  {
    name: "link-with-bold",
    doc: {
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            {
              type: "text",
              text: "site",
              marks: [
                { type: "link", attrs: { href: "https://example.com", title: null } },
                { type: "bold" },
              ],
            },
          ],
        },
      ],
    },
  },
  {
    name: "link-mark",
    doc: {
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            { type: "text", text: "Read " },
            {
              type: "text",
              text: "more",
              marks: [{ type: "link", attrs: { href: "https://example.com", title: "Example" } }],
            },
          ],
        },
      ],
    },
  },
  {
    name: "blockquote",
    doc: {
      type: "doc",
      content: [
        { type: "blockquote", content: [{ type: "paragraph", content: [{ type: "text", text: "Quoted" }] }] },
        { type: "paragraph", content: [{ type: "text", text: "After" }] },
      ],
    },
  },
  {
    name: "code-block-language",
    doc: {
      type: "doc",
      content: [
        { type: "codeBlock", attrs: { language: "mermaid" }, content: [{ type: "text", text: "graph TD; A-->B" }] },
      ],
    },
  },
  {
    name: "code-block-no-language",
    doc: {
      type: "doc",
      content: [
        { type: "codeBlock", attrs: { language: null }, content: [{ type: "text", text: "plain" }] },
      ],
    },
  },
  {
    name: "image-and-file",
    doc: {
      type: "doc",
      content: [
        { type: "paragraph", content: [{ type: "text", text: "Before" }] },
        {
          type: "image",
          attrs: { alt: "diagram", fileId: "file-1", width: 50 },
        },
        {
          type: "file",
          attrs: {
            fileId: "file-2",
            fileName: "report.pdf",
            mimeType: "application/pdf",
            size: 12,
          },
        },
        { type: "paragraph", content: [{ type: "text", text: "After" }] },
      ],
    },
  },
  {
    name: "image-inside-blockquote",
    doc: {
      type: "doc",
      content: [
        {
          type: "blockquote",
          content: [
            { type: "paragraph", content: [{ type: "text", text: "Note" }] },
            { type: "image", attrs: { alt: "sketch", fileId: "file-3" } },
          ],
        },
      ],
    },
  },
  {
    name: "horizontal-rule-between-paragraphs",
    doc: {
      type: "doc",
      content: [
        { type: "paragraph", content: [{ type: "text", text: "Above" }] },
        { type: "horizontalRule" },
        { type: "paragraph", content: [{ type: "text", text: "Below" }] },
      ],
    },
  },
  {
    name: "hard-break-inside-paragraph",
    doc: {
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            { type: "text", text: "A" },
            { type: "hardBreak" },
            { type: "text", text: "B" },
          ],
        },
      ],
    },
  },
  {
    name: "bullet-list-consecutive-items",
    doc: {
      type: "doc",
      content: [
        {
          type: "bulletList",
          content: [
            { type: "listItem", content: [{ type: "paragraph", content: [{ type: "text", text: "One" }] }] },
            { type: "listItem", content: [{ type: "paragraph", content: [{ type: "text", text: "Two" }] }] },
          ],
        },
      ],
    },
  },
  {
    name: "ordered-list",
    doc: {
      type: "doc",
      content: [
        {
          type: "orderedList",
          content: [
            { type: "listItem", content: [{ type: "paragraph", content: [{ type: "text", text: "First" }] }] },
            { type: "listItem", content: [{ type: "paragraph", content: [{ type: "text", text: "Second" }] }] },
          ],
        },
      ],
    },
  },
  {
    name: "nested-bullet-list",
    doc: {
      type: "doc",
      content: [
        {
          type: "bulletList",
          content: [
            {
              type: "listItem",
              content: [
                { type: "paragraph", content: [{ type: "text", text: "Outer" }] },
                {
                  type: "bulletList",
                  content: [
                    { type: "listItem", content: [{ type: "paragraph", content: [{ type: "text", text: "Inner" }] }] },
                  ],
                },
              ],
            },
          ],
        },
      ],
    },
  },
  {
    name: "table-header-and-cells",
    doc: {
      type: "doc",
      content: [
        {
          type: "table",
          content: [
            { type: "tableRow", content: [tableHeader("H1"), tableHeader("H2")] },
            { type: "tableRow", content: [tableCell("A"), tableCell("B")] },
          ],
        },
      ],
    },
  },
  {
    name: "mixed-document",
    doc: {
      type: "doc",
      content: [
        { type: "heading", attrs: { level: 1 }, content: [{ type: "text", text: "Title" }] },
        { type: "paragraph", content: [{ type: "text", text: "Intro" }] },
        {
          type: "bulletList",
          content: [
            { type: "listItem", content: [{ type: "paragraph", content: [{ type: "text", text: "Item", marks: [{ type: "bold" }] }] }] },
          ],
        },
        { type: "horizontalRule" },
        { type: "codeBlock", attrs: { language: null }, content: [{ type: "text", text: "code()" }] },
      ],
    },
  },
];

const corpus: CorpusEntry[] = [
  ...curatedCorpus,
  ...generatedPropertyCorpus(),
];

// FTR: runEditor drives an Automerge document through the real collaboration sync
// plugin, exactly as the editor does, so the resulting spans reflect arrangements
// that only arise from editing rather than from loading a clean document.
function runEditor(
  initialDoc: unknown,
  edit: (context: { state: EditorState; schema: Schema }) => EditorState,
): Automerge.Doc<RichEditorAutomergeDocument> {
  const document = createRichEditorAutomergeDocument(
    JSON.stringify(initialDoc),
    richEditorCollaborationExtensions,
  );

  return editDocument(document, edit);
}

function editDocument(
  initialDocument: Automerge.Doc<RichEditorAutomergeDocument>,
  edit: (context: { state: EditorState; schema: Schema }) => EditorState,
): Automerge.Doc<RichEditorAutomergeDocument> {
  let document = initialDocument;
  const handle: DocHandle<RichEditorAutomergeDocument> = {
    doc: () => document,
    change: (change) => {
      document = Automerge.change(document, change);
    },
    on: () => {},
    off: () => {},
  };
  const schema = getSchema(richEditorCollaborationExtensions);
  const adapter = createSchemaAdapter(richEditorCollaborationExtensions, schema);
  const initialAdapter = createSchemaAdapter(richEditorCollaborationExtensions);
  const pmDocument = schema.nodeFromJSON(
    pmDocFromSpans(initialAdapter, Automerge.spans(document, ["body"])).toJSON(),
  );
  const state = EditorState.create({
    schema,
    doc: pmDocument,
    plugins: [
      explicitBlockIdentityPlugin(),
      createAutomergeSyncPlugin(adapter, handle, ["body"]),
    ],
  });

  const finalState = edit({ state, schema });
  const syncedDocument = pmDocFromSpans(
    adapter,
    Automerge.spans(document, ["body"]),
  );
  expect(canonical(syncedDocument.toJSON() as never)).toEqual(
    canonical(finalState.doc.toJSON() as never),
  );

  return document;
}

function concurrentEdit(
  initialDoc: unknown,
  leftEdit: (context: { state: EditorState; schema: Schema }) => EditorState,
  rightEdit: (context: { state: EditorState; schema: Schema }) => EditorState,
): Automerge.Doc<RichEditorAutomergeDocument> {
  const base = createRichEditorAutomergeDocument(
    JSON.stringify(initialDoc),
    richEditorCollaborationExtensions,
  );
  const left = editDocument(
    Automerge.clone(base, { actor: "10000000000000000000000000000000" }),
    leftEdit,
  );
  const right = editDocument(
    Automerge.clone(base, { actor: "20000000000000000000000000000000" }),
    rightEdit,
  );

  return Automerge.merge(left, right);
}

function findTextPosition(state: EditorState, text: string): number {
  let position: number | undefined;
  state.doc.descendants((node, at) => {
    if (node.isText && node.text === text) {
      position = at;
      return false;
    }

    return true;
  });
  if (position === undefined) throw new Error(`missing text ${text}`);

  return position;
}

const editScenarios: EditScenario[] = [
  {
    name: "edit-divider-inserted-then-typed",
    build: () =>
      runEditor(
        {
          type: "doc",
          content: [{ type: "paragraph", content: [{ type: "text", text: "Before" }] }],
        },
        ({ state, schema }) => {
          const divider = schema.nodes.horizontalRule.create();
          const paragraph = schema.nodes.paragraph.create();
          let next = state.applyTransaction(
            state.tr.insert(
              state.doc.content.size,
              Fragment.fromArray([divider, paragraph]),
            ),
          ).state;
          const lastParagraphPosition = next.doc.content.size - paragraph.nodeSize;
          next = next.applyTransaction(
            next.tr.insertText("After", lastParagraphPosition + 1),
          ).state;

          return next;
        },
      ),
  },
  {
    name: "edit-two-dividers-then-typed",
    build: () =>
      runEditor(
        {
          type: "doc",
          content: [{ type: "paragraph", content: [{ type: "text", text: "Top" }] }],
        },
        ({ state, schema }) => {
          const divider = schema.nodes.horizontalRule.create();
          const paragraph = schema.nodes.paragraph.create();
          let next = state.applyTransaction(
            state.tr.insert(
              state.doc.content.size,
              Fragment.fromArray([divider, paragraph, divider.copy(), paragraph.copy()]),
            ),
          ).state;
          const lastParagraphPosition = next.doc.content.size - paragraph.nodeSize;
          next = next.applyTransaction(
            next.tr.insertText("Bottom", lastParagraphPosition + 1),
          ).state;

          return next;
        },
      ),
  },
  {
    name: "edit-table-cell-typed",
    build: () =>
      runEditor(tableDocument(), ({ state }) =>
        state.applyTransaction(
          state.tr.insertText("X", findTextPosition(state, "A") + 1),
        ).state,
      ),
  },
  {
    name: "edit-bold-toggle-with-unmarked-middle",
    build: () =>
      runEditor(
        {
          type: "doc",
          content: [{
            type: "paragraph",
            content: [{ type: "text", text: "Alpha Beta" }],
          }],
        },
        ({ state, schema }) => {
          const position = findTextPosition(state, "Alpha Beta");
          const bold = schema.marks.bold.create();
          let next = state.applyTransaction(
            state.tr.addMark(position, position + 10, bold),
          ).state;
          next = next.applyTransaction(
            next.tr.removeMark(position + 2, position + 7, schema.marks.bold),
          ).state;
          next = next.applyTransaction(
            next.tr.insertText("X", position + 7),
          ).state;

          return next;
        },
      ),
  },
  {
    name: "edit-overlapping-link-and-italic",
    build: () =>
      runEditor(
        {
          type: "doc",
          content: [{
            type: "paragraph",
            content: [{ type: "text", text: "Link target" }],
          }],
        },
        ({ state, schema }) => {
          const position = findTextPosition(state, "Link target");
          const link = schema.marks.link.create({
            href: "https://example.com/target",
            title: "Target",
          });
          const italic = schema.marks.italic.create();
          let next = state.applyTransaction(
            state.tr.addMark(position, position + 11, link),
          ).state;
          next = next.applyTransaction(
            next.tr.addMark(position + 5, position + 11, italic),
          ).state;
          next = next.applyTransaction(
            next.tr.removeMark(position + 8, position + 11, schema.marks.link),
          ).state;

          return next;
        },
      ),
  },
  {
    name: "edit-mark-over-emoji",
    build: () =>
      runEditor(
        {
          type: "doc",
          content: [{
            type: "paragraph",
            content: [{ type: "text", text: "A😀BC" }],
          }],
        },
        ({ state, schema }) => {
          const position = findTextPosition(state, "A😀BC");
          const underline = schema.marks.underline.create();
          let next = state.applyTransaction(
            state.tr.addMark(position + 1, position + 3, underline),
          ).state;
          next = next.applyTransaction(
            next.tr.insertText("🙂", position + 3),
          ).state;

          return next;
        },
      ),
  },
  {
    name: "concurrent-overlapping-marks",
    build: () =>
      concurrentEdit(
        {
          type: "doc",
          content: [{
            type: "paragraph",
            content: [{ type: "text", text: "Concurrent" }],
          }],
        },
        ({ state, schema }) => {
          const position = findTextPosition(state, "Concurrent");

          return state.applyTransaction(
            state.tr.addMark(
              position,
              position + 6,
              schema.marks.bold.create(),
            ),
          ).state;
        },
        ({ state, schema }) => {
          const position = findTextPosition(state, "Concurrent");

          return state.applyTransaction(
            state.tr.addMark(
              position + 3,
              position + 10,
              schema.marks.italic.create(),
            ),
          ).state;
        },
      ),
  },
  {
    name: "concurrent-divider-and-marked-text",
    build: () =>
      concurrentEdit(
        {
          type: "doc",
          content: [
            { type: "paragraph", content: [{ type: "text", text: "Above" }] },
            { type: "paragraph", content: [{ type: "text", text: "Below" }] },
          ],
        },
        ({ state, schema }) => {
          const divider = schema.nodes.horizontalRule.create();

          return state.applyTransaction(
            state.tr.insert(state.doc.child(0).nodeSize, divider),
          ).state;
        },
        ({ state, schema }) => {
          const position = findTextPosition(state, "Below");

          return state.applyTransaction(
            state.tr.addMark(
              position,
              position + 5,
              schema.marks.underline.create(),
            ),
          ).state;
        },
      ),
  },
  {
    name: "concurrent-table-row-insertions",
    build: () =>
      concurrentEdit(
        tableDocument(),
        ({ state, schema }) =>
          insertTableRow(state, schema, "Left"),
        ({ state, schema }) =>
          insertTableRow(state, schema, "Right"),
      ),
  },
];

function insertTableRow(
  state: EditorState,
  schema: Schema,
  text: string,
): EditorState {
  const paragraph = schema.nodes.paragraph.create(
    null,
    schema.text(text),
  );
  const cell = schema.nodes.tableCell.create(
    {
      isAmgBlock: true,
      colspan: 1,
      rowspan: 1,
      colwidth: null,
    },
    paragraph,
  );
  const row = schema.nodes.tableRow.create(
    { isAmgBlock: true },
    [cell],
  );
  const table = state.doc.firstChild;
  if (!table) throw new Error("expected table");

  return state.applyTransaction(
    state.tr.insert(table.nodeSize - 1, row),
  ).state;
}

function tableDocument(): unknown {
  return {
    type: "doc",
    content: [
      {
        type: "table",
        content: [
          { type: "tableRow", content: [tableCell("A"), tableCell("B")] },
          { type: "tableRow", content: [tableCell("C"), tableCell("D")] },
        ],
      },
    ],
  };
}

function attachmentAttrs(
  source: Record<string, unknown>,
  strings: string[],
  numbers: string[],
): Record<string, unknown> | undefined {
  const attrs: Record<string, unknown> = {};
  for (const key of strings) {
    const value = source[key];
    if (typeof value === "string" && value.trim() !== "") {
      attrs[key] = value;
    }
  }
  for (const key of numbers) {
    const value = source[key];
    if (typeof value !== "number" || !Number.isFinite(value)) continue;
    if (key === "width" && (value <= 0 || value > 100)) continue;
    if (key === "size" && value < 0) continue;
    attrs[key] = value;
  }

  return Object.keys(attrs).length > 0 ? attrs : undefined;
}

function canonicalAttrs(
  type: string,
  attrs: Record<string, unknown> | undefined,
): Record<string, unknown> | undefined {
  const source = attrs ?? {};
  switch (type) {
    case "image":
      return attachmentAttrs(source, ["fileId", "src", "alt", "title"], ["width"]);
    case "file":
      return attachmentAttrs(source, ["fileId", "fileName", "mimeType"], ["size"]);
    case "heading":
      return { level: source.level };
    case "codeBlock":
      return { language: source.language ?? null };
    case "tableCell":
    case "tableHeader":
      return {
        colspan: source.colspan,
        rowspan: source.rowspan,
        colwidth: source.colwidth ?? null,
      };
    default:
      return undefined;
  }
}

function canonicalMark(mark: {
  type: string;
  attrs?: Record<string, unknown>;
}): unknown {
  if (mark.type === "link") {
    const attrs = mark.attrs ?? {};
    return {
      type: "link",
      attrs: { href: attrs.href ?? "", title: attrs.title ?? null },
    };
  }
  return { type: mark.type };
}

// FTR: canonical projects the official ProseMirror JSON onto the shape the Go renderer
// targets: editor-only attributes (isAmgBlock, unknownAttrs, align) and display-only
// link attributes (target, rel, class) are dropped, and empty content/marks/attrs are
// omitted to mirror the Go struct's omitempty encoding.
function canonical(node: {
  type: string;
  attrs?: Record<string, unknown>;
  text?: string;
  marks?: Array<{ type: string; attrs?: Record<string, unknown> }>;
  content?: unknown[];
}): unknown {
  const out: Record<string, unknown> = { type: node.type };
  const attrs = canonicalAttrs(node.type, node.attrs);
  if (attrs !== undefined) out.attrs = attrs;
  if (typeof node.text === "string") out.text = node.text;
  if (node.marks && node.marks.length > 0) out.marks = node.marks.map(canonicalMark);
  if (node.content && node.content.length > 0) {
    out.content = node.content.map(child => canonical(child as never));
  }
  return out;
}

function normalizeAutomerge(value: unknown): unknown {
  if (Automerge.isImmutableString(value)) return value.val;
  if (Array.isArray(value)) return value.map(normalizeAutomerge);
  if (value !== null && typeof value === "object") {
    return Object.fromEntries(
      Object.entries(value)
        .sort(([left], [right]) => left.localeCompare(right))
        .map(([key, item]) => [key, normalizeAutomerge(item)]),
    );
  }

  return value;
}

function normalizeSpans(spans: unknown[]): unknown[] {
  return spans.map((span) => {
    const normalized = normalizeAutomerge(span) as Record<string, unknown>;
    const marks = normalized.marks;
    if (
      marks !== null
      && typeof marks === "object"
      && !Array.isArray(marks)
      && Object.keys(marks).length === 0
    ) {
      delete normalized.marks;
    }

    return normalized;
  });
}

function entryFromDocument(
  name: string,
  document: Automerge.Doc<RichEditorAutomergeDocument>,
  sourceJSON?: unknown,
): FixtureEntry {
  const adapter = createSchemaAdapter(richEditorCollaborationExtensions);
  const spans = Automerge.spans(document, ["body"]);
  const renderedDocument = pmDocFromSpans(adapter, spans);
  const rendered: unknown = renderedDocument.toJSON();
  const reverseSpans = pmNodeToSpans(
    adapter,
    sourceJSON === undefined
      ? renderedDocument
      : adapter.schema.nodeFromJSON(sourceJSON),
  );

  // FTR: The direct pmNodeToSpans result and the spans materialized after
  // updateSpans must describe the same rich text. This is the frontend half of
  // the reverse-direction oracle; the Go test loads the saved document and
  // independently compares its native spans with this committed result.
  expect(normalizeSpans(reverseSpans), name).toEqual(
    normalizeSpans(spans),
  );

  return {
    name,
    document: Buffer.from(Automerge.save(document)).toString("base64"),
    expected: canonical(rendered as never),
    spans: normalizeSpans(reverseSpans),
  };
}

function build(): FixtureEntry[] {
  const fromDocuments = corpus.map(({ name, doc }) => {
    const document = createRichEditorAutomergeDocument(
      JSON.stringify(doc),
      richEditorCollaborationExtensions,
    );
    const sourceJSON = structuredClone(doc) as Record<string, unknown>;
    markAutomergeStructuralBlocks(sourceJSON);

    return entryFromDocument(name, document, sourceJSON);
  });

  const fromEdits = editScenarios.map(({ name, build: buildDocument }) =>
    entryFromDocument(name, buildDocument()),
  );

  return [...fromDocuments, ...fromEdits];
}

describe("ProseMirror render parity fixture", () => {
  it("matches the committed Go differential fixture", () => {
    const entries = build();

    if (process.env.GEN_PROSEMIRROR_PARITY) {
      writeFileSync(fixturePath, gzipSync(JSON.stringify(entries)));
      return;
    }

    expect(existsSync(fixturePath)).toBe(true);
    const committed = JSON.parse(
      gunzipSync(readFileSync(fixturePath)).toString("utf8"),
    ) as FixtureEntry[];

    expect(entries.map(entry => entry.name)).toEqual(
      committed.map(entry => entry.name),
    );
    for (const entry of entries) {
      const match = committed.find(candidate => candidate.name === entry.name);
      expect(match, entry.name).toBeDefined();
      expect(entry.expected, entry.name).toEqual(match!.expected);
      expect(entry.spans, entry.name).toEqual(match!.spans);
    }
  }, 30_000);
});
