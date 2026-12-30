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

import { formatDatetime, toPeriod } from "@probo/helpers";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dialog, type DialogProps } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { Field } from "@probo/ui/src/v2/form/Field";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { useState } from "react";
import { Controller, FormProvider, useForm, useWatch } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { graphql } from "react-relay";

import type { CreateRiskAnalysisDialogCreateMutation } from "#/__generated__/core/CreateRiskAnalysisDialogCreateMutation.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useMutation } from "#/lib/relay/useMutation";
import { isRichEditorContentEmpty } from "#/pages/organizations/_lib/richEditorContent";

import { riskDialog } from "../../variants";

import {
  formatMatrixSize,
  matrixSizeFromOption,
  type RiskAnalysisMatrixSizeOption,
  riskAnalysisMatrixSizeOptions,
} from "./matrixSize";
import {
  RiskAnalysisDescriptionFields,
  type RiskAnalysisFormValues,
  RiskAnalysisPeriodFields,
} from "./RiskAnalysisFields";
import {
  draftScoreLevels,
  type ScoreLevelDraft,
  scoreLevelDraftError,
  scoreLevelsFromDraft,
} from "./scoreLevels";
import { ScoreLevelsField } from "./ScoreLevelsField";

const createMutation = graphql`
  mutation CreateRiskAnalysisDialogCreateMutation(
    $input: CreateRiskAnalysisInput!
    $connections: [ID!]!
  ) {
    createRiskAnalysis(input: $input) {
      riskAnalysisEdge @prependEdge(connections: $connections) {
        node {
          id
          ...RiskAnalysisListItem_riskAnalysis
        }
      }
    }
  }
`;

type FormValues = RiskAnalysisFormValues & {
  matrixSize: RiskAnalysisMatrixSizeOption;
  scoreLevels: ScoreLevelDraft[];
  // Score levels follow the matrix size until the user edits them.
  scoreLevelsCustomized: boolean;
};

function createDefaultValues(): FormValues {
  return {
    name: "",
    description: "",
    periodStart: "",
    periodEnd: "",
    matrixSize: "5x5",
    scoreLevels: draftScoreLevels(5, 5),
    scoreLevelsCustomized: false,
  };
}

function matrixSizeLabel(key: RiskAnalysisMatrixSizeOption) {
  const { rows, cols } = matrixSizeFromOption(key);
  return formatMatrixSize(rows, cols);
}

interface CreateRiskAnalysisDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  connectionId: string;
}

export function CreateRiskAnalysisDialog({ open, onOpenChange, connectionId }: CreateRiskAnalysisDialogProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const [uploading, setUploading] = useState(false);
  const [createRiskAnalysis, isCreating] = useMutation<CreateRiskAnalysisDialogCreateMutation>(createMutation, {
    successMessage: t("createRiskAnalysisDialog.messages.created"),
    errorToast: t("createRiskAnalysisDialog.errors.create"),
  });
  const form = useForm<FormValues>({ defaultValues: createDefaultValues() });
  const { control, formState: { errors }, getValues, handleSubmit, reset, setValue } = form;
  const matrixSize = matrixSizeFromOption(useWatch({ control, name: "matrixSize" }));
  const maxScore = matrixSize.rows * matrixSize.cols;
  const { layout, fields } = riskDialog();

  // Esc and outside clicks keep the draft. Cancel discards it.
  const handleOpenChange: DialogProps["onOpenChange"] = (nextOpen, details) => {
    if (!nextOpen && details.reason === "close-press") {
      reset(createDefaultValues());
    }
    onOpenChange(nextOpen);
  };

  function handleMatrixSizeChange(key: RiskAnalysisMatrixSizeOption) {
    setValue("matrixSize", key, { shouldDirty: true });
    if (!getValues("scoreLevelsCustomized")) {
      const { rows, cols } = matrixSizeFromOption(key);
      setValue("scoreLevels", draftScoreLevels(rows, cols));
    }
  }

  async function onSubmit(data: FormValues) {
    if (uploading) {
      return;
    }

    try {
      await createRiskAnalysis({
        variables: {
          input: {
            organizationId,
            name: data.name,
            description: isRichEditorContentEmpty(data.description) ? null : data.description,
            period: toPeriod(formatDatetime(data.periodStart), formatDatetime(data.periodEnd)),
            matrixSize: matrixSizeFromOption(data.matrixSize),
            scoreLevels: scoreLevelsFromDraft(data.scoreLevels),
          },
          connections: [connectionId],
        },
      });
      reset(createDefaultValues());
      onOpenChange(false);
    } catch {
      // useMutation shows the error. The dialog stays open to retry.
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogPopup>
        <FormProvider {...form}>
          <form noValidate className={layout()} onSubmit={event => void handleSubmit(onSubmit)(event)}>
            <DialogHeader>
              <DialogTitle>{t("createRiskAnalysisDialog.title")}</DialogTitle>
            </DialogHeader>
            <DialogBody>
              <div className={fields()}>
                <RiskAnalysisDescriptionFields disabled={isCreating} onUploadingChange={setUploading} />
                <RiskAnalysisPeriodFields />
                <Controller
                  control={control}
                  name="matrixSize"
                  render={({ field }) => (
                    <Field label={t("riskAnalysisFields.matrixSize")} required>
                      <Select<RiskAnalysisMatrixSizeOption>
                        name={field.name}
                        value={field.value}
                        onValueChange={value => value && handleMatrixSizeChange(value)}
                      >
                        <SelectTrigger ref={field.ref} onBlur={field.onBlur}>
                          {(value: RiskAnalysisMatrixSizeOption) => matrixSizeLabel(value)}
                        </SelectTrigger>
                        <SelectPopup>
                          {riskAnalysisMatrixSizeOptions.map(({ key }) => (
                            <SelectItem key={key} value={key}>{matrixSizeLabel(key)}</SelectItem>
                          ))}
                        </SelectPopup>
                      </Select>
                    </Field>
                  )}
                />
                <Controller
                  control={control}
                  name="scoreLevels"
                  rules={{
                    validate: (value) => {
                      const error = scoreLevelDraftError(value, maxScore);
                      return error == null || t(`scoreLevels.validation.${error}`);
                    },
                  }}
                  render={({ field }) => (
                    <ScoreLevelsField
                      value={field.value}
                      maxScore={maxScore}
                      error={errors.scoreLevels?.message}
                      onChange={(value) => {
                        setValue("scoreLevelsCustomized", true);
                        field.onChange(value);
                      }}
                    />
                  )}
                />
              </div>
            </DialogBody>
            <DialogFooter>
              <DialogClose
                render={(
                  <Button type="button" variant="soft" color="neutral">
                    {t("common.actions.cancel")}
                  </Button>
                )}
              />
              <Button type="submit" variant="solid" loading={isCreating} disabled={uploading}>
                {t("createRiskAnalysisDialog.actions.create")}
              </Button>
            </DialogFooter>
          </form>
        </FormProvider>
      </DialogPopup>
    </Dialog>
  );
}
