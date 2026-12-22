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

import { emptyToNull } from "@probo/helpers";
import { useCallback, useMemo } from "react";
import { useSearchParams } from "react-router";

import type { CursorPaginationVariables } from "#/lib/relay/useCursorPagination";

// The register without inventory still pages 10 rows at a time.
export const LEGACY_ASSETS_PAGE_SIZE = 10;

export function readAssetListCursors(params: URLSearchParams): {
  after: string | null;
  before: string | null;
} {
  const after = emptyToNull(params.get("after"));
  const before = after == null ? emptyToNull(params.get("before")) : null;
  return { after, before };
}

export function assetListPagination(
  after: string | null,
  before: string | null,
  pageSize: number,
): CursorPaginationVariables {
  if (after != null) {
    return {
      first: pageSize,
      after,
      last: null,
      before: null,
    };
  }
  if (before != null) {
    return {
      first: null,
      after: null,
      last: pageSize,
      before,
    };
  }
  return {
    first: pageSize,
    after: null,
    last: null,
    before: null,
  };
}

export function sameAssetListPagination(
  left: CursorPaginationVariables,
  right: CursorPaginationVariables,
): boolean {
  return (left.first ?? null) === (right.first ?? null)
    && (left.after ?? null) === (right.after ?? null)
    && (left.last ?? null) === (right.last ?? null)
    && (left.before ?? null) === (right.before ?? null);
}

export function assetListPaginationFrom(
  variables: {
    after?: string | null;
    before?: string | null;
  },
  pageSize: number,
): CursorPaginationVariables {
  const after = emptyToNull(variables.after);
  const before = after == null ? emptyToNull(variables.before) : null;
  return assetListPagination(after, before, pageSize);
}

export function clearAssetListPagination(params: URLSearchParams) {
  params.delete("after");
  params.delete("before");
}

export function writeAssetListAfter(params: URLSearchParams, cursor: string) {
  const value = emptyToNull(cursor);
  if (value == null) {
    clearAssetListPagination(params);
    return;
  }
  params.set("after", value);
  params.delete("before");
}

export function writeAssetListBefore(params: URLSearchParams, cursor: string) {
  const value = emptyToNull(cursor);
  if (value == null) {
    clearAssetListPagination(params);
    return;
  }
  params.set("before", value);
  params.delete("after");
}

export function setAssetListParam(
  params: URLSearchParams,
  name: string,
  value: string | null,
) {
  if (value) {
    params.set(name, value);
  } else {
    params.delete(name);
  }
  clearAssetListPagination(params);
}

export function replaceAssetListParams(
  params: URLSearchParams,
  name: string,
  values: readonly string[],
) {
  params.delete(name);
  for (const value of values) {
    params.append(name, value);
  }
  clearAssetListPagination(params);
}

export function useAssetListCursors(pageSize: number) {
  const [searchParams, setSearchParams] = useSearchParams();
  const { after, before } = readAssetListCursors(searchParams);
  const graphqlPagination = useMemo(
    () => assetListPagination(after, before, pageSize),
    [after, before, pageSize],
  );

  const setAfter = useCallback((cursor: string) => {
    setSearchParams((previous) => {
      const next = new URLSearchParams(previous);
      writeAssetListAfter(next, cursor);
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  const setBefore = useCallback((cursor: string) => {
    setSearchParams((previous) => {
      const next = new URLSearchParams(previous);
      writeAssetListBefore(next, cursor);
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  const resetPagination = useCallback(() => {
    setSearchParams((previous) => {
      if (!previous.has("after") && !previous.has("before")) {
        return previous;
      }
      const next = new URLSearchParams(previous);
      clearAssetListPagination(next);
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  return {
    graphqlPagination,
    setAfter,
    setBefore,
    resetPagination,
  };
}
