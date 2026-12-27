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

export const accessInventoryChangeEventsPage = tv({
  slots: {
    root: "flex flex-col gap-6",
    header: "flex flex-wrap items-start justify-between gap-4",
    intro: "flex min-w-0 flex-col gap-2",
    actions: "flex shrink-0 items-center gap-2",
  },
});

export const accessInventoryChangeEventsPageSkeleton = tv({
  slots: {
    root: "flex flex-col gap-6",
    header: "flex flex-wrap items-start justify-between gap-4",
    intro: "flex min-w-0 flex-col gap-2",
    title: "w-40",
    description: "w-96 max-w-full",
    actions: "flex shrink-0 items-center gap-2",
    action: "w-32",
    tools: "flex flex-wrap items-center justify-between gap-2",
    filters: "flex flex-wrap items-center gap-2",
    filter: "w-44 shrink-0 max-sm:w-full",
    select: "w-full",
    dateFilter: "w-40 shrink-0 max-sm:w-full",
    dateField: "w-full",
  },
});

export const accessInventoryChangeEventsList = tv({
  slots: {
    root: "flex flex-col gap-4",
    tools: "flex flex-wrap items-center justify-between gap-2",
    filters: "flex flex-wrap items-center gap-2",
    filter: "w-44 shrink-0 max-sm:w-full",
    dateFilter: "w-40 shrink-0 max-sm:w-full",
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
  },
});
