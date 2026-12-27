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

export const thirdPartyMultiSelect = tv({
  slots: {
    root: "flex w-full min-w-0 flex-col gap-2",
    selection: "flex w-full flex-col gap-2",
    selected: "flex min-w-0 items-center gap-2",
    selectedName: "min-w-0 flex-1 truncate !block",
    remove: "shrink-0",
    inlineSelection: "relative block w-full min-w-0 overflow-hidden",
    inlineParties: "flex items-center gap-2",
    inlineParty: "flex min-w-0 items-center gap-1",
    inlineCount: "absolute inset-0 truncate",
    placeholder: "text-sand-a10",
    party: "flex min-w-0 max-w-full items-center",
    partyName: "min-w-0 truncate",
    popup: "flex w-full min-w-64 flex-col gap-1",
    list: "flex max-h-64 flex-col gap-1 overflow-y-auto",
    more: "w-full",
    empty: "px-3 py-1.5",
  },
  variants: {
    size: {
      1: { party: "gap-1" },
      2: { party: "gap-2" },
    },
    multiple: {
      true: { inlineParties: "w-max" },
    },
    collapsed: {
      true: { inlineParties: "invisible" },
    },
  },
  defaultVariants: {
    size: 2,
  },
});
