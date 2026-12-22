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

import { getRiskImpacts, getRiskLikelihoods, type RiskScoreLevelMapping } from "@probo/helpers";
import { Field } from "@probo/ui/src/v2/form/Field";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useId } from "react";
import { type Control, Controller, useWatch } from "react-hook-form";
import { useTranslation } from "react-i18next";

import { RiskScoreBadge } from "#/components/risks/RiskScoreBadge";

import type { MatrixSize } from "../../_components/matrixSize";
import type { TreatmentPlanFormValues, TreatmentPlanScoreName } from "../_lib/treatmentPlanForm";
import { treatmentPlanDialog } from "../variants";

interface TreatmentPlanScoreFieldsProps {
  control: Control<TreatmentPlanFormValues>;
  type: "inherent" | "residual";
  matrixSize: MatrixSize;
  scoreLevels: ReadonlyArray<RiskScoreLevelMapping>;
  hint?: string;
  disabled?: boolean;
  onScoreChange?: (name: TreatmentPlanScoreName, value: string) => void;
}

export function TreatmentPlanScoreFields(props: TreatmentPlanScoreFieldsProps) {
  const { control, type, matrixSize, scoreLevels, hint, disabled, onScoreChange } = props;
  const { t } = useTranslation();
  const titleId = useId();
  const { row, group, groupHeader, groupTitle } = treatmentPlanDialog();
  const [likelihood, impact] = useWatch({ control, name: [`${type}Likelihood`, `${type}Impact`] });
  const scales = [
    {
      name: `${type}Likelihood` as const,
      label: t("ui.risk.likelihood.label"),
      placeholder: t("formRiskDialog.placeholders.likelihood"),
      required: t("mitigationDialogFields.likelihoodRequired"),
      levels: getRiskLikelihoods(t, matrixSize.rows),
    },
    {
      name: `${type}Impact` as const,
      label: t("ui.risk.impact.label"),
      placeholder: t("formRiskDialog.placeholders.impact"),
      required: t("mitigationDialogFields.impactRequired"),
      levels: getRiskImpacts(t, matrixSize.cols),
    },
  ];

  return (
    <div role="group" aria-labelledby={titleId} className={group()}>
      <div className={groupHeader()}>
        <div className={groupTitle()}>
          <Heading id={titleId} level={3} size={2} weight="medium" highContrast>
            {t(`ui.risk.${type}`)}
          </Heading>
          <span role="status">
            {likelihood !== "" && impact !== "" && (
              <RiskScoreBadge
                likelihood={Number(likelihood)}
                impact={Number(impact)}
                matrixSize={matrixSize}
                scoreLevels={scoreLevels}
              />
            )}
          </span>
        </div>
        {hint != null && <Text size={1}>{hint}</Text>}
      </div>
      <div className={row()}>
        {scales.map(({ name, label, placeholder, required, levels }) => {
          const options = levels.map(level => ({
            value: level.value.toString(),
            label: t("mitigationDialogFields.scoreOption", { value: level.value, label: level.label }),
          }));

          return (
            <Controller
              key={name}
              control={control}
              name={name}
              rules={{ required }}
              render={({ field, fieldState }) => (
                <Field label={label} required error={fieldState.error?.message}>
                  <Select<string>
                    name={field.name}
                    value={field.value || null}
                    disabled={disabled}
                    onValueChange={(value) => {
                      if (value == null) {
                        return;
                      }
                      field.onChange(value);
                      onScoreChange?.(name, value);
                    }}
                  >
                    <SelectTrigger ref={field.ref} onBlur={field.onBlur} placeholder={placeholder}>
                      {(value: string | null) => options.find(option => option.value === value)?.label}
                    </SelectTrigger>
                    <SelectPopup>
                      {options.map(option => (
                        <SelectItem key={option.value} value={option.value}>{option.label}</SelectItem>
                      ))}
                    </SelectPopup>
                  </Select>
                </Field>
              )}
            />
          );
        })}
      </div>
    </div>
  );
}
