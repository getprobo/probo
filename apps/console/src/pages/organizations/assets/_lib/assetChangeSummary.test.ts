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

import {
  assetChangeSummary,
  assetChangeSummaryWithoutTags,
  assetTagChangeTable,
} from "./assetChangeSummary";

describe("assetChangeSummary", () => {
  it("says a created row was created", () => {
    expect(assetChangeSummary("CREATED", null, "{\"name\":\"Laptop\"}")).toEqual({ kind: "created" });
  });

  it("names the field an update changed", () => {
    expect(assetChangeSummary(
      "UPDATED",
      "{\"owner_profile_id\":\"old\"}",
      "{\"owner_profile_id\":\"new\"}",
    )).toEqual({
      kind: "updated",
      clauses: [{ field: "owner_profile_id", change: "changed" }],
    });
  });

  it("says a field that appears was added", () => {
    expect(assetChangeSummary("UPDATED", "{}", "{\"tags\":[\"aws/region:eu\"]}")).toEqual({
      kind: "updated",
      clauses: [{ field: "tags", change: "added", label: "aws/region:eu" }],
    });
  });

  it("names one tag that was added", () => {
    expect(assetChangeSummary(
      "UPDATED",
      "{}",
      "{\"tags\":\"aws/Environment:prod\"}",
    )).toEqual({
      kind: "updated",
      clauses: [{ field: "tags", change: "added", label: "aws/Environment:prod" }],
    });
  });

  it("names one tag that was removed", () => {
    expect(assetChangeSummary(
      "UPDATED",
      "{\"tags\":\"aws/Team:web\"}",
      "{}",
    )).toEqual({
      kind: "updated",
      clauses: [{ field: "tags", change: "removed", label: "aws/Team:web" }],
    });
  });

  it("lists added and removed tags for one history row", () => {
    expect(assetTagChangeTable(assetChangeSummary(
      "UPDATED",
      "{\"tags\":[\"aws/Team:web\",\"aws/region:eu\"]}",
      "{\"tags\":[\"aws/region:eu\",\"aws/Environment:dev\",\"aws/account:222\"]}",
    ))).toEqual({
      added: ["aws/Environment:dev", "aws/account:222"],
      removed: ["aws/Team:web"],
    });
  });

  it("names each tag when several change together", () => {
    expect(assetChangeSummary(
      "UPDATED",
      "{\"tags\":[\"aws/Team:web\",\"aws/region:eu\"]}",
      "{\"tags\":[\"aws/region:eu\",\"aws/Environment:dev\"]}",
    )).toEqual({
      kind: "updated",
      clauses: [
        { field: "tags", change: "added", label: "aws/Environment:dev" },
        { field: "tags", change: "removed", label: "aws/Team:web" },
      ],
    });
  });

  it("keeps deactivation as the sentence and adds the other fields", () => {
    expect(assetChangeSummary(
      "DEACTIVATED",
      "{\"status\":\"ACTIVE\",\"owner_profile_id\":\"old\"}",
      "{\"status\":\"DEACTIVATED\",\"owner_profile_id\":\"new\"}",
    )).toEqual({
      kind: "deactivated",
      clauses: [{ field: "owner_profile_id", change: "changed" }],
    });
  });

  it("skips a field that is present on both sides with the same value", () => {
    expect(assetChangeSummary(
      "UPDATED",
      "{\"last_seen_at\":\"2026-01-01T00:00:00Z\",\"name\":\"old\"}",
      "{\"last_seen_at\":\"2026-01-01T00:00:00Z\",\"name\":\"new\"}",
    )).toEqual({
      kind: "updated",
      clauses: [{ field: "name", change: "changed" }],
    });
  });

  it("does not fall back to a raw change type", () => {
    expect(assetChangeSummary("RENAMED", "not json", "{\"name\":\"x\"}")).toEqual({ kind: "recorded" });
  });

  it("drops named tag clauses and keeps the other fields", () => {
    const summary = assetChangeSummary(
      "UPDATED",
      "{\"name\":\"old\",\"tags\":[]}",
      "{\"name\":\"new\",\"tags\":[\"aws/Environment:prod\"]}",
    );

    expect(assetChangeSummaryWithoutTags(summary)).toEqual({
      kind: "updated",
      clauses: [{ field: "name", change: "changed" }],
    });
  });

  it("leaves a tag-only update with no text clauses", () => {
    const summary = assetChangeSummary(
      "UPDATED",
      "{}",
      "{\"tags\":[\"aws/Environment:prod\"]}",
    );

    expect(assetChangeSummaryWithoutTags(summary)).toEqual({
      kind: "updated",
      clauses: [],
    });
  });

  it("drops tag clauses from a deactivation", () => {
    const summary = assetChangeSummary(
      "DEACTIVATED",
      "{\"status\":\"ACTIVE\",\"tags\":[\"aws/Team:web\"]}",
      "{\"status\":\"DEACTIVATED\",\"tags\":[]}",
    );

    expect(summary).toEqual({
      kind: "deactivated",
      clauses: [{ field: "tags", change: "removed", label: "aws/Team:web" }],
    });
    expect(assetChangeSummaryWithoutTags(summary)).toEqual({
      kind: "deactivated",
      clauses: [],
    });
  });
});
