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

import { assetChangeHistory, assetChangeLine } from "./_components/variants";
import { type ChangeDiffKind, jsonChangeDiff } from "./_lib/jsonChangeDiff";

export interface AssetChangeDiffProps {
  before: string | null | undefined;
  after: string | null | undefined;
  label: string;
}

export function AssetChangeDiff({ before, after, label }: AssetChangeDiffProps) {
  const { diff } = assetChangeHistory();
  const lines = jsonChangeDiff(before, after);

  return (
    <pre
      className={diff()}
      aria-label={label}
    >
      {lines.map((line, index) => (
        <span key={`${index}-${line.kind}`} className={assetChangeLine({ kind: line.kind })}>
          {lineMark(line.kind)}
          {line.text}
        </span>
      ))}
    </pre>
  );
}

function lineMark(kind: ChangeDiffKind): string {
  if (kind === "removed") {
    return "- ";
  }

  if (kind === "added") {
    return "+ ";
  }

  return "  ";
}
