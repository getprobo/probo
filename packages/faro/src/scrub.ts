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

// The repetitions below are bounded where they could backtrack, so that a long
// message cannot make them slow.

// A query string or fragment that holds parameters, with or without a path.
const parameters = /[?#]\w[^=?#]{0,63}=/;

// The stack frame position and the punctuation that follow a URL in a text.
const trailer = /(?::\d{1,7}){0,2}[)\]}'`,.;:!]{0,8}$/;

// A credential outside of a URL, such as "token=abc".
const credential = /((?:token|secret|password|api_?key)=)(?!=)[^&,;)\]}'`]+/gi;

// Drops the query string and fragment of each URL in a text, and the value of
// each credential parameter. A text that is only a URL is parsed. In any other
// text the URLs have to be found first, and matching whole words keeps that
// linear on long messages.
export function scrubURLs(text: string): string {
  return scrubURL(text) ?? text.replaceAll(/[^\s"<>]+/g, (word) => {
    return dropParameters(word).replaceAll(credential, "$1");
  });
}

// Returns null when the text is not an absolute http or https URL.
function scrubURL(text: string): string | null {
  if (!/^https?:\/\/[^\s"<>]+$/i.test(text)) {
    return null;
  }
  try {
    const url = new URL(text);
    url.username = "";
    url.password = "";
    url.search = "";
    url.hash = "";
    return url.href;
  } catch {
    return null;
  }
}

function dropParameters(word: string): string {
  let end = word.search(/[?#]/);
  // Without a slash, "?" and "#" are often plain text, as in "issue #12".
  if (!word.slice(0, Math.max(end, 0)).includes("/")) {
    end = word.search(parameters);
  }
  if (end === -1) {
    return word;
  }
  return word.slice(0, end) + (trailer.exec(word.slice(end + 1))?.[0] ?? "");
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
