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

export const TAG_COLORS = [
  "indigo",
  "sky",
  "cyan",
  "teal",
  "grass",
  "gold",
  "orange",
  "crimson",
  "plum",
  "violet",
  "gray",
] as const;

export type TagColor = (typeof TAG_COLORS)[number];

// Hash picks skip gray so an unknown value never lands on the neutral dot.
const HASH_COLORS = TAG_COLORS.filter(color => color !== "gray");

const TAG_COLOR_BY_NAME: Record<string, TagColor> = {
  indigo: "indigo",
  sky: "sky",
  cyan: "cyan",
  teal: "teal",
  grass: "grass",
  gold: "gold",
  orange: "orange",
  crimson: "crimson",
  plum: "plum",
  violet: "violet",
  gray: "gray",
};

export function resolveTagColor(tag: { id: string; color: string | null }): TagColor {
  if (tag.color != null && tag.color !== "") {
    const known = lookupTagColor(tag.color.toLowerCase());
    if (known != null) {
      return known;
    }
  }
  const index = fnv1a32(tag.id) % HASH_COLORS.length;
  return HASH_COLORS[index] ?? "indigo";
}

// Own keys only. A plain record would return Object.prototype for "__proto__".
function lookupTagColor(name: string): TagColor | undefined {
  if (!Object.prototype.hasOwnProperty.call(TAG_COLOR_BY_NAME, name)) {
    return undefined;
  }
  return TAG_COLOR_BY_NAME[name];
}

// FNV-1a 32-bit over UTF-16 code units. Stable for a given id.
function fnv1a32(value: string): number {
  let hash = 0x811c9dc5;
  for (let index = 0; index < value.length; index += 1) {
    hash ^= value.charCodeAt(index);
    hash = Math.imul(hash, 0x01000193);
  }
  return hash >>> 0;
}
