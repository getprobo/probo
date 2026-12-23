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

import { useEffect, useRef, useState } from "react";

const SEARCH_DEBOUNCE_MS = 300;

let nextResetToken = 0;

export function createFilterResetState(): { filterResetToken: number } {
  return { filterResetToken: ++nextResetToken };
}

export function readFilterResetToken(state: unknown): number | undefined {
  if (
    typeof state === "object"
    && state !== null
    && "filterResetToken" in state
    && typeof state.filterResetToken === "number"
  ) {
    return state.filterResetToken;
  }

  return undefined;
}

// Owns a debounced search input backed by a URL query param. Mount in exactly
// one component per URL param (it is the single writer of that param). Keeps an
// immediate local value for the input and commits it to the URL after a
// debounce. A ref tracks our own writes so URL→input sync only reacts to
// external changes (clear button, back/forward), never echoing our own commit
// back onto the input. Passing a resetToken (e.g. from clearing all filters)
// cancels any pending write and resets the local input even when `query` was
// already empty.
export function useDebouncedQuery(
  query: string,
  setQuery: (value: string) => void,
  resetToken?: number,
): [string, (value: string) => void] {
  const [input, setInput] = useState(query);
  const lastCommittedRef = useRef(query);
  const lastResetTokenRef = useRef(resetToken);
  const timeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    if (input === query) {
      return;
    }

    const handle = setTimeout(() => {
      timeoutRef.current = null;
      lastCommittedRef.current = input;
      setQuery(input);
    }, SEARCH_DEBOUNCE_MS);
    timeoutRef.current = handle;

    return () => {
      clearTimeout(handle);
      if (timeoutRef.current === handle) {
        timeoutRef.current = null;
      }
    };
  }, [input, query, setQuery]);

  useEffect(() => {
    const isReset = resetToken !== undefined && resetToken !== lastResetTokenRef.current;
    lastResetTokenRef.current = resetToken;

    if (isReset || query !== lastCommittedRef.current) {
      if (timeoutRef.current !== null) {
        clearTimeout(timeoutRef.current);
        timeoutRef.current = null;
      }
      lastCommittedRef.current = query;
      setInput(query);
    }
  }, [query, resetToken]);

  return [input, setInput];
}
