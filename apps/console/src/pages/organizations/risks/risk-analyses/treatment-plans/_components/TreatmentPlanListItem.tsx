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

import { CaretDownIcon, CaretRightIcon, DotsThreeIcon, PencilSimpleIcon, TrashIcon } from "@phosphor-icons/react";
import type { RiskScoreLevelMapping } from "@probo/helpers";
import { Avatar } from "@probo/ui/src/v2/Avatar/Avatar";
import { Dropdown } from "@probo/ui/src/v2/Dropdown/Dropdown";
import { DropdownItem } from "@probo/ui/src/v2/Dropdown/DropdownItem";
import { DropdownPopup } from "@probo/ui/src/v2/Dropdown/DropdownPopup";
import { DropdownTrigger } from "@probo/ui/src/v2/Dropdown/DropdownTrigger";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { TableButton } from "@probo/ui/src/v2/Table/TableButton";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment, useRelayEnvironment } from "react-relay";
import { useParams } from "react-router";

import type { TreatmentPlanListItem_treatmentPlan$key } from "#/__generated__/core/TreatmentPlanListItem_treatmentPlan.graphql";
import { RiskScoreBadge } from "#/components/risks/RiskScoreBadge";
import { updateStoreCounter } from "#/hooks/useMutationWithIncrement";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import type { MatrixSize } from "../../_components/matrixSize";
import { treatmentPlanListItem } from "../variants";

import { TreatmentPlanDeleteDialog } from "./TreatmentPlanDeleteDialog";
import { TreatmentPlanInternalControlList } from "./TreatmentPlanInternalControlList";
import { TreatmentPlanProgressBar } from "./TreatmentPlanProgressBar";
import { UpdateTreatmentPlanDialog } from "./UpdateTreatmentPlanDialog";

export const mitigationListItemFragment = graphql`
  fragment TreatmentPlanListItem_treatmentPlan on Mitigation
  @argumentDefinitions(asOf: { type: "Datetime", defaultValue: null }) {
    id
    treatment
    inherentLikelihood
    inherentImpact
    residualLikelihood
    residualImpact
    category
    owner @required(action: THROW) {
      fullName
      emailAddress
      avatar {
        downloadUrl
      }
    }
    risk @required(action: THROW) {
      id
      referenceId
      name
    }
    canUpdate: permission(action: "risk-management:mitigation:update")
    canDelete: permission(action: "risk-management:mitigation:delete")
    progress @required(action: THROW) {
      done
      inProgress
      notImplemented
      total
    }
    ...TreatmentPlanInternalControlList_meta
    ...TreatmentPlanInternalControlList_treatmentPlan @arguments(asOf: $asOf)
    ...UpdateTreatmentPlanDialog_treatmentPlan
    ...TreatmentPlanDeleteDialog_treatmentPlan
  }
`;

interface TreatmentPlanListItemProps {
  treatmentPlanKey: TreatmentPlanListItem_treatmentPlan$key;
  connectionId: string;
  matrixSize: MatrixSize;
  scoreLevels: ReadonlyArray<RiskScoreLevelMapping>;
  readOnly?: boolean;
  onChanged?: () => void;
}

export function TreatmentPlanListItem({
  treatmentPlanKey,
  connectionId,
  matrixSize,
  scoreLevels,
  readOnly = false,
  onChanged,
}: TreatmentPlanListItemProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const { riskAnalysisId } = useParams<{ riskAnalysisId: string }>();
  const relayEnv = useRelayEnvironment();
  const treatmentPlan = useFragment(mitigationListItemFragment, treatmentPlanKey);
  const [expanded, setExpanded] = useState(false);
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const panelId = useId();
  const { risk, progress } = treatmentPlan;
  const canUpdate = !readOnly && treatmentPlan.canUpdate;
  const canDelete = !readOnly && treatmentPlan.canDelete;
  const { riskCell, identity, toggle, caret, code, raisedName, owner, ownerName, nowrap, panelCell, panel }
    = treatmentPlanListItem();
  const Caret = expanded ? CaretDownIcon : CaretRightIcon;

  function handleDeleted() {
    if (riskAnalysisId) {
      updateStoreCounter(relayEnv, riskAnalysisId, "mitigations(first:0)", -1);
    }
    onChanged?.();
  }

  return (
    <>
      <TableRow align="center" interactive>
        <TableRowHeaderCell className={riskCell()}>
          <div className={identity()}>
            <TableButton
              className={toggle()}
              aria-expanded={expanded}
              aria-controls={expanded ? panelId : undefined}
              aria-label={t(
                expanded ? "mitigationListItem.actions.collapse" : "mitigationListItem.actions.expand",
                { referenceId: risk.referenceId },
              )}
              onClick={() => setExpanded(!expanded)}
            >
              <Caret className={caret()} />
              <Text size={2} className={code()}>{risk.referenceId}</Text>
            </TableButton>
            <Link
              highContrast
              underline={false}
              className={raisedName()}
              to={`/organizations/${organizationId}/risk-management/risks/${risk.id}`}
            >
              {risk.name}
            </Link>
          </div>
        </TableRowHeaderCell>
        <TableCell><Text size={2}>{treatmentPlan.category}</Text></TableCell>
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
            matrixSize={matrixSize}
            scoreLevels={scoreLevels}
          />
        </TableCell>
        <TableCell className={nowrap()}>
          <RiskScoreBadge
            likelihood={treatmentPlan.residualLikelihood}
            impact={treatmentPlan.residualImpact}
            matrixSize={matrixSize}
            scoreLevels={scoreLevels}
          />
        </TableCell>
        <TableCell>
          <TreatmentPlanProgressBar
            done={progress.done}
            inProgress={progress.inProgress}
            notImplemented={progress.notImplemented}
            total={progress.total}
          />
        </TableCell>
        <TableCell interactive justify="end">
          {(canUpdate || canDelete) && (
            <Dropdown>
              <DropdownTrigger
                render={(
                  <IconButton
                    variant="ghost"
                    color="neutral"
                    aria-label={t("mitigationListItem.actions.menu", { referenceId: risk.referenceId })}
                  >
                    <DotsThreeIcon weight="bold" />
                  </IconButton>
                )}
              />
              <DropdownPopup align="end">
                {canUpdate && (
                  <DropdownItem iconStart={<PencilSimpleIcon />} onClick={() => setEditOpen(true)}>
                    {t("mitigationListItem.actions.edit")}
                  </DropdownItem>
                )}
                {canDelete && (
                  <DropdownItem color="error" iconStart={<TrashIcon />} onClick={() => setDeleteOpen(true)}>
                    {t("mitigationListItem.actions.delete")}
                  </DropdownItem>
                )}
              </DropdownPopup>
            </Dropdown>
          )}
          {canUpdate && (
            <UpdateTreatmentPlanDialog
              open={editOpen}
              onOpenChange={setEditOpen}
              onUpdated={onChanged}
              treatmentPlanKey={treatmentPlan}
              matrixSize={matrixSize}
              scoreLevels={scoreLevels}
            />
          )}
          {canDelete && (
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
      {expanded && (
        <TableRow id={panelId}>
          <TableCell colSpan={8} className={panelCell()}>
            <div className={panel()}>
              <TreatmentPlanInternalControlList
                treatmentPlanKey={treatmentPlan}
                onChanged={onChanged}
              />
            </div>
          </TableCell>
        </TableRow>
      )}
    </>
  );
}
