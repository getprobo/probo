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

import { useCallback, useEffect, useRef, useTransition } from "react";

import type { CursorPaginationVariables } from "#/lib/relay/useCursorPagination";

import { sameAssetListPagination } from "./assetListCursors";
import {
  type InventoryAssetListFilter,
  type InventoryAssetListOrder,
  sameInventoryAssetListFilter,
} from "./useInventoryAssetListFilters";

export { ASSET_PAGE_SIZE } from "./useInventoryAssetListFilters";

type FetchPolicy = "store-and-network" | "store-or-network" | "network-only";

type InventoryListRefetch = (
  variables: {
    first: number | null;
    after: string | null;
    last: number | null;
    before: string | null;
    filter: InventoryAssetListFilter;
    order: InventoryAssetListOrder;
  },
  options: { fetchPolicy: FetchPolicy },
) => void;

function sameInventoryAssetListOrder(
  left: InventoryAssetListOrder,
  right: InventoryAssetListOrder,
): boolean {
  return left.field === right.field && left.direction === right.direction;
}

export function useInventoryAssetListRefresh(
  refetch: InventoryListRefetch,
  filter: InventoryAssetListFilter,
  loadedFilter: InventoryAssetListFilter,
  order: InventoryAssetListOrder,
  loadedOrder: InventoryAssetListOrder,
  pagination: CursorPaginationVariables,
  loadedPagination: CursorPaginationVariables,
  loadOnMount: boolean,
) {
  const [isRefreshing, startTransition] = useTransition();
  const appliedRef = useRef({ filter: loadedFilter, order: loadedOrder, pagination: loadedPagination });
  const didMountRef = useRef(false);

  const refresh = useCallback((
    nextFilter: InventoryAssetListFilter,
    nextOrder: InventoryAssetListOrder,
    nextPagination: CursorPaginationVariables,
    fetchPolicy: FetchPolicy,
  ) => {
    appliedRef.current = { filter: nextFilter, order: nextOrder, pagination: nextPagination };
    startTransition(() => {
      refetch({
        first: nextPagination.first ?? null,
        after: nextPagination.after ?? null,
        last: nextPagination.last ?? null,
        before: nextPagination.before ?? null,
        filter: nextFilter,
        order: nextOrder,
      }, { fetchPolicy });
    });
  }, [refetch, startTransition]);

  useEffect(() => {
    const current = { filter, order, pagination };
    if (!didMountRef.current) {
      didMountRef.current = true;
      if (
        !loadOnMount
        && sameInventoryAssetListFilter(loadedFilter, filter)
        && sameInventoryAssetListOrder(loadedOrder, order)
        && sameAssetListPagination(loadedPagination, pagination)
      ) {
        appliedRef.current = current;
        return;
      }
      refresh(filter, order, pagination, "store-and-network");
      return;
    }
    const applied = appliedRef.current;
    if (
      sameInventoryAssetListFilter(applied.filter, filter)
      && sameInventoryAssetListOrder(applied.order, order)
      && sameAssetListPagination(applied.pagination, pagination)
    ) {
      return;
    }
    const filterChanged = !sameInventoryAssetListFilter(applied.filter, filter)
      || !sameInventoryAssetListOrder(applied.order, order);
    refresh(
      filter,
      order,
      pagination,
      filterChanged ? "store-and-network" : "store-or-network",
    );
  }, [
    filter,
    loadOnMount,
    loadedFilter,
    loadedOrder,
    loadedPagination,
    order,
    pagination,
    refresh,
  ]);

  const refetchCurrent = useCallback(() => {
    refresh(filter, order, pagination, "network-only");
  }, [filter, order, pagination, refresh]);

  return { isRefreshing, refetchCurrent };
}
