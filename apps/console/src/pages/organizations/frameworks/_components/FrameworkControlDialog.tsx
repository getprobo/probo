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

import { type ControlMaturityLevel, controlMaturityLevels } from "@probo/helpers";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Checkbox } from "@probo/ui/src/v2/Checkbox/Checkbox";
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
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
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useEffect, useId } from "react";
import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { FrameworkControlDialog_createMutation } from "#/__generated__/core/FrameworkControlDialog_createMutation.graphql";
import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { useMutation } from "#/lib/relay/useMutation";
import { z } from "#/lib/zod";

import { adjustFrameworkControlCount } from "../_lib/adjustFrameworkControlCount";
import { frameworkControlDialog } from "../variants";

const createControlMutation = graphql`
  mutation FrameworkControlDialog_createMutation(
    $input: CreateControlInput!
    $connections: [ID!]!
  ) {
    createControl(input: $input) {
      controlEdge @prependEdge(connections: $connections) {
        node {
          id
          ...FrameworkControlListItem_control
        }
      }
    }
  }
`;

const schema = z.object({
  sectionTitle: z.string().min(1),
  name: z.string().min(1),
  description: z.string().optional().nullable(),
  bestPractice: z.boolean(),
  maturityLevel: z.enum(controlMaturityLevels),
  notImplementedJustification: z.string().optional().nullable(),
});

const defaultValues: z.infer<typeof schema> = {
  sectionTitle: "",
  name: "",
  description: "",
  bestPractice: true,
  maturityLevel: "INITIAL",
  notImplementedJustification: "",
};

interface FrameworkControlDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  frameworkId: string;
  connectionId: string;
}

export function FrameworkControlDialog({
  open,
  onOpenChange,
  frameworkId,
  connectionId,
}: FrameworkControlDialogProps) {
  const { t } = useTranslation();
  const checkboxId = useId();
  const { fields, row, checkboxRow, checkboxLabel } = frameworkControlDialog();

  const {
    register,
    handleSubmit,
    reset,
    watch,
    setValue,
    formState: { errors },
  } = useFormWithSchema(schema, { defaultValues });

  useEffect(() => {
    if (open) {
      reset(defaultValues);
    }
  }, [open, reset]);

  const [createControl, isCreating] = useMutation<FrameworkControlDialog_createMutation>(
    createControlMutation,
    {
      successMessage: t("frameworkControlDialog.messages.created"),
      errorToast: t("frameworkControlDialog.errors.create"),
    },
  );

  const bestPracticeValue = watch("bestPractice");
  const maturityLevelValue = watch("maturityLevel");

  function onSubmit(data: z.infer<typeof schema>) {
    const justification = data.maturityLevel === "NONE"
      ? (data.notImplementedJustification || null)
      : null;

    void createControl({
      variables: {
        input: {
          frameworkId,
          sectionTitle: data.sectionTitle,
          name: data.name,
          description: data.description || null,
          bestPractice: data.bestPractice,
          maturityLevel: data.maturityLevel,
          notImplementedJustification: justification,
        },
        connections: [connectionId],
      },
      updater: store => adjustFrameworkControlCount(store, frameworkId, 1),
    }).then(
      () => {
        reset();
        onOpenChange(false);
      },
      () => {},
    );
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogPopup>
        <form onSubmit={e => void handleSubmit(onSubmit)(e)}>
          <DialogHeader>
            <DialogTitle>
              {t("frameworkControlDialog.breadcrumb.newControl")}
            </DialogTitle>
          </DialogHeader>
          <DialogBody>
            <div className={fields()}>
              <div className={row()}>
                <Field
                  label={t("frameworkControlDialog.fields.sectionTitle")}
                  required
                  error={errors.sectionTitle?.message}
                >
                  <TextField
                    {...register("sectionTitle")}
                    placeholder={t("frameworkControlDialog.fields.sectionTitle")}
                  />
                </Field>
                <Field
                  label={t("frameworkControlDialog.fields.maturityLevel")}
                  error={errors.maturityLevel?.message}
                >
                  <Select
                    value={maturityLevelValue}
                    onValueChange={(value) => {
                      if (value) {
                        setValue("maturityLevel", value);
                      }
                    }}
                  >
                    <SelectTrigger>
                      {(value: ControlMaturityLevel | null) =>
                        value ? t(`frameworkControlPage.maturityLevels.${value.toLowerCase()}`) : null}
                    </SelectTrigger>
                    <SelectPopup>
                      {controlMaturityLevels.map(level => (
                        <SelectItem key={level} value={level}>
                          {t(`frameworkControlPage.maturityLevels.${level.toLowerCase()}`)}
                        </SelectItem>
                      ))}
                    </SelectPopup>
                  </Select>
                </Field>
              </div>
              <Field
                label={t("frameworkControlDialog.fields.name")}
                required
                error={errors.name?.message}
              >
                <TextField
                  {...register("name")}
                  placeholder={t("frameworkControlDialog.fields.name")}
                />
              </Field>
              <Field error={errors.description?.message}>
                <Textarea
                  {...register("description")}
                  aria-label={t("frameworkControlDialog.fields.description")}
                  placeholder={t("frameworkControlDialog.fields.description")}
                  rows={4}
                />
              </Field>
              <div className={checkboxRow()}>
                <Checkbox
                  id={checkboxId}
                  checked={bestPracticeValue}
                  onCheckedChange={checked => setValue("bestPractice", checked)}
                />
                <label htmlFor={checkboxId} className={checkboxLabel()}>
                  <Text size={2}>
                    {t("frameworkControlDialog.fields.bestPractice")}
                  </Text>
                </label>
              </div>
              {maturityLevelValue === "NONE" && (
                <Field
                  label={t("frameworkControlDialog.fields.notImplementedJustification")}
                  error={errors.notImplementedJustification?.message}
                >
                  <Textarea
                    {...register("notImplementedJustification")}
                    placeholder={t("frameworkControlDialog.fields.notImplementedJustification")}
                    rows={3}
                  />
                </Field>
              )}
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
              {t("frameworkControlDialog.actions.create")}
            </Button>
          </DialogFooter>
        </form>
      </DialogPopup>
    </Dialog>
  );
}
