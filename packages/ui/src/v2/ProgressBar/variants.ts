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

export const progressBar = tv({
  base: "flex h-1.5 w-full overflow-hidden rounded-full bg-sand-3",
});

export const progressBarSegment = tv({
  base: "h-full",
  variants: {
    color: {
      neutral: "bg-sand-9",
      green: "bg-green-9",
      amber: "bg-amber-9",
      red: "bg-red-9",
      sky: "bg-sky-9",
      indigo: "bg-indigo-9",
    },
  },
  defaultVariants: {
    color: "neutral",
  },
});

export const progressBarSkeleton = tv({
  base: "h-1.5 w-full shrink-0 animate-pulse rounded-full bg-sand-3",
});
