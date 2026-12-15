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

import { dateTimeFormat } from "@probo/i18n";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { ConnectorHealthHistoryListItem_event$key } from "#/__generated__/core/ConnectorHealthHistoryListItem_event.graphql";
import { connectionTone } from "#/pages/organizations/_lib/connectorStatus";

import { ConnectorConnectionBadge } from "./ConnectorConnectionBadge";

const connectorHealthHistoryListItemFragment = graphql`
  fragment ConnectorHealthHistoryListItem_event on ConnectorHealthEvent {
    observedAt
    status
    failureCode
  }
`;

interface ConnectorHealthHistoryListItemProps {
  eventKey: ConnectorHealthHistoryListItem_event$key;
}

export function ConnectorHealthHistoryListItem({
  eventKey,
}: ConnectorHealthHistoryListItemProps) {
  const { i18n, t } = useTranslation("organizations/settings/integrations");
  const event = useFragment(connectorHealthHistoryListItemFragment, eventKey);
  const observedAt = dateTimeFormat(i18n.language, event.observedAt);
  const status = event.status;
  const failureCode = event.failureCode == null || event.failureCode.trim() === ""
    ? t("detailsPage.history.emptyValue")
    : event.failureCode;

  return (
    <TableRow align="center">
      <TableCell>
        {observedAt === "" ? t("detailsPage.history.unknown") : observedAt}
      </TableCell>
      <TableCell>
        {status == null
          ? t("detailsPage.history.unknown")
          : (
              <ConnectorConnectionBadge
                aggregated={false}
                aggregatedTotal={null}
                connectedCount={status === "CONNECTED" ? 1 : 0}
                tone={connectionTone(status)}
                solo={{ status, issue: null, warning: false }}
              />
            )}
      </TableCell>
      <TableCell overflow="truncate">{failureCode}</TableCell>
    </TableRow>
  );
}
