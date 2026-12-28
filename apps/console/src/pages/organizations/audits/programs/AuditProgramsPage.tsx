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

import { PlusIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { ButtonLink } from "@probo/ui/src/v2/Button/ButtonLink";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import {
  graphql,
  type PreloadedQuery,
  usePaginationFragment,
  usePreloadedQuery,
} from "react-relay";

import type { AuditProgramsPage_auditPrograms$key } from "#/__generated__/core/AuditProgramsPage_auditPrograms.graphql";
import type { AuditProgramsPageListQuery } from "#/__generated__/core/AuditProgramsPageListQuery.graphql";
import type { AuditProgramsPageQuery } from "#/__generated__/core/AuditProgramsPageQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";

import { AuditsTabs } from "../_components/AuditsTabs";

import { AuditProgramListItem } from "./_components/AuditProgramListItem";

const PAGE_SIZE = 20;

export const auditProgramsPageQuery = graphql`
  query AuditProgramsPageQuery($organizationId: ID!) {
    organization: node(id: $organizationId) {
      __typename
      ... on Organization {
        canListAuditPrograms: permission(action: "core:audit-program:list")
        canCreateAuditProgram: permission(action: "core:audit-program:create")
        auditsCount: audits(first: 0) {
          totalCount
        }
        ...AuditProgramsPage_auditPrograms
      }
    }
  }
`;

const auditProgramsFragment = graphql`
  fragment AuditProgramsPage_auditPrograms on Organization
  @refetchable(queryName: "AuditProgramsPageListQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    orderBy: { type: "AuditProgramOrder", defaultValue: null }
    after: { type: "CursorKey", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
  ) {
    auditPrograms(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: $orderBy
    ) @connection(key: "AuditProgramsPage_auditPrograms") @required(action: THROW) {
      __id
      totalCount
      edges {
        node {
          id
          ...AuditProgramListItem_auditProgram
        }
      }
    }
  }
`;

interface AuditProgramsPageProps {
  queryRef: PreloadedQuery<AuditProgramsPageQuery>;
}

export function AuditProgramsPage({ queryRef }: AuditProgramsPageProps) {
  const { t } = useTranslation("organizations/audits/programs");
  const organizationId = useOrganizationId();
  const newProgramPath = `/organizations/${organizationId}/governance/audits/programs/new`;
  const { organization } = usePreloadedQuery<AuditProgramsPageQuery>(
    auditProgramsPageQuery,
    queryRef,
  );
  if (organization.__typename !== "Organization" || !organization.canListAuditPrograms) {
    throw new NotFoundError("Audit programs not found");
  }

  const pagination = usePaginationFragment<
    AuditProgramsPageListQuery,
    AuditProgramsPage_auditPrograms$key
  >(auditProgramsFragment, organization);
  const { hasNext, isLoadingNext, loadNext } = pagination;
  const connectionId = pagination.data.auditPrograms.__id;
  const auditPrograms = pagination.data.auditPrograms.edges.map(edge => edge.node);
  const auditsCount = organization.auditsCount?.totalCount ?? 0;
  const programsCount = pagination.data.auditPrograms.totalCount ?? 0;

  usePageTitle(t("auditPrograms.list.title"));

  return (
    <div className="flex flex-col gap-6">
      <div className="flex items-start justify-between gap-4">
        <div className="flex min-w-0 flex-col gap-2">
          <Heading level={1} size={6} weight="medium" highContrast>
            {t("auditPrograms.list.title")}
          </Heading>
          <Text size={2} color="faint">
            {t("auditPrograms.list.description")}
          </Text>
        </div>
        {organization.canCreateAuditProgram && (
          <ButtonLink to={newProgramPath} iconStart={<PlusIcon />}>
            {t("auditPrograms.list.actions.create")}
          </ButtonLink>
        )}
      </div>
      <AuditsTabs
        activeTab="programs"
        auditsCount={auditsCount}
        programsCountNode={<Badge color="neutral">{programsCount}</Badge>}
        canListAuditPrograms
      />
      {auditPrograms.length === 0
        ? (
            <Card variant="soft" size={2}>
              <div className="flex flex-col items-center justify-center gap-2 py-12 text-center">
                <Text size={2} color="faint">
                  {t("auditPrograms.list.empty")}
                </Text>
              </div>
            </Card>
          )
        : (
            <Table variant="surface">
              <TableHeader>
                <TableRow>
                  <TableColumnHeaderCell>{t("auditPrograms.list.columns.name")}</TableColumnHeaderCell>
                  <TableColumnHeaderCell>{t("auditPrograms.list.columns.framework")}</TableColumnHeaderCell>
                  <TableColumnHeaderCell>{t("auditPrograms.list.columns.validity")}</TableColumnHeaderCell>
                  <TableColumnHeaderCell>{t("auditPrograms.list.columns.nextAudit")}</TableColumnHeaderCell>
                  <TableColumnHeaderCell>{t("auditPrograms.list.columns.audits")}</TableColumnHeaderCell>
                  <TableColumnHeaderCell />
                </TableRow>
              </TableHeader>
              <TableBody>
                {auditPrograms.map(auditProgram => (
                  <AuditProgramListItem
                    key={auditProgram.id}
                    auditProgramKey={auditProgram}
                    connectionId={connectionId}
                  />
                ))}
              </TableBody>
            </Table>
          )}
      {hasNext && (
        <Button
          variant="soft"
          color="neutral"
          disabled={isLoadingNext}
          onClick={() => loadNext(PAGE_SIZE)}
        >
          {t("auditPrograms.list.loadMore")}
        </Button>
      )}
    </div>
  );
}
