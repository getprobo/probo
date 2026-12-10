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

import { dateFormat } from "@probo/i18n";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableLink } from "@probo/ui/src/v2/Table/TableLink";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { useLocation } from "react-router";
import { graphql } from "relay-runtime";

import type { AgreementListItem_documentSigningConfig$key } from "#/__generated__/core/AgreementListItem_documentSigningConfig.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import {
  agreementModeColor,
  agreementOptionKey,
  agreementStateColor,
} from "../_lib/agreementOptions";
import { agreementDetailsPath } from "../_lib/agreementPath";

import { agreementColumnWidth, agreementsPage } from "./variants";

const agreementListItemFragment = graphql`
  fragment AgreementListItem_documentSigningConfig on DocumentSigningConfig {
    id
    name
    state
    mode
    updatedAt
    document {
      id
      title
    }
    acceptances(first: 0) {
      totalCount
    }
  }
`;

interface AgreementListItemProps {
  agreementKey: AgreementListItem_documentSigningConfig$key;
}

export function AgreementListItem({ agreementKey }: AgreementListItemProps) {
  const { i18n, t } = useTranslation("organizations/agreements");
  const organizationId = useOrganizationId();
  const location = useLocation();
  const agreement = useFragment(agreementListItemFragment, agreementKey);
  const { name, nameCell } = agreementsPage();

  return (
    <TableRow align="start" interactive>
      <TableRowHeaderCell className={nameCell()} minWidth={agreementColumnWidth.name}>
        <TableLink
          to={{
            pathname: agreementDetailsPath(organizationId, agreement.id),
            search: location.search,
          }}
        >
          <Text size={2} highContrast className={name()}>
            {agreement.name}
          </Text>
        </TableLink>
      </TableRowHeaderCell>
      <TableCell minWidth={agreementColumnWidth.document}>
        <Text size={2}>{agreement.document.title}</Text>
      </TableCell>
      <TableCell width={agreementColumnWidth.state}>
        <Badge variant="soft" color={agreementStateColor(agreement.state)}>
          {t(`list.states.${agreementOptionKey(agreement.state)}`)}
        </Badge>
      </TableCell>
      <TableCell width={agreementColumnWidth.mode}>
        <Badge variant="soft" color={agreementModeColor(agreement.mode)}>
          {t(`list.modes.${agreementOptionKey(agreement.mode)}`)}
        </Badge>
      </TableCell>
      <TableCell width={agreementColumnWidth.acceptances}>
        <Text size={2}>{agreement.acceptances.totalCount}</Text>
      </TableCell>
      <TableCell width={agreementColumnWidth.updated}>
        <Text size={2}>
          {dateFormat(i18n.language, agreement.updatedAt, { dateStyle: "medium" })}
        </Text>
      </TableCell>
    </TableRow>
  );
}
