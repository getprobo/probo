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

import { CaretLeftIcon } from "@phosphor-icons/react";
import { formatDatetime } from "@probo/helpers";
import { usePageTitle } from "@probo/hooks";
import {
  ActionDropdown,
  Button,
  Card,
  DropdownItem,
  Field,
  IconTrashCan,
  Input,
  Select,
  Table,
  Tbody,
  Th,
  Thead,
  Tr,
} from "@probo/ui";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Suspense } from "react";
import { Controller } from "react-hook-form";
import { useTranslation } from "react-i18next";
import {
  ConnectionHandler,
  graphql,
  type PreloadedQuery,
  usePaginationFragment,
  usePreloadedQuery,
} from "react-relay";
import { useLocation, useNavigate } from "react-router";

import type { AuditProgramDetailsPage_audits$key } from "#/__generated__/core/AuditProgramDetailsPage_audits.graphql";
import type { AuditProgramDetailsPageAuditsQuery } from "#/__generated__/core/AuditProgramDetailsPageAuditsQuery.graphql";
import type { AuditProgramDetailsPageQuery } from "#/__generated__/core/AuditProgramDetailsPageQuery.graphql";
import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";
import { z } from "#/lib/zod";

import { AuditProgramAuditListItem } from "./_components/AuditProgramAuditListItem";
import { AuditProgramCycleCard } from "./_components/AuditProgramCycleCard";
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
        ...AuditProgramCycleCard_auditProgram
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
  ) {
    audits(first: $first, after: $after)
      @connection(key: "AuditProgramDetailsPage_audits") @required(action: THROW) {
      totalCount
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
  const { t } = useTranslation("organizations/audits/programs");
  const organizationId = useOrganizationId();
  const navigate = useNavigate();
  const location = useLocation();
  const { auditProgram } = usePreloadedQuery<AuditProgramDetailsPageQuery>(
    auditProgramDetailsPageQuery,
    queryRef,
  );
  if (auditProgram.__typename !== "AuditProgram") {
    throw new NotFoundError("Audit program not found");
  }

  const programsPath = `/organizations/${organizationId}/governance/audits/programs`;
  const {
    data: auditsData,
    hasNext,
    isLoadingNext,
    loadNext,
  } = usePaginationFragment<
    AuditProgramDetailsPageAuditsQuery,
    AuditProgramDetailsPage_audits$key
  >(auditProgramAuditsFragment, auditProgram);
  const audits = auditsData.audits.edges.map(edge => edge.node);

  const [updateAuditProgram] = useUpdateAuditProgram();
  const deleteAuditProgram = useDeleteAuditProgram(
    auditProgram,
    ConnectionHandler.getConnectionID(organizationId, "AuditProgramsPage_auditPrograms"),
    () => void navigate(programsPath),
  );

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
    <div className="space-y-6">
      <Link
        to={{ pathname: programsPath, search: location.search }}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
      >
        {t("auditPrograms.details.back")}
      </Link>
      <div className="flex items-start justify-between">
        <div className="space-y-1">
          <div className="text-2xl">{auditProgram.name}</div>
          <div className="text-txt-secondary">
            {auditProgram.framework.name}
          </div>
        </div>
        {auditProgram.canDelete && (
          <ActionDropdown variant="secondary">
            <DropdownItem
              variant="danger"
              icon={IconTrashCan}
              onClick={deleteAuditProgram}
            >
              {t("auditPrograms.details.actions.delete")}
            </DropdownItem>
          </ActionDropdown>
        )}
      </div>

      <AuditProgramCycleCard auditProgramKey={auditProgram} />

      <form onSubmit={e => void onSubmit(e).catch(() => {})} className="space-y-6">
        <div className="grid grid-cols-1 gap-6 md:grid-cols-2">
          <Field
            label={t("auditPrograms.details.fields.name")}
            error={formState.errors.name?.message}
          >
            <Input {...register("name")} disabled={!auditProgram.canUpdate} />
          </Field>
          <Field
            label={t("auditPrograms.details.fields.framework")}
            error={formState.errors.frameworkId?.message}
          >
            <Suspense fallback={<Select variant="editor" disabled />}>
              <Controller
                control={control}
                name="frameworkId"
                render={({ field }) => (
                  <AuditProgramFrameworkSelect
                    organizationId={organizationId}
                    value={field.value}
                    onValueChange={field.onChange}
                    selectedFramework={auditProgram.framework}
                    disabled={!auditProgram.canUpdate}
                  />
                )}
              />
            </Suspense>
          </Field>
          <Field label={t("auditPrograms.details.fields.validFrom")}>
            <Input {...register("validFrom")} type="date" disabled={!auditProgram.canUpdate} />
          </Field>
          <Field label={t("auditPrograms.details.fields.validUntil")}>
            <Input {...register("validUntil")} type="date" disabled={!auditProgram.canUpdate} />
          </Field>
        </div>
        <div className="flex justify-end">
          {formState.isDirty && auditProgram.canUpdate && (
            <Button type="submit" disabled={formState.isSubmitting}>
              {formState.isSubmitting
                ? t("auditPrograms.details.actions.updating")
                : t("auditPrograms.details.actions.update")}
            </Button>
          )}
        </div>
      </form>

      <Card padded className="space-y-4">
        <h3 className="text-lg font-medium">
          {t("auditPrograms.details.audits.title")}
          {" "}
          <span className="text-txt-tertiary">{auditsData.audits.totalCount}</span>
        </h3>
        {audits.length === 0
          ? (
              <p className="text-txt-secondary">
                {t("auditPrograms.details.audits.empty")}
              </p>
            )
          : (
              <Table>
                <Thead>
                  <Tr>
                    <Th>{t("auditPrograms.details.audits.columns.name")}</Th>
                    <Th>{t("auditPrograms.details.audits.columns.role")}</Th>
                    <Th>{t("auditPrograms.details.audits.columns.state")}</Th>
                    <Th>{t("auditPrograms.details.audits.columns.auditPeriod")}</Th>
                    <Th>{t("auditPrograms.details.audits.columns.validity")}</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {audits.map(audit => (
                    <AuditProgramAuditListItem key={audit.id} auditKey={audit} />
                  ))}
                </Tbody>
              </Table>
            )}
        {hasNext && (
          <Button
            variant="tertiary"
            disabled={isLoadingNext}
            onClick={() => loadNext(AUDITS_PAGE_SIZE)}
          >
            {t("auditPrograms.details.audits.loadMore")}
          </Button>
        )}
      </Card>
    </div>
  );
}
