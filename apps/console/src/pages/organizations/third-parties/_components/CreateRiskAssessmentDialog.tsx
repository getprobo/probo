// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import { toDateInput } from "@probo/helpers";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { DateField } from "@probo/ui/src/v2/form/DateField";
import { Field } from "@probo/ui/src/v2/form/Field";
import { Textarea } from "@probo/ui/src/v2/form/Textarea";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useEffect, useId, useMemo } from "react";
import { Controller } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { CreateRiskAssessmentDialogMutation } from "#/__generated__/core/CreateRiskAssessmentDialogMutation.graphql";
import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { useMutation } from "#/lib/relay/useMutation";
import { z } from "#/lib/zod";

import { riskAssessmentDialog } from "../risks/variants";

const createRiskAssessmentMutation = graphql`
  mutation CreateRiskAssessmentDialogMutation(
    $input: CreateThirdPartyRiskAssessmentInput!
    $connections: [ID!]!
  ) {
    createThirdPartyRiskAssessment(input: $input) {
      thirdPartyRiskAssessmentEdge @prependEdge(connections: $connections) {
        node {
          ...ThirdPartyRiskAssessmentListItem_assessment
        }
      }
    }
  }
`;

const sensitivityLevels = ["NONE", "LOW", "MEDIUM", "HIGH", "CRITICAL"] as const;
const impactLevels = ["LOW", "MEDIUM", "HIGH", "CRITICAL"] as const;

// The API takes a time and refuses one in the past. Dates are saved as
// midnight UTC, so the first valid day is tomorrow in UTC, not local time.
function firstExpiryDate() {
  const date = new Date();
  date.setUTCDate(date.getUTCDate() + 1);
  return toDateInput(date.toISOString());
}

function emptyValues() {
  const nextYear = new Date();
  nextYear.setFullYear(nextYear.getFullYear() + 1);

  return {
    dataSensitivity: "",
    businessImpact: "",
    expiresOn: toDateInput(nextYear.toISOString()),
    notes: "",
  };
}

interface CreateRiskAssessmentDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  thirdPartyId: string;
  connectionId: string;
}

export function CreateRiskAssessmentDialog(props: CreateRiskAssessmentDialogProps) {
  const { open, onOpenChange, thirdPartyId, connectionId } = props;
  const { t, i18n } = useTranslation();
  const notesHintId = useId();
  const { layout, fields, hintedField, hint } = riskAssessmentDialog();
  const schema = useMemo(() => z.object({
    dataSensitivity: z.string().pipe(
      z.enum(sensitivityLevels, t("createThirdPartyRiskAssessmentDialog.validation.dataSensitivityRequired")),
    ),
    businessImpact: z.string().pipe(
      z.enum(impactLevels, t("createThirdPartyRiskAssessmentDialog.validation.businessImpactRequired")),
    ),
    expiresOn: z.string()
      .min(1, t("createThirdPartyRiskAssessmentDialog.validation.expiresOnRequired"))
      .refine(value => value >= firstExpiryDate(), t("createThirdPartyRiskAssessmentDialog.validation.expiresOnPast")),
    notes: z.string(),
  }), [t]);
  const { control, formState: { errors }, handleSubmit, register, reset }
    = useFormWithSchema(schema, { defaultValues: emptyValues() });

  useEffect(() => {
    if (open) {
      reset(emptyValues());
    }
  }, [open, reset]);

  const [createRiskAssessment, isCreating] = useMutation<CreateRiskAssessmentDialogMutation>(
    createRiskAssessmentMutation,
    {
      successMessage: t("createThirdPartyRiskAssessmentDialog.messages.created"),
      errorToast: t("createThirdPartyRiskAssessmentDialog.errors.create"),
    },
  );

  function levelLabel(level: string, descriptions: "sensitivityOptions" | "impactOptions") {
    const key = level.toLowerCase();

    return t("createThirdPartyRiskAssessmentDialog.levelOption", {
      level: t(`ui.risk.severity.${key}`),
      description: t(`ui.${descriptions}.${key}`),
    });
  }

  async function onSubmit({ expiresOn, ...data }: z.infer<typeof schema>) {
    try {
      await createRiskAssessment({
        variables: {
          input: {
            ...data,
            notes: data.notes || null,
            thirdPartyId,
            expiresAt: `${expiresOn}T00:00:00Z`,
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
        <form noValidate className={layout()} onSubmit={event => void handleSubmit(onSubmit)(event)}>
          <DialogHeader>
            <DialogTitle>{t("createThirdPartyRiskAssessmentDialog.title")}</DialogTitle>
          </DialogHeader>
          <DialogBody>
            <div className={fields()}>
              <Controller
                control={control}
                name="dataSensitivity"
                render={({ field }) => (
                  <Field label={t("createThirdPartyRiskAssessmentDialog.fields.dataSensitivity")} required error={errors.dataSensitivity?.message}>
                    <Select<string> name={field.name} value={field.value || null} onValueChange={value => field.onChange(value ?? "")}>
                      <SelectTrigger
                        ref={field.ref}
                        onBlur={field.onBlur}
                        placeholder={t("createThirdPartyRiskAssessmentDialog.placeholders.level")}
                      >
                        {(level: string | null) => level && levelLabel(level, "sensitivityOptions")}
                      </SelectTrigger>
                      <SelectPopup>
                        {sensitivityLevels.map(level => (
                          <SelectItem key={level} value={level}>{levelLabel(level, "sensitivityOptions")}</SelectItem>
                        ))}
                      </SelectPopup>
                    </Select>
                  </Field>
                )}
              />
              <Controller
                control={control}
                name="businessImpact"
                render={({ field }) => (
                  <Field label={t("createThirdPartyRiskAssessmentDialog.fields.businessImpact")} required error={errors.businessImpact?.message}>
                    <Select<string> name={field.name} value={field.value || null} onValueChange={value => field.onChange(value ?? "")}>
                      <SelectTrigger
                        ref={field.ref}
                        onBlur={field.onBlur}
                        placeholder={t("createThirdPartyRiskAssessmentDialog.placeholders.level")}
                      >
                        {(level: string | null) => level && levelLabel(level, "impactOptions")}
                      </SelectTrigger>
                      <SelectPopup>
                        {impactLevels.map(level => (
                          <SelectItem key={level} value={level}>{levelLabel(level, "impactOptions")}</SelectItem>
                        ))}
                      </SelectPopup>
                    </Select>
                  </Field>
                )}
              />
              <Controller
                control={control}
                name="expiresOn"
                // No `min` on DateField: it ignores an earlier typed date without
                // an error, and the form would then save the previous one.
                render={({ field }) => (
                  <Field label={t("createThirdPartyRiskAssessmentDialog.fields.expiresOn")} required error={errors.expiresOn?.message}>
                    <DateField
                      name={field.name}
                      locale={i18n.language}
                      nullable
                      value={field.value}
                      onValueChange={field.onChange}
                    />
                  </Field>
                )}
              />
              <div className={hintedField()}>
                <Field
                  label={t("createThirdPartyRiskAssessmentDialog.fields.notes")}
                  error={errors.notes?.message}
                >
                  <Textarea {...register("notes")} rows={5} aria-describedby={notesHintId} />
                </Field>
                <Text id={notesHintId} size={1} className={hint()}>
                  {t("createThirdPartyRiskAssessmentDialog.notesHelp")}
                </Text>
              </div>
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
            <Button type="submit" variant="solid" loading={isCreating}>
              {t("createThirdPartyRiskAssessmentDialog.actions.create")}
            </Button>
          </DialogFooter>
        </form>
      </DialogPopup>
    </Dialog>
  );
}
