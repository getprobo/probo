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

const badgeColors = ["neutral", "gold", "red", "green", "amber", "sky", "indigo"] as const;

export type TagBadgeColor = (typeof badgeColors)[number];

// A Map ignores Object.prototype, so a stored color named constructor
// or toString stays a custom color instead of becoming a function.
const aliases = new Map<string, TagBadgeColor>([
  ["blue", "indigo"],
  ["gray", "neutral"],
  ["grey", "neutral"],
  ["orange", "amber"],
  ["yellow", "amber"],
]);

// tagBadgeColor maps a stored tag color onto a kit badge hue. A custom
// value stays null so the chip can use that color as text on sand.
export function tagBadgeColor(color: string | null | undefined): TagBadgeColor | null {
  if (color == null) {
    return null;
  }

  const normalized = color.trim().toLowerCase();
  if (normalized === "") {
    return null;
  }

  if ((badgeColors as readonly string[]).includes(normalized)) {
    return normalized as TagBadgeColor;
  }

  return aliases.get(normalized) ?? null;
}
