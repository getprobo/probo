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

import DOMPurify, { type Config } from "dompurify";

// Diagram source is written by any member who can suggest a document change,
// and is rendered in the session of whoever opens it. Mermaid's own strict
// mode keeps forms and buttons in labels, so only text formatting is allowed
// here. Never add an element that can submit, navigate a frame, or load code.
const labelTags = [
  "b",
  "br",
  "code",
  "del",
  "div",
  "em",
  "i",
  "li",
  "ol",
  "p",
  "pre",
  "s",
  "small",
  "span",
  "strong",
  "sub",
  "sup",
  "u",
  "ul",
];

const sanitizeConfig: Config = {
  USE_PROFILES: { svg: true, svgFilters: true, mathMl: true },
  // Mermaid draws HTML labels inside foreignObject, which DOMPurify drops
  // unless it is allowed and declared as an HTML integration point.
  ADD_TAGS: ["foreignobject", ...labelTags],
  ADD_ATTR: ["dominant-baseline"],
  HTML_INTEGRATION_POINTS: { foreignobject: true },
};

export function sanitizeMermaidSvg(svg: string): string {
  return DOMPurify.sanitize(svg, sanitizeConfig);
}
