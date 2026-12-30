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

export const riskAssessmentsPage = tv({
  slots: {
    root: "flex min-w-0 flex-col gap-3",
    header: "flex min-h-8 flex-wrap items-center justify-between gap-3",
    list: "flex flex-col gap-4",
    loadMore: "self-center",
  },
  variants: {
    pending: {
      true: { list: "pointer-events-none opacity-50" },
    },
  },
});

export const riskAssessmentListItem = tv({
  slots: {
    toggle: "inline-flex items-center gap-2 text-left font-medium whitespace-nowrap",
    caret: "size-4 shrink-0 transition-transform motion-reduce:transition-none",
    expires: "flex items-center gap-2 whitespace-nowrap",
    notesCell: "whitespace-normal",
    notes: "flex max-w-4xl flex-col gap-2 [overflow-wrap:anywhere]",
  },
  variants: {
    expanded: {
      true: { caret: "rotate-90" },
    },
  },
});

export const riskAssessmentsPageSkeleton = tv({
  slots: {
    title: "w-40",
    action: "w-44",
  },
});

export const riskAssessmentDialog = tv({
  slots: {
    layout: "flex flex-col gap-4",
    fields: "flex flex-col gap-4",
    hintedField: "flex flex-col gap-1",
    hint: "whitespace-normal",
  },
});
