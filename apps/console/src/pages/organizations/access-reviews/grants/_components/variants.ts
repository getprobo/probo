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

export const accessInventoryGrantsPage = tv({
  slots: {
    root: "flex flex-col gap-6",
    header: "flex flex-wrap items-start justify-between gap-4",
    intro: "flex min-w-0 flex-col gap-2",
    actions: "flex shrink-0 items-center gap-2",
  },
});

export const accessInventoryGrantsPageSkeleton = tv({
  slots: {
    root: "flex flex-col gap-6",
    header: "flex flex-wrap items-start justify-between gap-4",
    intro: "flex min-w-0 flex-col gap-2",
    title: "w-36",
    description: "w-96 max-w-full",
    actions: "flex shrink-0 items-center gap-2",
    action: "w-36",
    tools: "flex flex-wrap items-center justify-between gap-3",
    segmented: "h-8 w-64",
    filters: "flex flex-wrap items-center gap-2",
    filter: "w-48 shrink-0 max-sm:w-full",
    select: "w-full",
  },
});

export const accessInventoryGrantsList = tv({
  slots: {
    root: "flex flex-col gap-4",
    tools: "flex flex-wrap items-center justify-between gap-3",
    filters: "flex flex-wrap items-center gap-2",
    filter: "w-48 shrink-0 max-sm:w-full",
    results: "transition-opacity",
    empty: "flex flex-col items-center gap-3 py-12 text-center",
    emptyIcon: "text-sand-11",
    emptyBody: "flex max-w-md flex-col items-center gap-1",
    emptyActions: "mt-1 flex flex-wrap items-center justify-center gap-2",
    pager: "flex justify-center",
    principal: "flex min-w-0 flex-col gap-0.5",
    resource: "flex min-w-0 flex-col gap-0.5",
    cellText: "block truncate",
    dateText: "whitespace-nowrap",
  },
  variants: {
    pending: {
      true: {
        results: "opacity-60",
      },
    },
    disappeared: {
      true: {
        principal: "opacity-60",
        resource: "opacity-60",
      },
    },
  },
});

export const accessInventorySourceSyncStatus = tv({
  slots: {
    trigger: "group flex w-full items-center justify-between gap-3 rounded-3 text-left",
    triggerMain: "inline-flex min-w-0 flex-wrap items-center gap-2",
    triggerIcon: "shrink-0",
    triggerBadges: "inline-flex flex-wrap items-center gap-1.5",
    triggerCaret: "shrink-0 text-sand-11 transition-transform group-data-[panel-open]:rotate-180",
    panel: "flex flex-col gap-3 pt-3",
    row: "flex w-full flex-wrap items-center justify-between gap-3",
    rowMain: "flex min-w-0 flex-col gap-1",
    rowHeader: "flex min-w-0 flex-wrap items-center gap-2",
    rowMeta: "flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1",
    rowAction: "shrink-0",
    footer: "flex justify-start pt-1",
  },
  variants: {
    health: {
      healthy: {
        triggerIcon: "text-green-11",
      },
      syncing: {
        triggerIcon: "text-sky-11",
      },
      failing: {
        triggerIcon: "text-red-11",
      },
    },
  },
  defaultVariants: {
    health: "healthy",
  },
});

export const accessInventoryGrantPage = tv({
  slots: {
    root: "flex flex-col gap-6",
    back: "self-start",
    header: "flex items-start justify-between gap-4",
    intro: "flex min-w-0 flex-col gap-2",
    titleRow: "flex min-w-0 flex-wrap items-center gap-2",
    title: "min-w-0",
    subtitle: "flex min-w-0 flex-wrap items-center gap-1.5",
    calloutBody: "flex flex-wrap items-center justify-between gap-2",
  },
});

export const accessInventoryGrantPageSkeleton = tv({
  slots: {
    root: "flex flex-col gap-6",
    back: "w-24",
    header: "flex items-start justify-between gap-4",
    intro: "flex min-w-0 flex-col gap-2",
    titleRow: "flex min-w-0 flex-wrap items-center gap-2",
    title: "w-56",
    presenceBadge: "w-20",
    entitlementBadge: "w-24",
    resourceName: "w-44",
    properties: "flex flex-col gap-3",
    sectionHeading: "w-24",
    fields: "grid grid-cols-2 gap-4 max-md:grid-cols-1",
    fieldItem: "h-10 w-full",
    history: "flex flex-col gap-3",
    historyHeading: "w-28",
    historyDescription: "w-72",
  },
});

export const accessInventoryGrantPropertiesSection = tv({
  slots: {
    root: "flex flex-col gap-3",
    intro: "flex min-w-0 flex-col gap-1",
    fields: "grid grid-cols-2 gap-4 max-md:grid-cols-1",
    stack: "flex min-w-0 flex-col items-start gap-1",
    labelWithHelp: "inline-flex items-center gap-1",
    helpTrigger: [
      "inline-flex cursor-pointer items-center justify-center rounded-1 text-sand-11",
      "hover:text-sand-12 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sand-8 focus-visible:ring-offset-1 focus-visible:ring-offset-sand-1",
    ],
    codeValue: "max-w-full break-all",
  },
});

export const accessInventoryGrantChangeEventList = tv({
  slots: {
    root: "flex flex-col gap-4",
    heading: "flex min-w-0 flex-col gap-1",
    results: "transition-opacity",
    empty: "flex flex-col items-center gap-3 py-10 text-center",
    emptyIcon: "text-sand-11",
    emptyBody: "flex max-w-md flex-col items-center gap-1",
    pager: "flex justify-center",
  },
  variants: {
    pending: {
      true: {
        results: "opacity-60",
      },
    },
  },
});

export const accessInventoryGrantChangeEventListItem = tv({
  slots: {
    content: "flex min-w-0 flex-1 flex-col gap-2",
    header: "flex min-w-0 flex-wrap items-center gap-2",
    meta: "flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1",
    snapshots: "grid grid-cols-[1fr_auto_1fr] items-stretch gap-2 max-sm:grid-cols-1",
    snapshot: "flex min-w-0 flex-col gap-1.5 rounded-3 border border-sand-6 bg-sand-2 p-3",
    snapshotBody: "flex min-w-0 flex-col items-start gap-1",
    snapshotArrow: "flex items-center justify-center text-sand-11 max-sm:hidden",
  },
});
