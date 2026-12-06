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

import {
  JSON_CHANGE_DIFF_BAND,
  JSON_CHANGE_DIFF_LINE_CAP,
  jsonChangeDiff,
} from "./jsonChangeDiff";

describe("jsonChangeDiff", () => {
  it("diffs pretty-printed JSON by line", () => {
    const lines = jsonChangeDiff(
      "{\"name\":\"a\",\"amount\":1}",
      "{\"name\":\"b\",\"amount\":1}",
    );

    expect(lines).toEqual([
      { kind: "same", text: "{" },
      { kind: "removed", text: "  \"name\": \"a\"," },
      { kind: "added", text: "  \"name\": \"b\"," },
      { kind: "same", text: "  \"amount\": 1" },
      { kind: "same", text: "}" },
    ]);
  });

  it("treats a missing before payload as additions", () => {
    const lines = jsonChangeDiff(null, "{\"name\":\"Laptop\"}");

    expect(lines.every(line => line.kind === "added")).toBe(true);
    expect(lines.map(line => line.text).join("\n")).toBe("{\n  \"name\": \"Laptop\"\n}");
  });

  it("diffs text that is not JSON as written", () => {
    expect(jsonChangeDiff("old", "new")).toEqual([
      { kind: "removed", text: "old" },
      { kind: "added", text: "new" },
    ]);
  });

  it("aligns a change that stays inside the band", () => {
    const inserted = Array.from(
      { length: JSON_CHANGE_DIFF_BAND },
      (_, index) => `inserted-${index}`,
    );
    const lines = jsonChangeDiff(
      ["alpha", "beta", "gamma", "delta"].join("\n"),
      ["alpha", "beta", ...inserted, "gamma", "delta"].join("\n"),
    );

    expect(lines).toEqual([
      { kind: "same", text: "alpha" },
      { kind: "same", text: "beta" },
      ...inserted.map(text => ({ kind: "added" as const, text })),
      { kind: "same", text: "gamma" },
      { kind: "same", text: "delta" },
    ]);
  });

  it("emits whole blocks past the line cap", () => {
    const payloadLines = Array.from(
      { length: JSON_CHANGE_DIFF_LINE_CAP + 1 },
      (_, index) => `row-${index}`,
    );
    const payload = payloadLines.join("\n");

    expect(jsonChangeDiff(payload, payload)).toEqual([
      ...payloadLines.map(text => ({ kind: "removed" as const, text })),
      ...payloadLines.map(text => ({ kind: "added" as const, text })),
    ]);
  });
});
