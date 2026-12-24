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

import { isRecentlyDiscoveredAsset } from "./recentlyDiscovered";

describe("isRecentlyDiscoveredAsset", () => {
  it("marks a discovered row written at the last successful sync", () => {
    expect(isRecentlyDiscoveredAsset(
      "2026-12-24T10:00:00Z",
      "aws.ec2.instance",
      "2026-12-24T10:00:00Z",
    )).toBe(true);
  });

  it("leaves a typed row unmarked", () => {
    expect(isRecentlyDiscoveredAsset(
      "2026-12-24T10:01:00Z",
      null,
      "2026-12-24T10:00:00Z",
    )).toBe(false);
  });

  it("leaves a discovered row written before the sync unmarked", () => {
    expect(isRecentlyDiscoveredAsset(
      "2026-12-24T09:00:00Z",
      "aws.ec2.instance",
      "2026-12-24T10:00:00Z",
    )).toBe(false);
  });
});
