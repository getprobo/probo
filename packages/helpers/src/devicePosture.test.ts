// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import { postureCheckLabel, postureValueLabel } from "./devicePosture";

const t = (key: string, options?: Record<string, unknown>) =>
  options === undefined ? key : `${key}:${JSON.stringify(options)}`;

describe("devicePosture", () => {
  it("resolves check labels under the given prefix", () => {
    expect(postureCheckLabel(t, "devices.postures", "DISK_ENCRYPTION")).toBe(
      "devices.postures.checks.diskEncryption",
    );
    expect(postureCheckLabel(t, "list.postures", "SCREEN_LOCK")).toBe(
      "list.postures.checks.screenLock",
    );
  });

  it("falls back to the raw key for an unknown check", () => {
    expect(postureCheckLabel(t, "devices.postures", "SOMETHING_NEW")).toBe(
      "SOMETHING_NEW",
    );
  });

  it("maps each value kind to its key", () => {
    const label = (value: Parameters<typeof postureValueLabel>[2]) =>
      postureValueLabel(t, "p", value);

    expect(label({ kind: "ON" })).toBe("p.values.on");
    expect(label({ kind: "OFF" })).toBe("p.values.off");
    expect(label({ kind: "IMMEDIATE" })).toBe("p.values.immediate");
    expect(label({ kind: "CONFIGURED" })).toBe("p.values.configured");
    expect(label({ kind: "NONE" })).toBe("p.values.none");
    expect(label({ kind: "SECONDS", number: 30 })).toBe(
      'p.values.seconds:{"seconds":30}',
    );
    expect(label({ kind: "SECONDS" })).toBe('p.values.seconds:{"seconds":0}');
    expect(label({ kind: "MIN_PASSWORD_LENGTH", number: 8 })).toBe(
      'p.values.minPasswordLength:{"length":8}',
    );
  });

  it("uses text values and falls back to unknown", () => {
    const label = (value: Parameters<typeof postureValueLabel>[2]) =>
      postureValueLabel(t, "p", value);

    expect(label({ kind: "TEXT", text: "Ubuntu 24.04" })).toBe("Ubuntu 24.04");
    expect(label({ kind: "TEXT", text: "" })).toBe("p.values.unknown");
    expect(label({ kind: "FUTURE_KIND" })).toBe("p.values.unknown");
  });
});
