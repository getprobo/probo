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

import { getSchema, getText, getTextSerializersFromSchema } from "@tiptap/core";
import type { TagParseRule } from "@tiptap/pm/model";
import { describe, expect, it } from "vitest";

import { richEditorHeaderFooterExtensions } from "./RichEditor";

const schema = getSchema(richEditorHeaderFooterExtensions);

function fakeElement(attributes: Record<string, string>): HTMLElement {
  return {
    getAttribute: (name: string) => attributes[name] ?? null,
  } as unknown as HTMLElement;
}

function parsedAttrs(nodeName: string, attributes: Record<string, string>) {
  const nodeType = schema.nodes[nodeName];
  const rule = nodeType.spec.parseDOM?.[0] as TagParseRule;
  const element = fakeElement(attributes);
  const ruleAttrs = typeof rule.getAttrs === "function" ? rule.getAttrs(element) : {};

  return { tag: rule.tag, attrs: ruleAttrs || {} };
}

describe("document field nodes", () => {
  it("renders the same markup as the Go HTML renderer", () => {
    const field = schema.nodes.documentField.create({ name: "pageNumber" });
    const logo = schema.nodes.organizationLogo.create({ height: 40 });

    expect(schema.nodes.documentField.spec.toDOM?.(field)).toEqual([
      "span",
      { "class": "document-field", "data-type": "document-field", "data-name": "pageNumber" },
      "{{pageNumber}}",
    ]);
    expect(schema.nodes.organizationLogo.spec.toDOM?.(logo)).toEqual([
      "span",
      { "class": "organization-logo", "data-type": "organization-logo", "data-height": "40" },
    ]);
  });

  it("omits the logo height when it is not set", () => {
    const logo = schema.nodes.organizationLogo.create();

    expect(schema.nodes.organizationLogo.spec.toDOM?.(logo)).toEqual([
      "span",
      { "class": "organization-logo", "data-type": "organization-logo" },
    ]);
  });

  it("parses the Go HTML renderer markup", () => {
    expect(parsedAttrs("documentField", { "data-name": "title" })).toEqual({
      tag: "span[data-type=\"document-field\"]",
      attrs: { name: "title" },
    });
    expect(parsedAttrs("organizationLogo", { "data-height": "40" })).toEqual({
      tag: "span[data-type=\"organization-logo\"]",
      attrs: { height: 40 },
    });
    expect(parsedAttrs("organizationLogo", {}).attrs).toEqual({});
  });

  it("writes the placeholder as plain text", () => {
    const doc = schema.nodes.doc.create(null, [
      schema.nodes.paragraph.create(null, [
        schema.text("Page "),
        schema.nodes.documentField.create({ name: "pageNumber" }),
      ]),
    ]);

    expect(getText(doc, { textSerializers: getTextSerializersFromSchema(schema) }))
      .toBe("Page {{pageNumber}}");
  });
});
