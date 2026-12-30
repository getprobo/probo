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

import { DotsThreeIcon, PencilSimpleIcon, TrashIcon } from "@phosphor-icons/react";
import { Dropdown } from "@probo/ui/src/v2/Dropdown/Dropdown";
import { DropdownItem } from "@probo/ui/src/v2/Dropdown/DropdownItem";
import { DropdownPopup } from "@probo/ui/src/v2/Dropdown/DropdownPopup";
import { DropdownTrigger } from "@probo/ui/src/v2/Dropdown/DropdownTrigger";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableLink } from "@probo/ui/src/v2/Table/TableLink";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { RiskListItem_risk$key } from "#/__generated__/core/RiskListItem_risk.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { risksPage } from "../variants";

import { FormRiskDialog } from "./FormRiskDialog";
import { RiskDeleteDialog } from "./RiskDeleteDialog";

const riskListItemFragment = graphql`
  fragment RiskListItem_risk on Risk {
    id
    referenceId
    name
    category
    canUpdate: permission(action: "risk-management:risk:update")
    canDelete: permission(action: "risk-management:risk:delete")
    ...FormRiskDialog_risk
    ...RiskDeleteDialog_risk
  }
`;

interface RiskListItemProps {
  riskKey: RiskListItem_risk$key;
  connectionId: string;
}

export function RiskListItem({ riskKey, connectionId }: RiskListItemProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const risk = useFragment(riskListItemFragment, riskKey);
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const { nameCell, name, reference } = risksPage();

  return (
    <TableRow align="center" interactive>
      <TableCell>
        <Text size={2} className={reference()}>{risk.referenceId}</Text>
      </TableCell>
      <TableRowHeaderCell className={nameCell()}>
        <TableLink
          to={`/organizations/${organizationId}/risk-management/risks/${risk.id}/mitigations`}
          className={name()}
        >
          {risk.name}
        </TableLink>
      </TableRowHeaderCell>
      <TableCell>
        <Text size={2}>{risk.category}</Text>
      </TableCell>
      <TableCell interactive={risk.canUpdate || risk.canDelete} justify="end">
        {(risk.canUpdate || risk.canDelete) && (
          <Dropdown>
            <DropdownTrigger
              render={(
                <IconButton
                  variant="ghost"
                  color="neutral"
                  aria-label={t("riskListItem.actions.menu", { referenceId: risk.referenceId })}
                >
                  <DotsThreeIcon weight="bold" />
                </IconButton>
              )}
            />
            <DropdownPopup align="end">
              {risk.canUpdate && (
                <DropdownItem iconStart={<PencilSimpleIcon />} onClick={() => setEditOpen(true)}>
                  {t("riskListItem.actions.edit")}
                </DropdownItem>
              )}
              {risk.canDelete && (
                <DropdownItem color="error" iconStart={<TrashIcon />} onClick={() => setDeleteOpen(true)}>
                  {t("riskListItem.actions.delete")}
                </DropdownItem>
              )}
            </DropdownPopup>
          </Dropdown>
        )}
        {risk.canUpdate && (
          <FormRiskDialog open={editOpen} onOpenChange={setEditOpen} risk={risk} />
        )}
        {risk.canDelete && (
          <RiskDeleteDialog
            open={deleteOpen}
            onOpenChange={setDeleteOpen}
            riskKey={risk}
            connectionId={connectionId}
          />
        )}
      </TableCell>
    </TableRow>
  );
}
