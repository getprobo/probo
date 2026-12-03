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
const LOOSE_TAG = /^(?:[Ff][Tt][Rr]|[Ff][Ii][Xx])\s*:|^FTR\b/;
const STRICT_TAG = /^(FTR|FIX): \S/;
const EXCUSE = /^(TODO|FIXME|XXX|HACK)\b/;
const MAX_TAUTOLOGY_WORDS = 6;
const STOP_WORDS = new Set([
  "a", "an", "the", "of", "to", "for", "and", "or", "in", "on", "at", "by", "with",
  "from", "into", "is", "are", "be", "this", "that", "it", "its", "as", "all", "each",
]);

function contentLines(group: Comment[]): string[] {
  const lines = group
    .flatMap(c => c.value.split("\n"))
    .map(line => line.trim().replace(/^\*+/, "").replace(/^\/+/, "").replace(/\*\/$/, "").trim());
  while (lines.length > 0 && lines[0] === "") lines.shift();
  while (lines.length > 0 && lines.at(-1) === "") lines.pop();
  return lines;
}

function codeWords(code: string): string[] {
  return (code.match(/[A-Za-z0-9]+/g) ?? []).flatMap(ident =>
    ident
      .replace(/([a-z])([A-Z])/g, "$1 $2")
      .replace(/([A-Z])([A-Z][a-z])/g, "$1 $2")
      .replace(/([0-9])([A-Za-z])|([A-Za-z])([0-9])/g, "$1$3 $2$4")
      .toLowerCase()
      .split(" "),
  );
}

function sameWord(a: string, b: string): boolean {
  if (a === b) return true;
  const [short, long] = a.length > b.length ? [b, a] : [a, b];
  return short.length >= 3 && long.startsWith(short) && long.length - short.length <= 3;
}

// FTR: Same narrow heuristic as internal/commentlint (Tautology): at most six
// significant words, every one of them found in the annotated line, so CI
// only flags comments that are certainly restating the code.
function isTautology(comment: string, code: string): boolean {
  if (code.trim() === "") return false;
  const words = (comment.match(/[A-Za-z]+|[0-9]+/g) ?? [])
    .map(w => w.toLowerCase())
    .filter(w => !STOP_WORDS.has(w));
  if (words.length === 0 || words.length > MAX_TAUTOLOGY_WORDS) return false;
  const code_ = codeWords(code);
  return words.every(w => code_.some(cw => sameWord(w, cw)));
}

// Mirrors the grouping of internal/commentlint so a block of
// adjacent line comments is judged once, like the Go and YAML check.
const commentCheck: Rule.RuleModule = {
  meta: {
    type: "suggestion",
    docs: {
      description:
        "Require well-formed FTR:/FIX: tags, FIX: on TODO-style comments, and no comments that restate the code",
    },
    messages: {
      invalidTag: "Write the tag as \"FTR: \" or \"FIX: \" in capitals, followed by text.",
      excuse: "Start this TODO-style comment with FIX: instead.",
      tautology: "This comment restates the code next to it; delete it.",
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
        const annotatedLine = (group: Comment[]): string => {
          const first = group[0];
          const last = group.at(-1)!;
          if (isTrailing(first)) {
            return sourceCode.lines[first.loc!.start.line - 1].slice(0, first.loc!.start.column);
          }
          let token = sourceCode.getTokenAfter(last, { includeComments: false });
          while (token !== null && token.loc.start.line <= last.loc!.end.line) {
            token = sourceCode.getTokenAfter(token, { includeComments: false });
          }
          return token === null ? "" : sourceCode.lines[token.loc.start.line - 1];
        };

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
          const lines = contentLines(group);
          if (lines.length === 0) continue;
          const jsdoc = first.type === "Block" && first.value.startsWith("*");
          if (jsdoc && lines[0].startsWith("@")) continue;
          if (jsdoc && !isTrailing(first)) {
            const after = sourceCode.getTokenAfter(first, { includeComments: false });
            if (after?.value === "export") continue;
          }
          if (LOOSE_TAG.test(lines[0]) && !STRICT_TAG.test(lines[0])) {
            context.report({ loc: first.loc!, messageId: "invalidTag" });
          } else if (TAG.test(lines[0])) {
            continue;
          } else if (EXCUSE.test(lines[0])) {
            context.report({ loc: first.loc!, messageId: "excuse" });
          } else if (lines.length === 1 && isTautology(lines[0], annotatedLine(group))) {
            context.report({ loc: first.loc!, messageId: "tautology" });
          }
        }
      },
    };
  },
};

export const commentPlugin: ESLint.Plugin = {
  meta: { name: "@probo/eslint-config/comments" },
  rules: { "comment-check": commentCheck },
};

export const commentConfigs: FlatConfig.ConfigArray = [
  {
    plugins: { probo: commentPlugin },
    rules: { "probo/comment-check": "error" },
  },
];
