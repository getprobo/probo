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

import { writeFileSync } from "node:fs";
import { ESLint } from "eslint";

// Keeps the usual log output and saves errors for reviewdog in one pass.
export default async function format(results, context) {
  const diagnostics = results.flatMap((result) =>
    result.messages
      .filter((message) => message.severity === 2)
      .map((message) =>
        JSON.stringify({
          message: message.message,
          severity: "ERROR",
          source: { name: "eslint" },
          code: message.ruleId ? { value: message.ruleId } : undefined,
          location: {
            path: result.filePath,
            range: {
              start: { line: message.line || 1, column: message.column || 1 },
            },
          },
        }),
      ),
  );

  writeFileSync(
    process.env.ESLINT_REVIEWDOG_REPORT,
    diagnostics.map((line) => `${line}\n`).join(""),
  );

  const stylish = await new ESLint().loadFormatter("stylish");
  return stylish.format(results, context);
}
