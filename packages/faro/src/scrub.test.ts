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

import { type TransportItem, TransportItemType } from "@grafana/faro-web-sdk";
import { describe, expect, it } from "vitest";

import { scrubTransportItem, scrubURLs } from "./scrub";

const page = "https://probo.example/auth/reset-password";
const leakyPage = `${page}?token=canary#canary`;

describe("scrubURLs", () => {
  it.each([
    ["a query string", `${page}?token=canary`, page],
    ["a fragment", `${page}#token=canary`, page],
    ["a query string and a fragment", leakyPage, page],
    ["a nested URL", `${page}?continue=https://a.example/?token=canary`, page],
    ["a rooted path", "/auth/reset-password?token=canary", "/auth/reset-password"],
    [
      "a URL inside a message",
      `Failed to load "${leakyPage}" twice`,
      `Failed to load "${page}" twice`,
    ],
  ])("strips %s", (_name, text, expected) => {
    expect(scrubURLs(text)).toBe(expected);
  });

  it.each([
    page,
    "Is this undefined? See issue #12",
    "Cannot read private member #token",
  ])("keeps %s", (text) => {
    expect(scrubURLs(text)).toBe(text);
  });
});

describe("scrubTransportItem", () => {
  it("scrubs the page URL without mutating the item", () => {
    const item: TransportItem = {
      type: TransportItemType.EVENT,
      meta: { page: { id: "/auth/reset-password", url: leakyPage } },
      payload: {
        name: "route_change",
        timestamp: "2026-12-30T00:00:00.000Z",
        attributes: { fromUrl: leakyPage, toUrl: page },
      },
    };

    const scrubbed = scrubTransportItem(item);

    expect(scrubbed).toEqual({
      type: TransportItemType.EVENT,
      meta: { page: { id: "/auth/reset-password", url: page } },
      payload: {
        name: "route_change",
        timestamp: "2026-12-30T00:00:00.000Z",
        attributes: { fromUrl: page, toUrl: page },
      },
    });
    expect(item.meta.page?.url).toBe(leakyPage);
  });

  it("scrubs stack frames", () => {
    const scrubbed = scrubTransportItem({
      type: TransportItemType.EXCEPTION,
      meta: {},
      payload: {
        type: "Error",
        value: `Cannot open ${leakyPage}`,
        timestamp: "2026-12-30T00:00:00.000Z",
        stacktrace: {
          frames: [{ filename: leakyPage, function: "?", lineno: 1, colno: 2 }],
        },
      },
    });

    expect(JSON.stringify(scrubbed)).not.toContain("canary");
    expect(scrubbed.payload).toMatchObject({
      stacktrace: {
        frames: [{ filename: page, function: "?", lineno: 1, colno: 2 }],
      },
    });
  });

  it("scrubs span attributes", () => {
    const span = {
      name: "HTTP GET",
      attributes: [{ key: "url.full", value: { stringValue: leakyPage } }],
    };
    const scrubbed = scrubTransportItem({
      type: TransportItemType.TRACE,
      meta: {},
      payload: { resourceSpans: [{ scopeSpans: [{ spans: [span] }] }] },
    } as unknown as TransportItem);

    expect(scrubbed.payload).toEqual({
      resourceSpans: [{
        scopeSpans: [{
          spans: [{
            name: "HTTP GET",
            attributes: [{ key: "url.full", value: { stringValue: page } }],
          }],
        }],
      }],
    });
  });
});
