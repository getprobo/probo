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

import {
  computePageBreaks,
  type PageBlock,
  type PageBreak,
  type PageLayout,
} from "@probo/document-style/src/paginate.js";
import { Extension } from "@tiptap/core";
import type { Node as ProseMirrorNode } from "@tiptap/pm/model";
import { type EditorState, Plugin, PluginKey } from "@tiptap/pm/state";
import { Decoration, DecorationSet, type EditorView } from "@tiptap/pm/view";

import { pageBreakNodeName } from "./PageBreakExtension";

export { computePageBreaks };
export type { PageBlock, PageBreak, PageLayout };

export type PaginationOptions = {
  layout: PageLayout;
  onPages?: (pages: number) => void;
};

const listTypes = new Set(["bulletList", "orderedList", "taskList"]);
const tableNodeName = "table";

// The extension does not change heights itself, but a spacer can stop two
// block margins from collapsing. A difference this small is not a new layout.
const breakTolerance = 2;

const paginationKey = new PluginKey<PaginationState>("document-pagination");

type PaginationState = {
  breaks: PageBreak[];
  decorations: DecorationSet;
};

// hasPagination reports whether the editor lays its document out on pages.
export function hasPagination(state: EditorState): boolean {
  return paginationKey.getState(state) !== undefined;
}

// createPaginationExtension lays the editor out on pages with spacer widgets
// at each break. The spacers are decorations, so the document never changes.
export function createPaginationExtension(options: PaginationOptions) {
  return Extension.create({
    name: "documentPagination",
    addProseMirrorPlugins() {
      return [
        new Plugin<PaginationState>({
          key: paginationKey,
          state: {
            init: () => ({ breaks: [], decorations: DecorationSet.empty }),
            apply(transaction, value, _oldState, newState) {
              const next = transaction.getMeta(paginationKey) as PageBreak[] | undefined;
              if (next) {
                return { breaks: next, decorations: spacerDecorations(newState.doc, next) };
              }
              if (!transaction.docChanged) return value;
              return {
                breaks: value.breaks.map(item => ({
                  pos: transaction.mapping.map(item.pos),
                  spacer: item.spacer,
                })),
                decorations: value.decorations.map(transaction.mapping, transaction.doc),
              };
            },
          },
          props: {
            decorations(state) {
              return paginationKey.getState(state)?.decorations;
            },
          },
          view: view => new PaginationView(view, options),
        }),
      ];
    },
  });
}

class PaginationView {
  private frame = 0;
  private readonly view: EditorView;
  private readonly options: PaginationOptions;
  private readonly observer: ResizeObserver;

  constructor(view: EditorView, options: PaginationOptions) {
    this.view = view;
    this.options = options;
    this.observer = new ResizeObserver(() => this.schedule());
    this.observer.observe(view.dom);
    this.schedule();
  }

  update(view: EditorView, previous: EditorState) {
    if (view.state.doc !== previous.doc) this.schedule();
  }

  destroy() {
    if (this.frame !== 0) window.cancelAnimationFrame(this.frame);
    this.observer.disconnect();
  }

  private schedule() {
    if (this.frame !== 0) return;
    this.frame = window.requestAnimationFrame(() => {
      this.frame = 0;
      this.measure();
    });
  }

  private measure() {
    if (!this.view.dom.isConnected) return;
    const current = paginationKey.getState(this.view.state)?.breaks ?? [];
    const blocks = measureBlocks(this.view, current);
    const { breaks, pages } = computePageBreaks(blocks, this.options.layout);
    this.options.onPages?.(pages);
    if (sameBreaks(current, breaks)) return;
    this.view.dispatch(
      this.view.state.tr
        .setMeta(paginationKey, breaks)
        .setMeta("addToHistory", false),
    );
  }
}

// Breaks fall between top-level blocks, list items and table rows, so a long
// list or table can continue on the next page. pageBlockElements in
// @probo/document-style picks the same units in the PDF.
function measureBlocks(view: EditorView, breaks: ReadonlyArray<PageBreak>): PageBlock[] {
  const origin = layoutTop(view.dom);
  const candidates: Array<{ pos: number; forced: boolean }> = [];
  let afterPageBreak = false;
  view.state.doc.forEach((node, offset) => {
    const forced = afterPageBreak;
    afterPageBreak = node.type.name === pageBreakNodeName;
    if (listTypes.has(node.type.name) || node.type.name === tableNodeName) {
      node.forEach((_child, childOffset, index) => {
        candidates.push({ pos: offset + 1 + childOffset, forced: forced && index === 0 });
      });
      return;
    }
    candidates.push({ pos: offset, forced });
  });

  const blocks: PageBlock[] = [];
  for (const { pos, forced } of candidates) {
    const dom = view.nodeDOM(pos);
    if (!(dom instanceof HTMLElement)) continue;
    const spacersAbove = breaks.reduce((sum, item) => (item.pos <= pos ? sum + item.spacer : sum), 0);
    blocks.push({
      pos,
      top: layoutTop(dom) - origin - spacersAbove,
      height: dom.offsetHeight,
      forced,
    });
  }
  return blocks;
}

// Offsets are layout pixels, so CSS zoom on an ancestor does not skew them.
function layoutTop(element: HTMLElement): number {
  let top = 0;
  let current: HTMLElement | null = element;
  while (current) {
    top += current.offsetTop;
    current = current.offsetParent instanceof HTMLElement ? current.offsetParent : null;
  }
  return top;
}

function spacerDecorations(doc: ProseMirrorNode, breaks: ReadonlyArray<PageBreak>): DecorationSet {
  return DecorationSet.create(doc, breaks.map(item => Decoration.widget(item.pos, () => {
    const inTable = doc.resolve(item.pos).parent.type.name === tableNodeName;
    const spacer = inTable ? tableSpacer(item.spacer) : document.createElement("div");
    spacer.className = "pagination-spacer";
    spacer.setAttribute("aria-hidden", "true");
    spacer.contentEditable = "false";
    spacer.style.height = `${item.spacer}px`;
    spacer.style.pointerEvents = "none";
    return spacer;
  }, {
    side: -1,
    ignoreSelection: true,
    key: `page-break-${item.pos}-${Math.round(item.spacer)}`,
  })));
}

// A break between table rows needs a row: a div would be moved out of the
// table body by the browser.
function tableSpacer(height: number): HTMLElement {
  const row = document.createElement("tr");
  const cell = row.appendChild(document.createElement("td"));
  cell.colSpan = 1000;
  cell.style.height = `${height}px`;
  return row;
}

function sameBreaks(current: ReadonlyArray<PageBreak>, next: ReadonlyArray<PageBreak>): boolean {
  if (current.length !== next.length) return false;
  return current.every((item, index) =>
    item.pos === next[index].pos
    && Math.abs(item.spacer - next[index].spacer) <= breakTolerance,
  );
}
