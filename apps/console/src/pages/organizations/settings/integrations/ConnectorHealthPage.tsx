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

import { CaretLeftIcon, HeartbeatIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Drawer } from "@probo/ui/src/v2/Drawer/Drawer";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery, useQueryLoader } from "react-relay";

import type { ConnectorHealthCheckListQuery } from "#/__generated__/core/ConnectorHealthCheckListQuery.graphql";
import type { ConnectorHealthPageQuery } from "#/__generated__/core/ConnectorHealthPageQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";

import { connectorHealthCheckListQuery } from "./_components/ConnectorHealthCheckList";
import { ConnectorHealthChecksDrawer } from "./_components/ConnectorHealthChecksDrawer";
import { ConnectorHealthListItem } from "./_components/ConnectorHealthListItem";
import { integrationListPath } from "./_lib/integrationPath";
import { connectorHealthPage } from "./variants";

export const connectorHealthPageQuery = graphql`
  query ConnectorHealthPageQuery($organizationId: ID!) {
    organization: node(id: $organizationId) {
      __typename
      ... on Organization {
        connectors {
          id
          ...ConnectorHealthListItem_connector
        }
      }
    }
  }
`;

interface ConnectorHealthPageProps {
  queryRef: PreloadedQuery<ConnectorHealthPageQuery>;
}

export function ConnectorHealthPage({ queryRef }: ConnectorHealthPageProps) {
  const { t } = useTranslation("organizations/settings/integrations");
  const organizationId = useOrganizationId();
  const checksHandle = useMemo(() => Drawer.createHandle<string>(), []);
  const [checksRef, loadChecks] = useQueryLoader<ConnectorHealthCheckListQuery>(
    connectorHealthCheckListQuery,
  );
  const { organization } = usePreloadedQuery<ConnectorHealthPageQuery>(
    connectorHealthPageQuery,
    queryRef,
  );

  usePageTitle(t("healthPage.title"));

  if (organization.__typename !== "Organization") {
    throw new NotFoundError(t("listPage.notFound"));
  }

  const { root, back, intro, empty, emptyIcon } = connectorHealthPage();

  function openChecks(connectorId: string) {
    loadChecks({ connectorId }, { fetchPolicy: "network-only" });
    checksHandle.openWithPayload(connectorId);
  }

  return (
    <div className={root()}>
      <Link
        to={integrationListPath(organizationId)}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className={back()}
      >
        {t("healthPage.back")}
      </Link>
      <div className={intro()}>
        <Heading level={1} size={6} weight="medium" highContrast>
          {t("healthPage.title")}
        </Heading>
        <Text size={2} color="faint">
          {t("healthPage.description")}
        </Text>
      </div>
      {organization.connectors.length === 0
        ? (
            <Card variant="soft" size={2}>
              <div className={empty()}>
                <HeartbeatIcon size={24} className={emptyIcon()} />
                <Text size={2} color="faint">
                  {t("healthPage.empty")}
                </Text>
              </div>
            </Card>
          )
        : (
            <Table variant="surface" size={2}>
              <TableHeader>
                <TableRow>
                  <TableColumnHeaderCell>{t("healthPage.columns.connector")}</TableColumnHeaderCell>
                  <TableColumnHeaderCell>{t("healthPage.columns.status")}</TableColumnHeaderCell>
                  <TableColumnHeaderCell>{t("healthPage.columns.lastHealthy")}</TableColumnHeaderCell>
                  <TableColumnHeaderCell>{t("healthPage.columns.lastFailure")}</TableColumnHeaderCell>
                  <TableColumnHeaderCell>{t("healthPage.columns.consecutiveFailures")}</TableColumnHeaderCell>
                  <TableColumnHeaderCell>{t("healthPage.columns.nextCheck")}</TableColumnHeaderCell>
                </TableRow>
              </TableHeader>
              <TableBody>
                {organization.connectors.map(connector => (
                  <ConnectorHealthListItem
                    key={connector.id}
                    connectorKey={connector}
                    onOpen={() => openChecks(connector.id)}
                  />
                ))}
              </TableBody>
            </Table>
          )}
      <ConnectorHealthChecksDrawer
        handle={checksHandle}
        queryRef={checksRef}
      />
    </div>
  );
}
