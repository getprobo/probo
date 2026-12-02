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

import { useEffect, useState } from "react";

import { useGVLVendorFilters } from "./useGVLVendorFilters";

const SEARCH_DEBOUNCE_MS = 300;

// FTR: Owns the debounced search input. Mount this in exactly one component (the
// search field) — it is the single writer of the `q` URL param.
export function useGVLVendorSearch(): [string, (value: string) => void] {
  const { query, membership, setQuery } = useGVLVendorFilters();
  const [input, setInput] = useState(query);
  const [lastCommitted, setLastCommitted] = useState(query);
  const [prevFilters, setPrevFilters] = useState({ query, membership });

  if (query !== prevFilters.query || membership !== prevFilters.membership) {
    setPrevFilters({ query, membership });

    if (query === "" && membership === "all") {
      setLastCommitted("");
      setInput("");
    } else if (query !== lastCommitted) {
      setLastCommitted(query);
      setInput(query);
    }
  }

  useEffect(() => {
    if (input === query) {
      return;
    }

    const handle = setTimeout(() => {
      setLastCommitted(input);
      setQuery(input);
    }, SEARCH_DEBOUNCE_MS);

    return () => clearTimeout(handle);
  }, [input, query, setQuery]);

  return [input, setInput];
}
