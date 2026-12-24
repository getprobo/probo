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

export const riskAnalysisDescriptionField = tv({
  slots: {
    editor: "[&_.tiptap>p:first-child]:mt-0",
  },
  variants: {
    density: {
      form: {
        editor: "min-h-40 border border-sand-a5 py-3! shadow-none [&_.tiptap]:min-h-full",
      },
      display: {
        editor: "flex-none min-h-0 py-0! pl-0! pr-0! shadow-none bg-transparent [&_.tiptap]:min-h-0",
      },
    },
  },
  defaultVariants: {
    density: "form",
  },
});

export const riskAnalysisDetailSummary = tv({
  slots: {
    body: "flex flex-col gap-4",
    meta: "grid gap-4 not-first:border-t not-first:border-sand-a3 not-first:pt-4 sm:grid-cols-3",
    item: "flex min-w-0 flex-col gap-1",
  },
});

export const riskAnalysisPeriod = tv({
  base: "flex flex-col whitespace-nowrap",
});

export const scoreLevelsField = tv({
  slots: {
    root: "flex min-w-0 flex-col gap-2",
    levels: "grid gap-2 sm:grid-cols-2",
    level: "flex items-center gap-2",
    name: "flex-1",
    score: "w-20",
  },
});
