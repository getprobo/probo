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
import { type RefObject, useCallback, useEffect, useRef, useState } from "react";
import { useForm } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";
import { useParams } from "react-router";

import type { CreateTreatmentPlanDialog_risk$key } from "#/__generated__/core/CreateTreatmentPlanDialog_risk.graphql";
import type { CreateTreatmentPlanDialogCreateMutation } from "#/__generated__/core/CreateTreatmentPlanDialogCreateMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import type { MatrixSize } from "../../_components/matrixSize";
import {
  type TreatmentPlanFormValues,
  treatmentPlanInput,
  type TreatmentPlanScoreName,
} from "../_lib/treatmentPlanForm";
import { type TreatmentPlanPrefillValues, usePrefillFromRisk } from "../_lib/usePrefillFromRisk";
import { treatmentPlanDialog } from "../variants";

import { TreatmentPlanDialogFields } from "./TreatmentPlanDialogFields";

const riskFragment = graphql`
  fragment CreateTreatmentPlanDialog_risk on Risk {
    id
    referenceId
    name
  }
`;

const createMutation = graphql`
  mutation CreateTreatmentPlanDialogCreateMutation(
    $input: CreateMitigationInput!
    $connections: [ID!]!
  ) {
    createMitigation(input: $input) {
      mitigationEdge @prependEdge(connections: $connections) {
        node {
          id
          inherentLikelihood
          inherentImpact
          netLikelihood
          netImpact
          residualLikelihood
          residualImpact
          risk {
            id
            name
          }
          ...TreatmentPlanListItem_treatmentPlan
        }
      }
    }
  }
`;

interface CreateTreatmentPlanDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  riskKey: CreateTreatmentPlanDialog_risk$key;
  connectionId: string;
  matrixSize: MatrixSize;
  scoreLevels: ReadonlyArray<RiskScoreLevelMapping>;
  onCompleted?: () => void;
}

export function CreateTreatmentPlanDialog(props: CreateTreatmentPlanDialogProps) {
  const { open, onOpenChange, onCompleted, ...formProps } = props;
  const popupRef = useRef<HTMLDivElement>(null);

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogPopup ref={popupRef} initialFocus={popupRef}>
        <CreateTreatmentPlanForm
          {...formProps}
          popupRef={popupRef}
          onCreated={() => {
            onOpenChange(false);
            onCompleted?.();
          }}
        />
      </DialogPopup>
    </Dialog>
  );
}

// Mounts with the popup, so each opening starts clean and prefills again.
function CreateTreatmentPlanForm({
  riskKey,
  connectionId,
  matrixSize,
  scoreLevels,
  popupRef,
  onCreated,
}: Pick<CreateTreatmentPlanDialogProps, "riskKey" | "connectionId" | "matrixSize" | "scoreLevels"> & {
  popupRef: RefObject<HTMLDivElement | null>;
  onCreated: () => void;
}) {
  const { t } = useTranslation();
  const { riskAnalysisId } = useParams<{ riskAnalysisId: string }>();
  const { form } = treatmentPlanDialog();
  const risk = useFragment(riskFragment, riskKey);
  const [createTreatmentPlan, isCreating] = useMutation<CreateTreatmentPlanDialogCreateMutation>(createMutation, {
    successMessage: t("createMitigationDialog.messages.created"),
    errorToast: t("createMitigationDialog.errors.create"),
  });
  const { control, handleSubmit, setFocus, setValue, formState: { isSubmitted } } = useForm<TreatmentPlanFormValues>({
    defaultValues: {
      treatment: "MITIGATED",
      ownerId: "",
      inherentLikelihood: "",
      inherentImpact: "",
      residualLikelihood: "",
      residualImpact: "",
    },
  });
  const [prefill, setPrefill] = useState<TreatmentPlanPrefillValues | null>(null);
  const [residualEdited, setResidualEdited] = useState(false);

  const onPrefill = useCallback((values: TreatmentPlanPrefillValues) => {
    setValue("treatment", values.treatment);
    setValue("ownerId", values.ownerId);
    setPrefill(values);
  }, [setValue]);

  usePrefillFromRisk(risk.id, onPrefill);

  // The fields are disabled until the prefill returns, so the popup holds focus
  // until then. Focus stays put if the user has already moved it.
  const isReady = prefill != null;
  useEffect(() => {
    const active = document.activeElement;
    if (isReady && (active === popupRef.current || !popupRef.current?.contains(active))) {
      setFocus("treatment");
    }
  }, [isReady, popupRef, setFocus]);

  function handleScoreChange(name: TreatmentPlanScoreName, value: string) {
    if (name === "residualLikelihood" || name === "residualImpact") {
      setResidualEdited(true);
      return;
    }
    if (!residualEdited) {
      setValue(name === "inherentLikelihood" ? "residualLikelihood" : "residualImpact", value, {
        shouldValidate: isSubmitted,
      });
    }
  }

  async function onSubmit(values: TreatmentPlanFormValues) {
    if (!riskAnalysisId) {
      return;
    }

    try {
      await createTreatmentPlan({
        variables: {
          input: { riskId: risk.id, riskAnalysisId, ...treatmentPlanInput(values) },
          connections: [connectionId],
        },
      });
      onCreated();
    } catch {
      // useMutation shows the error. The dialog stays open to retry.
    }
  }

  return (
    <form noValidate className={form()} onSubmit={event => void handleSubmit(onSubmit)(event)}>
      <DialogHeader>
        <DialogTitle>{t("createMitigationDialog.title")}</DialogTitle>
        <DialogDescription>
          {t("mitigationDialogFields.risk", { referenceId: risk.referenceId, name: risk.name })}
        </DialogDescription>
      </DialogHeader>
      <DialogBody>
        <TreatmentPlanDialogFields
          control={control}
          matrixSize={matrixSize}
          scoreLevels={scoreLevels}
          ownerName={prefill?.ownerName ?? null}
          residualHint={residualEdited ? undefined : t("createMitigationDialog.residualHint")}
          disabled={!isReady}
          onScoreChange={handleScoreChange}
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
        <Button type="submit" variant="solid" loading={isCreating} disabled={!isReady}>
          {t("createMitigationDialog.actions.create")}
        </Button>
      </DialogFooter>
    </form>
  );
}
