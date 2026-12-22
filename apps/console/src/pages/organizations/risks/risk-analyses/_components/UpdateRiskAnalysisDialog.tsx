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

import { formatDatetime, toDateInput } from "@probo/helpers";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { useEffect, useMemo, useState } from "react";
import { Controller, FormProvider, useForm } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { UpdateRiskAnalysisDialog_riskAnalysis$key } from "#/__generated__/core/UpdateRiskAnalysisDialog_riskAnalysis.graphql";
import type { UpdateRiskAnalysisDialogMutation } from "#/__generated__/core/UpdateRiskAnalysisDialogMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";
import { isRichEditorContentEmpty } from "#/pages/organizations/_lib/richEditorContent";

import { riskDialog } from "../../variants";

import {
  RiskAnalysisDescriptionFields,
  type RiskAnalysisFormValues,
  RiskAnalysisPeriodFields,
} from "./RiskAnalysisFields";
import {
  draftFromScoreLevels,
  type ScoreLevelDraft,
  scoreLevelDraftError,
  scoreLevelsFromDraft,
} from "./scoreLevels";
import { ScoreLevelsField } from "./ScoreLevelsField";

const updateRiskAnalysisDialogFragment = graphql`
  fragment UpdateRiskAnalysisDialog_riskAnalysis on RiskAnalysis {
    id
    name
    description
    period {
      start
      end
    }
    matrixSize {
      rows
      cols
    }
    scoreLevels {
      level
      minScore
    }
  }
`;

const updateMutation = graphql`
  mutation UpdateRiskAnalysisDialogMutation(
    $input: UpdateRiskAnalysisInput!
  ) {
    updateRiskAnalysis(input: $input) {
      riskAnalysis {
        id
        name
        description
        period {
          start
          end
        }
        matrixSize {
          rows
          cols
        }
        scoreLevels {
          level
          minScore
        }
        updatedAt
      }
    }
  }
`;

type FormValues = RiskAnalysisFormValues & {
  scoreLevels: ScoreLevelDraft[];
};

interface UpdateRiskAnalysisDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  riskAnalysisKey: UpdateRiskAnalysisDialog_riskAnalysis$key;
}

export function UpdateRiskAnalysisDialog({ open, onOpenChange, riskAnalysisKey }: UpdateRiskAnalysisDialogProps) {
  const { t } = useTranslation();
  const riskAnalysis = useFragment(updateRiskAnalysisDialogFragment, riskAnalysisKey);
  const [uploading, setUploading] = useState(false);
  const [updateRiskAnalysis, isUpdating] = useMutation<UpdateRiskAnalysisDialogMutation>(updateMutation, {
    successMessage: t("updateRiskAnalysisDialog.messages.updated"),
    errorToast: t("riskAnalysisDetailPage.errors.update"),
  });
  const { rows, cols } = riskAnalysis.matrixSize;
  const maxScore = rows * cols;
  const defaultValues = useMemo<FormValues>(() => ({
    name: riskAnalysis.name,
    description: riskAnalysis.description ?? "",
    periodStart: toDateInput(riskAnalysis.period?.start),
    periodEnd: toDateInput(riskAnalysis.period?.end),
    scoreLevels: draftFromScoreLevels(riskAnalysis.scoreLevels, rows, cols),
  }), [cols, riskAnalysis, rows]);
  const form = useForm<FormValues>({ defaultValues });
  const { control, formState: { errors }, handleSubmit, reset } = form;
  const { layout, fields } = riskDialog();

  useEffect(() => {
    if (open) {
      reset(defaultValues);
    }
  }, [defaultValues, open, reset]);

  async function onSubmit(data: FormValues) {
    if (uploading) {
      return;
    }

    try {
      await updateRiskAnalysis({
        variables: {
          input: {
            id: riskAnalysis.id,
            name: data.name,
            description: isRichEditorContentEmpty(data.description) ? null : data.description,
            period: {
              start: formatDatetime(data.periodStart) ?? null,
              end: formatDatetime(data.periodEnd) ?? null,
            },
            scoreLevels: scoreLevelsFromDraft(data.scoreLevels),
          },
        },
      });
      onOpenChange(false);
    } catch {
      // useMutation shows the error. The dialog stays open to retry.
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogPopup>
        <FormProvider {...form}>
          <form noValidate className={layout()} onSubmit={event => void handleSubmit(onSubmit)(event)}>
            <DialogHeader>
              <DialogTitle>{t("updateRiskAnalysisDialog.title")}</DialogTitle>
            </DialogHeader>
            <DialogBody>
              <div className={fields()}>
                <RiskAnalysisDescriptionFields disabled={isUpdating} onUploadingChange={setUploading} />
                <RiskAnalysisPeriodFields />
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
                      onChange={field.onChange}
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
              <Button type="submit" variant="solid" loading={isUpdating} disabled={uploading}>
                {t("updateRiskAnalysisDialog.actions.save")}
              </Button>
            </DialogFooter>
          </form>
        </FormProvider>
      </DialogPopup>
    </Dialog>
  );
}
