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

import {
  createContext,
  createElement,
  type ReactNode,
  useCallback,
  useContext,
  useMemo,
} from "react";
import { useSearchParams } from "react-router";

import type { ConnectorProvider } from "#/__generated__/core/InventoryAssetsPageQuery.graphql";

import {
  ASSET_PAGE_SIZE,
  clearAssetListPagination,
  replaceAssetListParams,
  setAssetListParam,
  useAssetListCursors,
} from "./assetListCursors";

export { ASSET_PAGE_SIZE };

const noProviders: ConnectorProvider[] = [];
const noKinds: string[] = [];
const knownInventoryProviders = createContext<readonly ConnectorProvider[]>(noProviders);

export function InventoryAssetProvidersProvider(props: {
  providers: readonly ConnectorProvider[];
  children: ReactNode;
}) {
  return createElement(
    knownInventoryProviders.Provider,
    { value: props.providers },
    props.children,
  );
}

const inventoryAssetListViews = ["active", "deactivated"] as const;
export type InventoryAssetListView = (typeof inventoryAssetListViews)[number];

export type InventoryAssetListFilter = {
  query: string | null;
  providers: ConnectorProvider[] | null;
  kinds: string[] | null;
  ownerId: string | null;
  recentlyDiscovered: boolean | null;
};

export const inventoryAssetListSort = "lastSeen";

export type InventoryAssetListOrder = {
  field: "LAST_SEEN_AT";
  direction: "ASC" | "DESC";
};

export const defaultInventoryAssetListOrder: InventoryAssetListOrder = {
  field: "LAST_SEEN_AT",
  direction: "DESC",
};

export function inventoryAssetListOrder(
  sort: string | null,
  direction: string | null,
): InventoryAssetListOrder {
  if (sort != null && sort !== "" && sort !== inventoryAssetListSort) {
    return defaultInventoryAssetListOrder;
  }
  if (direction === "asc") {
    return { field: "LAST_SEEN_AT", direction: "ASC" };
  }
  return defaultInventoryAssetListOrder;
}

export function inventoryAssetListHeaderSort(
  order: InventoryAssetListOrder,
): "ascending" | "descending" {
  return order.direction === "ASC" ? "ascending" : "descending";
}

export function writeInventoryAssetListOrder(
  params: URLSearchParams,
  direction: InventoryAssetListOrder["direction"],
) {
  if (direction === defaultInventoryAssetListOrder.direction) {
    params.delete("sort");
    params.delete("dir");
    return;
  }
  params.set("sort", inventoryAssetListSort);
  params.set("dir", "asc");
}

type ComparableInventoryAssetListFilter = {
  query?: string | null;
  providers?: readonly string[] | null;
  kinds?: readonly string[] | null;
  ownerId?: string | null;
  recentlyDiscovered?: boolean | null;
};

export function isInventoryAssetListView(value: string): value is InventoryAssetListView {
  return (inventoryAssetListViews as readonly string[]).includes(value);
}

export function inventoryAssetListQuery(query: string): string | null {
  const trimmed = query.trim();
  return trimmed === "" ? null : trimmed;
}

export function sameInventoryAssetListFilter(
  left: ComparableInventoryAssetListFilter | null | undefined,
  right: ComparableInventoryAssetListFilter | null | undefined,
): boolean {
  const leftQuery = left?.query?.trim() || null;
  const rightQuery = right?.query?.trim() || null;
  if (leftQuery !== rightQuery) {
    return false;
  }
  if ((left?.ownerId?.trim() || null) !== (right?.ownerId?.trim() || null)) {
    return false;
  }
  if ((left?.recentlyDiscovered === true) !== (right?.recentlyDiscovered === true)) {
    return false;
  }
  return sameStringList(left?.providers, right?.providers)
    && sameStringList(left?.kinds, right?.kinds);
}

function sameStringList(
  left: readonly string[] | null | undefined,
  right: readonly string[] | null | undefined,
): boolean {
  const leftValues = normalizedStringSet(left);
  const rightValues = normalizedStringSet(right);
  if (leftValues.size !== rightValues.size) {
    return false;
  }
  for (const value of leftValues) {
    if (!rightValues.has(value)) {
      return false;
    }
  }
  return true;
}

// Providers and kinds are unordered. Trim, drop blanks, and ignore order so
// the same members do not look like a new filter.
function normalizedStringSet(values: readonly string[] | null | undefined): Set<string> {
  const normalized = new Set<string>();
  for (const value of values ?? []) {
    const token = value.trim();
    if (token !== "") {
      normalized.add(token);
    }
  }
  return normalized;
}

export function useInventoryAssetListFilters() {
  const knownProviders = useContext(knownInventoryProviders);
  const [searchParams, setSearchParams] = useSearchParams();
  const {
    graphqlPagination,
    setAfter,
    setBefore,
    resetPagination,
  } = useAssetListCursors(ASSET_PAGE_SIZE);
  const query = searchParams.get("q") ?? "";
  const view: InventoryAssetListView = searchParams.get("view") === "deactivated"
    ? "deactivated"
    : "active";
  const providerKey = searchParams.getAll("provider").join("\0");
  const kindKey = searchParams.getAll("kind").join("\0");
  const ownerId = searchParams.get("owner")?.trim() || null;
  const recentlyDiscovered = view === "active" && searchParams.get("recent") === "1";
  const sortParam = searchParams.get("sort");
  const directionParam = searchParams.get("dir");
  const order = useMemo(
    () => inventoryAssetListOrder(sortParam, directionParam),
    [directionParam, sortParam],
  );
  const assetQuery = inventoryAssetListQuery(query);
  const filter = useMemo<InventoryAssetListFilter>(() => {
    const providers = selectedProviders(
      providerKey === "" ? [] : providerKey.split("\0"),
      knownProviders,
    );
    const kinds = selectedKinds(kindKey === "" ? [] : kindKey.split("\0"));
    return {
      query: assetQuery,
      providers: providers.length === 0 ? null : providers,
      kinds: kinds.length === 0 ? null : kinds,
      ownerId,
      recentlyDiscovered: recentlyDiscovered ? true : null,
    };
  }, [assetQuery, kindKey, knownProviders, ownerId, providerKey, recentlyDiscovered]);
  const providers = filter.providers ?? noProviders;
  const kinds = filter.kinds ?? noKinds;

  const setParam = useCallback((name: string, value: string | null) => {
    setSearchParams((previous) => {
      const next = new URLSearchParams(previous);
      setAssetListParam(next, name, value);
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  const setListParam = useCallback((name: string, values: readonly string[]) => {
    setSearchParams((previous) => {
      const next = new URLSearchParams(previous);
      replaceAssetListParams(next, name, values);
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  const setQuery = useCallback((value: string) => {
    setParam("q", value || null);
  }, [setParam]);

  const setView = useCallback((value: InventoryAssetListView) => {
    setSearchParams((previous) => {
      const next = new URLSearchParams(previous);
      if (value === "deactivated") {
        next.set("view", "deactivated");
      } else {
        next.delete("view");
      }
      clearAssetListPagination(next);
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  const setProviders = useCallback((values: readonly string[]) => {
    setListParam("provider", selectedProviders(values, knownProviders));
  }, [knownProviders, setListParam]);

  const setKinds = useCallback((values: readonly string[]) => {
    setListParam("kind", selectedKinds(values));
  }, [setListParam]);

  const setOwnerId = useCallback((value: string | null) => {
    setParam("owner", value?.trim() || null);
  }, [setParam]);

  const setRecentlyDiscovered = useCallback((value: boolean) => {
    setSearchParams((previous) => {
      const next = new URLSearchParams(previous);
      if (value) {
        next.set("recent", "1");
      } else {
        next.delete("recent");
      }
      clearAssetListPagination(next);
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  const setOrder = useCallback(() => {
    setSearchParams((previous) => {
      const next = new URLSearchParams(previous);
      const current = inventoryAssetListOrder(next.get("sort"), next.get("dir"));
      writeInventoryAssetListOrder(next, current.direction === "DESC" ? "ASC" : "DESC");
      clearAssetListPagination(next);
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  return {
    query,
    assetQuery,
    view,
    providers,
    kinds,
    ownerId,
    recentlyDiscovered,
    filter,
    order,
    hasFilter: assetQuery != null
      || providers.length > 0
      || kinds.length > 0
      || ownerId != null
      || recentlyDiscovered,
    setQuery,
    setView,
    setProviders,
    setKinds,
    setOwnerId,
    setRecentlyDiscovered,
    setOrder,
    graphqlPagination,
    setAfter,
    setBefore,
    resetPagination,
  };
}

// The inventory query sends providers as a GraphQL enum. A token is
// kept only when inventoryAssetProviders already returned it.
export function selectedProviders(
  values: readonly string[],
  known: readonly ConnectorProvider[],
): ConnectorProvider[] {
  const allowed = new Map<string, ConnectorProvider>(
    known.map(provider => [provider, provider]),
  );
  const seen = new Set<string>();
  const selected: ConnectorProvider[] = [];
  for (const value of values) {
    const token = value.trim();
    const provider = allowed.get(token);
    if (token === "" || provider == null || seen.has(provider)) {
      continue;
    }
    seen.add(provider);
    selected.push(provider);
  }
  return selected;
}

function selectedKinds(values: readonly string[]): string[] {
  const seen = new Set<string>();
  const selected: string[] = [];
  for (const value of values) {
    const kind = value.trim();
    if (kind === "" || seen.has(kind)) {
      continue;
    }
    seen.add(kind);
    selected.push(kind);
  }
  return selected;
}
