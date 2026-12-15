// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import { DotsThreeIcon, TrashIcon } from "@phosphor-icons/react";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import { Dropdown } from "@probo/ui/src/v2/Dropdown/Dropdown";
import { DropdownItem } from "@probo/ui/src/v2/Dropdown/DropdownItem";
import { DropdownPopup } from "@probo/ui/src/v2/Dropdown/DropdownPopup";
import { DropdownTrigger } from "@probo/ui/src/v2/Dropdown/DropdownTrigger";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableLink } from "@probo/ui/src/v2/Table/TableLink";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { AuditListItem_audit$key } from "#/__generated__/core/AuditListItem_audit.graphql";
import { useAuditFrameworkNames } from "#/components/audits/AuditFrameworkNames";
import { deleteAuditMutation } from "#/hooks/graph/AuditGraph";
import { useMutationWithToasts } from "#/hooks/useMutationWithToasts";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { getAuditStateBadgeColor } from "../_lib/auditStateBadgeColor";
import { formatAuditPeriod } from "../_lib/formatAuditPeriod";

const auditListItemFragment = graphql`
  fragment AuditListItem_audit on Audit {
    id
    name
    validity {
      start
      end
    }
    auditDates {
      start
      end
    }
    reportFiles {
      id
    }
    auditProgram {
      id
      name
    }
    state
    ...AuditFrameworkNames_audit
    canDelete: permission(action: "core:audit:delete")
  }
`;

interface AuditListItemProps {
  auditKey: AuditListItem_audit$key;
  connectionId: string;
  hasAnyAction: boolean;
}

export function AuditListItem({
  auditKey,
  connectionId,
  hasAnyAction,
}: AuditListItemProps) {
  const audit = useFragment(auditListItemFragment, auditKey);
  const organizationId = useOrganizationId();
  const { i18n, t } = useTranslation();
  const [deleteOpen, setDeleteOpen] = useState(false);
  const { label: frameworkLabel } = useAuditFrameworkNames(audit);
  const [deleteAudit, isDeleting] = useMutationWithToasts(deleteAuditMutation, {
    successMessage: t("auditGraph.messages.deleted"),
    errorMessage: t("auditGraph.errors.delete"),
  });

  function formatPeriod(
    start: string | null | undefined,
    end: string | null | undefined,
  ) {
    return formatAuditPeriod({
      language: i18n.language,
      start,
      end,
      from: date => t("auditsPage.row.period.from", { date }),
      until: date => t("auditsPage.row.period.until", { date }),
      notSet: t("auditsPage.row.notSet"),
    });
  }

  return (
    <>
      <TableRow align="center" interactive>
        <TableRowHeaderCell>
          <TableLink to={`/organizations/${organizationId}/governance/audits/${audit.id}`}>
            {audit.name || t("auditsPage.row.untitled")}
          </TableLink>
        </TableRowHeaderCell>
        <TableCell>
          {frameworkLabel || t("auditsPage.row.unknownFramework")}
        </TableCell>
        <TableCell interactive={audit.auditProgram != null}>
          {audit.auditProgram
            ? (
                <Link
                  to={`/organizations/${organizationId}/governance/audits/programs/${audit.auditProgram.id}`}
                  size={2}
                  color="neutral"
                >
                  {audit.auditProgram.name}
                </Link>
              )
            : "—"}
        </TableCell>
        <TableCell>
          <Badge color={getAuditStateBadgeColor(audit.state)}>
            {t(`auditsPage.states.${audit.state.toLowerCase()}`)}
          </Badge>
        </TableCell>
        <TableCell className="whitespace-nowrap">
          {formatPeriod(audit.auditDates?.start, audit.auditDates?.end)}
        </TableCell>
        <TableCell className="whitespace-nowrap">
          {formatPeriod(audit.validity?.start, audit.validity?.end)}
        </TableCell>
        <TableCell>
          {(audit.reportFiles?.length ?? 0) > 0
            ? (
                <Badge color="green">
                  {t("auditsPage.row.uploaded")}
                </Badge>
              )
            : (
                <Badge color="neutral">
                  {t("auditsPage.row.notUploaded")}
                </Badge>
              )}
        </TableCell>
        {hasAnyAction && (
          <TableCell interactive={audit.canDelete} className="w-12 text-end">
            {audit.canDelete && (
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
                    color="error"
                    onClick={() => setDeleteOpen(true)}
                  >
                    <TrashIcon />
                    {t("auditsPage.actions.delete")}
                  </DropdownItem>
                </DropdownPopup>
              </Dropdown>
            )}
          </TableCell>
        )}
      </TableRow>
      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title={t("auditsPage.actions.delete")}
        description={t("auditGraph.deleteConfirmation", {
          frameworkName: frameworkLabel || t("auditsPage.row.unknownFramework"),
        })}
        cancelLabel={t("common.actions.cancel")}
        confirmLabel={t("auditsPage.actions.delete")}
        confirmIcon={<TrashIcon />}
        loading={isDeleting}
        onConfirm={() => {
          void deleteAudit({
            variables: {
              input: {
                auditId: audit.id,
              },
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
