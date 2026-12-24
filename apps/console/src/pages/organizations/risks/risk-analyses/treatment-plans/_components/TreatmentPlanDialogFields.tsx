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

import { WarningIcon } from "@phosphor-icons/react";
import type { RiskScoreLevelMapping } from "@probo/helpers";
import { Callout } from "@probo/ui/src/v2/Callout/Callout";
import { Field } from "@probo/ui/src/v2/form/Field";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { type Control, Controller, useWatch } from "react-hook-form";
import { useTranslation } from "react-i18next";

import type { MatrixSize } from "../../_components/matrixSize";
import {
  type TreatmentPlanFormValues,
  type TreatmentPlanScoreName,
  treatmentPlanTreatments,
} from "../_lib/treatmentPlanForm";
import { treatmentPlanDialog } from "../variants";

import { TreatmentPlanOwnerSelect } from "./TreatmentPlanOwnerSelect";
import { TreatmentPlanScoreFields } from "./TreatmentPlanScoreFields";

interface TreatmentPlanDialogFieldsProps {
  control: Control<TreatmentPlanFormValues>;
  matrixSize: MatrixSize;
  scoreLevels: ReadonlyArray<RiskScoreLevelMapping>;
  ownerName: string | null;
  residualHint?: string;
  disabled?: boolean;
  onScoreChange?: (name: TreatmentPlanScoreName, value: string) => void;
}

export function TreatmentPlanDialogFields(props: TreatmentPlanDialogFieldsProps) {
  const { control, matrixSize, scoreLevels, ownerName, residualHint, disabled, onScoreChange } = props;
  const { t } = useTranslation();
  const { fields, row } = treatmentPlanDialog();
  const [inherentLikelihood, inherentImpact, residualLikelihood, residualImpact] = useWatch({
    control,
    name: ["inherentLikelihood", "inherentImpact", "residualLikelihood", "residualImpact"],
  });
  const inherentScore = Number(inherentLikelihood) * Number(inherentImpact);
  const residualScore = Number(residualLikelihood) * Number(residualImpact);
  const residualExceedsInherent = inherentScore > 0 && residualScore > inherentScore;
  const treatmentLabel = (value: string) => t(`formRiskDialog.treatments.${value.toLowerCase()}`);

  return (
    <div className={fields()}>
      <div className={row()}>
        <Controller
          control={control}
          name="treatment"
          render={({ field, fieldState }) => (
            <Field label={t("mitigationDialogFields.treatment")} error={fieldState.error?.message}>
              <Select<string>
                name={field.name}
                value={field.value}
                disabled={disabled}
                onValueChange={(value) => {
                  if (value != null) {
                    field.onChange(value);
                  }
                }}
              >
                <SelectTrigger ref={field.ref} onBlur={field.onBlur}>
                  {treatmentLabel}
                </SelectTrigger>
                <SelectPopup>
                  {treatmentPlanTreatments.map(value => (
                    <SelectItem key={value} value={value}>{treatmentLabel(value)}</SelectItem>
                  ))}
                </SelectPopup>
              </Select>
            </Field>
          )}
        />
        <Controller
          control={control}
          name="ownerId"
          rules={{ required: t("mitigationDialogFields.ownerRequired") }}
          render={({ field, fieldState }) => (
            <Field label={t("mitigationDialogFields.owner")} required error={fieldState.error?.message}>
              <TreatmentPlanOwnerSelect
                ref={field.ref}
                value={field.value}
                ownerName={ownerName}
                disabled={disabled}
                onBlur={field.onBlur}
                onValueChange={field.onChange}
              />
            </Field>
          )}
        />
      </div>
      <TreatmentPlanScoreFields
        control={control}
        type="inherent"
        matrixSize={matrixSize}
        scoreLevels={scoreLevels}
        disabled={disabled}
        onScoreChange={onScoreChange}
      />
      <TreatmentPlanScoreFields
        control={control}
        type="residual"
        matrixSize={matrixSize}
        scoreLevels={scoreLevels}
        hint={residualHint}
        disabled={disabled}
        onScoreChange={onScoreChange}
      />
      {residualExceedsInherent && (
        <Callout role="status" color="amber" highContrast icon={<WarningIcon weight="fill" />}>
          {t("mitigationDialogFields.residualAboveInherent")}
        </Callout>
      )}
    </div>
  );
}
