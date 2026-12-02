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

import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";

import type { ConnectorHealthCheckListQuery } from "#/__generated__/core/ConnectorHealthCheckListQuery.graphql";
import { NotFoundError } from "#/lib/relay/errors";

import { ConnectorHealthCheckListContent } from "./ConnectorHealthCheckListContent";

export const connectorHealthCheckListQuery = graphql`
  query ConnectorHealthCheckListQuery($connectorId: ID!) {
    connector: node(id: $connectorId) {
      __typename
      ... on Connector {
        displayName
        name
        ...ConnectorHealthCheckListContent_connector
      }
    }
  }
`;

interface ConnectorHealthCheckListProps {
  queryRef: PreloadedQuery<ConnectorHealthCheckListQuery>;
}

export function ConnectorHealthCheckList({ queryRef }: ConnectorHealthCheckListProps) {
  const { t } = useTranslation("organizations/settings/integrations");
  const data = usePreloadedQuery<ConnectorHealthCheckListQuery>(
    connectorHealthCheckListQuery,
    queryRef,
  );

  if (data.connector?.__typename !== "Connector") {
    throw new NotFoundError(t("detailsPage.notFound"));
  }

  return (
    <ConnectorHealthCheckListContent
      title={t("healthPage.checks.titleFor", {
        provider: data.connector.displayName,
        name: data.connector.name,
      })}
      connectorKey={data.connector}
    />
  );
}
