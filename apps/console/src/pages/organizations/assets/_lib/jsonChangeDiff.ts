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

export type ChangeDiffKind = "same" | "removed" | "added";

export interface ChangeDiffLine {
  kind: ChangeDiffKind;
  text: string;
}

// jsonChangeDiff pretty-prints both payloads and returns a line diff of that
// JSON. It does not interpret fields.
export function jsonChangeDiff(
  before: string | null | undefined,
  after: string | null | undefined,
): ChangeDiffLine[] {
  return diffLines(formatJSON(before), formatJSON(after));
}

function formatJSON(value: string | null | undefined): string {
  if (value == null || value === "") {
    return "";
  }

  try {
    return JSON.stringify(JSON.parse(value), null, 2);
  } catch {
    return value;
  }
}

function diffLines(before: string, after: string): ChangeDiffLine[] {
  const left = splitLines(before);
  const right = splitLines(after);
  const lengths = commonLengths(left, right);
  const lines: ChangeDiffLine[] = [];
  let leftIndex = 0;
  let rightIndex = 0;

  while (leftIndex < left.length && rightIndex < right.length) {
    if (left[leftIndex] === right[rightIndex]) {
      lines.push({ kind: "same", text: left[leftIndex] });
      leftIndex += 1;
      rightIndex += 1;
      continue;
    }

    if (lengths[leftIndex + 1][rightIndex] >= lengths[leftIndex][rightIndex + 1]) {
      lines.push({ kind: "removed", text: left[leftIndex] });
      leftIndex += 1;
      continue;
    }

    lines.push({ kind: "added", text: right[rightIndex] });
    rightIndex += 1;
  }

  while (leftIndex < left.length) {
    lines.push({ kind: "removed", text: left[leftIndex] });
    leftIndex += 1;
  }

  while (rightIndex < right.length) {
    lines.push({ kind: "added", text: right[rightIndex] });
    rightIndex += 1;
  }

  return lines;
}

function commonLengths(left: string[], right: string[]): number[][] {
  const lengths = Array.from({ length: left.length + 1 }, () => Array<number>(right.length + 1).fill(0));

  for (let leftIndex = left.length - 1; leftIndex >= 0; leftIndex -= 1) {
    for (let rightIndex = right.length - 1; rightIndex >= 0; rightIndex -= 1) {
      if (left[leftIndex] === right[rightIndex]) {
        lengths[leftIndex][rightIndex] = lengths[leftIndex + 1][rightIndex + 1] + 1;
        continue;
      }

      lengths[leftIndex][rightIndex] = Math.max(
        lengths[leftIndex + 1][rightIndex],
        lengths[leftIndex][rightIndex + 1],
      );
    }
  }

  return lengths;
}

function splitLines(value: string): string[] {
  if (value === "") {
    return [];
  }

  return value.split("\n");
}
