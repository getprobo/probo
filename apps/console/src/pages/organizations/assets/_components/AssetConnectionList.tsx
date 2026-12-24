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

import { type RefObject, useEffect, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { AssetConnectionList_connection$key } from "#/__generated__/core/AssetConnectionList_connection.graphql";
import type { CursorPaginationVariables } from "#/lib/relay/useCursorPagination";

import {
  type InventoryAssetListFilter,
  type InventoryAssetListOrder,
  useInventoryAssetListFilters,
} from "../_lib/useInventoryAssetListFilters";
import { useInventoryAssetListRefresh } from "../_lib/useInventoryAssetListRefresh";

import { AssetTable } from "./AssetTable";
import { InventoryAssetListItem } from "./InventoryAssetListItem";

export const assetConnectionListFragment = graphql`
  fragment AssetConnectionList_connection on AssetConnection {
    totalCount @required(action: THROW)
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
    edges {
      node {
        id
        displayName
        ...InventoryAssetListItem_asset
      }
    }
  }
`;

export interface InventoryAssetListSelection {
  selectedIds: readonly string[];
  onSelectedChange: (id: string, checked: boolean) => void;
  onSelectVisible: (ids: readonly string[], checked: boolean) => void;
  onVisibleAssetsChange: (assets: readonly { id: string; name: string }[]) => void;
}

type AssetConnectionRefetch = (
  variables: {
    first?: number | null;
    after?: string | null;
    last?: number | null;
    before?: string | null;
    filter: InventoryAssetListFilter;
    order: InventoryAssetListOrder;
  },
  options?: {
    fetchPolicy?: "store-and-network" | "network-only" | "store-or-network";
  },
) => void;

interface AssetConnectionListProps {
  connectionKey: AssetConnectionList_connection$key;
  refetch: AssetConnectionRefetch;
  refetchRef: RefObject<(() => void) | null>;
  filter: InventoryAssetListFilter;
  loadedFilter: InventoryAssetListFilter;
  order: InventoryAssetListOrder;
  loadedOrder: InventoryAssetListOrder;
  loadedPagination: CursorPaginationVariables;
  loadOnMount: boolean;
  hasFilter: boolean;
  recentlyDiscoveredSince?: string | null;
  showDiscovered?: boolean;
  onTotalCount: (count: number) => void;
  selection?: InventoryAssetListSelection;
  // Active rows and deactivated rows share this list. The flag chooses the
  // empty copy and the row actions.
  deactivated: boolean;
}

export function AssetConnectionList(props: AssetConnectionListProps) {
  const {
    connectionKey,
    refetch,
    refetchRef,
    filter,
    loadedFilter,
    order,
    loadedOrder,
    loadedPagination,
    loadOnMount,
    hasFilter,
    recentlyDiscoveredSince = null,
    showDiscovered = false,
    onTotalCount,
    selection,
    deactivated,
  } = props;
  const { t } = useTranslation("organizations/assets");
  const { graphqlPagination, setAfter, setBefore } = useInventoryAssetListFilters();
  const connection = useFragment(assetConnectionListFragment, connectionKey);
  useEffect(() => {
    onTotalCount(connection.totalCount);
  }, [connection.totalCount, onTotalCount]);
  const { isRefreshing, refetchCurrent } = useInventoryAssetListRefresh(
    (variables, options) => {
      refetch(variables, options);
    },
    filter,
    loadedFilter,
    order,
    loadedOrder,
    graphqlPagination,
    loadedPagination,
    loadOnMount,
  );
  useEffect(() => {
    refetchRef.current = refetchCurrent;

    return () => {
      refetchRef.current = null;
    };
  }, [refetchCurrent, refetchRef]);
  const visibleAssets = useMemo(
    () => connection.edges.map(edge => ({
      id: edge.node.id,
      name: edge.node.displayName ?? "",
    })),
    [connection.edges],
  );
  const visibleKey = visibleAssets.map(asset => `${asset.id}\0${asset.name}`).join("\n");
  const onVisibleAssetsChange = selection?.onVisibleAssetsChange;
  useEffect(() => {
    onVisibleAssetsChange?.(visibleAssets);
  }, [onVisibleAssetsChange, visibleAssets, visibleKey]);
  const visibleIds = visibleAssets.map(asset => asset.id);
  const selectedIdSet = new Set(selection?.selectedIds ?? []);
  const selectedVisibleCount = visibleIds.filter(id => selectedIdSet.has(id)).length;
  const recentOnly = filter.recentlyDiscovered === true
    && filter.query == null
    && (filter.providers == null || filter.providers.length === 0)
    && (filter.kinds == null || filter.kinds.length === 0)
    && filter.ownerId == null;
  const emptyLabel = recentOnly
    ? t("list.recentEmpty")
    : hasFilter
      ? t("list.filters.empty")
      : t(deactivated ? "list.deactivatedEmpty" : "list.empty");

  return (
    <AssetTable
      pending={isRefreshing}
      pageInfo={connection.pageInfo}
      emptyLabel={emptyLabel}
      isEmpty={connection.edges.length === 0}
      showDiscovered={showDiscovered}
      selection={selection == null
        ? undefined
        : {
            allSelected: visibleIds.length > 0 && selectedVisibleCount === visibleIds.length,
            indeterminate: selectedVisibleCount > 0 && selectedVisibleCount < visibleIds.length,
            disabled: visibleIds.length === 0,
            onCheckedChange: checked => selection.onSelectVisible(visibleIds, checked),
          }}
      onPrevious={() => {
        if (connection.pageInfo.startCursor != null) {
          setBefore(connection.pageInfo.startCursor);
        }
      }}
      onNext={() => {
        if (connection.pageInfo.endCursor != null) {
          setAfter(connection.pageInfo.endCursor);
        }
      }}
    >
      {connection.edges.map(edge => (
        <InventoryAssetListItem
          key={edge.node.id}
          assetKey={edge.node}
          deactivated={deactivated}
          recentlyDiscoveredSince={recentlyDiscoveredSince}
          showDiscovered={showDiscovered}
          selected={selectedIdSet.has(edge.node.id)}
          onSelectedChange={selection == null
            ? undefined
            : checked => selection.onSelectedChange(edge.node.id, checked)}
        />
      ))}
    </AssetTable>
  );
}
