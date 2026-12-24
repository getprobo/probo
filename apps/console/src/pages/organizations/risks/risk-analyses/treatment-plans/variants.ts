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

export const treatmentPlansSection = tv({
  slots: {
    root: "flex flex-col gap-6",
    // Lets an expanded row size its content to the visible table width.
    list: "@container flex flex-col gap-4 rounded-4 outline-none transition-opacity focus-visible:ring-2 focus-visible:ring-sand-8 focus-visible:ring-offset-2 focus-visible:ring-offset-sand-2",
    filter: "self-start",
    history: "flex flex-wrap items-center justify-between gap-x-4 gap-y-2",
    headerCell: "whitespace-nowrap",
    loadMore: "self-center",
  },
  variants: {
    pending: {
      true: { list: "opacity-60" },
    },
  },
});

export const treatmentPlanMatrices = tv({
  slots: {
    content: "flex flex-col gap-4",
    header: "flex flex-wrap items-end justify-between gap-4",
    note: "max-w-prose flex-1 basis-60",
    asOf: "w-44",
    // The padding leaves room for the selected cell's outline.
    scroller: "-m-1 overflow-x-auto p-1 transition-opacity",
    // Capped so the table below starts within the first screen.
    grid: "grid grid-cols-[repeat(auto-fit,minmax(12rem,14rem))] gap-x-8 gap-y-6 lg:grid-cols-[repeat(3,minmax(0,13rem))]",
    legend: "flex flex-col gap-2",
  },
  variants: {
    pending: {
      true: { scroller: "opacity-60" },
    },
  },
});

export const treatmentPlanListItem = tv({
  slots: {
    riskCell: "min-w-64",
    analysisCell: "min-w-48",
    identity: "flex items-start gap-3",
    reference: "inline-flex shrink-0 items-center gap-2",
    toggle: "inline-flex shrink-0 cursor-pointer items-center gap-2",
    caret: "size-4 shrink-0 text-sand-11",
    code: "whitespace-nowrap font-mono",
    name: "min-w-0 text-left font-medium [overflow-wrap:anywhere]",
    // Sits above the toggle, whose hit area covers the row.
    raisedName: "pointer-events-auto relative z-1 min-w-0 text-left font-medium [overflow-wrap:anywhere]",
    raisedAction: "pointer-events-auto relative z-1",
    owner: "flex min-w-0 items-center gap-2",
    ownerName: "truncate",
    nowrap: "whitespace-nowrap",
    unplanned: "flex items-center gap-4 whitespace-nowrap",
    panelCell: "bg-sand-2",
    panel: "sticky left-3 w-[calc(100cqw-1.625rem)]",
  },
});

export const treatmentPlanProgress = tv({
  slots: {
    root: "flex w-44 flex-col gap-1.5",
    breakdown: "tabular-nums",
    empty: "whitespace-nowrap",
  },
});

export const treatmentPlanDialog = tv({
  slots: {
    form: "flex flex-col gap-4",
    fields: "flex flex-col gap-5",
    row: "grid gap-4 sm:grid-cols-2",
    group: "flex flex-col gap-3",
    groupHeader: "flex flex-col gap-1",
    groupTitle: "flex min-h-6 flex-wrap items-center justify-between gap-2",
    body: "flex flex-col gap-4",
    netRisk: "flex flex-wrap items-center gap-2",
    loading: "flex justify-center py-6",
  },
});

export const treatmentPlanInternalControls = tv({
  slots: {
    root: "flex flex-col gap-3",
    header: "flex flex-wrap items-center justify-between gap-3",
    actions: "flex flex-wrap items-center gap-2",
    list: "flex flex-col divide-y divide-sand-a3",
    item: "flex flex-wrap items-center justify-between gap-x-4 gap-y-1 py-2",
    name: "min-w-0 flex-1 basis-40 [overflow-wrap:anywhere]",
    status: "flex shrink-0 items-center gap-2",
    loadMore: "self-center",
  },
});
