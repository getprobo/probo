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

import { useCallback } from "react";
import { useLocation, useSearchParams } from "react-router";

import { createFilterResetState, readFilterResetToken } from "#/lib/search/useDebouncedQuery";

export interface ControlFilters {
  query: string;
  category: string;
  hasActiveFilters: boolean;
  resetToken: number | undefined;
  setQuery: (value: string) => void;
  setCategory: (value: string) => void;
  clear: () => void;
}

export function useControlFilters(): ControlFilters {
  const [searchParams, setSearchParams] = useSearchParams();
  const location = useLocation();

  const category = searchParams.get("category") ?? "";
  const query = searchParams.get("q") ?? "";
  const resetToken = readFilterResetToken(location.state);

  const setParam = useCallback((key: string, value: string) => {
    setSearchParams((previous) => {
      const next = new URLSearchParams(previous);
      if (value) {
        next.set(key, value);
      } else {
        next.delete(key);
      }
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  const setQuery = useCallback((value: string) => setParam("q", value), [setParam]);
  const setCategory = useCallback((value: string) => setParam("category", value), [setParam]);

  const clear = useCallback(() => {
    setSearchParams({}, { replace: true, state: createFilterResetState() });
  }, [setSearchParams]);

  return {
    query,
    category,
    hasActiveFilters: query !== "" || category !== "",
    resetToken,
    setQuery,
    setCategory,
    clear,
  };
}
