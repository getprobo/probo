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
  inventoryAssetListOrder,
  inventoryAssetListView,
  sameInventoryAssetListFilter,
  selectedProviders,
  writeInventoryAssetListOrder,
} from "./useInventoryAssetListFilters";

const listed = ["AWS", "GCP", "GOOGLE_WORKSPACE"] as const;

describe("sameInventoryAssetListFilter", () => {
  it("treats providers and kinds as unordered sets", () => {
    expect(sameInventoryAssetListFilter(
      { providers: ["AWS", "GCP"], kinds: ["instance", "bucket"] },
      { providers: ["GCP", " AWS "], kinds: ["bucket", "instance", "bucket"] },
    )).toBe(true);
  });

  it("sees a different member", () => {
    expect(sameInventoryAssetListFilter(
      { providers: ["AWS"], kinds: ["instance"] },
      { providers: ["AWS", "GCP"], kinds: ["instance"] },
    )).toBe(false);
  });

  it("sees the not-viewed filter", () => {
    expect(sameInventoryAssetListFilter(
      { unacknowledged: true },
      { unacknowledged: null },
    )).toBe(false);
  });
});

describe("inventoryAssetListView", () => {
  it("reads the not-viewed list", () => {
    expect(inventoryAssetListView("not-viewed")).toBe("not-viewed");
  });

  it("falls back to the active list", () => {
    expect(inventoryAssetListView("discovered")).toBe("active");
  });
});

describe("inventoryAssetListOrder", () => {
  it("defaults to last seen, newest first", () => {
    expect(inventoryAssetListOrder(null, null)).toEqual({
      field: "LAST_SEEN_AT",
      direction: "DESC",
    });
  });

  it("reads an ascending last-seen sort", () => {
    expect(inventoryAssetListOrder("lastSeen", "asc")).toEqual({
      field: "LAST_SEEN_AT",
      direction: "ASC",
    });
  });

  it("ignores any other column", () => {
    expect(inventoryAssetListOrder("name", "asc")).toEqual({
      field: "LAST_SEEN_AT",
      direction: "DESC",
    });
  });
});

describe("writeInventoryAssetListOrder", () => {
  it("omits the default direction", () => {
    const params = new URLSearchParams("sort=lastSeen&dir=asc&q=db");
    writeInventoryAssetListOrder(params, "DESC");
    expect(params.toString()).toBe("q=db");
  });

  it("records ascending last seen", () => {
    const params = new URLSearchParams("q=db");
    writeInventoryAssetListOrder(params, "ASC");
    expect(params.get("sort")).toBe("lastSeen");
    expect(params.get("dir")).toBe("asc");
  });
});

describe("selectedProviders", () => {
  it("keeps tokens the backend listed", () => {
    expect(selectedProviders(["AWS", " GCP ", "GOOGLE_WORKSPACE"], listed)).toEqual([
      "AWS",
      "GCP",
      "GOOGLE_WORKSPACE",
    ]);
  });

  it("drops tokens the backend did not list", () => {
    expect(selectedProviders(["BOGUS", "AWS", "GCP", "aws"], ["AWS"])).toEqual([
      "AWS",
    ]);
  });

  it("drops empty and repeated values", () => {
    expect(selectedProviders(["", " AWS ", "AWS", "  "], listed)).toEqual(["AWS"]);
  });
});
