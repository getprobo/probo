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
import { useTranslation } from "react-i18next";
import { graphql, usePaginationFragment } from "react-relay";

import type { ConnectorHealthHistory_connector$key } from "#/__generated__/core/ConnectorHealthHistory_connector.graphql";
import type { ConnectorHealthHistoryRefetchQuery } from "#/__generated__/core/ConnectorHealthHistoryRefetchQuery.graphql";

import { connectorDetailsPage } from "../variants";

import { ConnectorHealthHistoryListItem } from "./ConnectorHealthHistoryListItem";

const pageSize = 20;

const connectorHealthHistoryFragment = graphql`
  fragment ConnectorHealthHistory_connector on Connector
  @refetchable(queryName: "ConnectorHealthHistoryRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    name
    healthEvents(
      first: $first
      after: $after
      orderBy: { field: OBSERVED_AT, direction: DESC }
    ) @connection(key: "ConnectorHealthHistory_healthEvents") {
      edges {
        node {
          id
          ...ConnectorHealthHistoryListItem_event
        }
      }
    }
  }
`;

interface ConnectorHealthHistoryProps {
  connector: ConnectorHealthHistory_connector$key;
  labeled: boolean;
}

export function ConnectorHealthHistory({
  connector: connectorKey,
  labeled,
}: ConnectorHealthHistoryProps) {
  const { t } = useTranslation("organizations/settings/integrations");
  const { data, hasNext, isLoadingNext, loadNext } = usePaginationFragment<
    ConnectorHealthHistoryRefetchQuery,
    ConnectorHealthHistory_connector$key
  >(connectorHealthHistoryFragment, connectorKey);
  const { history, more } = connectorDetailsPage();
  const edges = data.healthEvents?.edges ?? [];

  return (
    <section className={history()} aria-busy={isLoadingNext}>
      <Heading level={2} size={3} weight="medium">
        {t("detailsPage.history.title")}
      </Heading>
      {labeled && (
        <Text size={2} color="faint">{data.name}</Text>
      )}
      <Table size={2} variant="surface">
        <TableHeader>
          <TableRow>
            <TableColumnHeaderCell>
              {t("detailsPage.history.columns.time")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell>
              {t("detailsPage.history.columns.status")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell>
              {t("detailsPage.history.columns.failureCode")}
            </TableColumnHeaderCell>
          </TableRow>
        </TableHeader>
        <TableBody>
          {edges.length === 0
            ? (
                <TableRow>
                  <TableCell colSpan={3} justify="center">
                    <Text size={2} color="faint">{t("detailsPage.history.empty")}</Text>
                  </TableCell>
                </TableRow>
              )
            : edges.map(({ node }) => (
                <ConnectorHealthHistoryListItem key={node.id} eventKey={node} />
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
            {t("detailsPage.history.showMore")}
          </Button>
        </div>
      )}
    </section>
  );
}
