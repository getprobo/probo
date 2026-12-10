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
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Pagination } from "@probo/ui/src/v2/Pagination/Pagination";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import type { ReactNode } from "react";
import { useCallback, useRef } from "react";
import { useTranslation } from "react-i18next";
import { useRefetchableFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { AgreementList_organization$key } from "#/__generated__/core/AgreementList_organization.graphql";
import type { AgreementListRefetchQuery } from "#/__generated__/core/AgreementListRefetchQuery.graphql";
import type { CursorPaginationVariables } from "#/lib/relay/useCursorPagination";
import { useCursorPagination } from "#/lib/relay/useCursorPagination";

import { AgreementListItem } from "./AgreementListItem";
import { AgreementsEmpty } from "./AgreementsEmpty";
import { agreementColumnWidth, agreementsPage } from "./variants";

export const AGREEMENT_PAGE_SIZE = 25;

export const agreementListFragment = graphql`
  fragment AgreementList_organization on Organization
  @refetchable(queryName: "AgreementListRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 25 }
    after: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
  ) {
    canCreateDocumentSigningConfig: permission(action: "core:document-signing-config:create")
    documentSigningConfigs(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: { field: CREATED_AT, direction: DESC }
    ) @required(action: THROW) {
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
          ...AgreementListItem_documentSigningConfig
        }
      }
    }
  }
`;

interface AgreementListProps {
  organizationKey: AgreementList_organization$key;
  create: ReactNode;
}

export function AgreementList({ organizationKey, create }: AgreementListProps) {
  const { t } = useTranslation("organizations/agreements");
  const [organization, refetch] = useRefetchableFragment<
    AgreementListRefetchQuery,
    AgreementList_organization$key
  >(agreementListFragment, organizationKey);

  const pageVariablesRef = useRef<CursorPaginationVariables>({
    first: AGREEMENT_PAGE_SIZE,
    after: null,
    last: null,
    before: null,
  });

  const refetchPage = useCallback((variables: CursorPaginationVariables) => {
    pageVariablesRef.current = variables;
    refetch(variables, { fetchPolicy: "store-or-network" });
  }, [refetch]);

  const { isPending, goPrevious, goNext } = useCursorPagination(
    refetchPage,
    organization.documentSigningConfigs.pageInfo,
    AGREEMENT_PAGE_SIZE,
  );

  const edges = organization.documentSigningConfigs.edges;
  const pageInfo = organization.documentSigningConfigs.pageInfo;
  const canCreate = organization.canCreateDocumentSigningConfig ?? false;
  const { list, pager, nameCell } = agreementsPage({ pending: isPending });

  return (
    <div aria-busy={isPending} className={list()}>
      <Table size={2} variant="surface" layout="fixed">
        <TableHeader>
          <TableRow align="center">
            <TableColumnHeaderCell className={nameCell()} minWidth={agreementColumnWidth.name}>
              {t("list.columns.name")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell minWidth={agreementColumnWidth.document}>
              {t("list.columns.document")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell width={agreementColumnWidth.state}>
              {t("list.columns.state")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell width={agreementColumnWidth.mode}>
              {t("list.columns.mode")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell width={agreementColumnWidth.acceptances}>
              {t("list.columns.acceptances")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell width={agreementColumnWidth.updated}>
              {t("list.columns.updated")}
            </TableColumnHeaderCell>
          </TableRow>
        </TableHeader>
        <TableBody>
          {edges.length === 0
            ? (
                <AgreementsEmpty
                  canCreate={canCreate}
                  create={create ?? (
                    <Button variant="solid" iconStart={<PlusIcon />} disabled>
                      {t("list.actions.new")}
                    </Button>
                  )}
                />
              )
            : edges.map(({ node }) => (
                <AgreementListItem key={node.id} agreementKey={node} />
              ))}
        </TableBody>
      </Table>
      <div className={pager()}>
        <Pagination
          hasPrevious={pageInfo.hasPreviousPage}
          hasNext={pageInfo.hasNextPage}
          previousLabel={t("list.actions.previous")}
          nextLabel={t("list.actions.next")}
          showLabels
          disabled={isPending}
          onPrevious={goPrevious}
          onNext={goNext}
        />
      </div>
    </div>
  );
}
