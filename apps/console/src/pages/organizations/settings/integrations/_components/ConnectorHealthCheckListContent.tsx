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

import { XIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { DrawerBody } from "@probo/ui/src/v2/Drawer/DrawerBody";
import { DrawerClose } from "@probo/ui/src/v2/Drawer/DrawerClose";
import { DrawerHeader } from "@probo/ui/src/v2/Drawer/DrawerHeader";
import { DrawerTitle } from "@probo/ui/src/v2/Drawer/DrawerTitle";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, usePaginationFragment } from "react-relay";

import type { ConnectorHealthCheckListContent_connector$key } from "#/__generated__/core/ConnectorHealthCheckListContent_connector.graphql";
import type { ConnectorHealthCheckListContentPaginationQuery } from "#/__generated__/core/ConnectorHealthCheckListContentPaginationQuery.graphql";

import { connectorHealthDrawer } from "../variants";

import { ConnectorHealthCheckListItem } from "./ConnectorHealthCheckListItem";

const PAGE_SIZE = 20;

const connectorHealthCheckListContentFragment = graphql`
  fragment ConnectorHealthCheckListContent_connector on Connector
  @refetchable(queryName: "ConnectorHealthCheckListContentPaginationQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    healthChecks(
      first: $first
      after: $after
      orderBy: { direction: DESC, field: STARTED_AT }
    ) @connection(key: "ConnectorHealthCheckListContent_healthChecks", filters: []) {
      totalCount
      edges {
        node {
          id
          ...ConnectorHealthCheckListItem_check
        }
      }
    }
  }
`;

interface ConnectorHealthCheckListContentProps {
  title: string;
  connectorKey: ConnectorHealthCheckListContent_connector$key;
}

export function ConnectorHealthCheckListContent({ title, connectorKey }: ConnectorHealthCheckListContentProps) {
  const { t } = useTranslation("organizations/settings/integrations");
  const { data, loadNext, hasNext, isLoadingNext } = usePaginationFragment<
    ConnectorHealthCheckListContentPaginationQuery,
    ConnectorHealthCheckListContent_connector$key
  >(connectorHealthCheckListContentFragment, connectorKey);
  const checks = data.healthChecks.edges;
  const { heading, title: titleSlot, list, loadMore, empty } = connectorHealthDrawer();

  return (
    <>
      <DrawerHeader>
        <div className={heading()}>
          <div className={titleSlot()}>
            <DrawerTitle>{title}</DrawerTitle>
            <Text size={2} color="faint">{data.healthChecks.totalCount}</Text>
          </div>
          <Text size={2} color="faint">{t("healthPage.checks.retention")}</Text>
        </div>
        <DrawerClose
          render={(
            <IconButton
              variant="ghost"
              color="neutral"
              size={2}
              aria-label={t("detailsPage.actions.close")}
            >
              <XIcon />
            </IconButton>
          )}
        />
      </DrawerHeader>
      <DrawerBody>
        {checks.length === 0
          ? (
              <Card variant="soft" size={2}>
                <div className={empty()}>
                  <Text size={2} color="faint">
                    {t("healthPage.checks.empty")}
                  </Text>
                </div>
              </Card>
            )
          : (
              <div className={list()}>
                <Table variant="surface" size={1}>
                  <TableHeader>
                    <TableRow>
                      <TableColumnHeaderCell>{t("healthPage.checks.columns.startedAt")}</TableColumnHeaderCell>
                      <TableColumnHeaderCell>{t("healthPage.checks.columns.status")}</TableColumnHeaderCell>
                      <TableColumnHeaderCell>{t("healthPage.checks.columns.failureReason")}</TableColumnHeaderCell>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {checks.map(({ node }) => (
                      <ConnectorHealthCheckListItem key={node.id} checkKey={node} />
                    ))}
                  </TableBody>
                </Table>
                {hasNext && (
                  <Button
                    variant="ghost"
                    color="neutral"
                    loading={isLoadingNext}
                    className={loadMore()}
                    onClick={() => loadNext(PAGE_SIZE)}
                  >
                    {t("healthPage.checks.loadMore")}
                  </Button>
                )}
              </div>
            )}
      </DrawerBody>
    </>
  );
}
