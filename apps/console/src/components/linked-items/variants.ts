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

export const linkedItemsSection = tv({
  slots: {
    root: "flex min-w-0 flex-col gap-3 outline-none",
    header: "flex min-h-8 flex-wrap items-center justify-between gap-3",
    title: "flex min-w-0 items-center gap-2",
    count: "tabular-nums",
    showMore: "self-center",
  },
});

export const pendingButton = tv({
  base: "aria-disabled:cursor-default aria-disabled:opacity-50",
});

export const linkedItem = tv({
  slots: {
    nameCell: "min-w-40 whitespace-normal [overflow-wrap:anywhere]",
    name: "text-left font-medium [overflow-wrap:anywhere]",
    reference: "font-mono whitespace-nowrap",
  },
});

export const linkDialog = tv({
  slots: {
    body: "flex h-120 min-h-0 flex-col gap-4",
    results: "flex min-h-0 flex-1 flex-col gap-4",
    // The padding keeps the focus ring of the row buttons inside the scroller.
    scroller: "-m-1 flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto p-1",
    list: "shrink-0",
    itemName: "[overflow-wrap:anywhere]",
    itemMeta: "flex flex-wrap items-center gap-x-2 gap-y-1",
    placeholder: "flex flex-1 flex-col items-center justify-center gap-1 text-center",
    loadMore: "self-center",
    linkedCount: "me-auto tabular-nums max-sm:me-0 max-sm:text-center",
  },
});
