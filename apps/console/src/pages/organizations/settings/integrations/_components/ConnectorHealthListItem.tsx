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
import { ThirdPartyLogo } from "@probo/ui";
import { TableButton } from "@probo/ui/src/v2/Table/TableButton";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { ConnectorHealthListItem_connector$key } from "#/__generated__/core/ConnectorHealthListItem_connector.graphql";

import { connectorHealthPage } from "../variants";

import { ConnectorHealthStatusBadge } from "./ConnectorHealthStatusBadge";

const connectorHealthListItemFragment = graphql`
  fragment ConnectorHealthListItem_connector on Connector {
    name
    provider
    displayName
    health {
      latestCheck {
        status
        failureReason
      }
      lastHealthyAt
      lastFailedAt
      consecutiveFailures
      nextCheckAt
    }
  }
`;

interface ConnectorHealthListItemProps {
  connectorKey: ConnectorHealthListItem_connector$key;
  onOpen: () => void;
}

export function ConnectorHealthListItem({ connectorKey, onOpen }: ConnectorHealthListItemProps) {
  const { t, i18n } = useTranslation("organizations/settings/integrations");
  const connector = useFragment(connectorHealthListItemFragment, connectorKey);
  const { health } = connector;
  const latest = health.latestCheck;
  const { connector: identity, logo, name, failure } = connectorHealthPage();

  return (
    <TableRow align="center" interactive>
      <TableRowHeaderCell>
        <div className={identity()}>
          <ThirdPartyLogo thirdParty={connector.provider} className={logo()} />
          <div className={name()}>
            <TableButton
              aria-label={t("healthPage.actions.openChecks", { name: connector.displayName })}
              onClick={onOpen}
            >
              <Text size={2} weight="medium" highContrast>
                {connector.displayName}
              </Text>
            </TableButton>
            <Text size={1} color="faint">{connector.name}</Text>
          </div>
        </div>
      </TableRowHeaderCell>
      <TableCell>
        <ConnectorHealthStatusBadge status={latest?.status ?? null} />
      </TableCell>
      <TableCell>
        <Text size={2}>
          {health.lastHealthyAt == null
            ? t("healthPage.never")
            : dateTimeFormat(i18n.language, health.lastHealthyAt)}
        </Text>
      </TableCell>
      <TableCell>
        <div className={failure()}>
          <Text size={2}>
            {health.lastFailedAt == null
              ? t("healthPage.none")
              : dateTimeFormat(i18n.language, health.lastFailedAt)}
          </Text>
          {latest?.failureReason != null && (
            <Text size={1} color="faint">
              {t(`healthPage.failureReasons.${latest.failureReason}`)}
            </Text>
          )}
        </div>
      </TableCell>
      <TableCell>
        <Text size={2}>{health.consecutiveFailures}</Text>
      </TableCell>
      <TableCell>
        <Text size={2}>{dateTimeFormat(i18n.language, health.nextCheckAt)}</Text>
      </TableCell>
    </TableRow>
  );
}
