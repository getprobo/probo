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

import { tv } from "tailwind-variants/lite";

export const diagramColumnWidth = {
  name: "11rem",
  detail: "8rem",
  actions: "3.5rem",
} as const;

export const diagramsPage = tv({
  slots: {
    empty: "flex flex-col items-center gap-4 py-8 text-center",
    emptyIcon: "text-sand-11 [&_svg]:size-8",
    emptyCopy: "flex max-w-prose flex-col gap-1",
  },
});

export const diagramCard = tv({
  slots: {
    header: "flex items-start justify-between gap-3",
    intro: "flex min-w-0 flex-col gap-1",
    trigger: "group inline-flex min-h-6 max-w-full items-start gap-2 rounded-1 text-left",
    caret: "mt-0.5 size-4 shrink-0 transition-transform duration-150 group-data-panel-open:rotate-90 motion-reduce:transition-none",
    name: "min-w-0 [overflow-wrap:anywhere]",
    // The kit panel clips its overflow. The gutter leaves room for focus rings.
    panel: "-mx-1 px-1",
    body: "flex flex-col gap-6 pt-4 pb-1",
    structure: "border-t border-sand-a3 pt-5",
    columns: "grid grid-cols-1 gap-6 xl:grid-cols-2",
  },
});

export const diagramSection = tv({
  slots: {
    root: "flex min-w-0 flex-col gap-3",
    header: "flex flex-wrap items-end justify-between gap-3",
    intro: "flex min-w-0 flex-1 basis-60 flex-col gap-1",
    nameCell: "font-medium whitespace-normal [overflow-wrap:anywhere]",
    cell: "whitespace-normal [overflow-wrap:anywhere]",
    links: "flex flex-col items-start gap-1",
  },
});

export const diagramForm = tv({
  slots: {
    links: "flex min-w-0 flex-col gap-2",
    chips: "flex min-w-0 flex-wrap gap-2",
    chip: "flex min-w-0 max-w-full items-center gap-1 rounded-2 border border-sand-a3 bg-sand-a2 py-0.5 pr-0.5 pl-2",
    chipName: "min-w-0 truncate",
  },
});

// Mermaid draws the SVG, so its classes are the only styling hook. The chart
// source is stripped of its own colors first (see DiagramChart).
export const diagramChart = tv({
  slots: {
    root: "relative",
    copy: "absolute top-0 right-0 z-1",
    canvas: [
      "overflow-x-auto",
      // On a phone, scroll the chart at its own size (Mermaid sets max-width) instead of shrinking the labels.
      "max-sm:[&>div]:justify-start! max-sm:[&_svg]:w-400! max-sm:[&_svg]:shrink-0",
      "[&_.cluster_rect]:fill-transparent! [&_.cluster_rect]:stroke-amber-11!",
      "[&_.nodeLabel]:text-sand-12! [&_.node_*]:filter-none! [&_.cluster_*]:filter-none!",
      // The entity shape is a group: its first path is the fill, its last the outline.
      "[&_.nodeEntity_.label-container>:first-child]:fill-sky-3! [&_.nodeEntity_.label-container>:last-child]:stroke-sky-11!",
      "[&_.nodeAsset_.label-container]:fill-sand-3! [&_.nodeAsset_.label-container]:stroke-sand-11!",
      "[&_.nodeData_.label-container]:fill-green-3! [&_.nodeData_.label-container]:stroke-green-11!",
      "[&_.nodeThreat_.label-container]:fill-red-3! [&_.nodeThreat_.label-container]:stroke-red-11!",
      "[&_.labelBkg]:bg-sand-1! [&_.edgeLabel]:bg-sand-1! [&_.edgeLabel_p]:bg-sand-1! [&_.edgeLabel]:text-sand-12!",
      "[&_.flowchart-link]:stroke-sand-11! [&_.marker]:fill-sand-11! [&_.marker]:stroke-sand-11!",
    ],
    legend: "mt-3 flex flex-wrap items-center gap-x-4 gap-y-2",
    legendItem: "flex items-center gap-2",
    swatch: "h-4 w-7 shrink-0",
  },
  variants: {
    kind: {
      entity: { swatch: "fill-sky-3 stroke-sky-11" },
      boundary: { swatch: "fill-transparent stroke-amber-11" },
      asset: { swatch: "fill-sand-3 stroke-sand-11" },
      data: { swatch: "fill-green-3 stroke-green-11" },
      threat: { swatch: "fill-red-3 stroke-red-11" },
    },
  },
});

export const diagramsPageSkeleton = tv({
  slots: {
    title: "w-28",
    action: "w-32",
    cardTitle: "w-48 max-w-full",
    summary: "w-72 max-w-full",
  },
});
