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

import { campaignSourceLabel } from "./sourceLabel";

describe("campaignSourceLabel", () => {
  it("disambiguates accounts with the same name across providers", () => {
    expect(campaignSourceLabel({
      name: "GitHub",
      source: {
        name: "GitHub",
        providerName: "GitHub",
        accountName: "Acme",
      },
    })).toBe("GitHub · Acme");

    expect(campaignSourceLabel({
      name: "Render",
      source: {
        name: "Render",
        providerName: "Render",
        accountName: "Acme",
      },
    })).toBe("Render · Acme");
  });

  it("avoids repeating the provider name when it matches the account name", () => {
    expect(campaignSourceLabel({
      name: "GitHub",
      source: {
        name: "GitHub",
        providerName: "GitHub",
        accountName: "GitHub",
      },
    })).toBe("GitHub");
  });

  it("falls back to the source name for CSV sources without an account", () => {
    expect(campaignSourceLabel({
      name: "HR Export",
      source: {
        name: "HR CSV",
        providerName: null,
        accountName: null,
      },
    })).toBe("HR CSV");
  });

  it("falls back to the campaign source name when the source was deleted", () => {
    expect(campaignSourceLabel({
      name: "Archived Source",
      source: null,
    })).toBe("Archived Source");
  });
});
