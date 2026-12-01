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

// Writes the PDF renderer's assets into assets/ from the npm packages the apps
// use, so both sides load the same font and Mermaid files:
//   - fonts.css: the apps' @font-face rules with each woff2 file inlined as a
//     data URL, because the renderer's Chrome may not reach probod;
//   - mermaid.min.js: the Mermaid browser build.

import { copyFile, mkdir, readFile, writeFile } from "node:fs/promises";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const require = createRequire(import.meta.url);
const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const assets = join(root, "assets");

const fontStylesheets = [
  "@fontsource-variable/inter/index.css",
  "@fontsource/dejavu-mono/400.css",
  "@fontsource/dejavu-mono/700.css",
];

const srcPattern = /src:\s*([^;]+);/g;
const woff2Pattern = /url\(\.\/files\/([^)]+\.woff2)\)\s*format\('([^']+)'\)/;

async function inlineFonts(specifier) {
  const path = require.resolve(specifier);
  const css = await readFile(path, "utf8");
  const replacements = [];

  for (const match of css.matchAll(srcPattern)) {
    const woff2 = woff2Pattern.exec(match[1]);
    if (!woff2) {
      throw new Error(`${specifier}: no woff2 source in ${match[0]}`);
    }

    const font = await readFile(join(dirname(path), "files", woff2[1]));
    const url = `data:font/woff2;base64,${font.toString("base64")}`;
    replacements.push([match[0], `src: url(${url}) format('${woff2[2]}');`]);
  }

  return replacements.reduce((result, [from, to]) => result.replace(from, to), css);
}

await mkdir(assets, { recursive: true });

const fonts = await Promise.all(fontStylesheets.map(inlineFonts));
await writeFile(join(assets, "fonts.css"), fonts.join("\n"));

await copyFile(require.resolve("mermaid/dist/mermaid.min.js"), join(assets, "mermaid.min.js"));
