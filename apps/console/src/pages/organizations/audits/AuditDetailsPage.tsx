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
  CaretLeftIcon,
  DotsThreeIcon,
  DownloadSimpleIcon,
  FilePdfIcon,
  TrashIcon,
  UploadSimpleIcon,
} from "@phosphor-icons/react";
import {
  auditStates,
  formatDatetime,
  formatError,
  type GraphQLError,
  toPeriod,
} from "@probo/helpers";
import { dateFormat, fileSize } from "@probo/i18n";
import { FrameworkLogo } from "@probo/ui";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import { Dropdown } from "@probo/ui/src/v2/Dropdown/Dropdown";
import { DropdownItem } from "@probo/ui/src/v2/Dropdown/DropdownItem";
import { DropdownPopup } from "@probo/ui/src/v2/Dropdown/DropdownPopup";
import { DropdownTrigger } from "@probo/ui/src/v2/Dropdown/DropdownTrigger";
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
import { Spinner } from "@probo/ui/src/v2/Spinner/Spinner";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { Suspense, useEffect, useRef, useState } from "react";
import { Controller, useWatch } from "react-hook-form";
import { useTranslation } from "react-i18next";
import {
  ConnectionHandler,
  type PreloadedQuery,
  usePaginationFragment,
  usePreloadedQuery,
} from "react-relay";
import { useLocation, useNavigate } from "react-router";

import type { AuditGraphFrameworks_audit$key } from "#/__generated__/core/AuditGraphFrameworks_audit.graphql";
import type { AuditGraphFrameworksPaginationQuery } from "#/__generated__/core/AuditGraphFrameworksPaginationQuery.graphql";
import type { AuditGraphNodeQuery } from "#/__generated__/core/AuditGraphNodeQuery.graphql";
import { AuditProgramSelect } from "#/components/audits/AuditProgramSelect";
import { auditFrameworkNames } from "#/components/audits/formatAuditFrameworkNames";
import { useOrganizationFrameworkOptions } from "#/components/audits/useOrganizationFrameworkOptions";
import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { useMutationWithToasts } from "#/hooks/useMutationWithToasts";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { type FileDropzoneError, useFileDropzone } from "#/lib/useFileDropzone";
import { z } from "#/lib/zod";

import {
  auditFrameworksFragment,
  auditNodeQuery,
  deleteAuditMutation,
  useDeleteAuditReport,
  useLinkAuditFramework,
  useUnlinkAuditFramework,
  useUpdateAudit,
  useUploadAuditReport,
} from "../../../hooks/graph/AuditGraph";

import { getAuditStateBadgeColor } from "./_lib/auditStateBadgeColor";

const FRAMEWORK_PAGE_SIZE = 100;

const updateAuditSchema = z.object({
  name: z.string().nullable().optional(),
  firm: z.string().nullable().optional(),
  validFrom: z.string().optional(),
  validUntil: z.string().optional(),
  auditStartDate: z.string().optional(),
  auditEndDate: z.string().optional(),
  state: z.enum(auditStates),
  auditProgramId: z.string().optional(),
  auditProgramRole: z.string().optional(),
});

type Props = {
  queryRef: PreloadedQuery<AuditGraphNodeQuery>;
};

export default function AuditDetailsPage(props: Props) {
  const audit = usePreloadedQuery<AuditGraphNodeQuery>(
    auditNodeQuery,
    props.queryRef,
  );
  const auditEntry = audit.node;
  const { i18n, t } = useTranslation();
  const organizationId = useOrganizationId();
  const navigate = useNavigate();
  const location = useLocation();
  const [deleteAuditOpen, setDeleteAuditOpen] = useState(false);
  const [deleteReportTarget, setDeleteReportTarget] = useState<{ id: string; fileName: string } | null>(null);

  const {
    data: frameworkConnection,
    loadNext,
    hasNext,
    isLoadingNext,
  } = usePaginationFragment<
    AuditGraphFrameworksPaginationQuery,
    AuditGraphFrameworks_audit$key
  >(auditFrameworksFragment, audit.node as AuditGraphFrameworks_audit$key);
  const frameworksFailedRef = useRef(false);
  const auditId = auditEntry.id;
  const previousAuditIdRef = useRef(auditId);

  useEffect(() => {
    if (previousAuditIdRef.current !== auditId) {
      previousAuditIdRef.current = auditId;
      frameworksFailedRef.current = false;
    }

    if (frameworksFailedRef.current || !hasNext || isLoadingNext) {
      return;
    }

    loadNext(FRAMEWORK_PAGE_SIZE, {
      onComplete: (error) => {
        if (error != null) {
          frameworksFailedRef.current = true;
        }
      },
    });
  }, [auditId, hasNext, isLoadingNext, loadNext]);

  const frameworks = frameworkConnection.frameworks?.edges?.flatMap((edge) => {
    const framework = edge?.node;
    return framework ? [framework] : [];
  }) ?? [];
  const frameworkLabel = auditFrameworkNames(frameworkConnection.frameworks);
  const frameworksConnectionId = frameworkConnection.frameworks?.__id ?? "";
  const linkFramework = useLinkAuditFramework(frameworksConnectionId);
  const unlinkFramework = useUnlinkAuditFramework(frameworksConnectionId);

  const [deleteAudit, isDeletingAudit] = useMutationWithToasts(deleteAuditMutation, {
    successMessage: t("auditGraph.messages.deleted"),
    errorMessage: t("auditGraph.errors.delete"),
  });

  const { control, formState, handleSubmit, register, reset }
    = useFormWithSchema(updateAuditSchema, {
      defaultValues: {
        name: auditEntry.name || null,
        firm: auditEntry.firm || null,
        validFrom: auditEntry.validity?.start?.split("T")[0] || "",
        validUntil: auditEntry.validity?.end?.split("T")[0] || "",
        auditStartDate: auditEntry.auditDates?.start?.split("T")[0] || "",
        auditEndDate: auditEntry.auditDates?.end?.split("T")[0] || "",
        state: auditEntry.state || "NOT_STARTED",
        auditProgramId: auditEntry.auditProgram?.id ?? "",
        auditProgramRole: auditEntry.auditProgramRole ?? "",
      },
    });
  const selectedAuditProgramId = useWatch({ control, name: "auditProgramId" });

  const updateAudit = useUpdateAudit();
  const [uploadAuditReport, isUploading] = useUploadAuditReport();
  const [deleteAuditReport, isDeletingReport] = useDeleteAuditReport();
  const toast = useToast();

  const auditsPath = `/organizations/${organizationId}/governance/audits`;

  const onSubmit = handleSubmit(async (formData) => {
    if (!auditEntry.id) return;

    try {
      await updateAudit({
        id: auditEntry.id,
        name: formData.name || null,
        firm: formData.firm || null,
        validity: toPeriod(
          formatDatetime(formData.validFrom),
          formatDatetime(formData.validUntil),
        ),
        auditDates: toPeriod(
          formatDatetime(formData.auditStartDate),
          formatDatetime(formData.auditEndDate),
        ),
        state: formData.state,
        auditProgramId: formState.dirtyFields.auditProgramId
          ? formData.auditProgramId || null
          : undefined,
        auditProgramRole: formData.auditProgramId && formState.dirtyFields.auditProgramRole
          ? formData.auditProgramRole || null
          : undefined,
      });
      reset({
        ...formData,
        auditProgramRole: formData.auditProgramId ? formData.auditProgramRole : "",
      });
      toast.add({
        title: t("auditDetailsPage.messages.success"),
        description: t("auditDetailsPage.messages.updated"),
        type: "success",
      });
    } catch (error) {
      toast.add({
        title: t("auditDetailsPage.messages.error"),
        description: formatError(
          t("auditDetailsPage.errors.update"),
          error as GraphQLError,
        ),
        type: "error",
      });
    }
  });

  const handleUploadFile = async (file: File) => {
    if (auditEntry.id) {
      await uploadAuditReport({
        auditId: auditEntry.id,
        file,
      });
    }
  };

  const handleDropReject = (error: FileDropzoneError) => {
    toast.add({
      title: t("auditDetailsPage.messages.error"),
      description: t(`auditDetailsPage.report.errors.${error}`),
      type: "error",
    });
  };

  const { getRootProps, getInputProps, isDragActive } = useFileDropzone({
    accept: { "application/pdf": [".pdf"] },
    maxSize: 25 * 1024 * 1024,
    disabled: isUploading,
    onFile: file => void handleUploadFile(file),
    onReject: handleDropReject,
  });

  return (
    <div className="flex flex-col gap-6">
      <Link
        to={{ pathname: auditsPath, search: location.search }}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className="self-start"
      >
        {t("auditsPage.title")}
      </Link>

      <div className="flex items-start justify-between gap-4">
        <div className="flex flex-wrap items-center gap-3">
          {frameworks.map(framework => (
            <FrameworkLogo
              key={framework.id}
              name={framework.name}
              lightLogoURL={framework.lightLogo?.downloadUrl}
              darkLogoURL={framework.darkLogo?.downloadUrl}
            />
          ))}
          <Heading level={1} size={6} weight="medium" highContrast>
            {frameworkLabel || t("auditsPage.row.unknownFramework")}
          </Heading>
          <Badge color={getAuditStateBadgeColor(auditEntry.state || "NOT_STARTED")}>
            {t(`auditDetailsPage.states.${(auditEntry.state || "NOT_STARTED").toLowerCase()}`)}
          </Badge>
        </div>
        {auditEntry.canDelete && (
          <Dropdown>
            <DropdownTrigger
              render={(
                <IconButton
                  variant="soft"
                  color="neutral"
                  aria-label={t("common.actions.moreActions")}
                >
                  <DotsThreeIcon />
                </IconButton>
              )}
            />
            <DropdownPopup align="end">
              <DropdownItem
                color="error"
                onClick={() => setDeleteAuditOpen(true)}
              >
                <TrashIcon />
                {t("auditDetailsPage.actions.delete")}
              </DropdownItem>
            </DropdownPopup>
          </Dropdown>
        )}
      </div>

      <Card size={2} className="space-y-4">
        <Heading level={2} size={4} weight="medium" highContrast>
          {t("auditDetailsPage.frameworks.title")}
        </Heading>
        {frameworks.length === 0 && (
          <Text size={2} color="neutral">
            {t("auditDetailsPage.frameworks.empty")}
          </Text>
        )}
        <ul className="space-y-2">
          {frameworks.map(framework => (
            <li
              key={framework.id}
              className="flex items-center justify-between gap-3"
            >
              <div className="flex items-center gap-3">
                <FrameworkLogo
                  name={framework.name}
                  lightLogoURL={framework.lightLogo?.downloadUrl}
                  darkLogoURL={framework.darkLogo?.downloadUrl}
                />
                <Text size={2} weight="medium">
                  {framework.name}
                </Text>
              </div>
              {auditEntry.canUnlinkFramework && (
                <Button
                  type="button"
                  variant="soft"
                  color="neutral"
                  size={1}
                  iconStart={<TrashIcon />}
                  onClick={() => {
                    if (!auditEntry.id) {
                      return;
                    }
                    void unlinkFramework(auditEntry.id, framework.id);
                  }}
                >
                  {t("auditDetailsPage.frameworks.unlink")}
                </Button>
              )}
            </li>
          ))}
        </ul>
        {auditEntry.canLinkFramework && auditEntry.id && (
          <Suspense fallback={<SelectSkeleton className="w-full" />}>
            <LinkFrameworkSelect
              organizationId={organizationId}
              linkedIds={frameworks.map(framework => framework.id)}
              onLink={frameworkId => void linkFramework(auditEntry.id!, frameworkId)}
            />
          </Suspense>
        )}
      </Card>

      <div className="grid grid-cols-1 gap-6 md:grid-cols-2">
        <Card size={2}>
          <form noValidate onSubmit={e => void onSubmit(e)} className="space-y-5">
            <Field label={t("auditDetailsPage.fields.name")}>
              <TextField
                {...register("name")}
                placeholder={t("auditDetailsPage.fields.namePlaceholder")}
                disabled={!auditEntry.canUpdate}
              />
            </Field>

            <div className="space-y-2">
              <Suspense
                fallback={(
                  <Field label={t("auditDetailsPage.fields.program")}>
                    <SelectSkeleton className="w-full" />
                  </Field>
                )}
              >
                <Controller
                  control={control}
                  name="auditProgramId"
                  render={({ field }) => (
                    <Field label={t("auditDetailsPage.fields.program")}>
                      <AuditProgramSelect
                        organizationId={organizationId}
                        frameworkIds={frameworks.map(framework => framework.id)}
                        value={field.value ?? ""}
                        onValueChange={field.onChange}
                        disabled={!auditEntry.canUpdate}
                        linkedAuditProgram={auditEntry.auditProgram
                          ? {
                              id: auditEntry.auditProgram.id,
                              name: auditEntry.auditProgram.name,
                              frameworkId: auditEntry.auditProgram.framework.id,
                              frameworkName: auditEntry.auditProgram.framework.name,
                            }
                          : null}
                      />
                    </Field>
                  )}
                />
              </Suspense>
              {auditEntry.auditProgram && (
                <Link
                  size={2}
                  color="neutral"
                  to={`/organizations/${organizationId}/governance/audits/programs/${auditEntry.auditProgram.id}`}
                >
                  {t("auditDetailsPage.fields.programOpen", {
                    name: auditEntry.auditProgram.name,
                  })}
                </Link>
              )}
            </div>

            {selectedAuditProgramId && (
              <Field label={t("auditDetailsPage.fields.programRole")}>
                <TextField
                  {...register("auditProgramRole")}
                  placeholder={t("auditDetailsPage.fields.programRolePlaceholder")}
                  disabled={!auditEntry.canUpdate}
                />
              </Field>
            )}

            <Field label={t("auditDetailsPage.fields.firm")}>
              <TextField
                {...register("firm")}
                placeholder={t("auditDetailsPage.fields.firmPlaceholder")}
                disabled={!auditEntry.canUpdate}
              />
            </Field>

            <Controller
              control={control}
              name="state"
              render={({ field }) => (
                <Field label={t("auditDetailsPage.fields.state")}>
                  <Select
                    disabled={!auditEntry.canUpdate}
                    value={field.value}
                    onValueChange={(next) => {
                      if (next) field.onChange(next);
                    }}
                  >
                    <SelectTrigger className="w-full">
                      {selectedValue =>
                        typeof selectedValue === "string"
                          ? t(`auditDetailsPage.states.${selectedValue.toLowerCase()}`)
                          : undefined}
                    </SelectTrigger>
                    <SelectPopup>
                      <SelectList>
                        {auditStates.map(state => (
                          <SelectItem key={state} value={state}>
                            {t(`auditDetailsPage.states.${state.toLowerCase()}`)}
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
                  <Field label={t("auditDetailsPage.fields.validFrom")}>
                    <DateField
                      value={field.value ?? ""}
                      onValueChange={field.onChange}
                      locale={i18n.language}
                      disabled={!auditEntry.canUpdate}
                      nullable
                    />
                  </Field>
                )}
              />

              <Controller
                control={control}
                name="validUntil"
                render={({ field }) => (
                  <Field label={t("auditDetailsPage.fields.validUntil")}>
                    <DateField
                      value={field.value ?? ""}
                      onValueChange={field.onChange}
                      locale={i18n.language}
                      disabled={!auditEntry.canUpdate}
                      nullable
                    />
                  </Field>
                )}
              />

              <Controller
                control={control}
                name="auditStartDate"
                render={({ field }) => (
                  <Field label={t("auditDetailsPage.fields.auditStartDate")}>
                    <DateField
                      value={field.value ?? ""}
                      onValueChange={field.onChange}
                      locale={i18n.language}
                      disabled={!auditEntry.canUpdate}
                      nullable
                    />
                  </Field>
                )}
              />

              <Controller
                control={control}
                name="auditEndDate"
                render={({ field }) => (
                  <Field label={t("auditDetailsPage.fields.auditEndDate")}>
                    <DateField
                      value={field.value ?? ""}
                      onValueChange={field.onChange}
                      locale={i18n.language}
                      disabled={!auditEntry.canUpdate}
                      nullable
                    />
                  </Field>
                )}
              />
            </div>

            {formState.isDirty && auditEntry.canUpdate && (
              <div className="flex justify-end">
                <Button type="submit" disabled={formState.isSubmitting}>
                  {formState.isSubmitting
                    ? t("auditDetailsPage.actions.updating")
                    : t("auditDetailsPage.actions.update")}
                </Button>
              </div>
            )}
          </form>
        </Card>

        <Card size={2} className="space-y-4">
          <Heading level={2} size={4} weight="medium" highContrast>
            {t("auditDetailsPage.report.title")}
          </Heading>

          {(auditEntry.reportFiles?.length ?? 0) > 0 && (
            <div className="space-y-3">
              {auditEntry.reportFiles?.map(reportFile => (
                <div
                  key={reportFile.id}
                  className="flex items-center justify-between gap-3 rounded-3 border border-green-6 bg-green-2 p-4"
                >
                  <div className="flex min-w-0 items-center gap-3">
                    <FilePdfIcon size={24} className="shrink-0 text-green-11" />
                    <div className="min-w-0 flex-1">
                      <Text size={2} weight="medium" className="block truncate text-green-12">
                        {reportFile.fileName}
                      </Text>
                      <div className="flex flex-wrap items-center gap-3">
                        <Text size={1} className="text-green-11">
                          {fileSize(reportFile.size, t)}
                        </Text>
                        <Text size={1} className="text-green-11">
                          {t("auditDetailsPage.report.uploaded", {
                            date: dateFormat(
                              i18n.language,
                              reportFile.createdAt,
                            ),
                          })}
                        </Text>
                      </div>
                    </div>
                  </div>
                  <Dropdown>
                    <DropdownTrigger
                      render={(
                        <IconButton
                          variant="ghost"
                          size={1}
                          aria-label={t("common.actions.moreActions")}
                        >
                          <DotsThreeIcon />
                        </IconButton>
                      )}
                    />
                    <DropdownPopup align="end">
                      <DropdownItem
                        onClick={() => {
                          if (reportFile.downloadUrl) {
                            window.open(reportFile.downloadUrl, "_blank", "noopener,noreferrer");
                          }
                        }}
                      >
                        <DownloadSimpleIcon />
                        {t("auditDetailsPage.actions.download")}
                      </DropdownItem>
                      <DropdownItem
                        color="error"
                        onClick={() => setDeleteReportTarget({ id: reportFile.id, fileName: reportFile.fileName })}
                      >
                        <TrashIcon />
                        {t("auditDetailsPage.actions.delete")}
                      </DropdownItem>
                    </DropdownPopup>
                  </Dropdown>
                </div>
              ))}
            </div>
          )}

          <div className="space-y-4">
            <Text size={2} color="neutral" className="block">
              {t("auditDetailsPage.report.uploadDescription")}
            </Text>
            <div
              {...getRootProps()}
              className={`flex cursor-pointer flex-col items-center justify-center gap-2 rounded-3 border border-dashed p-8 text-center transition-colors ${
                isDragActive
                  ? "border-gold-8 bg-gold-3"
                  : "border-sand-7 bg-sand-2 hover:border-sand-8 hover:bg-sand-3"
              }`}
            >
              <input {...getInputProps()} />
              {isUploading
                ? <Spinner size={2} />
                : <UploadSimpleIcon size={24} className="text-sand-11" />}
              <Text size={2} color="neutral">
                {t("auditDetailsPage.report.dropzoneDescription")}
              </Text>
            </div>
          </div>
        </Card>
      </div>

      <ConfirmDialog
        open={deleteAuditOpen}
        onOpenChange={setDeleteAuditOpen}
        title={t("auditDetailsPage.actions.delete")}
        description={t("auditGraph.deleteConfirmation", {
          frameworkName: frameworkLabel || t("auditsPage.row.unknownFramework"),
        })}
        cancelLabel={t("common.actions.cancel")}
        confirmLabel={t("auditDetailsPage.actions.delete")}
        confirmIcon={<TrashIcon />}
        loading={isDeletingAudit}
        onConfirm={() => {
          if (!auditEntry.id) return;
          void deleteAudit({
            variables: {
              input: {
                auditId: auditEntry.id,
              },
              connections: [
                ConnectionHandler.getConnectionID(organizationId, "AuditsPage_audits"),
              ],
            },
          }).then(() => {
            setDeleteAuditOpen(false);
            void navigate(auditsPath);
          }).catch(() => {});
        }}
      />

      <ConfirmDialog
        open={deleteReportTarget != null}
        onOpenChange={(open) => {
          if (!open) setDeleteReportTarget(null);
        }}
        title={t("auditDetailsPage.actions.delete")}
        description={t("auditDetailsPage.deleteReportConfirmation", {
          name: deleteReportTarget?.fileName ?? "",
        })}
        cancelLabel={t("common.actions.cancel")}
        confirmLabel={t("auditDetailsPage.actions.delete")}
        confirmIcon={<TrashIcon />}
        loading={isDeletingReport}
        onConfirm={() => {
          if (!auditEntry.id || !deleteReportTarget) return;
          void deleteAuditReport({ auditId: auditEntry.id, fileId: deleteReportTarget.id }).then(() => {
            setDeleteReportTarget(null);
          }).catch(() => {});
        }}
      />
    </div>
  );
}

function LinkFrameworkSelect({
  organizationId,
  linkedIds,
  onLink,
}: {
  organizationId: string;
  linkedIds: string[];
  onLink: (frameworkId: string) => void;
}) {
  const { t } = useTranslation();
  const { frameworks: organizationFrameworks, failed, retry } = useOrganizationFrameworkOptions(organizationId);
  const linked = new Set(linkedIds);
  const frameworks = organizationFrameworks.filter(framework => !linked.has(framework.id));

  if (frameworks.length === 0 && !failed) {
    return null;
  }

  return (
    <div className="space-y-2">
      {frameworks.length > 0 && (
        <Select
          value={null}
          onValueChange={(next) => {
            if (next) onLink(next);
          }}
        >
          <SelectTrigger
            className="w-full"
            placeholder={t("auditDetailsPage.frameworks.addPlaceholder")}
          />
          <SelectPopup>
            <SelectList>
              {frameworks.map(framework => (
                <SelectItem key={framework.id} value={framework.id}>
                  {framework.name}
                </SelectItem>
              ))}
            </SelectList>
          </SelectPopup>
        </Select>
      )}
      {failed && (
        <Button type="button" variant="ghost" size={1} onClick={retry}>
          {t("auditDetailsPage.frameworks.retry")}
        </Button>
      )}
    </div>
  );
}
