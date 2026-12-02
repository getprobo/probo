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

// Adapted from @automerge/prosemirror's MIT-licensed sync plugin. The
// structural-leaf path deliberately bypasses its text-offset fast path.
// Images, files, and upload placeholders are leaves too. Placeholders stay
// in the local editor and are left out of the shared document.

import * as Automerge from "@automerge/automerge";
import type {
  DocHandle,
  SchemaAdapter,
} from "@automerge/prosemirror";
import { patchesToTr } from "@automerge/prosemirror/dist/patchesToTr.js";
import {
  pmDocFromSpans,
  pmNodeToSpans,
} from "@automerge/prosemirror/dist/traversal.js";
import { type Fragment, type Node as ProseMirrorNode } from "@tiptap/pm/model";
import {
  type EditorState,
  Plugin,
  PluginKey,
  type Transaction,
} from "@tiptap/pm/state";

import type { RichEditorAutomergeDocument } from "./collaboration";
import {
  collaborationDebug,
  summarizeAutomergeSpans,
  summarizeProseMirrorDocument,
} from "./collaborationDebug";
import { applyDocumentSteps, reassignSuggestionBlocks } from "./documentSteps";
import {
  suggestionReassignmentFrom,
  suggestionSplitFrom,
} from "./suggestionSplit";

export const automergeRemoteTransaction = "automerge-remote";

export const automergeSyncPluginKey = new PluginKey("automerge-sync");

export function createAutomergeSyncPlugin(
  adapter: SchemaAdapter,
  handle: DocHandle<RichEditorAutomergeDocument>,
  path: Automerge.Prop[],
): Plugin {
  let ignoreTransaction = false;

  return new Plugin({
    key: automergeSyncPluginKey,
    view: (view) => {
      const onPatch = ({
        doc,
        patches,
        patchInfo,
      }: {
        doc: Automerge.Doc<RichEditorAutomergeDocument>;
        patches: Automerge.Patch[];
        patchInfo: Automerge.PatchInfo<RichEditorAutomergeDocument>;
      }) => {
        if (ignoreTransaction) return;

        collaborationDebug("remote-patches", () => ({
          patchCount: patches.length,
          patches: patches.map(patch => ({
            action: patch.action,
            path: patch.path,
          })),
          heads: Automerge.getHeads(doc),
          spans: summarizeAutomergeSpans(doc),
          prosemirror: summarizeProseMirrorDocument(view.state.doc),
        }));

        const structuralLeaf = hasStructuralLeaf(view.state.doc)
          || spansHaveStructuralLeaf(doc, path)
          || tableStructureChanged(patchInfo.before, doc, path);
        const transaction = structuralLeaf
          ? reconcileAutomergeDocument(adapter, path, doc, view.state)
          : patchesToTr({
              adapter,
              path,
              before: patchInfo.before,
              after: doc,
              patches,
              state: view.state,
            });
        restoreContentUploads(view.state.doc, transaction);
        transaction.setMeta(automergeRemoteTransaction, true);
        ignoreTransaction = true;
        try {
          view.dispatch(transaction);
        } finally {
          ignoreTransaction = false;
        }
        collaborationDebug("remote-applied", () => ({
          stepCount: transaction.steps.length,
          prosemirror: summarizeProseMirrorDocument(view.state.doc),
        }));
      };

      handle.on("change", onPatch);

      return {
        destroy() {
          handle.off("change", onPatch);
        },
      };
    },
    appendTransaction(transactions, _oldState, state) {
      if (ignoreTransaction) return undefined;

      const changedTransactions = transactions.filter(
        transaction => transaction.docChanged,
      );
      const reassignment = suggestionReassignmentFrom(transactions);
      if (changedTransactions.length === 0) {
        if (reassignment) {
          ignoreTransaction = true;
          try {
            handle.change((document) => {
              reassignSuggestionBlocks(
                document,
                path,
                reassignment.from,
                reassignment.to,
              );
            });
          } finally {
            ignoreTransaction = false;
          }
        }
        return undefined;
      }

      collaborationDebug("local-before", () => ({
        transactionCount: changedTransactions.length,
        steps: changedTransactions.flatMap(transaction =>
          transaction.steps.map(step => step.constructor.name),
        ),
        heads: Automerge.getHeads(handle.doc()),
        spans: summarizeAutomergeSpans(handle.doc()),
        prosemirror: summarizeProseMirrorDocument(state.doc),
        structuralLeaf: hasStructuralLeaf(state.doc),
      }));

      ignoreTransaction = true;
      try {
        handle.change((document) => {
          if (hasStructuralLeaf(state.doc)) {
            Automerge.updateSpans(
              document,
              path,
              pmNodeToSpans(adapter, state.doc),
              adapter.updateSpansConfig(),
            );
            return;
          }
          for (const transaction of changedTransactions) {
            const applied = applyDocumentSteps(
              adapter,
              document,
              path,
              transaction.docs[0],
              transaction.steps,
              suggestionSplitFrom(transaction),
            );
            if (!applied) {
              Automerge.updateSpans(
                document,
                path,
                pmNodeToSpans(adapter, state.doc),
                adapter.updateSpansConfig(),
              );
              return;
            }
          }
          if (reassignment) {
            reassignSuggestionBlocks(
              document,
              path,
              reassignment.from,
              reassignment.to,
            );
          }
        });
      } finally {
        ignoreTransaction = false;
      }

      collaborationDebug("local-after", () => ({
        heads: Automerge.getHeads(handle.doc()),
        spans: summarizeAutomergeSpans(handle.doc()),
        prosemirror: summarizeProseMirrorDocument(state.doc),
      }));

      return undefined;
    },
  });
}

export function reconcileAutomergeDocument(
  adapter: SchemaAdapter,
  path: Automerge.Prop[],
  document: Automerge.Doc<RichEditorAutomergeDocument>,
  state: EditorState,
): Transaction {
  const nextDocument = pmDocFromSpans(
    adapter,
    Automerge.spans(document, path),
  );
  const transaction = state.tr;
  const change = findDocumentDiff(state.doc.content, nextDocument.content);
  if (!change) return transaction;

  transaction.replace(
    change.start,
    change.endBefore,
    nextDocument.slice(change.start, change.endAfter),
  );
  transaction.setMeta("addToHistory", false);
  return transaction;
}

const structuralLeafNodes = new Set([
  "contentUpload",
  "file",
  "horizontalRule",
  "image",
  "pageBreak",
]);

const structuralLeafBlocks = new Set([
  "file",
  "horizontal-rule",
  "image",
  "page-break",
]);

function spansHaveStructuralLeaf(
  document: Automerge.Doc<RichEditorAutomergeDocument>,
  path: Automerge.Prop[],
): boolean {
  return Automerge.spans(document, path).some((span) => {
    if (span.type !== "block") return false;
    const type = span.value.type;
    if (typeof type === "string") return structuralLeafBlocks.has(type);
    if (Automerge.isImmutableString(type)) {
      return structuralLeafBlocks.has(type.val);
    }
    return false;
  });
}

const tableStructureBlocks = new Set([
  "table",
  "table-row",
  "table-cell",
  "table-header",
]);

// Patches that add, remove or re-attribute rows, cells or tables (for example
// a decided table suggestion) do not map onto ProseMirror steps, so they
// reconcile.
function tableStructureChanged(
  before: Automerge.Doc<RichEditorAutomergeDocument>,
  after: Automerge.Doc<RichEditorAutomergeDocument>,
  path: Automerge.Prop[],
): boolean {
  const signature = (document: Automerge.Doc<RichEditorAutomergeDocument>) =>
    Automerge.spans(document, path).flatMap((span) => {
      if (span.type !== "block") return [];
      const type = span.value.type;
      const name = typeof type === "string"
        ? type
        : Automerge.isImmutableString(type) ? type.val : "";
      if (!tableStructureBlocks.has(name)) return [];
      const attrs = (span.value.attrs ?? {}) as Record<string, unknown>;
      const sorted = Object.keys(attrs).sort().map(key => [key, attrs[key]]);
      return [`${name}${JSON.stringify(sorted)}`];
    }).join(",");
  return signature(before) !== signature(after);
}

function hasStructuralLeaf(document: {
  descendants: (
    callback: (node: { type: { name: string } }) => boolean,
  ) => void;
}): boolean {
  let found = false;
  document.descendants((node) => {
    if (structuralLeafNodes.has(node.type.name)) {
      found = true;
      return false;
    }

    return true;
  });
  return found;
}

function restoreContentUploads(
  before: ProseMirrorNode,
  transaction: Transaction,
): void {
  const uploads: Array<{ id: string; node: ProseMirrorNode; pos: number }> = [];
  before.descendants((node, pos) => {
    if (node.type.name !== "contentUpload") return true;
    const id = typeof node.attrs.id === "string" ? node.attrs.id : "";
    uploads.push({ id, node, pos });
    return false;
  });
  if (uploads.length === 0) return;

  const placements = uploads
    .filter(upload => upload.id === "" || !hasContentUpload(transaction.doc, upload.id))
    .map(upload => ({
      node: upload.node,
      pos: transaction.mapping.map(upload.pos, -1),
    }))
    .sort((left, right) => right.pos - left.pos);

  for (const placement of placements) {
    const insertAt = Math.max(0, Math.min(placement.pos, transaction.doc.content.size));
    transaction.insert(insertAt, placement.node);
  }
}

function hasContentUpload(document: ProseMirrorNode, id: string): boolean {
  let found = false;
  document.descendants((node) => {
    if (node.type.name === "contentUpload" && node.attrs.id === id) {
      found = true;
      return false;
    }

    return !found;
  });
  return found;
}

function findDocumentDiff(
  before: Fragment,
  after: Fragment,
): {
  start: number;
  endBefore: number;
  endAfter: number;
} | null {
  let start = before.findDiffStart(after);
  if (start === null) return null;

  const end = before.findDiffEnd(after);
  if (!end) return null;

  let endBefore = end.a;
  let endAfter = end.b;
  if (endBefore < start && before.size < after.size) {
    if (
      start > 0
      && start < after.size
      && isSurrogatePair(after.textBetween(start - 1, start + 1))
    ) {
      start--;
    }
    endAfter = start + endAfter - endBefore;
    endBefore = start;
  } else if (endAfter < start) {
    if (
      start > 0
      && start < before.size
      && isSurrogatePair(before.textBetween(start - 1, start + 1))
    ) {
      start--;
    }
    endBefore = start + endBefore - endAfter;
    endAfter = start;
  }

  return { start, endBefore, endAfter };
}

export function isSurrogatePair(value: string): boolean {
  if (value.length !== 2) return false;
  const first = value.charCodeAt(0);
  const second = value.charCodeAt(1);
  return first >= 0xd800
    && first <= 0xdbff
    && second >= 0xdc00
    && second <= 0xdfff;
}
