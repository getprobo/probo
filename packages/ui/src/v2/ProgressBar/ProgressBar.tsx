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

import type { ComponentProps } from "react";
import type { VariantProps } from "tailwind-variants/lite";

import { progressBar, progressBarSegment } from "./variants";

export type ProgressBarColor = NonNullable<VariantProps<typeof progressBarSegment>["color"]>;

export interface ProgressBarSegment {
  value: number;
  color: ProgressBarColor;
}

export type ProgressBarProps = Omit<ComponentProps<"div">, "children"> & {
  "total": number;
  "segments": ProgressBarSegment[];
  "aria-label": string;
};

export function ProgressBar(props: ProgressBarProps) {
  const { total, segments, className, ...rest } = props;

  return (
    <div role="img" className={progressBar({ className })} {...rest}>
      {total > 0 && segments.map((segment, index) => (
        <div
          key={index}
          className={progressBarSegment({ color: segment.color })}
          style={{ width: `${(segment.value / total) * 100}%` }}
        />
      ))}
    </div>
  );
}
