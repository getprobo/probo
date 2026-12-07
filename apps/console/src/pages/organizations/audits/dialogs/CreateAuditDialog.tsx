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

import {
  auditStates,
  formatDatetime,
  formatError,
  type GraphQLError,
  toPeriod,
} from "@probo/helpers";
import {
  Breadcrumb,
  Button,
  Dialog,
  DialogContent,
  DialogFooter,
  type DialogRef,
  Field,
  IconUpload,
  Input,
  Option,
  Select,
  useDialogRef,
} from "@probo/ui";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Suspense } from "react";
import { type Control, Controller, useWatch } from "react-hook-form";
import { useTranslation } from "react-i18next";

import { AuditProgramSelect } from "#/components/audits/AuditProgramSelect";
import { useOrganizationFrameworkOptions } from "#/components/audits/useOrganizationFrameworkOptions";
import { ControlledField } from "#/components/form/ControlledField";
import { EntityMultiSelectField } from "#/components/form/EntityMultiSelectField";
import { useCreateAudit } from "#/hooks/graph/AuditGraph";
import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { z } from "#/lib/zod";

type Props = {
  children?: React.ReactNode;
  connection: string;
  organizationId: string;
  file?: File | null;
  ref?: DialogRef;
  onClose?: () => void;
};

export function CreateAuditDialog({
  children,
  connection,
  organizationId,
  file,
  ref: externalRef,
  onClose,
}: Props) {
  const { i18n, t } = useTranslation();
  const toast = useToast();
  const schema = z.object({
    frameworkIds: z.array(z.string()).min(1, t("createAuditDialog.validation.frameworkRequired")),
    name: z.string().optional(),
    firm: z.string().optional(),
    validFrom: z.string().optional(),
    validUntil: z.string().optional(),
    auditStartDate: z.string().optional(),
    auditEndDate: z.string().optional(),
    state: z.enum(auditStates),
    auditProgramId: z.string().optional(),
    auditProgramRole: z.string().optional(),
  });
  const { control, handleSubmit, register, formState, reset }
    = useFormWithSchema(schema, {
      defaultValues: {
        frameworkIds: [],
        name: "",
        firm: "",
        validFrom: "",
        validUntil: "",
        auditStartDate: "",
        auditEndDate: "",
        state: "NOT_STARTED",
        auditProgramId: "",
        auditProgramRole: "",
      },
    });
  const selectedAuditProgramId = useWatch({ control, name: "auditProgramId" });
  const internalRef = useDialogRef();
  const ref = externalRef ?? internalRef;
  const createAudit = useCreateAudit(connection);

  const onSubmit = async (data: z.infer<typeof schema>) => {
    try {
      await createAudit({
        organizationId,
        frameworkIds: data.frameworkIds,
        name: data.name || null,
        firm: data.firm || null,
        validity: toPeriod(
          formatDatetime(data.validFrom),
          formatDatetime(data.validUntil),
        ),
        auditDates: toPeriod(
          formatDatetime(data.auditStartDate),
          formatDatetime(data.auditEndDate),
        ),
        state: data.state,
        auditProgramId: data.auditProgramId || null,
        auditProgramRole: data.auditProgramId ? data.auditProgramRole || null : null,
        file: file ?? null,
      });

      ref.current?.close();
      reset();
      onClose?.();
      toast.add({
        title: t("createAuditDialog.messages.success"),
        description: file
          ? t("createAuditDialog.messages.createdWithReport")
          : t("createAuditDialog.messages.created"),
        type: "success",
      });
    } catch (error) {
      toast.add({
        title: t("createAuditDialog.messages.error"),
        description: formatError(
          t("createAuditDialog.errors.create"),
          error as GraphQLError,
        ),
        type: "error",
      });
    }
  };

  const handleClose = () => {
    onClose?.();
  };

  return (
    <Dialog
      ref={ref}
      trigger={children}
      title={(
        <Breadcrumb items={[
          t("createAuditDialog.breadcrumb.audits"),
          t("createAuditDialog.breadcrumb.newAudit"),
        ]}
        />
      )}
      onClose={handleClose}
    >
      <form onSubmit={e => void handleSubmit(onSubmit)(e)} className="space-y-4">
        <DialogContent padded className="space-y-4">
          {file && (
            <div className="flex items-center gap-3 rounded-lg border border-border-low bg-level-1 p-3">
              <IconUpload className="text-txt-secondary size-5 shrink-0" />
              <div className="min-w-0">
                <p className="text-txt-primary truncate text-sm font-medium">
                  {file.name}
                </p>
                <p className="text-txt-tertiary text-xs">
                  {t("createAuditDialog.fileSize", {
                    value: new Intl.NumberFormat(i18n.language, {
                      maximumFractionDigits: 2,
                    }).format(file.size / 1024 / 1024),
                  })}
                </p>
              </div>
            </div>
          )}

          <Field
            label={t("createAuditDialog.fields.framework")}
            error={formState.errors.frameworkIds?.message}
          >
            <Suspense
              fallback={(
                <Select
                  variant="editor"
                  disabled
                  placeholder={t("createAuditDialog.loading")}
                />
              )}
            >
              <FrameworkSelect
                organizationId={organizationId}
                control={control}
              />
            </Suspense>
          </Field>

          <Field label={t("createAuditDialog.fields.program")}>
            <Suspense
              fallback={(
                <Select
                  variant="editor"
                  disabled
                  placeholder={t("createAuditDialog.loading")}
                />
              )}
            >
              <ProgramSelect
                organizationId={organizationId}
                control={control}
              />
            </Suspense>
          </Field>

          {selectedAuditProgramId && (
            <Field label={t("createAuditDialog.fields.programRole")}>
              <Input
                {...register("auditProgramRole")}
                placeholder={t("createAuditDialog.fields.programRolePlaceholder")}
              />
            </Field>
          )}

          <Field label={t("createAuditDialog.fields.name")}>
            <Input
              {...register("name")}
              placeholder={t("createAuditDialog.fields.namePlaceholder")}
            />
          </Field>

          <Field label={t("createAuditDialog.fields.firm")}>
            <Input
              {...register("firm")}
              placeholder={t("createAuditDialog.fields.firmPlaceholder")}
            />
          </Field>

          <ControlledField
            control={control}
            name="state"
            type="select"
            label={t("createAuditDialog.fields.state")}
          >
            {auditStates.map(state => (
              <Option key={state} value={state}>
                {t(`createAuditDialog.states.${state.toLowerCase()}`)}
              </Option>
            ))}
          </ControlledField>

          <Field label={t("createAuditDialog.fields.validFrom")}>
            <Input {...register("validFrom")} type="date" />
          </Field>
          <Field label={t("createAuditDialog.fields.validUntil")}>
            <Input {...register("validUntil")} type="date" />
          </Field>
          <Field label={t("createAuditDialog.fields.auditStartDate")}>
            <Input {...register("auditStartDate")} type="date" />
          </Field>
          <Field label={t("createAuditDialog.fields.auditEndDate")}>
            <Input {...register("auditEndDate")} type="date" />
          </Field>
        </DialogContent>
        <DialogFooter>
          <Button disabled={formState.isSubmitting} type="submit">
            {t("createAuditDialog.actions.create")}
          </Button>
        </DialogFooter>
      </form>
    </Dialog>
  );
}

type FormSchema = {
  frameworkIds: string[];
  name?: string;
  firm?: string;
  validFrom?: string;
  validUntil?: string;
  auditStartDate?: string;
  auditEndDate?: string;
  state: (typeof auditStates)[number];
  auditProgramId?: string;
  auditProgramRole?: string;
};

function ProgramSelect({
  organizationId,
  control,
}: {
  organizationId: string;
  control: Control<FormSchema>;
}) {
  const frameworkIds = useWatch({ control, name: "frameworkIds" });

  return (
    <Controller
      control={control}
      name="auditProgramId"
      render={({ field }) => (
        <AuditProgramSelect
          organizationId={organizationId}
          frameworkIds={frameworkIds}
          value={field.value ?? ""}
          onValueChange={field.onChange}
        />
      )}
    />
  );
}

function FrameworkSelect({
  organizationId,
  control,
}: {
  organizationId: string;
  control: Control<FormSchema>;
}) {
  const { t } = useTranslation();
  const { frameworks, failed, retry } = useOrganizationFrameworkOptions(
    organizationId,
    "network-only",
  );

  return (
    <div className="space-y-2">
      <EntityMultiSelectField
        control={control}
        name="frameworkIds"
        items={frameworks}
        placeholder={t("createAuditDialog.fields.frameworkPlaceholder")}
        emptyLabel={t("createAuditDialog.validation.frameworkRequired")}
        renderOption={framework => framework.name}
        renderBadgeLabel={framework => framework.name}
        getRemoveAriaLabel={framework =>
          t("createAuditDialog.actions.remove", { name: framework.name })}
      />
      {failed && (
        <Button type="button" variant="tertiary" onClick={retry}>
          {t("createAuditDialog.actions.retry")}
        </Button>
      )}
    </div>
  );
}
