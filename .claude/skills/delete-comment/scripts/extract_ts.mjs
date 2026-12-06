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

// Prints every comment of the tracked TS/TSX/JS/MJS files as JSON lines
// (file, lang, start, end, start_offset, end_offset, style, trailing, text,
// next, kind, exempt), the input of classify.py.
//
// Usage (from the repository root):
//   node .claude/skills/delete-comment/scripts/extract_ts.mjs [path...]
//   node .claude/skills/delete-comment/scripts/extract_ts.mjs --verify <rev>
//
// --verify compares the token stream of every TS/JS file modified since
// <rev> with its version at <rev> and exits 1 when anything but comments
// changed.

import { execFileSync } from "node:child_process";
import fs from "node:fs";
import { createRequire } from "node:module";
import path from "node:path";

const require = createRequire(path.resolve("package.json"));
const ts = require("typescript");

const EXT = /\.(ts|tsx|js|jsx|mjs|cjs)$/;
const EXCLUDE =
  /(^|\/)(node_modules|vendor|__generated__|testdata|dist)\/|^pkg\/automerge\/internal\/testsupport\/reference\/|\.min\.|\.d\.ts$/;
const DIRECTIVE =
  /^(\/\/|\/\*+)\s*(eslint-disable|eslint-enable|eslint |global |globals |@ts-|prettier-ignore|biome-ignore|istanbul ignore|c8 ignore|v8 ignore|@vite-ignore|webpack[A-Z]|#__PURE__|@__PURE__|@refresh|@jsx|@jsxImportSource|@vitest-environment|@jest-environment|i18next-extract|@generated|@relayHash|@flow|cspell:|stylelint-|trufflehog:ignore|gitleaks:allow|nosemgrep|NOSONAR)|^\/\/\/\s*<(reference|amd)|^#!/;
const LICENSE = /Copyright \(c\)|Permission is hereby granted/;
const DEPRECATED = /(^|\n)\s*(\/\*\*|\*|\/\/)?\s*(@deprecated\b|Deprecated:)/;
const TAG = /^(FTR|FIX):/;

function scriptKind(file) {
  const ext = path.extname(file);
  if (ext === ".tsx") return ts.ScriptKind.TSX;
  if (ext === ".jsx") return ts.ScriptKind.JSX;
  if (ext === ".ts") return ts.ScriptKind.TS;
  return ts.ScriptKind.JS;
}

export function contentLines(text) {
  const out = text.split("\n").map((l) =>
    l
      .trim()
      .replace(/^(\{\/\*|\/\*\*?|\/\/+|\*\/|\*)/, "")
      .replace(/(\*\/\}?)\s*$/, "")
      .replace(/^\s*\*\s?/, "")
      .trim(),
  );
  while (out.length && !out[0]) out.shift();
  while (out.length && !out.at(-1)) out.pop();
  return out;
}

function collectRanges(sf, text) {
  const seen = new Map();
  const add = (ranges) => {
    for (const r of ranges ?? []) if (!seen.has(r.pos)) seen.set(r.pos, r);
  };
  const visit = (node) => {
    add(ts.getLeadingCommentRanges(text, node.pos));
    add(ts.getTrailingCommentRanges(text, node.end));
    if (node.kind === ts.SyntaxKind.JsxText) return;
    for (const k of node.getChildren(sf)) visit(k);
  };
  visit(sf);
  add(ts.getLeadingCommentRanges(text, sf.endOfFileToken.pos));
  return [...seen.values()].sort((a, b) => a.pos - b.pos);
}

export function scan(file, text) {
  const sf = ts.createSourceFile(file, text, ts.ScriptTarget.Latest, true, scriptKind(file));
  if (/@generated|Code generated .* DO NOT EDIT/.test(text.slice(0, 2000))) return [];

  const lines = text.split("\n");
  const lineOf = (pos) => sf.getLineAndCharacterOfPosition(pos).line + 1;
  let bytePos = 0;
  let byteAt = 0;
  const toByte = (pos) => {
    byteAt += Buffer.byteLength(text.slice(bytePos, pos));
    bytePos = pos;
    return byteAt;
  };

  const items = collectRanges(sf, text).map((r) => {
    const start = lineOf(r.pos);
    const lineStart = sf.getPositionOfLineAndCharacter(start - 1, 0);
    const before = text.slice(lineStart, r.pos);
    const raw = text.slice(r.pos, r.end);
    const block = r.kind === ts.SyntaxKind.MultiLineCommentTrivia;
    const jsx = block && /\{\s*$/.test(before) && /^\s*\}/.test(text.slice(r.end, r.end + 20));
    return {
      pos: r.pos,
      end: r.end,
      start,
      endLine: lineOf(r.end),
      raw,
      block,
      jsx,
      trailing: before.trim() !== "" && !(jsx && before.trim() === "{"),
      directive: DIRECTIVE.test(raw),
    };
  });

  const out = [];
  const emit = (group) => {
    const first = group[0];
    const last = group.at(-1);
    const rec = {
      file,
      lang: /\.(tsx|jsx)$/.test(file) ? "tsx" : /\.ts$/.test(file) ? "ts" : "js",
      start: first.start,
      end: last.endLine,
      start_offset: toByte(first.pos),
      end_offset: toByte(last.end),
      style: first.jsx ? "jsx" : first.block ? (first.raw.startsWith("/**") ? "jsdoc" : "block") : "line",
      trailing: first.trailing,
      text: group.map((g) => g.raw).join("\n"),
    };
    const next = [];
    if (first.trailing) next.push(text.slice(sf.getPositionOfLineAndCharacter(first.start - 1, 0), first.pos).trim());
    for (let i = rec.end; i < lines.length && next.length < 3; i++) {
      const t = lines[i].trim();
      if (!t || /^(\/\/|\/\*|\*|\{\/\*)/.test(t)) continue;
      next.push(t);
    }
    rec.next = next.join("\n");
    const exportedNext = /^export\b/.test(next[0] || "") && !first.trailing;
    rec.kind = first.jsx ? "jsx" : first.trailing ? "trailing" : exportedNext ? "doc_exported" : first.block ? "doc_unexported" : "inline";
    if (first.directive) rec.exempt = "directive";
    else if (LICENSE.test(rec.text)) rec.exempt = "license";
    else if (rec.style === "jsdoc" && exportedNext) rec.exempt = "exported_doc";
    else if (DEPRECATED.test(rec.text)) rec.exempt = "deprecated";
    const content = contentLines(rec.text);
    if (!rec.exempt && rec.style === "jsdoc" && (content[0] || "").startsWith("@")) rec.exempt = "directive";
    const tag = content.length ? TAG.exec(content[0]) : null;
    if (tag) rec.tag = tag[1];
    out.push(rec);
  };

  let group = [];
  for (const it of items) {
    const prev = group.at(-1);
    const joined =
      prev && !it.block && !prev.block && !it.trailing && !prev.trailing && it.directive === prev.directive && it.start === prev.endLine + 1;
    if (prev && !joined) {
      emit(group);
      group = [];
    }
    group.push(it);
  }
  if (group.length) emit(group);
  return out;
}

function tokens(file, text) {
  const sf = ts.createSourceFile(file, text, ts.ScriptTarget.Latest, true, scriptKind(file));
  const out = [];
  const visit = (node) => {
    if (node.kind >= ts.SyntaxKind.FirstJSDocNode && node.kind <= ts.SyntaxKind.LastJSDocNode) return;
    const kids = node.getChildren(sf);
    if (kids.length === 0) {
      out.push(`${node.kind}:${node.getText(sf)}`);
      return;
    }
    for (const k of kids) visit(k);
  };
  visit(sf);
  return out;
}

function git(...args) {
  return execFileSync("git", args, { encoding: "utf8", maxBuffer: 1 << 30 });
}

function verify(rev) {
  const files = git("diff", "--name-only", "--diff-filter=M", "--no-renames", rev, "--")
    .split("\n")
    .filter((f) => EXT.test(f));
  const changed = [];
  for (const f of files) {
    const before = git("show", `${rev}:${f}`);
    const after = fs.readFileSync(f, "utf8");
    const a = tokens(f, before);
    const b = tokens(f, after);
    if (a.length !== b.length || a.some((t, i) => t !== b[i])) changed.push(f);
  }
  for (const f of changed) console.log(`${f}: code changed, not only comments`);
  console.log(`extract_ts: ${files.length - changed.length} TS/JS files changed only in comments, ${changed.length} changed code`);
  process.exit(changed.length ? 1 : 0);
}

const args = process.argv.slice(2);
if (args[0] === "--verify") {
  verify(args[1]);
} else {
  const prefixes = args.map((p) => p.replace(/^\.\//, "").replace(/\/$/, ""));
  const files = git("ls-files", "-z")
    .split("\0")
    .filter((f) => EXT.test(f) && !EXCLUDE.test(f))
    .filter((f) => !prefixes.length || prefixes.some((p) => f === p || f.startsWith(p + "/")));
  for (const f of files) {
    let text;
    try {
      text = fs.readFileSync(f, "utf8");
    } catch {
      continue;
    }
    for (const r of scan(f, text)) process.stdout.write(JSON.stringify(r) + "\n");
  }
}
