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
  accessInventoryGrantsGraphqlFilter,
  defaultAccessInventoryGrantPresence,
  presenceFromSearchParams,
} from "./useAccessInventoryGrantsFilters";

describe("access inventory grants presence filter", () => {
  it("defaults to Present so disappeared grants stay hidden", () => {
    expect(presenceFromSearchParams(new URLSearchParams())).toBe(
      defaultAccessInventoryGrantPresence,
    );

    expect(accessInventoryGrantsGraphqlFilter({
      sourceId: null,
      presence: "PRESENT",
    })).toEqual({
      accessReviewSourceId: null,
      principalId: null,
      resourceId: null,
      presence: "PRESENT",
      includeDisappeared: null,
    });
  });

  it("maps All presence to includeDisappeared without a presence constraint", () => {
    expect(presenceFromSearchParams(new URLSearchParams("presence=all")))
      .toBe("ALL");

    expect(accessInventoryGrantsGraphqlFilter({
      sourceId: null,
      presence: "ALL",
    })).toEqual({
      accessReviewSourceId: null,
      principalId: null,
      resourceId: null,
      presence: null,
      includeDisappeared: true,
    });
  });

  it("maps Disappeared to presence and includeDisappeared", () => {
    expect(
      presenceFromSearchParams(new URLSearchParams("presence=disappeared")),
    ).toBe("DISAPPEARED");

    expect(accessInventoryGrantsGraphqlFilter({
      sourceId: "source-gid",
      presence: "DISAPPEARED",
    })).toEqual({
      accessReviewSourceId: "source-gid",
      principalId: null,
      resourceId: null,
      presence: "DISAPPEARED",
      includeDisappeared: true,
    });
  });

  it("treats the legacy includeDisappeared toggle as All", () => {
    expect(
      presenceFromSearchParams(new URLSearchParams("includeDisappeared=1")),
    ).toBe("ALL");
  });
});
