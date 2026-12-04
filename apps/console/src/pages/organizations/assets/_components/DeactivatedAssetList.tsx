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

import type { DeactivatedAssetList_organization$key } from "#/__generated__/core/DeactivatedAssetList_organization.graphql";
import type { DeactivatedAssetListRefetchQuery } from "#/__generated__/core/DeactivatedAssetListRefetchQuery.graphql";
import {
  type CursorPaginationVariables,
  useCursorPagination,
} from "#/lib/relay/useCursorPagination";

import type { InventoryAssetListFilter } from "../_lib/useInventoryAssetListFilters";
import {
  ASSET_PAGE_SIZE,
  useInventoryAssetListRefresh,
} from "../_lib/useInventoryAssetListRefresh";

import { AssetTable } from "./AssetTable";
import type { InventoryAssetListSelection } from "./InventoryAssetList";
import { InventoryAssetListItem } from "./InventoryAssetListItem";

export const deactivatedAssetListFragment = graphql`
  fragment DeactivatedAssetList_organization on Organization
  @refetchable(queryName: "DeactivatedAssetListRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 10 }
    after: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    filter: { type: "InventoryAssetFilter", defaultValue: null }
  ) {
    deactivatedAssets(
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

interface DeactivatedAssetListProps {
  organizationKey: DeactivatedAssetList_organization$key;
  filter: InventoryAssetListFilter;
  loadedFilter: InventoryAssetListFilter;
  loadOnMount: boolean;
  hasFilter: boolean;
  editing: boolean;
  onTotalCount: (count: number) => void;
  refetchRef: RefObject<(() => void) | null>;
  selection?: InventoryAssetListSelection;
}

export function DeactivatedAssetList(props: DeactivatedAssetListProps) {
  const {
    organizationKey,
    filter,
    loadedFilter,
    loadOnMount,
    hasFilter,
    editing,
    onTotalCount,
    refetchRef,
    selection,
  } = props;
  const { t } = useTranslation("organizations/assets");
  const [organization, refetch] = useRefetchableFragment<
    DeactivatedAssetListRefetchQuery,
    DeactivatedAssetList_organization$key
  >(deactivatedAssetListFragment, organizationKey);
  const connection = organization.deactivatedAssets;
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
      emptyLabel={hasFilter ? t("list.filters.empty") : t("list.deactivatedEmpty")}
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
          deactivated
          editing={editing}
          selected={selectedIdSet.has(edge.node.id)}
          onSelectedChange={selection == null
            ? undefined
            : (checked: boolean) => selection.onSelectedChange(edge.node.id, checked)}
          onChanged={refetchCurrent}
        />
      ))}
    </AssetTable>
  );
}
