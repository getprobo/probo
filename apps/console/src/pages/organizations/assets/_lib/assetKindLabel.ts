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

import type { TFunction } from "i18next";

// Kind ids are dotted paths (aws.ec2.instance). i18next uses that same
// separator, so the catalog nests one object per segment. A kind the
// catalog does not know stays the stored id.
export function assetKindLabel(
  kind: string | null | undefined,
  t: TFunction,
): string | null {
  if (kind == null) {
    return null;
  }

  const value = kind.trim();
  if (value === "") {
    return null;
  }

  return t(`list.kinds.${value}`, { defaultValue: value });
}

export function assetKindCountLabel(
  kind: string | null | undefined,
  count: number,
  t: TFunction,
): string | null {
  const singular = assetKindLabel(kind, t);
  if (singular == null || kind == null) {
    return null;
  }

  if (count === 1) {
    return singular;
  }

  const value = kind.trim();
  const plural = t(`regions.kindPlurals.${value}`, { defaultValue: "" });
  if (plural === "" || plural === `regions.kindPlurals.${value}`) {
    return singular;
  }

  return plural;
}

export function assetKindProvider(kind: string): string | null {
  const value = kind.trim();
  const separator = value.indexOf(".");
  if (separator <= 0) {
    return null;
  }

  return value.slice(0, separator).toUpperCase();
}
