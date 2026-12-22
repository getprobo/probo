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

export const riskColumnWidth = {
  reference: "9.5rem",
  name: "16rem",
  category: "12rem",
  treatment: "8rem",
  owner: "11rem",
  score: "9.5rem",
  progress: "9rem",
  actions: "3.5rem",
} as const;

// Page chrome shared by the risk register, risk detail, and risk analyses.
export const risksPage = tv({
  slots: {
    root: "flex flex-col gap-6",
    back: "self-start",
    header: "flex flex-wrap items-start justify-between gap-4",
    intro: "flex min-w-0 flex-1 basis-80 flex-col gap-1",
    title: "flex min-w-0 flex-wrap items-baseline gap-x-3 gap-y-1 [overflow-wrap:anywhere]",
    description: "max-w-prose whitespace-pre-line",
    actions: "flex shrink-0 flex-wrap items-center gap-2",
    list: "flex flex-col gap-4",
    sectionHeader: "flex flex-wrap items-center justify-between gap-3",
    nameCell: "min-w-0 max-w-0 whitespace-normal [overflow-wrap:anywhere]",
    reference: "font-mono",
    name: "line-clamp-2 min-w-0 text-left font-medium [overflow-wrap:anywhere]",
    loadMore: "self-center",
    count: "tabular-nums",
  },
  variants: {
    pending: {
      true: { list: "pointer-events-none opacity-50" },
    },
  },
});

export const riskDialog = tv({
  slots: {
    layout: "flex flex-col gap-4",
    fields: "flex flex-col gap-4",
    row: "grid gap-4 sm:grid-cols-2",
    section: "flex flex-col gap-3",
    clamp: "line-clamp-2 [overflow-wrap:anywhere]",
  },
});

// Label / value pairs in the header card of a detail page.
export const riskProperties = tv({
  slots: {
    root: "flex flex-col gap-4",
    grid: "grid gap-4 sm:grid-cols-2 lg:grid-cols-3",
    matrices: "grid gap-4 sm:grid-cols-2 xl:max-w-3xl",
    item: "flex min-w-0 flex-col gap-1",
    value: "flex min-w-0 flex-wrap items-center gap-2",
    note: "whitespace-pre-wrap [overflow-wrap:anywhere]",
  },
});

export const risksPageSkeleton = tv({
  slots: {
    back: "w-24",
    title: "w-64 max-w-full",
    description: "w-96 max-w-full",
    action: "w-28",
  },
});
