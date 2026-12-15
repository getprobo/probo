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

import { CaretLeftIcon, UploadSimpleIcon, XIcon } from "@phosphor-icons/react";
import {
  auditStates,
  formatDatetime,
  formatError,
  type GraphQLError,
  toPeriod,
} from "@probo/helpers";
import { usePageTitle } from "@probo/hooks";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { DateField } from "@probo/ui/src/v2/form/DateField";
import { Field } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectList } from "@probo/ui/src/v2/Select/SelectList";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectSkeleton } from "@probo/ui/src/v2/Select/SelectSkeleton";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { Suspense, useEffect, useRef, useState } from "react";
import { type Control, Controller, useWatch } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { useLocation, useNavigate } from "react-router";
import { ConnectionHandler } from "relay-runtime";

import { AuditProgramSelect } from "#/components/audits/AuditProgramSelect";
import { useOrganizationFrameworkOptions } from "#/components/audits/useOrganizationFrameworkOptions";
import { useCreateAudit } from "#/hooks/graph/AuditGraph";
import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { type FileDropzoneError, useFileDropzone } from "#/lib/useFileDropzone";
import { z } from "#/lib/zod";

type LocationState = {
  file?: File | null;
  auditProgramId?: string | null;
  frameworkId?: string | null;
} | null;

export default function NewAuditPage() {
  const { i18n, t } = useTranslation();
  const toast = useToast();
  const navigate = useNavigate();
  const location = useLocation();
  const organizationId = useOrganizationId();
  const locationState = location.state as LocationState;
  const [file, setFile] = useState<File | null>(
    () => locationState?.file ?? null,
  );

  const { getRootProps, getInputProps, isDragActive } = useFileDropzone({
    accept: { "application/pdf": [".pdf"] },
    maxSize: 25 * 1024 * 1024,
    onFile: setFile,
    onReject: (error: FileDropzoneError) => {
      toast.add({
        title: t("auditDetailsPage.messages.error"),
        description: t(`auditDetailsPage.report.errors.${error}`),
        type: "error",
      });
    },
  });

  usePageTitle(t("createAuditDialog.breadcrumb.newAudit"));

  const auditsBase = `/organizations/${organizationId}/governance/audits`;
  const connectionId = ConnectionHandler.getConnectionID(
    organizationId,
    "AuditsPage_audits",
  );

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
  const { control, handleSubmit, register, formState }
    = useFormWithSchema(schema, {
      defaultValues: {
        frameworkIds: locationState?.frameworkId ? [locationState.frameworkId] : [],
        name: "",
        firm: "",
        validFrom: "",
        validUntil: "",
        auditStartDate: "",
        auditEndDate: "",
        state: "NOT_STARTED",
        auditProgramId: locationState?.auditProgramId ?? "",
        auditProgramRole: "",
      },
    });
  const selectedAuditProgramId = useWatch({ control, name: "auditProgramId" });
  const createAudit = useCreateAudit(connectionId);

  const onSubmit = async (data: z.infer<typeof schema>) => {
    try {
      const response = await createAudit({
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
        file,
      });

      toast.add({
        title: t("createAuditDialog.messages.success"),
        description: file
          ? t("createAuditDialog.messages.createdWithReport")
          : t("createAuditDialog.messages.created"),
        type: "success",
      });

      const createdId = (response as { createAudit?: { auditEdge?: { node?: { id?: string } } } } | undefined)
        ?.createAudit?.auditEdge?.node?.id;
      void navigate(createdId ? `${auditsBase}/${createdId}` : auditsBase);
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

  return (
    <form
      noValidate
      className="flex flex-col gap-6"
      onSubmit={e => void handleSubmit(onSubmit)(e)}
    >
      <Link
        to={auditsBase}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className="self-start"
      >
        {t("auditsPage.title")}
      </Link>

      <div className="flex flex-wrap items-start justify-between gap-4">
        <Heading level={1} size={6} weight="medium" highContrast>
          {t("createAuditDialog.breadcrumb.newAudit")}
        </Heading>
        <Button type="submit" disabled={formState.isSubmitting}>
          {t("createAuditDialog.actions.create")}
        </Button>
      </div>

      <Card size={2} className="space-y-4">
        <Heading level={2} size={4} weight="medium" highContrast>
          {t("auditDetailsPage.frameworks.title")}
        </Heading>
        <Suspense
          fallback={(
            <Field
              label={t("createAuditDialog.fields.framework")}
              error={formState.errors.frameworkIds?.message}
              required
            >
              <SelectSkeleton className="w-full" />
            </Field>
          )}
        >
          <Controller
            control={control}
            name="frameworkIds"
            render={({ field }) => (
              <Field
                label={t("createAuditDialog.fields.framework")}
                error={formState.errors.frameworkIds?.message}
                required
              >
                <FrameworkSelect
                  organizationId={organizationId}
                  value={field.value}
                  onValueChange={field.onChange}
                />
              </Field>
            )}
          />
        </Suspense>
      </Card>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Card size={2} className="space-y-4">
          <Field label={t("createAuditDialog.fields.name")}>
            <TextField
              {...register("name")}
              placeholder={t("createAuditDialog.fields.namePlaceholder")}
            />
          </Field>

          <Suspense
            fallback={(
              <Field label={t("createAuditDialog.fields.program")}>
                <SelectSkeleton className="w-full" />
              </Field>
            )}
          >
            <ProgramSelect
              organizationId={organizationId}
              control={control}
            />
          </Suspense>

          {selectedAuditProgramId && (
            <Field label={t("createAuditDialog.fields.programRole")}>
              <TextField
                {...register("auditProgramRole")}
                placeholder={t("createAuditDialog.fields.programRolePlaceholder")}
              />
            </Field>
          )}

          <Field label={t("createAuditDialog.fields.firm")}>
            <TextField
              {...register("firm")}
              placeholder={t("createAuditDialog.fields.firmPlaceholder")}
            />
          </Field>

          <Controller
            control={control}
            name="state"
            render={({ field }) => (
              <Field label={t("createAuditDialog.fields.state")}>
                <Select
                  value={field.value}
                  onValueChange={next => field.onChange(next ?? "NOT_STARTED")}
                >
                  <SelectTrigger className="w-full">
                    {selectedValue => (
                      typeof selectedValue === "string"
                        ? t(`createAuditDialog.states.${selectedValue.toLowerCase()}`)
                        : undefined
                    )}
                  </SelectTrigger>
                  <SelectPopup>
                    <SelectList>
                      {auditStates.map(state => (
                        <SelectItem key={state} value={state}>
                          {t(`createAuditDialog.states.${state.toLowerCase()}`)}
                        </SelectItem>
                      ))}
                    </SelectList>
                  </SelectPopup>
                </Select>
              </Field>
            )}
          />

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <Controller
              control={control}
              name="validFrom"
              render={({ field }) => (
                <Field label={t("createAuditDialog.fields.validFrom")}>
                  <DateField
                    value={field.value ?? ""}
                    onValueChange={field.onChange}
                    locale={i18n.language}
                    nullable
                  />
                </Field>
              )}
            />
            <Controller
              control={control}
              name="validUntil"
              render={({ field }) => (
                <Field label={t("createAuditDialog.fields.validUntil")}>
                  <DateField
                    value={field.value ?? ""}
                    onValueChange={field.onChange}
                    locale={i18n.language}
                    nullable
                  />
                </Field>
              )}
            />
          </div>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <Controller
              control={control}
              name="auditStartDate"
              render={({ field }) => (
                <Field label={t("createAuditDialog.fields.auditStartDate")}>
                  <DateField
                    value={field.value ?? ""}
                    onValueChange={field.onChange}
                    locale={i18n.language}
                    nullable
                  />
                </Field>
              )}
            />
            <Controller
              control={control}
              name="auditEndDate"
              render={({ field }) => (
                <Field label={t("createAuditDialog.fields.auditEndDate")}>
                  <DateField
                    value={field.value ?? ""}
                    onValueChange={field.onChange}
                    locale={i18n.language}
                    nullable
                  />
                </Field>
              )}
            />
          </div>
        </Card>

        <Card size={2} className="space-y-4">
          <div className="space-y-1">
            <Heading level={2} size={4} weight="medium" highContrast>
              {t("createAuditDialog.report.title")}
            </Heading>
            <Text size={2} color="neutral">
              {t("createAuditDialog.report.uploadDescription")}
            </Text>
          </div>
          {file
            ? (
                <div className="flex items-center justify-between gap-3 rounded-3 border border-sand-6 bg-sand-2 p-3">
                  <div className="flex min-w-0 items-center gap-3">
                    <UploadSimpleIcon size={20} className="shrink-0 text-sand-11" />
                    <div className="min-w-0">
                      <Text size={2} weight="medium" className="block truncate">
                        {file.name}
                      </Text>
                      <Text size={1} color="neutral" className="block">
                        {t("createAuditDialog.fileSize", {
                          value: new Intl.NumberFormat(i18n.language, {
                            maximumFractionDigits: 2,
                          }).format(file.size / 1024 / 1024),
                        })}
                      </Text>
                    </div>
                  </div>
                  <IconButton
                    type="button"
                    size={1}
                    variant="ghost"
                    color="neutral"
                    aria-label={t("createAuditDialog.actions.remove", { name: file.name })}
                    onClick={() => setFile(null)}
                  >
                    <XIcon />
                  </IconButton>
                </div>
              )
            : (
                <div
                  {...getRootProps({
                    className: isDragActive
                      ? "flex w-full cursor-pointer flex-col items-center justify-center gap-2 rounded-3 border border-dashed border-gold-8 bg-gold-3/60 p-8 text-center transition-colors"
                      : "flex w-full cursor-pointer flex-col items-center justify-center gap-2 rounded-3 border border-dashed border-sand-6 bg-sand-2/50 p-8 text-center transition-colors hover:border-sand-8 hover:bg-sand-3/50",
                  })}
                >
                  <input {...getInputProps()} />
                  <UploadSimpleIcon size={24} className="text-sand-11" />
                  <Text size={2} color="neutral">
                    {t("auditDetailsPage.report.dropzoneDescription")}
                  </Text>
                </div>
              )}
        </Card>
      </div>
    </form>
  );
}

function ProgramSelect({
  organizationId,
  control,
}: {
  organizationId: string;
  control: Control<{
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
  }>;
}) {
  const { t } = useTranslation();
  const frameworkIds = useWatch({ control, name: "frameworkIds" });

  return (
    <Controller
      control={control}
      name="auditProgramId"
      render={({ field }) => (
        <Field label={t("createAuditDialog.fields.program")}>
          <AuditProgramSelect
            organizationId={organizationId}
            frameworkIds={frameworkIds}
            value={field.value ?? ""}
            onValueChange={field.onChange}
          />
        </Field>
      )}
    />
  );
}

function FrameworkSelect({
  id,
  required,
  "aria-invalid": ariaInvalid,
  "aria-describedby": ariaDescribedBy,
  "aria-required": ariaRequired,
  organizationId,
  value,
  onValueChange,
}: {
  "id"?: string;
  "required"?: boolean;
  "aria-invalid"?: boolean;
  "aria-describedby"?: string;
  "aria-required"?: boolean;
  "organizationId": string;
  "value": string[];
  "onValueChange": (ids: string[]) => void;
}) {
  const { t } = useTranslation();
  const { frameworks, failed, retry } = useOrganizationFrameworkOptions(
    organizationId,
    "network-only",
  );
  const selected = frameworks.filter(framework => value.includes(framework.id));
  const available = frameworks.filter(framework => !value.includes(framework.id));
  const triggerRef = useRef<HTMLButtonElement>(null);
  const badgeButtonRefs = useRef<Map<string, HTMLButtonElement>>(new Map());
  const pendingFocusRef = useRef<string | null>(null);

  useEffect(() => {
    const target = pendingFocusRef.current;
    if (!target) {
      return;
    }
    pendingFocusRef.current = null;
    if (target === "__trigger__") {
      triggerRef.current?.focus();
      return;
    }
    (badgeButtonRefs.current.get(target) ?? triggerRef.current)?.focus();
  }, [value]);

  const handleRemove = (frameworkId: string, index: number) => {
    const remaining = selected.filter(framework => framework.id !== frameworkId);
    pendingFocusRef.current = remaining.length > 0
      ? remaining[Math.min(index, remaining.length - 1)].id
      : "__trigger__";
    onValueChange(value.filter(item => item !== frameworkId));
  };

  return (
    <div className="space-y-2">
      {available.length > 0 && (
        <Select
          required={required}
          value={null}
          onValueChange={(next) => {
            if (next) {
              onValueChange([...value, next]);
            }
          }}
        >
          <SelectTrigger
            ref={triggerRef}
            id={id}
            aria-invalid={ariaInvalid}
            aria-describedby={ariaDescribedBy}
            aria-required={ariaRequired}
            className="w-full"
            placeholder={t("createAuditDialog.fields.frameworkPlaceholder")}
          />
          <SelectPopup>
            <SelectList>
              {available.map(framework => (
                <SelectItem key={framework.id} value={framework.id}>
                  {framework.name}
                </SelectItem>
              ))}
            </SelectList>
          </SelectPopup>
        </Select>
      )}
      {selected.length > 0 && (
        <div className="flex flex-wrap gap-2">
          {selected.map((framework, index) => (
            <Badge key={framework.id} color="neutral" size={2}>
              {framework.name}
              <button
                ref={(node) => {
                  if (node) {
                    badgeButtonRefs.current.set(framework.id, node);
                  } else {
                    badgeButtonRefs.current.delete(framework.id);
                  }
                }}
                type="button"
                className="inline-flex items-center justify-center rounded-1 text-sand-11 hover:text-sand-12"
                aria-label={t("createAuditDialog.actions.remove", { name: framework.name })}
                onClick={() => handleRemove(framework.id, index)}
              >
                <XIcon size={12} />
              </button>
            </Badge>
          ))}
        </div>
      )}
      {selected.length === 0 && available.length === 0 && !failed && !ariaInvalid && (
        <Text size={2} color="neutral">
          {t("createAuditDialog.validation.frameworkRequired")}
        </Text>
      )}
      {failed && (
        <Button type="button" variant="ghost" size={1} onClick={retry}>
          {t("createAuditDialog.actions.retry")}
        </Button>
      )}
    </div>
  );
}
