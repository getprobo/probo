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

export const inventoryAssetsPage = tv({
  slots: {
    root: "flex flex-col gap-6",
    back: "self-start",
    header: "flex flex-wrap items-start justify-between gap-4",
    intro: "flex min-w-0 flex-col gap-1",
    heading: "whitespace-nowrap",
    title: "flex min-w-0 items-center gap-2.5",
    actions: "flex flex-wrap items-center gap-2",
    sections: "flex flex-col gap-8",
    results: "flex flex-col gap-4",
    views: "flex flex-wrap items-center gap-2",
    tools: "flex flex-wrap items-center justify-between gap-2",
    selectionBar: "flex flex-wrap items-center gap-2",
    // The count and the select-all label reserve their widest text, so
    // checking a row does not change the line's height or push the buttons.
    selectionCount: "inline-grid h-8 shrink-0 items-center whitespace-nowrap tabular-nums",
    selectionSwitch: "inline-grid",
    selectionButton: "relative",
    selectionSpinner: "pointer-events-none absolute top-1/2 left-1/2 size-4 -translate-x-1/2 -translate-y-1/2 animate-spin",
    selectionSizer: "invisible col-start-1 row-start-1 whitespace-nowrap",
    selectionValue: "col-start-1 row-start-1 whitespace-nowrap",
    tableFilters: "flex flex-wrap items-center justify-end gap-2",
    filter: "w-40 shrink-0",
    kindFilter: "w-56 shrink-0",
    kindOption: "flex min-w-0 items-center gap-2",
    kindOptionLogo: "size-4 shrink-0",
    kindOptionLabel: "min-w-0 truncate",
    search: "w-80 max-sm:min-w-0 max-sm:w-full",
    list: "flex flex-col gap-4 transition-opacity",
    section: "flex flex-col gap-4",
    configuration: "overflow-x-auto rounded-2 bg-sand-2 p-4 font-mono text-1 text-sand-12",
    history: "flex flex-col gap-4",
    skeletonTitle: "w-32",
    skeletonIntro: "w-80",
    skeletonAction: "w-28",
    skeletonBack: "w-16",
  },
  variants: {
    pending: {
      true: {
        list: "opacity-60",
      },
    },
  },
});

export const assetChangeHistory = tv({
  slots: {
    more: "flex justify-center",
    time: "inline-flex cursor-pointer items-center gap-2 whitespace-nowrap border-0 bg-transparent p-0 text-inherit",
    diff: "overflow-x-auto rounded-2 border border-sand-6 bg-sand-2 py-2 font-mono text-1",
    // Date and actor hug their text. The extra end padding is the gutter
    // before the next column, on top of the table's own cell padding.
    shortColumn: "whitespace-nowrap pr-9",
    // The sentence is the only flexible column. width 100% takes the
    // leftover after the date and actor, and max-w-0 lets a long
    // sentence ellipsize instead of opening a gap.
    changeColumn: "min-w-0",
  },
  variants: {
    tags: {
      true: {
        changeColumn: "whitespace-normal",
      },
      false: {
        changeColumn: "max-w-0 overflow-hidden",
      },
    },
  },
  defaultVariants: {
    tags: false,
  },
});

export const assetTagChangeTable = tv({
  slots: {
    root: "w-full border-collapse text-left",
    header: "pb-1 pr-6 text-left text-1 font-medium text-sand-11",
    cell: "py-0.5 pr-6 align-top text-sand-12",
  },
});

export const historyColumnWidth = {
  short: "1%",
  change: "100%",
} as const;

export const assetChangeLine = tv({
  base: "block px-3 whitespace-pre",
  variants: {
    kind: {
      same: "text-sand-11",
      removed: "bg-red-3 text-red-11",
      added: "bg-green-3 text-green-11",
    },
  },
});

export const assetRegionList = tv({
  slots: {
    empty: "flex flex-col items-center gap-3 px-6 py-12 text-center",
    name: "flex min-w-0 items-center gap-2 whitespace-nowrap",
    mark: "relative z-1 shrink-0 pointer-events-auto",
    count: "tabular-nums",
    contentColumn: "whitespace-nowrap",
    actionColumn: "sticky right-0 z-1 bg-sand-1 max-sm:border-l max-sm:border-sand-a3",
    confirm: "flex flex-col gap-2",
    kinds: "flex flex-wrap gap-2",
  },
});

export const newAssetPage = tv({
  slots: {
    root: "flex flex-col gap-6",
    back: "self-start",
    form: "flex flex-col gap-4",
    actions: "flex justify-end gap-2",
  },
});

export const newAssetPageSkeleton = tv({
  slots: {
    root: "flex flex-col gap-6",
    form: "flex flex-col gap-4",
  },
});

export const assetCardFields = tv({
  slots: {
    root: "grid grid-cols-3 gap-4 max-lg:grid-cols-2 max-sm:grid-cols-1 *:min-w-0",
    property: "flex min-w-0 flex-col gap-1",
    // Tags sit on their own row. col-span-full follows the grid as it
    // drops from three columns to one.
    wide: "col-span-full flex min-w-0 flex-col gap-1",
    group: "flex min-w-0 items-center gap-2",
    controls: "flex items-center gap-2",
  },
});

export const assetSelectPopup = tv({
  slots: {
    root: "flex w-full min-w-64 flex-col gap-1",
    list: "flex max-h-64 flex-col gap-1 overflow-y-auto",
    more: "w-full",
    empty: "px-3 py-1.5",
  },
});

export const assetInlineSelect = tv({
  slots: {
    root: "w-full min-w-0",
    value: "block min-w-0 truncate",
    truncate: "block min-w-0 truncate",
  },
  variants: {
    lifted: {
      true: {
        truncate: "relative z-1 pointer-events-auto",
      },
    },
  },
});

// Name is the only flexible column: width 100% takes the leftover, and
// max-w-0 stops the nowrap title from widening it, so the title
// ellipsizes only when it is longer than that leftover. A fixed table
// cannot do this and also size the text columns to their content, so
// the table stays automatic. Tags is 18rem, enough for one chip such as
// aws/account:123456789012 plus the +N trigger, and max-w-0 keeps
// TagList measuring the column rather than the trigger. Text columns
// use 1% so they hug their content. There is no spacer.
export const assetColumnWidth = {
  select: "3rem",
  name: "100%",
  tags: "18rem",
  content: "1%",
} as const;

export const assetListRow = tv({
  slots: {
    name: "flex min-w-0 items-center gap-2",
    mark: "relative z-1 shrink-0 pointer-events-auto",
    link: "block min-w-0",
    owner: "flex min-w-0 items-center gap-2",
    badgeTrigger: "inline-flex",
    // The badge's caps sit about a pixel above the size-6 title.
    syncBadge: "inline-flex translate-y-px",
    syncTooltip: "max-w-64",
    status: "uppercase",
    nameColumn: "min-w-0 max-w-0 overflow-hidden",
    tagsColumn: "max-w-0 overflow-hidden",
    contentColumn: "whitespace-nowrap",
    row: "",
    seen: "inline-flex whitespace-nowrap",
    seenDate: "relative inline-flex",
    unreviewed: "absolute top-0 right-0 size-2 translate-x-1/2 -translate-y-1/2 rounded-full bg-indigo-9",
  },
  variants: {
    unmarked: {
      true: {
        // Paint the wash on the cells. A row background covers the
        // collapsed sand-a3 separators. Those collapsed borders sit on
        // the page canvas, so the same sand-a3 line reads fainter on
        // indigo-2 than on sand-1. Fill the border with the wash and
        // redraw the separator on the cell so the contrast matches.
        row: [
          "[&_td]:bg-indigo-2 [&_th]:bg-indigo-2",
          "hover:[&_td]:bg-indigo-3 hover:[&_th]:bg-indigo-3",
          "[&_td]:border-b-indigo-2 [&_th]:border-b-indigo-2",
          "hover:[&_td]:border-b-indigo-3 hover:[&_th]:border-b-indigo-3",
          "[&:not(:last-child)_td]:shadow-[inset_0_-1px_0_0_var(--sand-a3)]",
          "[&:not(:last-child)_th]:shadow-[inset_0_-1px_0_0_var(--sand-a3)]",
        ],
      },
    },
  },
});
