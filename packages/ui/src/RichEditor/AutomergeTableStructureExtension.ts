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

import { Extension } from "@tiptap/core";

export const AutomergeTableStructureExtension = Extension.create({
  name: "automergeTableStructure",

  addGlobalAttributes() {
    return [
      {
        types: [
          "automergeUnknownBlock",
          "blockquote",
          "codeBlock",
          "heading",
          "listItem",
          "paragraph",
          "taskItem",
        ],
        attributes: {
          isAmgBlock: {
            default: false,
            rendered: false,
            keepOnSplit: true,
          },
          unknownAttrs: {
            default: null,
            rendered: false,
          },
        },
      },
      {
        types: [
          "file",
          "horizontalRule",
          "image",
          "pageBreak",
          "table",
          "tableRow",
          "tableCell",
          "tableHeader",
        ],
        attributes: {
          isAmgBlock: {
            default: true,
            rendered: false,
            keepOnSplit: true,
          },
          // Carries suggestion splits on rows, cells and embeds.
          unknownAttrs: {
            default: null,
            rendered: false,
            keepOnSplit: false,
          },
        },
      },
    ];
  },
});
