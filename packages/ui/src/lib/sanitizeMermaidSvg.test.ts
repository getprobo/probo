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

import { JSDOM } from "jsdom";
import { afterAll, describe, expect, it, vi } from "vitest";

const { window } = new JSDOM("");

// DOMPurify binds to the global window when it is first imported.
vi.stubGlobal("window", window);

const { sanitizeMermaidSvg } = await import("./sanitizeMermaidSvg");

afterAll(() => {
  vi.unstubAllGlobals();
});

function diagram(label: string, extra = "") {
  return `<svg xmlns="http://www.w3.org/2000/svg" id="d1" viewBox="0 0 200 100">
    <style>#d1 .node rect { fill: #eee; }</style>
    <g class="node" transform="translate(10, 10)">
      <rect class="label-container" width="180" height="40"></rect>
      <foreignObject width="160" height="24"><div xmlns="http://www.w3.org/1999/xhtml" style="display: table-cell;"><span class="nodeLabel">${label}</span></div></foreignObject>
      <text dominant-baseline="middle">Plain text</text>
    </g>${extra}
  </svg>`;
}

function render(svg: string) {
  const container = window.document.createElement("div");
  container.innerHTML = sanitizeMermaidSvg(svg);
  return container;
}

describe("sanitizeMermaidSvg", () => {
  it("removes a form that would post a GraphQL mutation", () => {
    const container = render(
      diagram(
        `<form action="/api/connect/v1/graphql" method="post" enctype="multipart/form-data">
          <input type="hidden" name="operations" value="{}">
          <input type="hidden" name="map" value="{}">
          <button type="submit">Open document</button>
        </form>`,
      ),
    );

    expect(container.querySelector("svg")).not.toBeNull();
    expect(container.querySelector("form, input, button")).toBeNull();
    expect(container.innerHTML).not.toContain("/api/connect/v1/graphql");
  });

  it.each([
    ["button", `<button form="f" formaction="/x">Go</button>`],
    ["textarea", `<textarea name="operations">{}</textarea>`],
    ["select", `<select name="map"><option>{}</option></select>`],
    ["iframe", `<iframe src="/x"></iframe>`],
    ["object", `<object data="/x"></object>`],
    ["embed", `<embed src="/x">`],
    ["script", `<script>alert(1)</script>`],
  ])("removes %s elements from labels", (tag, label) => {
    const container = render(diagram(`before ${label}`));

    expect(container.querySelector(tag)).toBeNull();
    expect(container.querySelector(".nodeLabel")?.textContent).toContain("before");
  });

  it("removes event handlers and script URLs", () => {
    const container = render(
      diagram(
        `<b onclick="alert(1)">Label</b>`,
        `<a href="javascript:alert(1)"><rect onload="alert(1)" width="1" height="1"></rect></a>`,
      ),
    );

    expect(container.querySelector("b")?.textContent).toBe("Label");
    expect(container.innerHTML).not.toMatch(/onclick|onload|javascript:/);
  });

  it("keeps ordinary diagram markup", () => {
    const container = render(
      diagram(`<p>First<br><strong>bold</strong> <em>italic</em> <code>x</code></p>`),
    );

    expect(container.querySelector("style")?.textContent).toContain(".node rect");
    expect(container.querySelector("rect.label-container")?.getAttribute("width")).toBe("180");
    expect(container.querySelector("text")?.getAttribute("dominant-baseline")).toBe("middle");

    const label = container.querySelector("foreignObject .nodeLabel");
    expect(label?.querySelector("br")).not.toBeNull();
    expect(label?.querySelector("strong")?.textContent).toBe("bold");
    expect(label?.querySelector("em")?.textContent).toBe("italic");
    expect(label?.querySelector("code")?.textContent).toBe("x");
  });
});
