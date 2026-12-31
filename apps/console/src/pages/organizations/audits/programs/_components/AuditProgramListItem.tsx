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

import { CalendarPlusIcon, DotsThreeIcon, TrashIcon } from "@phosphor-icons/react";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import { Dropdown } from "@probo/ui/src/v2/Dropdown/Dropdown";
import { DropdownItem } from "@probo/ui/src/v2/Dropdown/DropdownItem";
import { DropdownPopup } from "@probo/ui/src/v2/Dropdown/DropdownPopup";
import { DropdownTrigger } from "@probo/ui/src/v2/Dropdown/DropdownTrigger";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableLink } from "@probo/ui/src/v2/Table/TableLink";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { AuditProgramListItem_auditProgram$key } from "#/__generated__/core/AuditProgramListItem_auditProgram.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { formatAuditPeriod, formatCalendarDate } from "../../_lib/formatAuditPeriod";
import { useDeleteAuditProgram } from "../_lib/auditProgramMutations";
import { useAuditProgramCalendarExport } from "../_lib/useAuditProgramCalendarExport";

const auditProgramListItemFragment = graphql`
  fragment AuditProgramListItem_auditProgram on AuditProgram {
    id
    name
    framework @required(action: THROW) {
      id
      name
    }
    validity {
      start
      end
    }
    audits(first: 0) @required(action: THROW) {
      totalCount
    }
    cycle @required(action: THROW) {
      nextAuditAt
    }
    canDelete: permission(action: "core:audit-program:delete")
  }
`;

interface AuditProgramListItemProps {
  auditProgramKey: AuditProgramListItem_auditProgram$key;
  connectionId: string;
}

export function AuditProgramListItem({
  auditProgramKey,
  connectionId,
}: AuditProgramListItemProps) {
  const { i18n, t } = useTranslation("organizations/audits/programs");
  const organizationId = useOrganizationId();
  const auditProgram = useFragment(auditProgramListItemFragment, auditProgramKey);
  const { exportCalendar, isExporting } = useAuditProgramCalendarExport();
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleteAuditProgram, isDeleting] = useDeleteAuditProgram();

  return (
    <>
      <TableRow align="center" interactive>
        <TableRowHeaderCell>
          <TableLink to={`/organizations/${organizationId}/governance/audits/programs/${auditProgram.id}`}>
            {auditProgram.name}
          </TableLink>
        </TableRowHeaderCell>
        <TableCell>
          {auditProgram.framework.name}
        </TableCell>
        <TableCell className="whitespace-nowrap">
          {formatAuditPeriod({
            language: i18n.language,
            start: auditProgram.validity?.start,
            end: auditProgram.validity?.end,
            from: date => t("auditPrograms.period.from", { date }),
            until: date => t("auditPrograms.period.until", { date }),
            notSet: t("auditPrograms.period.notSet"),
          })}
        </TableCell>
        <TableCell className="whitespace-nowrap">
          {auditProgram.cycle.nextAuditAt
            ? formatCalendarDate(i18n.language, auditProgram.cycle.nextAuditAt)
            : "-"}
        </TableCell>
        <TableCell>{auditProgram.audits.totalCount}</TableCell>
        <TableCell interactive className="w-12 text-end">
          <Dropdown>
            <DropdownTrigger
              render={(
                <IconButton
                  variant="ghost"
                  size={1}
                  aria-label={t("common.actions.moreActions")}
                >
                  <DotsThreeIcon />
                </IconButton>
              )}
            />
            <DropdownPopup align="end">
              <DropdownItem
                disabled={isExporting}
                iconStart={<CalendarPlusIcon />}
                onClick={() => void exportCalendar(auditProgram.id).catch(() => {})}
              >
                {t("auditPrograms.details.actions.addToCalendar")}
              </DropdownItem>
              {auditProgram.canDelete && (
                <DropdownItem
                  color="error"
                  iconStart={<TrashIcon />}
                  onClick={() => setDeleteOpen(true)}
                >
                  {t("auditPrograms.list.actions.delete")}
                </DropdownItem>
              )}
            </DropdownPopup>
          </Dropdown>
        </TableCell>
      </TableRow>
      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title={t("auditPrograms.list.actions.delete")}
        description={t("auditPrograms.deleteConfirmation", { name: auditProgram.name })}
        cancelLabel={t("common.actions.cancel")}
        confirmLabel={t("auditPrograms.list.actions.delete")}
        confirmIcon={<TrashIcon />}
        loading={isDeleting}
        onConfirm={() => {
          void deleteAuditProgram({
            variables: {
              input: { auditProgramId: auditProgram.id },
              connections: [connectionId],
            },
          }).then(() => {
            setDeleteOpen(false);
          }).catch(() => {});
        }}
      />
    </>
  );
}
