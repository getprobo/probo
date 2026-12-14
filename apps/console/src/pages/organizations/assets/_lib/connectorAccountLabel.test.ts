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

import { connectorAccountLabel } from "./connectorAccountLabel";

describe("connectorAccountLabel", () => {
  it("uses the display name when the account has one", () => {
    expect(connectorAccountLabel({
      name: "Production",
      externalAccountId: "111111111111",
    })).toBe("Production");
  });

  it("uses the raw id when the stored name is that id", () => {
    expect(connectorAccountLabel({
      name: "111111111111",
      externalAccountId: "111111111111",
    })).toBe("111111111111");
  });

  it("uses the raw id when the name is empty", () => {
    expect(connectorAccountLabel({
      name: "  ",
      externalAccountId: "111111111111",
    })).toBe("111111111111");
  });

  it("uses the display name when the external id is empty", () => {
    expect(connectorAccountLabel({
      name: "Production",
      externalAccountId: "  ",
    })).toBe("Production");
  });

  it("is empty when the name and the external id are blank", () => {
    expect(connectorAccountLabel({
      name: "  ",
      externalAccountId: "",
    })).toBeNull();
  });

  it("is empty when the asset has no account", () => {
    expect(connectorAccountLabel(null)).toBeNull();
    expect(connectorAccountLabel(undefined)).toBeNull();
  });
});
