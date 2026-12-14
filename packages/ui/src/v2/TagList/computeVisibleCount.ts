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

export interface ComputeVisibleCountInput {
  chipWidths: readonly number[];
  overflowWidth: (hidden: number) => number;
  gap: number;
  available: number;
}

// Subpixel layout can miss an exact fit by a fraction of a pixel.
const FIT_TOLERANCE_PX = 0.5;

// Largest prefix of chips that fits with the overflow trigger for the rest.
// Returns the full length when every chip fits, or 0 when only the trigger
// (or not even the trigger) fits. Never skips a chip to fit a later one.
export function computeVisibleCount(input: ComputeVisibleCountInput): number {
  const { chipWidths, overflowWidth, gap, available } = input;
  const count = chipWidths.length;
  if (count === 0) {
    return 0;
  }

  const limit = available + FIT_TOLERANCE_PX;
  if (sumWidths(chipWidths, count) + gap * (count - 1) <= limit) {
    return count;
  }

  let prefixWidth = 0;
  let visible = 0;
  for (let prefix = 0; prefix < count; prefix += 1) {
    const hidden = count - prefix;
    const used = prefixWidth + gap * prefix + overflowWidth(hidden);
    if (used <= limit) {
      visible = prefix;
    }
    prefixWidth += chipWidths[prefix] ?? 0;
  }
  return visible;
}

function sumWidths(widths: readonly number[], count: number): number {
  let total = 0;
  for (let index = 0; index < count; index += 1) {
    total += widths[index] ?? 0;
  }
  return total;
}
