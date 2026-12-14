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

import { describe, expect, it } from "vitest";

import { computeVisibleCount } from "./computeVisibleCount";

describe("computeVisibleCount", () => {
  it("returns 0 for an empty list", () => {
    expect(computeVisibleCount({
      chipWidths: [],
      gap: 4,
      available: 200,
      overflowWidth: () => 20,
    })).toBe(0);
  });

  it("returns every chip when they fit exactly", () => {
    expect(computeVisibleCount({
      chipWidths: [20, 30],
      gap: 4,
      available: 54,
      overflowWidth: () => {
        throw new Error("overflow is not needed when every chip fits");
      },
    })).toBe(2);
  });

  it("drops to a prefix when the row is one pixel short", () => {
    const seen: number[] = [];
    const visible = computeVisibleCount({
      chipWidths: [50, 50],
      gap: 10,
      available: 109,
      overflowWidth: (hidden) => {
        seen.push(hidden);
        return 20;
      },
    });

    expect(visible).toBe(1);
    expect(seen).toContain(1);
  });

  it("fits fewer chips when the overflow trigger grows", () => {
    const chipWidths = [40, 40, 40];
    const gap = 4;
    const available = 100;

    expect(computeVisibleCount({
      chipWidths,
      gap,
      available,
      overflowWidth: hidden => hidden === 1 ? 10 : 30,
    })).toBe(2);

    expect(computeVisibleCount({
      chipWidths,
      gap,
      available,
      overflowWidth: () => 30,
    })).toBe(1);
  });

  it("returns 0 when the first chip is wider than the row", () => {
    expect(computeVisibleCount({
      chipWidths: [80, 10],
      gap: 4,
      available: 70,
      overflowWidth: () => 16,
    })).toBe(0);
  });

  it("returns 0 when the trigger alone is wider than the row", () => {
    expect(computeVisibleCount({
      chipWidths: [10],
      gap: 4,
      available: 8,
      overflowWidth: () => 20,
    })).toBe(0);
  });

  it("keeps a prefix instead of skipping a long chip for later short ones", () => {
    expect(computeVisibleCount({
      chipWidths: [30, 10, 10],
      gap: 0,
      available: 48,
      overflowWidth: () => 15,
    })).toBe(1);

    expect(computeVisibleCount({
      chipWidths: [90, 10, 10],
      gap: 0,
      available: 40,
      overflowWidth: () => 12,
    })).toBe(0);
  });

  it("treats a half pixel over the row as still fitting", () => {
    expect(computeVisibleCount({
      chipWidths: [10],
      gap: 0,
      available: 9.5,
      overflowWidth: () => 0,
    })).toBe(1);

    expect(computeVisibleCount({
      chipWidths: [10],
      gap: 0,
      available: 9.4,
      overflowWidth: () => 0,
    })).toBe(0);
  });
});
