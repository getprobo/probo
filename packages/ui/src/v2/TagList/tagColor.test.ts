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

import { resolveTagColor, TAG_COLORS } from "./tagColor";

describe("resolveTagColor", () => {
  it("accepts a palette name in any case", () => {
    for (const color of TAG_COLORS) {
      expect(resolveTagColor({ id: "other", color })).toBe(color);
      expect(resolveTagColor({ id: "other", color: color.toUpperCase() })).toBe(color);
    }
    expect(resolveTagColor({ id: "other", color: "Indigo" })).toBe("indigo");
    expect(resolveTagColor({ id: "other", color: "gRaY" })).toBe("gray");
  });

  it("hashes null, empty, hex, and unknown values from the id", () => {
    const id = "asset-1";
    const hashed = resolveTagColor({ id, color: null });

    expect(hashed).not.toBe("gray");
    expect(TAG_COLORS).toContain(hashed);
    expect(resolveTagColor({ id, color: "" })).toBe(hashed);
    expect(resolveTagColor({ id, color: "#ff0000" })).toBe(hashed);
    expect(resolveTagColor({ id, color: "banana" })).toBe(hashed);
    expect(resolveTagColor({ id, color: null })).toBe(hashed);
  });

  it("keeps the same colour for the same id", () => {
    const first = resolveTagColor({ id: "stable-tag", color: null });
    expect(resolveTagColor({ id: "stable-tag", color: "#abcdef" })).toBe(first);
    expect(resolveTagColor({ id: "stable-tag", color: "not-a-color" })).toBe(first);
    expect(resolveTagColor({ id: "different-tag", color: null })).not.toBe(first);
  });

  it("hashes inherited property names from the id", () => {
    const hashed = resolveTagColor({ id: "asset-1", color: null });
    for (const color of ["__proto__", "constructor", "toString"]) {
      const resolved = resolveTagColor({ id: "asset-1", color });
      expect(resolved).toBe(hashed);
      expect(typeof resolved).toBe("string");
    }
  });

  it("never chooses gray from the hash", () => {
    const unknowns = [null, "", "#ff0000", "banana", "not-a-color"] as const;
    for (let index = 0; index < 200; index += 1) {
      for (const color of unknowns) {
        expect(resolveTagColor({ id: `tag-${index}`, color })).not.toBe("gray");
      }
    }
  });
});
