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

// Chip face is tagChipClassName(). Slots place the remove control and the popup rows.
export const tagEditor = tv({
  slots: {
    chips: "flex min-w-0 flex-1 flex-wrap items-center gap-1",
    chip: "max-w-full min-w-0",
    name: "min-w-0 truncate",
    option: "inline-flex min-w-0 items-center gap-2",
    optionName: "min-w-0 text-1 text-sand-12",
    create: "inline-flex min-w-0 items-center gap-2",
    createIcon: "size-3 shrink-0 text-sand-11",
    createLabel: "min-w-0 text-2 text-sand-12",
  },
});
