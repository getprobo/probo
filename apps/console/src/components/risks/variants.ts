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

export const riskMatrix = tv({
  slots: {
    root: "flex min-w-0 flex-col gap-3",
    body: "flex gap-2",
    impactAxis: "shrink-0 rotate-180 self-stretch text-center [writing-mode:vertical-rl]",
    plot: "flex min-w-0 flex-1 flex-col gap-1.5",
    grid: "grid gap-1",
    impactValue: "flex items-center justify-end pr-1",
    likelihoodValue: "pt-1 text-center",
    likelihoodAxis: "pl-5 text-center",
  },
});

// Low, medium, high, critical read as green, amber, red, and inverted red.
// Status hues only: gold is the attention accent, not a severity.
export const riskMatrixCell = tv({
  base: "flex aspect-square items-center justify-center rounded-3 text-2 font-medium tabular-nums",
  variants: {
    level: { LOW: "", MEDIUM: "", HIGH: "", CRITICAL: "" },
    filled: { true: "", false: "" },
    interactive: {
      true: [
        "cursor-pointer appearance-none p-0 outline-none transition-colors",
        "focus-visible:ring-2 focus-visible:ring-sand-8 focus-visible:ring-offset-1 focus-visible:ring-offset-sand-1",
      ],
      false: "",
    },
    selected: {
      true: "outline-2 outline-offset-2 outline-sand-12",
      false: "",
    },
  },
  compoundVariants: [
    { level: "LOW", filled: false, class: "bg-green-3" },
    { level: "MEDIUM", filled: false, class: "bg-amber-3" },
    { level: "HIGH", filled: false, class: "bg-red-3" },
    { level: "CRITICAL", filled: false, class: "bg-red-12/70" },
    { level: "LOW", filled: true, class: "border border-green-8 bg-green-4 text-green-12" },
    { level: "MEDIUM", filled: true, class: "border border-amber-8 bg-amber-4 text-amber-12" },
    { level: "HIGH", filled: true, class: "border border-red-8 bg-red-4 text-red-12" },
    { level: "CRITICAL", filled: true, class: "border border-transparent bg-red-12 text-red-1" },
    { level: "LOW", filled: true, interactive: true, class: "hover:bg-green-5" },
    { level: "MEDIUM", filled: true, interactive: true, class: "hover:bg-amber-5" },
    { level: "HIGH", filled: true, interactive: true, class: "hover:bg-red-5" },
    { level: "CRITICAL", filled: true, interactive: true, class: "hover:opacity-90" },
  ],
  defaultVariants: {
    filled: false,
    interactive: false,
    selected: false,
  },
});

export const riskMatrixLegend = tv({
  slots: {
    root: "flex flex-wrap items-center gap-x-4 gap-y-2",
    item: "flex items-center gap-1.5",
    swatch: "size-3 shrink-0 rounded-1 border",
  },
  variants: {
    level: {
      LOW: { swatch: "border-green-8 bg-green-4" },
      MEDIUM: { swatch: "border-amber-8 bg-amber-4" },
      HIGH: { swatch: "border-red-8 bg-red-4" },
      CRITICAL: { swatch: "border-transparent bg-red-12" },
    },
  },
});
