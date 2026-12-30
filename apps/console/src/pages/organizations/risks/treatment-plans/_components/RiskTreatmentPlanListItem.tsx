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

import { DotsThreeIcon, PencilSimpleIcon, ShieldCheckIcon, TrashIcon } from "@phosphor-icons/react";
import { Avatar } from "@probo/ui/src/v2/Avatar/Avatar";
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
import { graphql, useFragment, useRelayEnvironment } from "react-relay";
import { useParams } from "react-router";

import type { RiskTreatmentPlanListItem_treatmentPlan$key } from "#/__generated__/core/RiskTreatmentPlanListItem_treatmentPlan.graphql";
import { RiskScoreBadge } from "#/components/risks/RiskScoreBadge";
import { updateStoreCounter } from "#/hooks/useMutationWithIncrement";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { TreatmentPlanDeleteDialog } from "../../risk-analyses/treatment-plans/_components/TreatmentPlanDeleteDialog";
import { TreatmentPlanInternalControlsDialog } from "../../risk-analyses/treatment-plans/_components/TreatmentPlanInternalControlsDialog";
import { UpdateTreatmentPlanDialog } from "../../risk-analyses/treatment-plans/_components/UpdateTreatmentPlanDialog";
import { treatmentPlanListItem } from "../../risk-analyses/treatment-plans/variants";

export const riskMitigationListItemFragment = graphql`
  fragment RiskTreatmentPlanListItem_treatmentPlan on Mitigation {
    id
    treatment
    inherentLikelihood
    inherentImpact
    residualLikelihood
    residualImpact
    owner @required(action: THROW) {
      fullName
      emailAddress
      avatar {
        downloadUrl
      }
    }
    riskAnalysis @required(action: THROW) {
      id
      name
      matrixSize {
        rows
        cols
      }
      scoreLevels {
        level
        minScore
      }
    }
    canUpdate: permission(action: "risk-management:mitigation:update")
    canDelete: permission(action: "risk-management:mitigation:delete")
    ...UpdateTreatmentPlanDialog_treatmentPlan
    ...TreatmentPlanDeleteDialog_treatmentPlan
  }
`;

interface RiskTreatmentPlanListItemProps {
  treatmentPlanKey: RiskTreatmentPlanListItem_treatmentPlan$key;
  connectionId: string;
}

export function RiskTreatmentPlanListItem({
  treatmentPlanKey,
  connectionId,
}: RiskTreatmentPlanListItemProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const { riskId } = useParams<{ riskId: string }>();
  const relayEnv = useRelayEnvironment();
  const treatmentPlan = useFragment(riskMitigationListItemFragment, treatmentPlanKey);
  const [internalControlsOpen, setInternalControlsOpen] = useState(false);
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const { riskAnalysis } = treatmentPlan;
  const { matrixSize, scoreLevels } = riskAnalysis;
  const hasInternalControls = treatmentPlan.treatment !== "ACCEPTED";
  const canUpdate = treatmentPlan.canUpdate && matrixSize != null;
  const { analysisCell, name, owner, ownerName, nowrap } = treatmentPlanListItem();

  function handleDeleted() {
    if (riskId) {
      updateStoreCounter(relayEnv, riskId, "mitigations(first:0)", -1);
    }
  }

  return (
    <TableRow align="center" interactive>
      <TableRowHeaderCell className={analysisCell()}>
        <TableLink
          to={`/organizations/${organizationId}/risk-management/risk-analyses/${riskAnalysis.id}/mitigations`}
          className={name()}
        >
          {riskAnalysis.name}
        </TableLink>
      </TableRowHeaderCell>
      <TableCell>
        <Text size={2}>{t(`formRiskDialog.treatments.${treatmentPlan.treatment.toLowerCase()}`)}</Text>
      </TableCell>
      <TableCell>
        <span className={owner()}>
          <Avatar
            size={1}
            radius="full"
            name={treatmentPlan.owner.fullName}
            email={treatmentPlan.owner.emailAddress}
            src={treatmentPlan.owner.avatar?.downloadUrl}
          />
          <Text size={2} className={ownerName()}>{treatmentPlan.owner.fullName}</Text>
        </span>
      </TableCell>
      <TableCell className={nowrap()}>
        <RiskScoreBadge
          likelihood={treatmentPlan.inherentLikelihood}
          impact={treatmentPlan.inherentImpact}
          matrixSize={matrixSize ?? undefined}
          scoreLevels={scoreLevels}
        />
      </TableCell>
      <TableCell className={nowrap()}>
        <RiskScoreBadge
          likelihood={treatmentPlan.residualLikelihood}
          impact={treatmentPlan.residualImpact}
          matrixSize={matrixSize ?? undefined}
          scoreLevels={scoreLevels}
        />
      </TableCell>
      <TableCell interactive justify="end">
        {(hasInternalControls || canUpdate || treatmentPlan.canDelete) && (
          <Dropdown>
            <DropdownTrigger
              render={(
                <IconButton
                  variant="ghost"
                  color="neutral"
                  aria-label={t("riskMitigationListItem.actions.menu", { name: riskAnalysis.name })}
                >
                  <DotsThreeIcon weight="bold" />
                </IconButton>
              )}
            />
            <DropdownPopup align="end">
              {hasInternalControls && (
                <DropdownItem iconStart={<ShieldCheckIcon />} onClick={() => setInternalControlsOpen(true)}>
                  {t("riskMitigationListItem.actions.internalControls")}
                </DropdownItem>
              )}
              {canUpdate && (
                <DropdownItem iconStart={<PencilSimpleIcon />} onClick={() => setEditOpen(true)}>
                  {t("riskMitigationListItem.actions.edit")}
                </DropdownItem>
              )}
              {treatmentPlan.canDelete && (
                <DropdownItem color="error" iconStart={<TrashIcon />} onClick={() => setDeleteOpen(true)}>
                  {t("riskMitigationListItem.actions.delete")}
                </DropdownItem>
              )}
            </DropdownPopup>
          </Dropdown>
        )}
        {hasInternalControls && (
          <TreatmentPlanInternalControlsDialog
            open={internalControlsOpen}
            onOpenChange={setInternalControlsOpen}
            treatmentPlanId={treatmentPlan.id}
            riskAnalysisName={riskAnalysis.name}
          />
        )}
        {canUpdate && (
          <UpdateTreatmentPlanDialog
            open={editOpen}
            onOpenChange={setEditOpen}
            treatmentPlanKey={treatmentPlan}
            matrixSize={matrixSize}
            scoreLevels={scoreLevels}
          />
        )}
        {treatmentPlan.canDelete && (
          <TreatmentPlanDeleteDialog
            open={deleteOpen}
            onOpenChange={setDeleteOpen}
            treatmentPlanKey={treatmentPlan}
            connectionId={connectionId}
            onDeleted={handleDeleted}
          />
        )}
      </TableCell>
    </TableRow>
  );
}
