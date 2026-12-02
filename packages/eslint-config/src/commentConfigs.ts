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

import type { ESLint, Rule } from "eslint";
import type { Comment } from "estree";
import type { FlatConfig } from "typescript-eslint";

const DIRECTIVE = new RegExp(
  [
    "^\\s*(eslint-disable|eslint-enable|eslint |global |globals |@ts-|prettier-ignore|biome-ignore",
    "|istanbul ignore|c8 ignore|v8 ignore|@vite-ignore|webpack[A-Z]|#__PURE__|@__PURE__|@refresh",
    "|@jsx|@jsxImportSource|@vitest-environment|@jest-environment|i18next-extract|@generated",
    "|@relayHash|@flow|cspell:|stylelint-|trufflehog:ignore|gitleaks:allow|nosemgrep|NOSONAR)",
    "|^\\/\\s*<(reference|amd)",
  ].join(""),
);
const LICENSE = /Copyright \(c\)|Permission is hereby granted/;
const DEPRECATED = /(^|\n)\s*\*?\s*(@deprecated\b|Deprecated:)/;
const GENERATED = /@generated|Code generated .* DO NOT EDIT/;
const TAG = /^(FTR|FIX):/;

function firstContentLine(comment: Comment): string {
  for (const line of comment.value.split("\n")) {
    const s = line.trim().replace(/^\*+/, "").replace(/^\/+/, "").trim();
    if (s) return s;
  }
  return "";
}

// FTR: Mirrors the grouping of internal/commentlint so a block of
// adjacent line comments counts once, like the Go and YAML ratchet.
const commentTag: Rule.RuleModule = {
  meta: {
    type: "suggestion",
    docs: {
      description:
        "Require comments to start with FTR: (decision record) or FIX: (known shortcut)",
    },
    messages: {
      untagged:
        "Start this comment with FTR: when it records a non-obvious decision or FIX: when it marks a shortcut, or delete it if it restates the code.",
    },
    schema: [],
  },
  create(context) {
    const sourceCode = context.sourceCode;

    return {
      Program() {
        if (GENERATED.test(sourceCode.text.slice(0, 2000))) return;

        const isTrailing = (c: Comment) => {
          const before = sourceCode.getTokenBefore(c, { includeComments: false });
          return before !== null && before.loc.end.line === c.loc!.start.line;
        };
        const isDirective = (c: Comment) => DIRECTIVE.test(c.value);

        const groups: Comment[][] = [];
        for (const c of sourceCode.getAllComments()) {
          if ((c.type as string) === "Shebang") continue;
          const group = groups.at(-1);
          const prev = group?.at(-1);
          const joined
            = prev !== undefined
              && c.type === "Line"
              && prev.type === "Line"
              && !isTrailing(c)
              && !isTrailing(prev)
              && isDirective(c) === isDirective(prev)
              && c.loc!.start.line === prev.loc!.end.line + 1;
          if (joined) group!.push(c);
          else groups.push([c]);
        }

        for (const group of groups) {
          const first = group[0];
          const text = group.map(c => c.value).join("\n");
          if (isDirective(first) || LICENSE.test(text) || DEPRECATED.test(text)) continue;
          if (TAG.test(firstContentLine(first))) continue;
          if (first.type === "Block" && first.value.startsWith("*") && firstContentLine(first).startsWith("@")) continue;
          if (first.type === "Block" && first.value.startsWith("*") && !isTrailing(first)) {
            const after = sourceCode.getTokenAfter(first, { includeComments: false });
            if (after?.value === "export") continue;
          }
          context.report({ loc: first.loc!, messageId: "untagged" });
        }
      },
    };
  },
};

export const commentPlugin: ESLint.Plugin = {
  meta: { name: "@probo/eslint-config/comments" },
  rules: { "comment-tag": commentTag },
};

export const commentConfigs: FlatConfig.ConfigArray = [
  {
    plugins: { probo: commentPlugin },
    rules: { "probo/comment-tag": "error" },
  },
];
