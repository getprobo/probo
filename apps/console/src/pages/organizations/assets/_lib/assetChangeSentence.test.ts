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

import { describe, expect, it } from "vitest";

import { assetChangeSentence } from "./assetChangeSentence";
import { assetChangeSummary } from "./assetChangeSummary";

function catalog(key: string, values?: Record<string, string>): string {
  if (key === "list.join.pair") {
    return `${values?.first ?? ""} // ${values?.second ?? ""}`;
  }

  if (key === "list.join.earlier") {
    return `${values?.earlier ?? ""} / ${values?.next ?? ""}`;
  }

  if (key === "list.join.last") {
    return `${values?.earlier ?? ""} // ${values?.last ?? ""}`;
  }

  if (values?.field != null) {
    return `${key}:${values.field}`;
  }

  return key;
}

describe("assetChangeSentence", () => {
  it("names an added tag with the added sentence", () => {
    const summary = assetChangeSummary(
      "UPDATED",
      "{}",
      "{\"tags\":\"aws/Environment:prod\"}",
    );

    expect(assetChangeSentence(summary, catalog)).toBe(
      "details.history.sentences.added:aws/Environment:prod",
    );
  });

  it("names a removed tag with the removed sentence", () => {
    const summary = assetChangeSummary(
      "UPDATED",
      "{\"tags\":\"aws/Team:web\"}",
      "{}",
    );

    expect(assetChangeSentence(summary, catalog)).toBe(
      "details.history.sentences.removed:aws/Team:web",
    );
  });

  it("joins several tag sentences with the catalog keys", () => {
    const summary = assetChangeSummary(
      "UPDATED",
      "{\"tags\":[\"aws/Team:web\"]}",
      "{\"tags\":[\"aws/Environment:dev\",\"aws/region:eu\"]}",
    );

    expect(assetChangeSentence(summary, catalog)).toBe(
      "details.history.sentences.added:aws/Environment:dev / details.history.sentences.added:aws/region:eu // details.history.sentences.removed:aws/Team:web",
    );
  });
});
