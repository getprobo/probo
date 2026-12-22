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

import { DateField } from "@probo/ui/src/v2/form/DateField";
import { Field } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { Controller, useFormContext, useWatch } from "react-hook-form";
import { useTranslation } from "react-i18next";

import { RichEditor } from "#/pages/organizations/_components/RichEditor";

import { riskDialog } from "../../variants";
import { riskAnalysisDescriptionField } from "../variants";

export interface RiskAnalysisFormValues {
  name: string;
  description: string;
  periodStart: string;
  periodEnd: string;
}

interface RiskAnalysisDescriptionFieldsProps {
  disabled: boolean;
  onUploadingChange: (uploading: boolean) => void;
}

// Name and description of the create, edit and fork dialogs. Reads the form
// from FormProvider because each dialog adds its own fields to the values.
export function RiskAnalysisDescriptionFields(props: RiskAnalysisDescriptionFieldsProps) {
  const { disabled, onUploadingChange } = props;
  const { t } = useTranslation();
  const { control, formState: { errors }, register } = useFormContext<RiskAnalysisFormValues>();

  return (
    <>
      <Field label={t("riskAnalysisFields.name")} required error={errors.name?.message}>
        <TextField
          {...register("name", {
            validate: value => value.trim() !== "" || t("riskAnalysisFields.validation.nameRequired"),
          })}
          placeholder={t("riskAnalysisFields.placeholders.name")}
        />
      </Field>
      <Controller
        control={control}
        name="description"
        render={({ field }) => (
          <Field label={t("riskAnalysisFields.description")}>
            <RichEditor
              className={riskAnalysisDescriptionField().editor()}
              content={field.value}
              disabled={disabled}
              placeholder={t("riskAnalysisFields.placeholders.description")}
              aria-label={t("riskAnalysisFields.description")}
              onChangeContent={field.onChange}
              onUploadingChange={onUploadingChange}
            />
          </Field>
        )}
      />
    </>
  );
}

export function RiskAnalysisPeriodFields() {
  const { i18n, t } = useTranslation();
  const { control, formState: { errors } } = useFormContext<RiskAnalysisFormValues>();
  const periodStart = useWatch({ control, name: "periodStart" });
  const { row } = riskDialog();

  return (
    <div className={row()}>
      <Controller
        control={control}
        name="periodStart"
        render={({ field }) => (
          <Field label={t("riskAnalysisFields.periodStart")}>
            <DateField nullable locale={i18n.language} value={field.value} onValueChange={field.onChange} />
          </Field>
        )}
      />
      <Controller
        control={control}
        name="periodEnd"
        rules={{
          validate: (value, values) =>
            !value
            || !values.periodStart
            || value >= values.periodStart
            || t("riskAnalysisFields.validation.periodEndBeforeStart"),
        }}
        render={({ field }) => (
          <Field label={t("riskAnalysisFields.periodEnd")} error={errors.periodEnd?.message}>
            <DateField
              nullable
              locale={i18n.language}
              min={periodStart || undefined}
              value={field.value}
              onValueChange={field.onChange}
            />
          </Field>
        )}
      />
    </div>
  );
}
