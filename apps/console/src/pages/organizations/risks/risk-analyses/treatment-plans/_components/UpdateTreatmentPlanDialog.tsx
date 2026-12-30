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

import type { RiskScoreLevelMapping } from "@probo/helpers";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogDescription } from "@probo/ui/src/v2/Dialog/DialogDescription";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { useForm } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { UpdateTreatmentPlanDialog_treatmentPlan$key } from "#/__generated__/core/UpdateTreatmentPlanDialog_treatmentPlan.graphql";
import type { UpdateTreatmentPlanDialogMutation } from "#/__generated__/core/UpdateTreatmentPlanDialogMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import type { MatrixSize } from "../../_components/matrixSize";
import { type TreatmentPlanFormValues, treatmentPlanInput } from "../_lib/treatmentPlanForm";
import { treatmentPlanDialog } from "../variants";

import { TreatmentPlanDialogFields } from "./TreatmentPlanDialogFields";

export const updateMitigationDialogFragment = graphql`
  fragment UpdateTreatmentPlanDialog_treatmentPlan on Mitigation {
    id
    treatment
    owner @required(action: THROW) {
      id
      fullName
    }
    inherentLikelihood
    inherentImpact
    residualLikelihood
    residualImpact
    risk @required(action: THROW) {
      referenceId
      name
    }
  }
`;

const updateMutation = graphql`
  mutation UpdateTreatmentPlanDialogMutation($input: UpdateMitigationInput!) {
    updateMitigation(input: $input) {
      mitigation {
        id
        netLikelihood
        netImpact
        netRiskScore
        ...UpdateTreatmentPlanDialog_treatmentPlan
        ...TreatmentPlanListItem_treatmentPlan
        ...RiskTreatmentPlanListItem_treatmentPlan
      }
    }
  }
`;

interface UpdateTreatmentPlanDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onUpdated?: () => void;
  treatmentPlanKey: UpdateTreatmentPlanDialog_treatmentPlan$key;
  matrixSize: MatrixSize;
  scoreLevels: ReadonlyArray<RiskScoreLevelMapping>;
}

export function UpdateTreatmentPlanDialog(props: UpdateTreatmentPlanDialogProps) {
  const { open, onOpenChange, onUpdated, treatmentPlanKey, matrixSize, scoreLevels } = props;

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogPopup>
        <UpdateTreatmentPlanForm
          treatmentPlanKey={treatmentPlanKey}
          matrixSize={matrixSize}
          scoreLevels={scoreLevels}
          onSaved={() => {
            onOpenChange(false);
            onUpdated?.();
          }}
        />
      </DialogPopup>
    </Dialog>
  );
}

// Mounts with the popup, so each opening starts from the saved values.
function UpdateTreatmentPlanForm({
  treatmentPlanKey,
  matrixSize,
  scoreLevels,
  onSaved,
}: Pick<UpdateTreatmentPlanDialogProps, "treatmentPlanKey" | "matrixSize" | "scoreLevels"> & { onSaved: () => void }) {
  const { t } = useTranslation();
  const { form } = treatmentPlanDialog();
  const treatmentPlan = useFragment(updateMitigationDialogFragment, treatmentPlanKey);
  const [updateTreatmentPlan, isUpdating] = useMutation<UpdateTreatmentPlanDialogMutation>(updateMutation, {
    successMessage: t("updateMitigationDialog.messages.updated"),
    errorToast: t("updateMitigationDialog.errors.update"),
  });
  const { control, handleSubmit } = useForm<TreatmentPlanFormValues>({
    defaultValues: {
      treatment: treatmentPlan.treatment,
      ownerId: treatmentPlan.owner.id,
      inherentLikelihood: String(treatmentPlan.inherentLikelihood),
      inherentImpact: String(treatmentPlan.inherentImpact),
      residualLikelihood: String(treatmentPlan.residualLikelihood),
      residualImpact: String(treatmentPlan.residualImpact),
    },
  });

  async function onSubmit(values: TreatmentPlanFormValues) {
    try {
      await updateTreatmentPlan({
        variables: { input: { id: treatmentPlan.id, ...treatmentPlanInput(values) } },
      });
      onSaved();
    } catch {
      // useMutation shows the error. The dialog stays open to retry.
    }
  }

  return (
    <form noValidate className={form()} onSubmit={event => void handleSubmit(onSubmit)(event)}>
      <DialogHeader>
        <DialogTitle>{t("updateMitigationDialog.title")}</DialogTitle>
        <DialogDescription>
          {t("mitigationDialogFields.risk", {
            referenceId: treatmentPlan.risk.referenceId,
            name: treatmentPlan.risk.name,
          })}
        </DialogDescription>
      </DialogHeader>
      <DialogBody>
        <TreatmentPlanDialogFields
          control={control}
          matrixSize={matrixSize}
          scoreLevels={scoreLevels}
          ownerName={treatmentPlan.owner.fullName}
        />
      </DialogBody>
      <DialogFooter>
        <DialogClose
          render={(
            <Button type="button" variant="soft" color="neutral">
              {t("common.actions.cancel")}
            </Button>
          )}
        />
        <Button type="submit" variant="solid" loading={isUpdating}>
          {t("updateMitigationDialog.actions.update")}
        </Button>
      </DialogFooter>
    </form>
  );
}
