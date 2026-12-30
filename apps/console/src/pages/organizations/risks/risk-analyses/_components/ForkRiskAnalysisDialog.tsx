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
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useEffect, useState } from "react";
import { FormProvider, useForm } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { ForkRiskAnalysisDialog_riskAnalysis$key } from "#/__generated__/core/ForkRiskAnalysisDialog_riskAnalysis.graphql";
import type { ForkRiskAnalysisDialogMutation } from "#/__generated__/core/ForkRiskAnalysisDialogMutation.graphql";
import { riskLevelKey } from "#/components/risks/riskLevels";
import { useMutation } from "#/lib/relay/useMutation";
import { isRichEditorContentEmpty } from "#/pages/organizations/_lib/richEditorContent";

import { riskDialog } from "../../variants";

import { formatMatrixSize } from "./matrixSize";
import {
  RiskAnalysisDescriptionFields,
  type RiskAnalysisFormValues,
  RiskAnalysisPeriodFields,
} from "./RiskAnalysisFields";
import { formatScoreLevelSummary } from "./scoreLevels";

const forkRiskAnalysisDialogFragment = graphql`
  fragment ForkRiskAnalysisDialog_riskAnalysis on RiskAnalysis {
    id
    name
    description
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

const forkMutation = graphql`
  mutation ForkRiskAnalysisDialogMutation(
    $input: ForkRiskAnalysisInput!
    $connections: [ID!]!
  ) {
    forkRiskAnalysis(input: $input) {
      riskAnalysisEdge @prependEdge(connections: $connections) {
        node {
          id
          ...RiskAnalysisListItem_riskAnalysis
        }
      }
    }
  }
`;

interface ForkRiskAnalysisDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  riskAnalysisKey: ForkRiskAnalysisDialog_riskAnalysis$key;
  connectionId: string;
}

export function ForkRiskAnalysisDialog(props: ForkRiskAnalysisDialogProps) {
  const { open, onOpenChange, riskAnalysisKey, connectionId } = props;
  const { t } = useTranslation();
  const riskAnalysis = useFragment(forkRiskAnalysisDialogFragment, riskAnalysisKey);
  const { name, description, scoreLevels, matrixSize: { rows, cols } } = riskAnalysis;
  const [uploading, setUploading] = useState(false);
  const [forkRiskAnalysis, isForking] = useMutation<ForkRiskAnalysisDialogMutation>(forkMutation, {
    successMessage: t("forkRiskAnalysisDialog.messages.forked"),
    errorToast: t("forkRiskAnalysisDialog.errors.fork"),
  });
  const form = useForm<RiskAnalysisFormValues>({
    defaultValues: { name, description: description ?? "", periodStart: "", periodEnd: "" },
  });
  const { handleSubmit, reset } = form;
  const { layout, fields, section } = riskDialog();
  const inherited = [
    { label: t("riskAnalysisFields.matrixSize"), value: formatMatrixSize(rows, cols) },
    {
      label: t("scoreLevels.field"),
      value: formatScoreLevelSummary(scoreLevels, rows * cols, level => t(riskLevelKey(level))),
    },
  ];

  useEffect(() => {
    if (open) {
      reset({ name, description: description ?? "", periodStart: "", periodEnd: "" });
    }
  }, [description, name, open, reset]);

  async function onSubmit(data: RiskAnalysisFormValues) {
    if (uploading) {
      return;
    }

    try {
      await forkRiskAnalysis({
        variables: {
          input: {
            riskAnalysisId: riskAnalysis.id,
            name: data.name,
            description: isRichEditorContentEmpty(data.description) ? null : data.description,
            period: toPeriod(formatDatetime(data.periodStart), formatDatetime(data.periodEnd)),
          },
          connections: [connectionId],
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
              <DialogTitle>{t("forkRiskAnalysisDialog.title")}</DialogTitle>
            </DialogHeader>
            <DialogBody>
              <div className={fields()}>
                <RiskAnalysisDescriptionFields disabled={isForking} onUploadingChange={setUploading} />
                <RiskAnalysisPeriodFields />
                <dl className={section()}>
                  {inherited.map(({ label, value }) => (
                    <div key={label}>
                      <dt><Text size={2} weight="medium" highContrast>{label}</Text></dt>
                      <dd><Text size={2}>{value}</Text></dd>
                    </div>
                  ))}
                </dl>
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
              <Button type="submit" variant="solid" loading={isForking} disabled={uploading}>
                {t("forkRiskAnalysisDialog.actions.fork")}
              </Button>
            </DialogFooter>
          </form>
        </FormProvider>
      </DialogPopup>
    </Dialog>
  );
}
