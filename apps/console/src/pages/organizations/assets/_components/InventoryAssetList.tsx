// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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
import { useRefetchableFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { InventoryAssetList_organization$key } from "#/__generated__/core/InventoryAssetList_organization.graphql";
import type { InventoryAssetListRefetchQuery } from "#/__generated__/core/InventoryAssetListRefetchQuery.graphql";
import {
  type CursorPaginationVariables,
  useCursorPagination,
} from "#/lib/relay/useCursorPagination";

import {
  type InventoryAssetListFilter,
} from "../_lib/useInventoryAssetListFilters";
import {
  ASSET_PAGE_SIZE,
  useInventoryAssetListRefresh,
} from "../_lib/useInventoryAssetListRefresh";

import { AssetTable } from "./AssetTable";
import { InventoryAssetListItem } from "./InventoryAssetListItem";

export { ASSET_PAGE_SIZE };

export const inventoryAssetListFragment = graphql`
  fragment InventoryAssetList_organization on Organization
  @refetchable(queryName: "InventoryAssetListRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 10 }
    after: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    filter: { type: "InventoryAssetFilter", defaultValue: null }
  ) {
    inventoryAssets(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: { field: CREATED_AT, direction: DESC }
      filter: $filter
    ) @required(action: THROW) {
      totalCount
      pageInfo {
        hasNextPage
        hasPreviousPage
        startCursor
        endCursor
      }
      edges {
        node {
          id
          name
          ...InventoryAssetListItem_asset
        }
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

interface InventoryAssetListProps {
  organizationKey: InventoryAssetList_organization$key;
  refetchRef: RefObject<(() => void) | null>;
  filter: InventoryAssetListFilter;
  loadedFilter: InventoryAssetListFilter;
  loadOnMount: boolean;
  hasFilter: boolean;
  editing: boolean;
  onTotalCount: (count: number) => void;
  selection?: InventoryAssetListSelection;
}

export function InventoryAssetList(props: InventoryAssetListProps) {
  const {
    organizationKey,
    refetchRef,
    filter,
    loadedFilter,
    loadOnMount,
    hasFilter,
    editing,
    onTotalCount,
    selection,
  } = props;
  const { t } = useTranslation("organizations/assets");
  const [organization, refetch] = useRefetchableFragment<
    InventoryAssetListRefetchQuery,
    InventoryAssetList_organization$key
  >(inventoryAssetListFragment, organizationKey);
  const connection = organization.inventoryAssets;
  useEffect(() => {
    onTotalCount(connection.totalCount);
  }, [connection.totalCount, onTotalCount]);
  const { isRefreshing, refetchCurrent } = useInventoryAssetListRefresh(
    (variables, options) => {
      refetch(variables, options);
    },
    filter,
    loadedFilter,
    loadOnMount,
  );
  useEffect(() => {
    refetchRef.current = refetchCurrent;

    return () => {
      refetchRef.current = null;
    };
  }, [refetchCurrent, refetchRef]);
  const visibleAssets = useMemo(
    () => connection.edges.map(edge => ({ id: edge.node.id, name: edge.node.name })),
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
  const { isPending, goPrevious, goNext } = useCursorPagination(
    (variables: CursorPaginationVariables) => {
      refetch({ ...variables, filter }, { fetchPolicy: "store-or-network" });
    },
    connection.pageInfo,
    ASSET_PAGE_SIZE,
  );

  return (
    <AssetTable
      pending={isPending || isRefreshing}
      pageInfo={connection.pageInfo}
      emptyLabel={hasFilter ? t("list.filters.empty") : t("list.empty")}
      isEmpty={connection.edges.length === 0}
      selection={selection == null
        ? undefined
        : {
            allSelected: visibleIds.length > 0 && selectedVisibleCount === visibleIds.length,
            indeterminate: selectedVisibleCount > 0 && selectedVisibleCount < visibleIds.length,
            disabled: visibleIds.length === 0,
            onCheckedChange: checked => selection.onSelectVisible(visibleIds, checked),
          }}
      onPrevious={goPrevious}
      onNext={goNext}
    >
      {connection.edges.map(edge => (
        <InventoryAssetListItem
          key={edge.node.id}
          assetKey={edge.node}
          deactivated={false}
          editing={editing}
          selected={selectedIdSet.has(edge.node.id)}
          onSelectedChange={selection == null
            ? undefined
            : checked => selection.onSelectedChange(edge.node.id, checked)}
          onChanged={refetchCurrent}
        />
      ))}
    </AssetTable>
  );
}
