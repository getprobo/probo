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

import { CaretLeftIcon, DotsThreeIcon, PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { formatDatetime } from "@probo/helpers";
import { usePageTitle } from "@probo/hooks";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { ButtonLink } from "@probo/ui/src/v2/Button/ButtonLink";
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
import { Pagination } from "@probo/ui/src/v2/Pagination/Pagination";
import { SelectSkeleton } from "@probo/ui/src/v2/Select/SelectSkeleton";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { Suspense, useCallback, useState } from "react";
import { Controller } from "react-hook-form";
import { useTranslation } from "react-i18next";
import {
  ConnectionHandler,
  graphql,
  type PreloadedQuery,
  usePreloadedQuery,
  useRefetchableFragment,
} from "react-relay";
import { useLocation, useNavigate } from "react-router";

import type { AuditProgramDetailsPage_audits$key } from "#/__generated__/core/AuditProgramDetailsPage_audits.graphql";
import type { AuditProgramDetailsPageAuditsQuery } from "#/__generated__/core/AuditProgramDetailsPageAuditsQuery.graphql";
import type { AuditProgramDetailsPageQuery } from "#/__generated__/core/AuditProgramDetailsPageQuery.graphql";
import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";
import {
  type CursorPaginationVariables,
  useCursorPagination,
} from "#/lib/relay/useCursorPagination";
import { z } from "#/lib/zod";

import { AddAuditProgramToCalendarButton } from "./_components/AddAuditProgramToCalendarButton";
import { AuditProgramAuditListItem } from "./_components/AuditProgramAuditListItem";
import { AuditProgramFrameworkSelect } from "./_components/AuditProgramFrameworkSelect";
import {
  useDeleteAuditProgram,
  useUpdateAuditProgram,
} from "./_lib/auditProgramMutations";

const AUDITS_PAGE_SIZE = 20;

export const auditProgramDetailsPageQuery = graphql`
  query AuditProgramDetailsPageQuery($auditProgramId: ID!) {
    auditProgram: node(id: $auditProgramId) {
      __typename
      ... on AuditProgram {
        id
        name
        framework @required(action: THROW) {
          id
          name
        }
        validity {
          start
          end
        }
        canUpdate: permission(action: "core:audit-program:update")
        canDelete: permission(action: "core:audit-program:delete")
        canCreateAudit: permission(action: "core:audit:create")
        ...AuditProgramDetailsPage_audits
      }
    }
  }
`;

const auditProgramAuditsFragment = graphql`
  fragment AuditProgramDetailsPage_audits on AuditProgram
  @refetchable(queryName: "AuditProgramDetailsPageAuditsQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    after: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
  ) {
    audits(first: $first, after: $after, last: $last, before: $before)
      @required(action: THROW) {
      totalCount
      pageInfo {
        hasNextPage
        hasPreviousPage
        startCursor
        endCursor
      }
      edges {
        node {
          id
          ...AuditProgramAuditListItem_audit
        }
      }
    }
  }
`;

const updateAuditProgramSchema = z.object({
  name: z.string().trim().min(1),
  frameworkId: z.string().min(1),
  validFrom: z.string().optional(),
  validUntil: z.string().optional(),
});

interface AuditProgramDetailsPageProps {
  queryRef: PreloadedQuery<AuditProgramDetailsPageQuery>;
}

export function AuditProgramDetailsPage({ queryRef }: AuditProgramDetailsPageProps) {
  const { i18n, t } = useTranslation("organizations/audits/programs");
  const organizationId = useOrganizationId();
  const navigate = useNavigate();
  const location = useLocation();
  const [deleteOpen, setDeleteOpen] = useState(false);
  const { auditProgram } = usePreloadedQuery<AuditProgramDetailsPageQuery>(
    auditProgramDetailsPageQuery,
    queryRef,
  );
  if (auditProgram.__typename !== "AuditProgram") {
    throw new NotFoundError("Audit program not found");
  }

  const programsPath = `/organizations/${organizationId}/governance/audits/programs`;
  const [auditsData, refetchAudits] = useRefetchableFragment<
    AuditProgramDetailsPageAuditsQuery,
    AuditProgramDetailsPage_audits$key
  >(auditProgramAuditsFragment, auditProgram);
  const audits = auditsData.audits.edges.map(edge => edge.node);
  const pageInfo = auditsData.audits.pageInfo;

  const refetchAuditsPage = useCallback(
    (variables: CursorPaginationVariables) => {
      refetchAudits(variables, { fetchPolicy: "store-or-network" });
    },
    [refetchAudits],
  );

  const { isPending: isPagePending, goPrevious, goNext } = useCursorPagination(
    refetchAuditsPage,
    pageInfo,
    AUDITS_PAGE_SIZE,
  );

  const [updateAuditProgram] = useUpdateAuditProgram();
  const [deleteAuditProgram, isDeleting] = useDeleteAuditProgram();

  const { control, formState, handleSubmit, register, reset }
    = useFormWithSchema(updateAuditProgramSchema, {
      defaultValues: {
        name: auditProgram.name,
        frameworkId: auditProgram.framework.id,
        validFrom: auditProgram.validity?.start?.split("T")[0] ?? "",
        validUntil: auditProgram.validity?.end?.split("T")[0] ?? "",
      },
    });

  usePageTitle(auditProgram.name);

  const onSubmit = handleSubmit(async (formData) => {
    await updateAuditProgram({
      variables: {
        input: {
          id: auditProgram.id,
          name: formData.name,
          frameworkId: formData.frameworkId,
          validity: {
            start: formatDatetime(formData.validFrom) ?? null,
            end: formatDatetime(formData.validUntil) ?? null,
          },
        },
      },
    });
    reset(formData);
  });

  return (
    <div className="flex flex-col gap-6">
      <Link
        to={{ pathname: programsPath, search: location.search }}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className="self-start"
      >
        {t("auditPrograms.details.back")}
      </Link>
      <div className="flex items-start justify-between gap-4">
        <div className="flex min-w-0 flex-col gap-2">
          <Heading level={1} size={6} weight="medium" highContrast>
            {auditProgram.name}
          </Heading>
          <Text size={2} color="faint">
            {auditProgram.framework.name}
          </Text>
        </div>
        <div className="flex items-center gap-2">
          <AddAuditProgramToCalendarButton auditProgramId={auditProgram.id} />
          {auditProgram.canDelete && (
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
                  iconStart={<TrashIcon />}
                  onClick={() => setDeleteOpen(true)}
                >
                  {t("auditPrograms.details.actions.delete")}
                </DropdownItem>
              </DropdownPopup>
            </Dropdown>
          )}
        </div>
      </div>

      <Card size={2}>
        <form noValidate onSubmit={e => void onSubmit(e).catch(() => {})} className="space-y-6">
          <div className="grid grid-cols-1 gap-6 md:grid-cols-2">
            <Field
              label={t("auditPrograms.details.fields.name")}
              error={formState.errors.name?.message}
            >
              <TextField {...register("name")} disabled={!auditProgram.canUpdate} />
            </Field>
            <Suspense
              fallback={(
                <Field
                  label={t("auditPrograms.details.fields.framework")}
                  error={formState.errors.frameworkId?.message}
                >
                  <SelectSkeleton className="w-full" />
                </Field>
              )}
            >
              <Controller
                control={control}
                name="frameworkId"
                render={({ field }) => (
                  <Field
                    label={t("auditPrograms.details.fields.framework")}
                    error={formState.errors.frameworkId?.message}
                  >
                    <AuditProgramFrameworkSelect
                      organizationId={organizationId}
                      value={field.value}
                      onValueChange={field.onChange}
                      selectedFramework={auditProgram.framework}
                      disabled={!auditProgram.canUpdate}
                    />
                  </Field>
                )}
              />
            </Suspense>
            <Controller
              control={control}
              name="validFrom"
              render={({ field }) => (
                <Field label={t("auditPrograms.details.fields.validFrom")}>
                  <DateField
                    value={field.value ?? ""}
                    onValueChange={field.onChange}
                    locale={i18n.language}
                    disabled={!auditProgram.canUpdate}
                    nullable
                  />
                </Field>
              )}
            />
            <Controller
              control={control}
              name="validUntil"
              render={({ field }) => (
                <Field label={t("auditPrograms.details.fields.validUntil")}>
                  <DateField
                    value={field.value ?? ""}
                    onValueChange={field.onChange}
                    locale={i18n.language}
                    disabled={!auditProgram.canUpdate}
                    nullable
                  />
                </Field>
              )}
            />
          </div>
          {formState.isDirty && auditProgram.canUpdate && (
            <div className="flex justify-end">
              <Button type="submit" disabled={formState.isSubmitting}>
                {formState.isSubmitting
                  ? t("auditPrograms.details.actions.updating")
                  : t("auditPrograms.details.actions.update")}
              </Button>
            </div>
          )}
        </form>
      </Card>

      <Card size={2} className="space-y-4">
        <div className="flex items-center justify-between gap-4">
          <div className="flex items-center gap-2">
            <Heading level={2} size={4} weight="medium" highContrast>
              {t("auditPrograms.details.audits.title")}
            </Heading>
            <Badge color="neutral">{auditsData.audits.totalCount}</Badge>
          </div>
          {auditProgram.canCreateAudit && (
            <ButtonLink
              to={`/organizations/${organizationId}/governance/audits/new`}
              state={{
                auditProgramId: auditProgram.id,
                frameworkId: auditProgram.framework.id,
              }}
              iconStart={<PlusIcon />}
            >
              {t("auditPrograms.details.audits.actions.add")}
            </ButtonLink>
          )}
        </div>
        {audits.length === 0
          ? (
              <Text size={2} color="neutral">
                {t("auditPrograms.details.audits.empty")}
              </Text>
            )
          : (
              <Table variant="surface">
                <TableHeader>
                  <TableRow>
                    <TableColumnHeaderCell>{t("auditPrograms.details.audits.columns.name")}</TableColumnHeaderCell>
                    <TableColumnHeaderCell>{t("auditPrograms.details.audits.columns.role")}</TableColumnHeaderCell>
                    <TableColumnHeaderCell>{t("auditPrograms.details.audits.columns.state")}</TableColumnHeaderCell>
                    <TableColumnHeaderCell>{t("auditPrograms.details.audits.columns.auditPeriod")}</TableColumnHeaderCell>
                    <TableColumnHeaderCell>{t("auditPrograms.details.audits.columns.validity")}</TableColumnHeaderCell>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {audits.map(audit => (
                    <AuditProgramAuditListItem key={audit.id} auditKey={audit} />
                  ))}
                </TableBody>
              </Table>
            )}
        {(pageInfo.hasPreviousPage || pageInfo.hasNextPage) && (
          <div className="flex justify-end">
            <Pagination
              hasPrevious={pageInfo.hasPreviousPage}
              hasNext={pageInfo.hasNextPage}
              showLabels
              disabled={isPagePending}
              onPrevious={goPrevious}
              onNext={goNext}
            />
          </div>
        )}
      </Card>

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title={t("auditPrograms.details.actions.delete")}
        description={t("auditPrograms.deleteConfirmation", { name: auditProgram.name })}
        cancelLabel={t("common.actions.cancel")}
        confirmLabel={t("auditPrograms.details.actions.delete")}
        confirmIcon={<TrashIcon />}
        loading={isDeleting}
        onConfirm={() => {
          void deleteAuditProgram({
            variables: {
              input: { auditProgramId: auditProgram.id },
              connections: [
                ConnectionHandler.getConnectionID(organizationId, "AuditProgramsPage_auditPrograms"),
              ],
            },
          }).then(() => {
            setDeleteOpen(false);
            void navigate(programsPath);
          }).catch(() => {});
        }}
      />
    </div>
  );
}
