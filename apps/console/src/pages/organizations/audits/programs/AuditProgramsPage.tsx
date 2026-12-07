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

import { usePageTitle } from "@probo/hooks";
import {
  Button,
  IconPlusLarge,
  PageHeader,
  Table,
  Tbody,
  Td,
  Th,
  Thead,
  Tr,
} from "@probo/ui";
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
import { CreateAuditProgramDialog } from "./_components/CreateAuditProgramDialog";

const PAGE_SIZE = 20;

export const auditProgramsPageQuery = graphql`
  query AuditProgramsPageQuery($organizationId: ID!) {
    organization: node(id: $organizationId) {
      __typename
      ... on Organization {
        canListAuditPrograms: permission(action: "core:audit-program:list")
        canCreateAuditProgram: permission(action: "core:audit-program:create")
        ...AuditsTabs_organization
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
      edges {
        node {
          id
          canDelete: permission(action: "core:audit-program:delete")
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
  const hasAnyAction = auditPrograms.some(auditProgram => auditProgram.canDelete);

  usePageTitle(t("auditPrograms.list.title"));

  return (
    <div className="space-y-6">
      <PageHeader
        title={t("auditPrograms.list.title")}
        description={t("auditPrograms.list.description")}
      >
        {organization.canCreateAuditProgram && (
          <CreateAuditProgramDialog
            connectionId={connectionId}
            organizationId={organizationId}
          >
            <Button icon={IconPlusLarge}>
              {t("auditPrograms.list.actions.create")}
            </Button>
          </CreateAuditProgramDialog>
        )}
      </PageHeader>
      <AuditsTabs organizationKey={organization} />
      <Table>
        <Thead>
          <Tr>
            <Th>{t("auditPrograms.list.columns.name")}</Th>
            <Th>{t("auditPrograms.list.columns.framework")}</Th>
            <Th>{t("auditPrograms.list.columns.validity")}</Th>
            <Th>{t("auditPrograms.list.columns.status")}</Th>
            <Th>{t("auditPrograms.list.columns.nextAuditDue")}</Th>
            <Th>{t("auditPrograms.list.columns.audits")}</Th>
            {hasAnyAction && <Th></Th>}
          </Tr>
        </Thead>
        <Tbody>
          {auditPrograms.length === 0 && (
            <Tr>
              <Td colSpan={6} className="text-center text-txt-secondary">
                {t("auditPrograms.list.empty")}
              </Td>
            </Tr>
          )}
          {auditPrograms.map(auditProgram => (
            <AuditProgramListItem
              key={auditProgram.id}
              auditProgramKey={auditProgram}
              connectionId={connectionId}
              hasAnyAction={hasAnyAction}
            />
          ))}
        </Tbody>
      </Table>
      {hasNext && (
        <Button
          variant="tertiary"
          disabled={isLoadingNext}
          onClick={() => loadNext(PAGE_SIZE)}
        >
          {t("auditPrograms.list.loadMore")}
        </Button>
      )}
    </div>
  );
}
