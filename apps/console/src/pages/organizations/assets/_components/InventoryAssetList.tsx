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

import { type RefObject } from "react";
import { useRefetchableFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { InventoryAssetList_organization$key } from "#/__generated__/core/InventoryAssetList_organization.graphql";
import type { InventoryAssetListRefetchQuery } from "#/__generated__/core/InventoryAssetListRefetchQuery.graphql";
import type { CursorPaginationVariables } from "#/lib/relay/useCursorPagination";

import type {
  InventoryAssetListFilter,
  InventoryAssetListOrder,
} from "../_lib/useInventoryAssetListFilters";
import { ASSET_PAGE_SIZE } from "../_lib/useInventoryAssetListRefresh";

import { AssetConnectionList, type InventoryAssetListSelection } from "./AssetConnectionList";

export { ASSET_PAGE_SIZE };
export type { InventoryAssetListSelection };

export const inventoryAssetListFragment = graphql`
  fragment InventoryAssetList_organization on Organization
  @refetchable(queryName: "InventoryAssetListRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    filter: { type: "InventoryAssetFilter", defaultValue: null }
    order: { type: "AssetOrder", defaultValue: { field: LAST_SEEN_AT, direction: DESC } }
  ) {
    inventoryAssets(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: $order
      filter: $filter
    ) @required(action: THROW) {
      ...AssetConnectionList_connection
    }
  }
`;

interface InventoryAssetListProps {
  organizationKey: InventoryAssetList_organization$key;
  refetchRef: RefObject<(() => void) | null>;
  filter: InventoryAssetListFilter;
  loadedFilter: InventoryAssetListFilter;
  order: InventoryAssetListOrder;
  loadedOrder: InventoryAssetListOrder;
  loadedPagination: CursorPaginationVariables;
  loadOnMount: boolean;
  hasFilter: boolean;
  recentlyDiscoveredSince: string | null;
  showDiscovered: boolean;
  onTotalCount: (count: number) => void;
  selection?: InventoryAssetListSelection;
}

export function InventoryAssetList(props: InventoryAssetListProps) {
  const { organizationKey, ...listProps } = props;
  const [organization, refetch] = useRefetchableFragment<
    InventoryAssetListRefetchQuery,
    InventoryAssetList_organization$key
  >(inventoryAssetListFragment, organizationKey);

  return (
    <AssetConnectionList
      {...listProps}
      connectionKey={organization.inventoryAssets}
      deactivated={false}
      refetch={(variables, options) => {
        refetch(variables, options);
      }}
    />
  );
}
