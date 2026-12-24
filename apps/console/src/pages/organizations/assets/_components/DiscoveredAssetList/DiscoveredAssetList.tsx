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

import { Pagination } from "@probo/ui/src/v2/Pagination/Pagination";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { useTranslation } from "react-i18next";
import { useRefetchableFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { DiscoveredAssetList_organization$key } from "#/__generated__/core/DiscoveredAssetList_organization.graphql";
import type { DiscoveredAssetListRefetchQuery } from "#/__generated__/core/DiscoveredAssetListRefetchQuery.graphql";

import { ASSET_PAGE_SIZE, useAssetListCursors } from "../../_lib/assetListCursors";
import { discoveredAssetList, inventoryAssetsPage } from "../variants";

import { DiscoveredAssetListEmpty } from "./DiscoveredAssetListEmpty";
import { DiscoveredAssetListItem } from "./DiscoveredAssetListItem";

export const discoveredAssetListFragment = graphql`
  fragment DiscoveredAssetList_organization on Organization
  @refetchable(queryName: "DiscoveredAssetListRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
  ) {
    canUpdateAsset: permission(action: "core:asset:update")
    inventoryAssets(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: { field: CREATED_AT, direction: DESC }
      filter: { unacknowledged: true }
    ) @required(action: THROW) {
      pageInfo {
        hasNextPage
        hasPreviousPage
        startCursor
        endCursor
      }
      edges {
        node {
          id
          ...DiscoveredAssetListItem_asset
        }
      }
    }
  }
`;

interface DiscoveredAssetListProps {
  organizationKey: DiscoveredAssetList_organization$key;
  onChanged: () => void;
}

export function DiscoveredAssetList(props: DiscoveredAssetListProps) {
  const { organizationKey, onChanged } = props;
  const { t } = useTranslation("organizations/assets");
  const { setAfter, setBefore } = useAssetListCursors(ASSET_PAGE_SIZE);
  const [organization, refetch] = useRefetchableFragment<
    DiscoveredAssetListRefetchQuery,
    DiscoveredAssetList_organization$key
  >(discoveredAssetListFragment, organizationKey);
  const connection = organization.inventoryAssets;
  const canUpdate = organization.canUpdateAsset ?? false;
  const { list } = inventoryAssetsPage();
  const { actionColumn, contentColumn } = discoveredAssetList();

  if (connection.edges.length === 0) {
    return <DiscoveredAssetListEmpty />;
  }

  return (
    <div className={list()}>
      <Table size={2} variant="surface" layout="auto">
        <TableHeader>
          <TableRow align="center">
            <TableColumnHeaderCell>{t("list.columns.name")}</TableColumnHeaderCell>
            <TableColumnHeaderCell className={contentColumn()}>
              {t("list.columns.kind")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell className={contentColumn()}>
              {t("list.columns.account")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell className={contentColumn()}>
              {t("list.columns.region")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell className={contentColumn()}>
              {t("list.columns.discovered")}
            </TableColumnHeaderCell>
            {canUpdate && (
              <TableColumnHeaderCell
                className={actionColumn({ className: contentColumn() })}
                justify="end"
              >
                {t("discovered.actions")}
              </TableColumnHeaderCell>
            )}
          </TableRow>
        </TableHeader>
        <TableBody>
          {connection.edges.map(edge => (
            <DiscoveredAssetListItem
              key={edge.node.id}
              assetKey={edge.node}
              onAcknowledged={() => {
                refetch({}, { fetchPolicy: "network-only" });
                onChanged();
              }}
            />
          ))}
        </TableBody>
      </Table>
      <Pagination
        hasPrevious={connection.pageInfo.hasPreviousPage}
        hasNext={connection.pageInfo.hasNextPage}
        previousLabel={t("list.actions.previous")}
        nextLabel={t("list.actions.next")}
        showLabels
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
      />
    </div>
  );
}
