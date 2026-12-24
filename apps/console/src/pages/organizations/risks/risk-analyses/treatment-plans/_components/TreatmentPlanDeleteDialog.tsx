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

import { TrashIcon } from "@phosphor-icons/react";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { TreatmentPlanDeleteDialog_treatmentPlan$key } from "#/__generated__/core/TreatmentPlanDeleteDialog_treatmentPlan.graphql";
import type { TreatmentPlanDeleteDialogMutation } from "#/__generated__/core/TreatmentPlanDeleteDialogMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

const treatmentPlanFragment = graphql`
  fragment TreatmentPlanDeleteDialog_treatmentPlan on Mitigation {
    id
    risk @required(action: THROW) {
      name
    }
    riskAnalysis @required(action: THROW) {
      name
    }
  }
`;

const deleteMutation = graphql`
  mutation TreatmentPlanDeleteDialogMutation(
    $input: DeleteMitigationInput!
    $connections: [ID!]!
  ) {
    deleteMitigation(input: $input) {
      deletedMitigationId @deleteEdge(connections: $connections)
    }
  }
`;

interface TreatmentPlanDeleteDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  treatmentPlanKey: TreatmentPlanDeleteDialog_treatmentPlan$key;
  connectionId: string;
  onDeleted: () => void;
}

export function TreatmentPlanDeleteDialog(props: TreatmentPlanDeleteDialogProps) {
  const { open, onOpenChange, treatmentPlanKey, connectionId, onDeleted } = props;
  const { t } = useTranslation();
  const treatmentPlan = useFragment(treatmentPlanFragment, treatmentPlanKey);
  const [deleteTreatmentPlan, isDeleting] = useMutation<TreatmentPlanDeleteDialogMutation>(deleteMutation, {
    successMessage: t("mitigationDeleteDialog.messages.deleted"),
    errorToast: t("mitigationDeleteDialog.errors.delete"),
  });

  function handleConfirm() {
    void deleteTreatmentPlan({
      variables: {
        input: { mitigationId: treatmentPlan.id },
        connections: [connectionId],
      },
    }).then(
      () => {
        onOpenChange(false);
        onDeleted();
      },
      () => {},
    );
  }

  return (
    <ConfirmDialog
      open={open}
      onOpenChange={onOpenChange}
      title={t("mitigationDeleteDialog.title")}
      description={t("mitigationDeleteDialog.confirmation", {
        risk: treatmentPlan.risk.name,
        analysis: treatmentPlan.riskAnalysis.name,
      })}
      cancelLabel={t("common.actions.cancel")}
      confirmLabel={t("mitigationDeleteDialog.actions.delete")}
      confirmIcon={<TrashIcon />}
      loading={isDeleting}
      onConfirm={handleConfirm}
    />
  );
}
