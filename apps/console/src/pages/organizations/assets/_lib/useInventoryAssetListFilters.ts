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

import { useCallback, useMemo } from "react";
import { useSearchParams } from "react-router";

import type { ConnectorProvider } from "#/__generated__/core/InventoryAssetsPageQuery.graphql";

const noProviders: ConnectorProvider[] = [];
const noKinds: string[] = [];

const inventoryAssetListViews = ["active", "deactivated"] as const;
export type InventoryAssetListView = (typeof inventoryAssetListViews)[number];

export type InventoryAssetListFilter = {
  query: string | null;
  providers: ConnectorProvider[] | null;
  kinds: string[] | null;
  ownerId: string | null;
};

type ComparableInventoryAssetListFilter = {
  query?: string | null;
  providers?: readonly string[] | null;
  kinds?: readonly string[] | null;
  ownerId?: string | null;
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
  return sameStringList(left?.providers, right?.providers)
    && sameStringList(left?.kinds, right?.kinds);
}

function sameStringList(
  left: readonly string[] | null | undefined,
  right: readonly string[] | null | undefined,
): boolean {
  const leftValues = left ?? [];
  const rightValues = right ?? [];
  if (leftValues.length !== rightValues.length) {
    return false;
  }
  return leftValues.every((value, index) => value === rightValues[index]);
}

export function useInventoryAssetListFilters() {
  const [searchParams, setSearchParams] = useSearchParams();
  const query = searchParams.get("q") ?? "";
  const view: InventoryAssetListView = searchParams.get("view") === "deactivated"
    ? "deactivated"
    : "active";
  const providerKey = searchParams.getAll("provider").join("\0");
  const kindKey = searchParams.getAll("kind").join("\0");
  const ownerId = searchParams.get("owner")?.trim() || null;
  const assetQuery = inventoryAssetListQuery(query);
  const filter = useMemo<InventoryAssetListFilter>(() => {
    const providers = selectedProviders(providerKey === "" ? [] : providerKey.split("\0"));
    const kinds = selectedKinds(kindKey === "" ? [] : kindKey.split("\0"));
    return {
      query: assetQuery,
      providers: providers.length === 0 ? null : providers,
      kinds: kinds.length === 0 ? null : kinds,
      ownerId,
    };
  }, [assetQuery, kindKey, ownerId, providerKey]);
  const providers = filter.providers ?? noProviders;
  const kinds = filter.kinds ?? noKinds;

  const setParam = useCallback((name: string, value: string | null) => {
    setSearchParams((previous) => {
      const next = new URLSearchParams(previous);
      if (value) {
        next.set(name, value);
      } else {
        next.delete(name);
      }
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  const setListParam = useCallback((name: string, values: readonly string[]) => {
    setSearchParams((previous) => {
      const next = new URLSearchParams(previous);
      next.delete(name);
      for (const value of values) {
        next.append(name, value);
      }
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
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  const setProviders = useCallback((values: readonly string[]) => {
    setListParam("provider", selectedProviders(values));
  }, [setListParam]);

  const setKinds = useCallback((values: readonly string[]) => {
    setListParam("kind", selectedKinds(values));
  }, [setListParam]);

  const setOwnerId = useCallback((value: string | null) => {
    setParam("owner", value?.trim() || null);
  }, [setParam]);

  return {
    query,
    assetQuery,
    view,
    providers,
    kinds,
    ownerId,
    filter,
    hasFilter: assetQuery != null || providers.length > 0 || kinds.length > 0 || ownerId != null,
    setQuery,
    setView,
    setProviders,
    setKinds,
    setOwnerId,
  };
}

function selectedProviders(values: readonly string[]): ConnectorProvider[] {
  return selectedTokens(values, /^[A-Z][A-Z0-9_]*$/) as ConnectorProvider[];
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

function selectedTokens(values: readonly string[], pattern: RegExp): string[] {
  const seen = new Set<string>();
  const selected: string[] = [];
  for (const value of values) {
    const token = value.trim();
    if (token === "" || seen.has(token) || !pattern.test(token)) {
      continue;
    }
    seen.add(token);
    selected.push(token);
  }
  return selected;
}
