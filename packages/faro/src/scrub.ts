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

import type { TransportItem } from "@grafana/faro-web-sdk";

// Query strings and fragments can carry credentials, such as the reset
// password token. Faro copies URLs into page meta, navigation events, spans,
// resource timings, and stack frames, so every string of an item is scrubbed.
export function scrubTransportItem(item: TransportItem): TransportItem {
  return {
    ...item,
    payload: scrub(item.payload),
    meta: scrub(item.meta),
  };
}

// Drops the query string and fragment of each absolute or rooted URL in a
// text. Matching whole words keeps this linear on long messages.
export function scrubURLs(text: string): string {
  return text.replaceAll(/[^\s"<>]+/g, (word) => {
    const end = word.search(/[?#]/);
    if (end === -1 || !word.slice(0, end).includes("/")) {
      return word;
    }
    return word.slice(0, end);
  });
}

// Copies instead of mutating: Faro shares meta between items and compares
// payloads with the previous one to drop duplicates.
function scrub<T>(value: T): T {
  return scrubValue(value) as T;
}

function scrubValue(value: unknown): unknown {
  if (typeof value === "string") {
    return scrubURLs(value);
  }
  if (Array.isArray(value)) {
    return value.map(scrubValue);
  }
  if (isPlainObject(value)) {
    return Object.fromEntries(
      Object.entries(value).map(([key, entry]) => [key, scrubValue(entry)]),
    );
  }
  return value;
}

function isPlainObject(value: unknown): value is Record<string, unknown> {
  if (typeof value !== "object" || value === null) {
    return false;
  }
  const prototype: unknown = Object.getPrototypeOf(value);
  return prototype === Object.prototype || prototype === null;
}
