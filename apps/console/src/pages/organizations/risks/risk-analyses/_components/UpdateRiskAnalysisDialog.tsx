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
import {
  Breadcrumb,
  Button,
  Dialog,
  DialogContent,
  DialogFooter,
  Field,
  Input,
  useDialogRef,
} from "@probo/ui";
import { useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { UpdateRiskAnalysisDialog_riskAnalysis$key } from "#/__generated__/core/UpdateRiskAnalysisDialog_riskAnalysis.graphql";
import type { UpdateRiskAnalysisDialogMutation } from "#/__generated__/core/UpdateRiskAnalysisDialogMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";
import { RichEditor } from "#/pages/organizations/_components/RichEditor";
import { isRichEditorContentEmpty } from "#/pages/organizations/_lib/richEditorContent";

import { riskAnalysisDescriptionField } from "../variants";

import { ScenarioRequiredField } from "./ScenarioRequiredField";
import {
  draftFromScoreLevels,
  type ScoreLevelDraft,
  scoreLevelDraftError,
  type ScoreLevelError,
  scoreLevelsFromDraft,
} from "./scoreLevels";
import { ScoreLevelsField } from "./ScoreLevelsField";

export const updateRiskAnalysisDialogFragment = graphql`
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
    scenarioRequired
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
        scenarioRequired
        updatedAt
      }
    }
  }
`;

type FormData = {
  name: string;
  description: string;
  periodStart: string;
  periodEnd: string;
  scoreLevels: ScoreLevelDraft[];
  scenarioRequired: boolean;
};

function scoreLevelErrorMessage(
  error: ScoreLevelError,
  t: (key: string) => string,
) {
  return t(`scoreLevels.validation.${error}`);
}

interface UpdateRiskAnalysisDialogProps {
  riskAnalysisKey: UpdateRiskAnalysisDialog_riskAnalysis$key;
  dialogRef: ReturnType<typeof useDialogRef>;
}

export function UpdateRiskAnalysisDialog({
  riskAnalysisKey,
  dialogRef,
}: UpdateRiskAnalysisDialogProps) {
  const { t } = useTranslation();
  const riskAnalysis = useFragment(updateRiskAnalysisDialogFragment, riskAnalysisKey);
  const [updateRiskAnalysis, isUpdating] = useMutation<UpdateRiskAnalysisDialogMutation>(updateMutation);
  const [uploading, setUploading] = useState(false);
  const { register, handleSubmit, control, formState } = useForm<FormData>({
    values: {
      name: riskAnalysis.name,
      description: riskAnalysis.description ?? "",
      periodStart: toDateInput(riskAnalysis.period?.start),
      periodEnd: toDateInput(riskAnalysis.period?.end),
      scoreLevels: draftFromScoreLevels(
        riskAnalysis.scoreLevels.map(level => ({
          level: level.level,
          minScore: level.minScore,
        })),
        riskAnalysis.matrixSize.rows,
        riskAnalysis.matrixSize.cols,
      ),
      scenarioRequired: riskAnalysis.scenarioRequired,
    },
  });
  const maxScore = riskAnalysis.matrixSize.rows * riskAnalysis.matrixSize.cols;

  const onSubmit = async (data: FormData) => {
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
            scenarioRequired: data.scenarioRequired,
          },
        },
      });
      dialogRef.current?.close();
    } catch {
      // Error toast is handled by useMutation.
    }
  };

  return (
    <Dialog
      className="max-w-2xl"
      ref={dialogRef}
      title={(
        <Breadcrumb
          items={[
            t("updateRiskAnalysisDialog.breadcrumb.riskAnalyses"),
            t("updateRiskAnalysisDialog.title"),
          ]}
        />
      )}
    >
      <form onSubmit={e => void handleSubmit(onSubmit)(e)}>
        <DialogContent padded className="space-y-4">
          <Field
            label={t("updateRiskAnalysisDialog.fields.name")}
            {...register("name", { required: t("updateRiskAnalysisDialog.validation.nameRequired") })}
            type="text"
            error={formState.errors.name?.message}
            placeholder={t("updateRiskAnalysisDialog.placeholders.name")}
          />
          <Field label={t("updateRiskAnalysisDialog.fields.description")}>
            <Controller
              control={control}
              name="description"
              render={({ field }) => (
                <RichEditor
                  className={riskAnalysisDescriptionField().editor()}
                  content={field.value}
                  disabled={isUpdating}
                  placeholder={t("updateRiskAnalysisDialog.placeholders.description")}
                  aria-label={t("updateRiskAnalysisDialog.fields.description")}
                  onChangeContent={field.onChange}
                  onUploadingChange={setUploading}
                />
              )}
            />
          </Field>
          <Controller
            control={control}
            name="scoreLevels"
            rules={{
              validate: (value) => {
                const error = scoreLevelDraftError(value, maxScore);
                return error == null || scoreLevelErrorMessage(error, t);
              },
            }}
            render={({ field }) => (
              <ScoreLevelsField
                id="update-score-levels"
                label={t("scoreLevels.field")}
                value={field.value}
                maxScore={maxScore}
                error={formState.errors.scoreLevels?.message}
                onChange={field.onChange}
              />
            )}
          />
          <Field
            label={t("updateRiskAnalysisDialog.fields.periodStart")}
            error={formState.errors.periodStart?.message}
          >
            <Input {...register("periodStart")} type="date" />
          </Field>
          <Field
            label={t("updateRiskAnalysisDialog.fields.periodEnd")}
            error={formState.errors.periodEnd?.message}
          >
            <Input
              {...register("periodEnd", {
                validate: (value, formValues) =>
                  !value
                  || !formValues.periodStart
                  || value >= formValues.periodStart
                  || t("updateRiskAnalysisDialog.validation.periodEndBeforeStart"),
              })}
              type="date"
            />
          </Field>
          <Controller
            control={control}
            name="scenarioRequired"
            render={({ field }) => (
              <ScenarioRequiredField
                checked={field.value}
                disabled={isUpdating}
                onChange={field.onChange}
              />
            )}
          />
        </DialogContent>
        <DialogFooter>
          <Button type="submit" disabled={isUpdating || uploading}>
            {t("updateRiskAnalysisDialog.actions.save")}
          </Button>
        </DialogFooter>
      </form>
    </Dialog>
  );
}
