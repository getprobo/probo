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

import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dialog, type DialogProps } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { Field } from "@probo/ui/src/v2/form/Field";
import { Textarea } from "@probo/ui/src/v2/form/Textarea";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { useEffect, useMemo, useRef } from "react";
import { Controller, useWatch } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { FormRiskDialog_risk$key } from "#/__generated__/core/FormRiskDialog_risk.graphql";
import type { FormRiskDialogMutation } from "#/__generated__/core/FormRiskDialogMutation.graphql";
import type { FormRiskDialogUpdateRiskMutation } from "#/__generated__/core/FormRiskDialogUpdateRiskMutation.graphql";
import { useFetchQuery } from "#/hooks/useFetchQuery";
import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useMutation } from "#/lib/relay/useMutation";
import { z } from "#/lib/zod";

import { riskDialog } from "../variants";

type RiskTemplate = {
  category: string;
  name: string;
  description: string;
};

const formRiskFragment = graphql`
  fragment FormRiskDialog_risk on Risk {
    id
    referenceId
    name
    category
    description
    note
  }
`;

const createRiskMutation = graphql`
  mutation FormRiskDialogMutation(
    $input: CreateRiskInput!
    $connections: [ID!]!
  ) {
    createRisk(input: $input) {
      riskEdge @prependEdge(connections: $connections) {
        node {
          ...FormRiskDialog_risk
          ...RiskListItem_risk
        }
      }
    }
  }
`;

const updateRiskMutation = graphql`
  mutation FormRiskDialogUpdateRiskMutation($input: UpdateRiskInput!) {
    updateRisk(input: $input) {
      risk {
        ...FormRiskDialog_risk
      }
    }
  }
`;

interface FormRiskValues {
  category: string;
  name: string;
  description: string;
  note: string;
}

interface FormRiskDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  // Edits this risk. Without it, the dialog creates one in `connectionId`.
  risk?: FormRiskDialog_risk$key;
  connectionId?: string;
}

export function FormRiskDialog(props: FormRiskDialogProps) {
  const { open, onOpenChange, risk: riskKey, connectionId } = props;
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const risk = useFragment(formRiskFragment, riskKey ?? null);
  const { layout, fields, row } = riskDialog();

  const schema = useMemo(() => z.object({
    category: z.string().min(1, t("formRiskDialog.validation.categoryRequired")),
    name: z.string().trim().min(1, t("formRiskDialog.validation.nameRequired")),
    description: z.string(),
    note: z.string(),
  }), [t]);
  const defaultValues = useMemo<FormRiskValues>(() => ({
    category: risk?.category ?? "",
    name: risk?.name ?? "",
    description: risk?.description ?? "",
    note: risk?.note ?? "",
  }), [risk?.category, risk?.description, risk?.name, risk?.note]);
  const { control, formState: { errors }, getValues, handleSubmit, register, reset, setValue }
    = useFormWithSchema(schema, { defaultValues });

  const isEditing = risk != null;
  const appliedTemplate = useRef<RiskTemplate | null>(null);

  useEffect(() => {
    if (open && isEditing) {
      reset(defaultValues);
    }
  }, [defaultValues, isEditing, open, reset]);

  function resetDraft() {
    appliedTemplate.current = null;
    reset(defaultValues);
  }

  // Esc and outside clicks keep the draft of a new risk. Cancel discards it.
  const handleOpenChange: DialogProps["onOpenChange"] = (nextOpen, details) => {
    if (!nextOpen && details.reason === "close-press") {
      resetDraft();
    }
    onOpenChange(nextOpen);
  };

  const [createRisk, isCreating] = useMutation<FormRiskDialogMutation>(createRiskMutation, {
    successMessage: t("formRiskDialog.messages.created"),
    errorToast: t("formRiskDialog.errors.create"),
  });
  const [updateRisk, isUpdating] = useMutation<FormRiskDialogUpdateRiskMutation>(updateRiskMutation, {
    successMessage: t("formRiskDialog.messages.updated"),
    errorToast: t("formRiskDialog.errors.update"),
  });

  const { data: templates } = useFetchQuery<RiskTemplate[]>("/data/risks/risks.json", { staleTime: 100_000 });
  const selectedCategory = useWatch({ control, name: "category" });
  // A saved category can come from the API and be missing from the templates.
  const categories = [...new Set([
    ...(templates?.map(template => template.category) ?? []),
    ...(risk?.category ? [risk.category] : []),
  ])];
  const categoryTemplates = templates?.filter(template => template.category === selectedCategory) ?? [];

  function applyTemplate(name: string | null) {
    const template = categoryTemplates.find(item => item.name === name);
    if (!template) {
      return;
    }
    // Only fill what is empty or came from the previous template.
    const current = getValues();
    const previous = appliedTemplate.current;
    if (!current.name.trim() || current.name === previous?.name) {
      setValue("name", template.name, { shouldDirty: true, shouldValidate: true });
    }
    if (!current.description.trim() || current.description === previous?.description) {
      setValue("description", template.description, { shouldDirty: true });
    }
    appliedTemplate.current = template;
  }

  async function onSubmit(data: FormRiskValues) {
    const input = {
      ...data,
      description: data.description || null,
      // The API rejects an empty note, and null leaves the saved one as is.
      // Clearing a saved note must fail visibly instead of being ignored.
      note: data.note || (risk?.note ? "" : null),
    };

    try {
      if (risk) {
        await updateRisk({
          variables: { input: { id: risk.id, ...input } },
        });
      } else {
        await createRisk({
          variables: {
            input: { ...input, organizationId },
            connections: connectionId == null ? [] : [connectionId],
          },
        });
      }
      resetDraft();
      onOpenChange(false);
    } catch {
      // useMutation shows the error. The dialog stays open to retry.
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogPopup>
        <form noValidate className={layout()} onSubmit={event => void handleSubmit(onSubmit)(event)}>
          <DialogHeader>
            <DialogTitle>
              {risk ? t("formRiskDialog.title.edit") : t("formRiskDialog.title.new")}
            </DialogTitle>
          </DialogHeader>
          <DialogBody>
            <div className={fields()}>
              <div className={row()}>
                <Controller
                  control={control}
                  name="category"
                  render={({ field }) => (
                    <Field label={t("formRiskDialog.fields.category")} required error={errors.category?.message}>
                      <Select<string>
                        name={field.name}
                        value={field.value || null}
                        onValueChange={value => field.onChange(value ?? "")}
                      >
                        <SelectTrigger
                          ref={field.ref}
                          onBlur={field.onBlur}
                          placeholder={t("formRiskDialog.placeholders.category")}
                        />
                        <SelectPopup>
                          {categories.map(category => (
                            <SelectItem key={category} value={category}>{category}</SelectItem>
                          ))}
                        </SelectPopup>
                      </Select>
                    </Field>
                  )}
                />
                {risk == null && (
                  <Field label={t("formRiskDialog.fields.template")}>
                    <Select<string>
                      key={selectedCategory}
                      disabled={categoryTemplates.length === 0}
                      onValueChange={applyTemplate}
                    >
                      <SelectTrigger
                        placeholder={selectedCategory
                          ? t("formRiskDialog.placeholders.template")
                          : t("formRiskDialog.placeholders.templateNeedsCategory")}
                      />
                      <SelectPopup>
                        {categoryTemplates.map(template => (
                          <SelectItem key={template.name} value={template.name}>{template.name}</SelectItem>
                        ))}
                      </SelectPopup>
                    </Select>
                  </Field>
                )}
              </div>
              <Field label={t("formRiskDialog.fields.name")} required error={errors.name?.message}>
                <TextField {...register("name")} placeholder={t("formRiskDialog.placeholders.name")} />
              </Field>
              <Field label={t("formRiskDialog.fields.description")} error={errors.description?.message}>
                <Textarea
                  {...register("description")}
                  rows={4}
                  placeholder={t("formRiskDialog.placeholders.description")}
                />
              </Field>
              <Field label={t("formRiskDialog.fields.note")} error={errors.note?.message}>
                <Textarea {...register("note")} rows={2} placeholder={t("formRiskDialog.placeholders.note")} />
              </Field>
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
            <Button type="submit" variant="solid" loading={isCreating || isUpdating}>
              {risk ? t("formRiskDialog.actions.update") : t("formRiskDialog.actions.create")}
            </Button>
          </DialogFooter>
        </form>
      </DialogPopup>
    </Dialog>
  );
}
