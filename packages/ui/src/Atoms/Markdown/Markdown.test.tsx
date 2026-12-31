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

import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";

import { Markdown } from "./Markdown";

function html(content: string): string {
  return renderToStaticMarkup(<Markdown content={content} />);
}

describe("Markdown", () => {
  it("drops a role-change form hidden in uploaded content", () => {
    // The evidence-preview escalation: a full-screen overlay whose form posts
    // updateMembership under whoever opens the preview.
    const out = html(
      [
        "# Evidence",
        "",
        "<div style=\"position:fixed;inset:0;z-index:99999\">",
        "<form action=\"/api/connect/v1/graphql\" method=\"post\" enctype=\"multipart/form-data\" target=\"sink\">",
        "<input type=\"hidden\" name=\"operations\" value=\"{}\">",
        "<input type=\"hidden\" name=\"map\" value=\"{}\">",
        "<button type=\"submit\" style=\"position:fixed;inset:0;opacity:0\">ok</button>",
        "</form>",
        "<iframe name=\"sink\"></iframe>",
        "</div>",
      ].join("\n"),
    );

    expect(out).not.toMatch(/<form/);
    expect(out).not.toMatch(/<button/);
    expect(out).not.toMatch(/<iframe/);
    expect(out).not.toContain("name=\"operations\"");
    expect(out).not.toContain("/api/connect/v1/graphql");
  });

  it("removes scripts, event handlers and javascript: urls", () => {
    const out = html(
      [
        "<script>alert(1)</script>",
        "<img src=\"x\" onerror=\"alert(1)\">",
        "<a href=\"javascript:alert(1)\">x</a>",
      ].join("\n\n"),
    );

    expect(out).not.toMatch(/<script/);
    expect(out).not.toMatch(/onerror/);
    expect(out).not.toMatch(/javascript:/);
  });

  it("keeps ordinary formatting", () => {
    const out = html("# Title\n\nSome **bold** and *italic* and `code`.\n\n- one\n- two");

    expect(out).toContain("<h1");
    expect(out).toContain("<strong>bold</strong>");
    expect(out).toContain("<em>italic</em>");
    expect(out).toContain("<code>code</code>");
    expect(out).toContain("<li>");
  });

  it("keeps fenced code blocks and their language class", () => {
    // The pre override routes language-mermaid to a diagram, so the sanitizer
    // must keep language-* on code. A normal fence proves code blocks survive.
    const out = html("```bash\necho hi\n```");

    expect(out).toContain("<code");
    expect(out).toContain("language-bash");
    expect(out).toContain("echo hi");
  });
});
