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

import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableLink } from "@probo/ui/src/v2/Table/TableLink";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { AuditProgramAuditListItem_audit$key } from "#/__generated__/core/AuditProgramAuditListItem_audit.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { getAuditStateBadgeColor } from "../../_lib/auditStateBadgeColor";
import { formatAuditPeriod } from "../../_lib/formatAuditPeriod";

const auditProgramAuditListItemFragment = graphql`
  fragment AuditProgramAuditListItem_audit on Audit {
    id
    name
    auditProgramRole
    state
    auditDates {
      start
      end
    }
    validity {
      start
      end
    }
  }
`;

interface AuditProgramAuditListItemProps {
  auditKey: AuditProgramAuditListItem_audit$key;
}

export function AuditProgramAuditListItem({ auditKey }: AuditProgramAuditListItemProps) {
  const { i18n, t } = useTranslation("organizations/audits/programs");
  const organizationId = useOrganizationId();
  const audit = useFragment(auditProgramAuditListItemFragment, auditKey);

  function formatPeriod(start?: string | null, end?: string | null) {
    return formatAuditPeriod({
      language: i18n.language,
      start,
      end,
      from: date => t("auditPrograms.period.from", { date }),
      until: date => t("auditPrograms.period.until", { date }),
      notSet: t("auditPrograms.period.notSet"),
    });
  }

  return (
    <TableRow align="center" interactive>
      <TableRowHeaderCell>
        <TableLink to={`/organizations/${organizationId}/governance/audits/${audit.id}`}>
          {audit.name || t("auditPrograms.untitled")}
        </TableLink>
      </TableRowHeaderCell>
      <TableCell>{audit.auditProgramRole ?? "-"}</TableCell>
      <TableCell>
        <Badge color={getAuditStateBadgeColor(audit.state)}>
          {t(`auditPrograms.states.${audit.state.toLowerCase()}`)}
        </Badge>
      </TableCell>
      <TableCell className="whitespace-nowrap">
        {formatPeriod(audit.auditDates?.start, audit.auditDates?.end)}
      </TableCell>
      <TableCell className="whitespace-nowrap">
        {formatPeriod(audit.validity?.start, audit.validity?.end)}
      </TableCell>
    </TableRow>
  );
}
