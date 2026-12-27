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
  assetListPagination,
  clearAssetListPagination,
  readAssetListCursors,
  replaceAssetListParams,
  setAssetListParam,
  writeAssetListAfter,
  writeAssetListBefore,
} from "./assetListCursors";

describe("readAssetListCursors", () => {
  it("omits empty cursors on the first page", () => {
    expect(readAssetListCursors(new URLSearchParams())).toEqual({
      after: null,
      before: null,
    });
    expect(readAssetListCursors(new URLSearchParams("after=&before="))).toEqual({
      after: null,
      before: null,
    });
  });

  it("lets after win when both cursors are present", () => {
    expect(readAssetListCursors(new URLSearchParams("after=next&before=prev"))).toEqual({
      after: "next",
      before: null,
    });
  });
});

describe("assetListPagination", () => {
  it("requests the first page when no cursor is set", () => {
    expect(assetListPagination(null, null, 50)).toEqual({
      first: 50,
      after: null,
      last: null,
      before: null,
    });
  });

  it("moves forward with after", () => {
    expect(assetListPagination("cursor", null, 50)).toEqual({
      first: 50,
      after: "cursor",
      last: null,
      before: null,
    });
  });

  it("moves backward with before", () => {
    expect(assetListPagination(null, "cursor", 10)).toEqual({
      first: null,
      after: null,
      last: 10,
      before: "cursor",
    });
  });
});

describe("asset list cursor writes", () => {
  it("stores after and drops before", () => {
    const params = new URLSearchParams("before=prev&q=db");
    writeAssetListAfter(params, "next");
    expect(params.toString()).toBe("q=db&after=next");
  });

  it("stores before and drops after", () => {
    const params = new URLSearchParams("after=next&q=db");
    writeAssetListBefore(params, "prev");
    expect(params.toString()).toBe("q=db&before=prev");
  });

  it("omits a blank cursor instead of writing it", () => {
    const params = new URLSearchParams("after=next&before=prev");
    writeAssetListAfter(params, "  ");
    expect(params.has("after")).toBe(false);
    expect(params.has("before")).toBe(false);
  });

  it("clears both cursors", () => {
    const params = new URLSearchParams("q=db&after=next&before=prev");
    clearAssetListPagination(params);
    expect(params.toString()).toBe("q=db");
  });

  it("clears cursors when a filter changes", () => {
    const params = new URLSearchParams("q=db&after=next&view=deactivated");
    setAssetListParam(params, "q", "disk");
    expect(params.get("q")).toBe("disk");
    expect(params.get("view")).toBe("deactivated");
    expect(params.has("after")).toBe(false);
    expect(params.has("before")).toBe(false);
  });

  it("clears both cursors when a filter is replaced", () => {
    const params = new URLSearchParams("q=db&after=next&before=prev");
    replaceAssetListParams(params, "provider", ["AWS"]);
    expect(params.get("q")).toBe("db");
    expect(params.getAll("provider")).toEqual(["AWS"]);
    expect(params.has("after")).toBe(false);
    expect(params.has("before")).toBe(false);
  });
});
