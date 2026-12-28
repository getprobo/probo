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

import { PlusIcon, UploadSimpleIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { ButtonLink } from "@probo/ui/src/v2/Button/ButtonLink";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { Suspense, useCallback, useEffect, useRef, useState, useTransition } from "react";
import { useDropzone } from "react-dropzone";
import { useTranslation } from "react-i18next";
import {
  graphql,
  type PreloadedQuery,
  usePaginationFragment,
  usePreloadedQuery,
} from "react-relay";
import { useNavigate, useSearchParams } from "react-router";

import type { AuditGraphListQuery } from "#/__generated__/core/AuditGraphListQuery.graphql";
import type {
  AuditsPageFragment$key,
} from "#/__generated__/core/AuditsPageFragment.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { auditsQuery } from "../../../hooks/graph/AuditGraph";

import { AuditListItem } from "./_components/AuditListItem";
import { AuditProgramFilterSelect } from "./_components/AuditProgramFilterSelect";
import { AuditProgramsCountBadge } from "./_components/AuditProgramsCountBadge";
import { AuditsTabs } from "./_components/AuditsTabs";

const PAGE_SIZE = 10;

const paginatedAuditsFragment = graphql`
  fragment AuditsPageFragment on Organization
  @refetchable(queryName: "AuditsListQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 10 }
    orderBy: { type: "AuditOrder", defaultValue: null }
    filter: { type: "AuditFilter", defaultValue: null }
    after: { type: "CursorKey", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
  ) {
    audits(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: $orderBy
      filter: $filter
    ) @connection(key: "AuditsPage_audits") @required(action: THROW) {
      __id
      edges {
        node {
          id
          canUpdate: permission(action: "core:audit:update")
          canDelete: permission(action: "core:audit:delete")
          ...AuditListItem_audit
        }
      }
    }
  }
`;

type Props = {
  queryRef: PreloadedQuery<AuditGraphListQuery>;
};

export default function AuditsPage(props: Props) {
  const { t } = useTranslation();
  const toast = useToast();
  const navigate = useNavigate();
  const organizationId = useOrganizationId();
  const newAuditPath = `/organizations/${organizationId}/governance/audits/new`;

  const data = usePreloadedQuery<AuditGraphListQuery>(auditsQuery, props.queryRef);
  // eslint-disable-next-line relay/generated-typescript-types
  const pagination = usePaginationFragment(
    paginatedAuditsFragment,
    data.node as AuditsPageFragment$key,
  );
  const { hasNext, isLoadingNext, loadNext, refetch } = pagination;
  const audits = pagination.data.audits?.edges?.map(edge => edge.node) ?? [];
  const connectionId = pagination.data.audits.__id;

  const [searchParams, setSearchParams] = useSearchParams();
  const auditProgramId = searchParams.get("auditProgramId") || null;
  const [isPending, startTransition] = useTransition();
  const isInitialRender = useRef(true);

  const setAuditProgramId = useCallback(
    (value: string | null) => {
      setSearchParams(
        (prev) => {
          const next = new URLSearchParams(prev);
          if (value) {
            next.set("auditProgramId", value);
          } else {
            next.delete("auditProgramId");
          }
          return next;
        },
        { replace: true },
      );
    },
    [setSearchParams],
  );

  useEffect(() => {
    if (isInitialRender.current) {
      isInitialRender.current = false;
      if (!auditProgramId) return;
    }

    startTransition(() => {
      refetch(
        {
          filter: auditProgramId ? { auditProgramId } : null,
        },
        { fetchPolicy: "network-only" },
      );
    });
  }, [auditProgramId, refetch]);

  usePageTitle(t("auditsPage.title"));

  const hasAnyAction = audits.some(
    audit => audit.canDelete || audit.canUpdate,
  );

  const canCreateAudit = data.node.canCreateAudit;
  const canListAuditPrograms = data.node.canListAuditPrograms ?? false;
  const auditsCount = data.node.allAudits?.totalCount ?? 0;
  const [isDragging, setIsDragging] = useState(false);
  const dragCounterRef = useRef(0);

  const onDrop = useCallback(
    (acceptedFiles: File[], fileRejections: { file: File }[]) => {
      setIsDragging(false);
      dragCounterRef.current = 0;
      if (fileRejections.length > 0) {
        toast.add({
          title: t("auditsPage.errors.unsupportedFileType.title"),
          description: t("auditsPage.errors.unsupportedFileType.description"),
          type: "error",
        });
        return;
      }
      if (!canCreateAudit || acceptedFiles.length === 0) return;
      void navigate(newAuditPath, { state: { file: acceptedFiles[0] } });
    },
    [canCreateAudit, navigate, newAuditPath, toast, t],
  );

  useEffect(() => {
    if (!canCreateAudit) return;

    const handleDragEnter = (e: DragEvent) => {
      e.preventDefault();
      dragCounterRef.current++;
      if (e.dataTransfer?.types.includes("Files")) {
        setIsDragging(true);
      }
    };

    const handleDragLeave = (e: DragEvent) => {
      e.preventDefault();
      dragCounterRef.current = Math.max(0, dragCounterRef.current - 1);
      if (dragCounterRef.current <= 0) {
        setIsDragging(false);
      }
    };

    const handleDragOver = (e: DragEvent) => {
      e.preventDefault();
    };

    const handleDrop = () => {
      setIsDragging(false);
      dragCounterRef.current = 0;
    };

    window.addEventListener("dragenter", handleDragEnter);
    window.addEventListener("dragleave", handleDragLeave);
    window.addEventListener("dragover", handleDragOver);
    window.addEventListener("drop", handleDrop);

    return () => {
      window.removeEventListener("dragenter", handleDragEnter);
      window.removeEventListener("dragleave", handleDragLeave);
      window.removeEventListener("dragover", handleDragOver);
      window.removeEventListener("drop", handleDrop);
    };
  }, [canCreateAudit]);

  const { getRootProps, getInputProps } = useDropzone({
    noClick: true,
    noKeyboard: true,
    accept: { "application/pdf": [".pdf"] },
    multiple: false,
    onDrop,
    disabled: !canCreateAudit,
  });

  return (
    <div className="flex flex-col gap-6">
      {isDragging && canCreateAudit && (
        <div
          {...getRootProps()}
          className="pointer-events-auto fixed inset-0 top-12 z-4 flex flex-col items-center justify-center border-2 border-dashed border-gold-8 bg-gold-3/60"
        >
          <input {...getInputProps()} />
          <UploadSimpleIcon size={32} className="mb-2 text-gold-11" />
          <Text size={3} weight="medium" className="text-gold-11">
            {t("auditsPage.dropzoneOverlay")}
          </Text>
        </div>
      )}
      <div className="flex items-start justify-between gap-4">
        <div className="flex min-w-0 flex-col gap-2">
          <Heading level={1} size={6} weight="medium" highContrast>
            {t("auditsPage.title")}
          </Heading>
          <Text size={2} color="faint">
            {t("auditsPage.description")}
          </Text>
        </div>
        <div className="flex items-center gap-2">
          {canCreateAudit && (
            <ButtonLink to={newAuditPath} iconStart={<PlusIcon />}>
              {t("auditsPage.actions.addAudit")}
            </ButtonLink>
          )}
        </div>
      </div>
      <AuditsTabs
        activeTab="audits"
        auditsCount={auditsCount}
        canListAuditPrograms={canListAuditPrograms}
        programsCountNode={canListAuditPrograms
          ? (
              <Suspense fallback={null}>
                <AuditProgramsCountBadge />
              </Suspense>
            )
          : undefined}
      />
      <div className="flex flex-col gap-4">
        {canListAuditPrograms && (
          <div className="flex flex-wrap items-center justify-end gap-2">
            <div className="w-64 shrink-0">
              <AuditProgramFilterSelect
                organizationId={organizationId}
                value={auditProgramId}
                onChange={setAuditProgramId}
              />
            </div>
          </div>
        )}
        <div
          aria-busy={isPending}
          className={`transition-opacity ${isPending ? "opacity-60" : ""}`}
        >
          {audits.length === 0
            ? (
                <Card variant="soft" size={2}>
                  <div className="flex flex-col items-center justify-center gap-2 py-12 text-center">
                    <Text size={2} color="faint">
                      {auditProgramId ? t("auditsPage.emptyFiltered") : t("auditsPage.empty")}
                    </Text>
                  </div>
                </Card>
              )
            : (
                <Table variant="surface">
                  <TableHeader>
                    <TableRow>
                      <TableColumnHeaderCell>{t("auditsPage.columns.name")}</TableColumnHeaderCell>
                      <TableColumnHeaderCell>{t("auditsPage.columns.framework")}</TableColumnHeaderCell>
                      <TableColumnHeaderCell>{t("auditsPage.columns.program")}</TableColumnHeaderCell>
                      <TableColumnHeaderCell>{t("auditsPage.columns.state")}</TableColumnHeaderCell>
                      <TableColumnHeaderCell>{t("auditsPage.columns.auditPeriod")}</TableColumnHeaderCell>
                      <TableColumnHeaderCell>{t("auditsPage.columns.validityPeriod")}</TableColumnHeaderCell>
                      <TableColumnHeaderCell>{t("auditsPage.columns.report")}</TableColumnHeaderCell>
                      {hasAnyAction && <TableColumnHeaderCell />}
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {audits.map(entry => (
                      <AuditListItem
                        key={entry.id}
                        auditKey={entry}
                        connectionId={connectionId}
                        hasAnyAction={hasAnyAction}
                      />
                    ))}
                  </TableBody>
                </Table>
              )}
        </div>
      </div>
      {hasNext && (
        <Button
          variant="soft"
          color="neutral"
          disabled={isLoadingNext}
          onClick={() => loadNext(PAGE_SIZE)}
        >
          {t("common.actions.loadMore")}
        </Button>
      )}
    </div>
  );
}
