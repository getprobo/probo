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
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { ConnectorHealthCheckListItem_check$key } from "#/__generated__/core/ConnectorHealthCheckListItem_check.graphql";

import { ConnectorHealthStatusBadge } from "./ConnectorHealthStatusBadge";

const connectorHealthCheckListItemFragment = graphql`
  fragment ConnectorHealthCheckListItem_check on ConnectorHealthCheck {
    status
    failureReason
    startedAt
  }
`;

interface ConnectorHealthCheckListItemProps {
  checkKey: ConnectorHealthCheckListItem_check$key;
}

export function ConnectorHealthCheckListItem({ checkKey }: ConnectorHealthCheckListItemProps) {
  const { t, i18n } = useTranslation("organizations/settings/integrations");
  const check = useFragment(connectorHealthCheckListItemFragment, checkKey);

  return (
    <TableRow align="center">
      <TableRowHeaderCell>
        <Text size={2}>{dateTimeFormat(i18n.language, check.startedAt)}</Text>
      </TableRowHeaderCell>
      <TableCell>
        <ConnectorHealthStatusBadge status={check.status} />
      </TableCell>
      <TableCell>
        <Text size={2} color="faint">
          {check.failureReason == null
            ? ""
            : t(`healthPage.failureReasons.${check.failureReason}`)}
        </Text>
      </TableCell>
    </TableRow>
  );
}
