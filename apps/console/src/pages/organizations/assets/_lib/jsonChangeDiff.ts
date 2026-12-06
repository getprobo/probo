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

// A full left-by-right matrix allocates one cell per line pair. History
// payloads are aligned only near the diagonal, and a payload past this many
// lines is shown as two whole blocks instead of aligned.
export const JSON_CHANGE_DIFF_LINE_CAP = 400;

// Lines farther apart than this are not matched. A local insert or delete
// within the band still lines up with the unchanged lines around it.
export const JSON_CHANGE_DIFF_BAND = 32;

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
  if (left.length > JSON_CHANGE_DIFF_LINE_CAP || right.length > JSON_CHANGE_DIFF_LINE_CAP) {
    return wholeBlocks(left, right);
  }

  const lengthAt = commonLengths(left, right);
  const lines: ChangeDiffLine[] = [];
  let leftIndex = 0;
  let rightIndex = 0;

  while (leftIndex < left.length && rightIndex < right.length) {
    const diagonal = leftIndex - rightIndex;
    if (diagonal > JSON_CHANGE_DIFF_BAND) {
      lines.push({ kind: "added", text: right[rightIndex] });
      rightIndex += 1;
      continue;
    }

    if (-diagonal > JSON_CHANGE_DIFF_BAND) {
      lines.push({ kind: "removed", text: left[leftIndex] });
      leftIndex += 1;
      continue;
    }

    if (left[leftIndex] === right[rightIndex]) {
      lines.push({ kind: "same", text: left[leftIndex] });
      leftIndex += 1;
      rightIndex += 1;
      continue;
    }

    if (lengthAt(leftIndex + 1, rightIndex) >= lengthAt(leftIndex, rightIndex + 1)) {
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

function wholeBlocks(left: string[], right: string[]): ChangeDiffLine[] {
  const lines: ChangeDiffLine[] = [];

  for (const text of left) {
    lines.push({ kind: "removed", text });
  }

  for (const text of right) {
    lines.push({ kind: "added", text });
  }

  return lines;
}

function commonLengths(left: string[], right: string[]): (leftIndex: number, rightIndex: number) => number {
  const band = JSON_CHANGE_DIFF_BAND;
  const width = band * 2 + 1;
  const rows = Array.from({ length: left.length }, () => Array<number>(width).fill(0));

  const lengthAt = (leftIndex: number, rightIndex: number): number => {
    if (leftIndex < 0 || rightIndex < 0 || leftIndex >= left.length || rightIndex >= right.length) {
      return 0;
    }

    if (Math.abs(leftIndex - rightIndex) > band) {
      return 0;
    }

    return rows[leftIndex][rightIndex - leftIndex + band];
  };

  for (let leftIndex = left.length - 1; leftIndex >= 0; leftIndex -= 1) {
    const rightStart = Math.max(0, leftIndex - band);
    const rightEnd = Math.min(right.length - 1, leftIndex + band);

    for (let rightIndex = rightEnd; rightIndex >= rightStart; rightIndex -= 1) {
      const offset = rightIndex - leftIndex + band;
      if (left[leftIndex] === right[rightIndex]) {
        rows[leftIndex][offset] = lengthAt(leftIndex + 1, rightIndex + 1) + 1;
        continue;
      }

      rows[leftIndex][offset] = Math.max(
        lengthAt(leftIndex + 1, rightIndex),
        lengthAt(leftIndex, rightIndex + 1),
      );
    }
  }

  return lengthAt;
}

function splitLines(value: string): string[] {
  if (value === "") {
    return [];
  }

  return value.split("\n");
}
