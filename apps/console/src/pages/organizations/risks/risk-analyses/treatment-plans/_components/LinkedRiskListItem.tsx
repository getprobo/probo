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

import { PlusIcon } from "@phosphor-icons/react";
import type { RiskScoreLevelMapping } from "@probo/helpers";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableLink } from "@probo/ui/src/v2/Table/TableLink";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { LinkedRiskListItem_analysis$key } from "#/__generated__/core/LinkedRiskListItem_analysis.graphql";
import type { LinkedRiskListItem_risk$key } from "#/__generated__/core/LinkedRiskListItem_risk.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import type { MatrixSize } from "../../_components/matrixSize";
import { treatmentPlanListItem } from "../variants";

import { CreateTreatmentPlanDialog } from "./CreateTreatmentPlanDialog";

export const linkedRiskListItemFragment = graphql`
  fragment LinkedRiskListItem_risk on Risk {
    id
    referenceId
    name
    category
    ...CreateTreatmentPlanDialog_risk
  }
`;

export const linkedRiskListItemAnalysisFragment = graphql`
  fragment LinkedRiskListItem_analysis on RiskAnalysis {
    canCreateTreatmentPlan: permission(action: "risk-management:mitigation:create")
  }
`;

interface LinkedRiskListItemProps {
  riskKey: LinkedRiskListItem_risk$key;
  analysisKey: LinkedRiskListItem_analysis$key;
  connectionId: string;
  matrixSize: MatrixSize;
  scoreLevels: ReadonlyArray<RiskScoreLevelMapping>;
  onCreated?: () => void;
}

export function LinkedRiskListItem({
  riskKey,
  analysisKey,
  connectionId,
  matrixSize,
  scoreLevels,
  onCreated,
}: LinkedRiskListItemProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const [createOpen, setCreateOpen] = useState(false);
  const risk = useFragment(linkedRiskListItemFragment, riskKey);
  const analysis = useFragment(linkedRiskListItemAnalysisFragment, analysisKey);
  const { riskCell, identity, reference, caret, code, name, unplanned, raisedAction } = treatmentPlanListItem();

  return (
    <TableRow align="center" interactive>
      <TableRowHeaderCell className={riskCell()}>
        <div className={identity()}>
          <span className={reference()}>
            <span aria-hidden className={caret()} />
            <Text size={2} className={code()}>{risk.referenceId}</Text>
          </span>
          <TableLink
            to={`/organizations/${organizationId}/risk-management/risks/${risk.id}`}
            className={name()}
          >
            {risk.name}
          </TableLink>
        </div>
      </TableRowHeaderCell>
      <TableCell><Text size={2}>{risk.category}</Text></TableCell>
      <TableCell colSpan={6}>
        <div className={unplanned()}>
          <Text size={2}>{t("linkedRiskListItem.empty")}</Text>
          {analysis.canCreateTreatmentPlan && (
            <>
              <Button
                variant="soft"
                color="neutral"
                className={raisedAction()}
                iconStart={<PlusIcon />}
                aria-label={t("linkedRiskListItem.actions.createFor", { referenceId: risk.referenceId })}
                onClick={() => setCreateOpen(true)}
              >
                {t("linkedRiskListItem.actions.create")}
              </Button>
              <CreateTreatmentPlanDialog
                open={createOpen}
                onOpenChange={setCreateOpen}
                riskKey={risk}
                connectionId={connectionId}
                matrixSize={matrixSize}
                scoreLevels={scoreLevels}
                onCompleted={onCreated}
              />
            </>
          )}
        </div>
      </TableCell>
    </TableRow>
  );
}
