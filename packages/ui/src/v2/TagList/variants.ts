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

// Single-line tag chips. The measure row is invisible and out of flow so the
// visible prefix can be chosen without the list widening its container.
export const tagList = tv({
  slots: {
    frame: "relative min-w-0 w-full",
    row: "flex min-w-0 w-full flex-nowrap items-center gap-1 overflow-hidden",
    item: "flex shrink-0",
    measure: [
      "pointer-events-none invisible absolute top-0 right-0 left-0 flex h-0 w-full",
      "flex-nowrap items-center gap-1 overflow-hidden whitespace-nowrap",
    ],
    measureItem: "inline-flex shrink-0",
    empty: "text-1 text-sand-11",
    trigger: [
      "group relative z-1 inline-flex shrink-0 items-center rounded-1 border",
      "border-sand-6 bg-sand-1 px-1.5 py-0.5 outline-none",
    ],
    dots: "inline-flex items-center",
    count: "ms-1 text-1 text-sand-11",
    popup: "flex max-h-72 flex-col overflow-y-auto",
    header: "text-1 text-sand-11",
    menu: "flex flex-col",
    menuItem: "flex min-w-0 items-center gap-2 py-1",
    name: "min-w-0 text-1 text-sand-12",
  },
  variants: {
    overflow: {
      popover: {
        trigger: [
          "cursor-pointer pointer-events-auto",
          "hover:bg-sand-3 data-popup-open:bg-sand-3",
          "focus-visible:ring-2 focus-visible:ring-sand-8 focus-visible:ring-offset-1 focus-visible:ring-offset-sand-1",
        ],
      },
      static: {
        trigger: "pointer-events-none",
      },
    },
  },
  defaultVariants: {
    overflow: "popover",
  },
});

// Categorical tag palette, step 9 only. gray is the sand solid so a tag dot
// never uses a status hue (red / green / amber).
export const tagDot = tv({
  base: "inline-block shrink-0 rounded-full",
  variants: {
    color: {
      indigo: "bg-indigo-9",
      sky: "bg-sky-9",
      cyan: "bg-cyan-9",
      teal: "bg-teal-9",
      grass: "bg-grass-9",
      gold: "bg-gold-9",
      orange: "bg-orange-9",
      crimson: "bg-crimson-9",
      plum: "bg-plum-9",
      violet: "bg-violet-9",
      gray: "bg-sand-9",
    },
    stacked: {
      true: [
        "size-2.5 ring-[1.5px] ring-sand-1",
        "group-hover:ring-sand-3 group-data-popup-open:ring-sand-3",
      ],
      false: "size-2",
    },
    overlap: {
      true: "-ms-1",
      false: "",
    },
  },
  defaultVariants: {
    stacked: false,
    overlap: false,
  },
});
