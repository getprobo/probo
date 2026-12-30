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
  creatableTagName,
  filterTagEditorItem,
  TAG_NAME_MAX_LENGTH,
  tagEditorItems,
  type TagEditorTag,
} from "./tagEditorItems";

function tag(id: string, name: string): TagEditorTag {
  return { id, name, color: null };
}

const catalog = [
  tag("prod", "Production"),
  tag("eu", "eu-west"),
];

describe("creatableTagName", () => {
  it("trims a usable name", () => {
    expect(creatableTagName("  Production  ")).toBe("Production");
  });

  it("rejects empty, oversized, markup, and control characters", () => {
    expect(creatableTagName("   ")).toBeNull();
    expect(creatableTagName("a".repeat(TAG_NAME_MAX_LENGTH))).toHaveLength(TAG_NAME_MAX_LENGTH);
    expect(creatableTagName("a".repeat(TAG_NAME_MAX_LENGTH + 1))).toBeNull();
    expect(creatableTagName("😀".repeat(25))).toBe("😀".repeat(25));
    expect(creatableTagName("😀".repeat(26))).toBeNull();
    expect(creatableTagName("5 < 10")).toBe("5 < 10");
    expect(creatableTagName("aws/<env>")).toBeNull();
    expect(creatableTagName("line\nbreak")).toBeNull();
    expect(creatableTagName("hid\u200bden")).toBeNull();
    expect(creatableTagName("over\u202eride")).toBeNull();
    expect(creatableTagName("c1\u0085")).toBeNull();
  });
});

describe("tagEditorItems", () => {
  it("keeps a selected tag that is not in the catalog", () => {
    const selected = tag("legacy", "Legacy");
    const items = tagEditorItems({
      options: catalog,
      value: [selected],
      query: "",
      canCreate: true,
    });

    expect(items.map(item => item.kind === "tag" ? item.tag.id : item.kind)).toEqual([
      "prod",
      "eu",
      "legacy",
    ]);
  });

  it("offers create only when the typed name is not already present", () => {
    const exact = tagEditorItems({
      options: catalog,
      value: [],
      query: "Production",
      canCreate: true,
    });
    const otherCase = tagEditorItems({
      options: catalog,
      value: [],
      query: "production",
      canCreate: true,
    });
    const closed = tagEditorItems({
      options: catalog,
      value: [],
      query: "Staging",
      canCreate: false,
    });

    expect(exact.some(item => item.kind === "create")).toBe(false);
    expect(otherCase).toContainEqual({ kind: "create", name: "production" });
    expect(closed.some(item => item.kind === "create")).toBe(false);
  });

  it("filters tags and keeps the create row", () => {
    const items = tagEditorItems({
      options: catalog,
      value: [],
      query: "prod",
      canCreate: true,
    });

    expect(items.filter(item => filterTagEditorItem(item, "prod")).map(item => (
      item.kind === "tag" ? item.tag.name : item.name
    ))).toEqual(["Production", "prod"]);
  });

  it("finds a tag in any letter case, whatever the language of the browser", () => {
    const hr = tag("hr", "İnsan Kaynakları");
    const scim = tag("scim", "SCIM");

    expect(filterTagEditorItem({ kind: "tag", tag: hr }, "insan")).toBe(true);
    expect(filterTagEditorItem({ kind: "tag", tag: scim }, "scim")).toBe(true);
    expect(filterTagEditorItem({ kind: "tag", tag: scim }, "insan")).toBe(false);
  });
});
