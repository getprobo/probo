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

import { Node } from "@tiptap/core";
import { ReactNodeViewRenderer } from "@tiptap/react";

import { presentStrings, readNumberAttribute } from "./automergeMapping";
import { DocumentFieldNodeView, OrganizationLogoNodeView } from "./FieldNodeViews";

function logoAttrs(attributes: unknown): Record<string, number> {
  const height = readNumberAttribute(attributes, "height", Number.NaN);

  return Number.isFinite(height) ? { height } : {};
}

// DocumentFieldExtension is an inline atom that shows a value of the
// rendered document, such as the page number or the version.
export const DocumentFieldExtension = Node.create({
  name: "documentField",
  group: "inline",
  inline: true,
  atom: true,
  selectable: true,
  automerge: () => ({
    block: "document-field",
    isEmbed: true,
    attrParsers: {
      fromAutomerge: block => presentStrings(block.attrs, ["name"]),
      fromProsemirror: node => presentStrings(node.attrs, ["name"]),
    },
  }),
  addAttributes() {
    return {
      name: {
        default: null,
        parseHTML: element => element.getAttribute("data-name"),
        renderHTML: () => ({}),
      },
    };
  },
  parseHTML() {
    return [{ tag: "span[data-type=\"document-field\"]" }];
  },
  renderHTML({ node }) {
    const name = typeof node.attrs.name === "string" ? node.attrs.name : "";

    return [
      "span",
      { "class": "document-field", "data-type": "document-field", "data-name": name },
      `{{${name}}}`,
    ];
  },
  renderText({ node }) {
    return `{{${String(node.attrs.name ?? "")}}}`;
  },
  addNodeView() {
    return ReactNodeViewRenderer(DocumentFieldNodeView);
  },
});

// OrganizationLogoExtension is an inline atom that shows the organization's
// horizontal logo at a given height.
export const OrganizationLogoExtension = Node.create({
  name: "organizationLogo",
  group: "inline",
  inline: true,
  atom: true,
  selectable: true,
  automerge: () => ({
    block: "organization-logo",
    isEmbed: true,
    attrParsers: {
      fromAutomerge: block => logoAttrs(block.attrs),
      fromProsemirror: node => logoAttrs(node.attrs),
    },
  }),
  addAttributes() {
    return {
      height: {
        default: null,
        parseHTML: (element) => {
          const height = Number(element.getAttribute("data-height"));
          return Number.isFinite(height) && height > 0 ? height : null;
        },
        renderHTML: () => ({}),
      },
    };
  },
  parseHTML() {
    return [{ tag: "span[data-type=\"organization-logo\"]" }];
  },
  renderHTML({ node }) {
    const height = typeof node.attrs.height === "number" ? String(node.attrs.height) : undefined;

    return [
      "span",
      { "class": "organization-logo", "data-type": "organization-logo", "data-height": height },
    ];
  },
  addNodeView() {
    return ReactNodeViewRenderer(OrganizationLogoNodeView);
  },
});
