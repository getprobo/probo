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

import { Button } from "@probo/ui/src/v2/Button/Button";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { type RefObject, useEffect, useTransition } from "react";
import { useTranslation } from "react-i18next";
import { graphql, usePaginationFragment } from "react-relay";

import type { AssetChangeHistory_asset$key } from "#/__generated__/core/AssetChangeHistory_asset.graphql";
import type { AssetChangeHistoryRefetchQuery } from "#/__generated__/core/AssetChangeHistoryRefetchQuery.graphql";

import { assetChangeHistory, historyColumnWidth, inventoryAssetsPage } from "./_components/variants";
import { AssetChangeHistoryListItem } from "./AssetChangeHistoryListItem";

const pageSize = 20;

const assetChangeHistoryFragment = graphql`
  fragment AssetChangeHistory_asset on Asset
  @refetchable(queryName: "AssetChangeHistoryRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    changeEvents(
      first: $first
      after: $after
      orderBy: { field: OBSERVED_AT, direction: DESC }
    ) @connection(key: "AssetChangeHistory_changeEvents") @required(action: THROW) {
      edges {
        node {
          id
          ...AssetChangeHistoryListItem_event
        }
      }
    }
  }
`;

export function AssetChangeHistory(props: {
  asset: AssetChangeHistory_asset$key;
  refreshHistoryRef?: RefObject<(() => void) | null>;
}) {
  const { asset, refreshHistoryRef } = props;
  const { t } = useTranslation("organizations/assets");
  const { data, hasNext, isLoadingNext, loadNext, refetch } = usePaginationFragment<
    AssetChangeHistoryRefetchQuery,
    AssetChangeHistory_asset$key
  >(assetChangeHistoryFragment, asset);
  const [isRefreshing, startTransition] = useTransition();
  useEffect(() => {
    if (refreshHistoryRef == null) {
      return;
    }

    refreshHistoryRef.current = () => {
      startTransition(() => {
        refetch({}, { fetchPolicy: "network-only" });
      });
    };

    return () => {
      refreshHistoryRef.current = null;
    };
  }, [refetch, refreshHistoryRef, startTransition]);
  const { history } = inventoryAssetsPage();
  const { more, shortColumn, changeColumn } = assetChangeHistory();
  const edges = data.changeEvents.edges;

  return (
    <section className={history()} aria-busy={isLoadingNext || isRefreshing}>
      <Heading level={2} size={3} weight="medium">
        {t("details.history.title")}
      </Heading>
      <Table size={2} variant="surface">
        <TableHeader>
          <TableRow>
            <TableColumnHeaderCell className={shortColumn()} width={historyColumnWidth.short}>
              {t("details.history.columns.time")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell className={shortColumn()} width={historyColumnWidth.short}>
              {t("details.history.columns.actor")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell className={changeColumn()} width={historyColumnWidth.change}>
              {t("details.history.columns.change")}
            </TableColumnHeaderCell>
          </TableRow>
        </TableHeader>
        <TableBody>
          {edges.length === 0
            ? (
                <TableRow>
                  <TableCell colSpan={3} justify="center">
                    <Text size={2} color="faint">{t("details.history.empty")}</Text>
                  </TableCell>
                </TableRow>
              )
            : edges.map(({ node }) => (
                <AssetChangeHistoryListItem key={node.id} eventKey={node} />
              ))}
        </TableBody>
      </Table>
      {hasNext && (
        <div className={more()}>
          <Button
            variant="soft"
            color="neutral"
            loading={isLoadingNext}
            onClick={() => loadNext(pageSize)}
          >
            {t("details.history.showMore")}
          </Button>
        </div>
      )}
    </section>
  );
}
