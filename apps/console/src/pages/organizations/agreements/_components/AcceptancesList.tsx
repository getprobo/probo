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

import { MagnifyingGlassIcon } from "@phosphor-icons/react";
import { Pagination } from "@probo/ui/src/v2/Pagination/Pagination";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useCallback, useRef } from "react";
import { useTranslation } from "react-i18next";
import { useRefetchableFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { AcceptancesList_documentSigningConfig$key } from "#/__generated__/core/AcceptancesList_documentSigningConfig.graphql";
import type { AcceptancesListRefetchQuery } from "#/__generated__/core/AcceptancesListRefetchQuery.graphql";
import type { CursorPaginationVariables } from "#/lib/relay/useCursorPagination";
import { useCursorPagination } from "#/lib/relay/useCursorPagination";

import { AcceptanceListItem } from "./AcceptanceListItem";
import { acceptanceColumnWidth, agreementsPage } from "./variants";

export const ACCEPTANCE_PAGE_SIZE = 25;

export const acceptancesListFragment = graphql`
  fragment AcceptancesList_documentSigningConfig on DocumentSigningConfig
  @refetchable(queryName: "AcceptancesListRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 25 }
    after: { type: "String", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    before: { type: "String", defaultValue: null }
  ) {
    acceptances(first: $first, after: $after, last: $last, before: $before)
      @connection(key: "AcceptancesList_acceptances")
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
          ...AcceptanceListItem_clickwrapAcceptance
        }
      }
    }
  }
`;

interface AcceptancesListProps {
  agreementKey: AcceptancesList_documentSigningConfig$key;
}

export function AcceptancesList({ agreementKey }: AcceptancesListProps) {
  const { t } = useTranslation("organizations/agreements");
  const [agreement, refetch] = useRefetchableFragment<
    AcceptancesListRefetchQuery,
    AcceptancesList_documentSigningConfig$key
  >(acceptancesListFragment, agreementKey);

  const pageVariablesRef = useRef<CursorPaginationVariables>({
    first: ACCEPTANCE_PAGE_SIZE,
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
    agreement.acceptances.pageInfo,
    ACCEPTANCE_PAGE_SIZE,
  );

  const edges = agreement.acceptances.edges;
  const pageInfo = agreement.acceptances.pageInfo;
  const { list, pager, empty } = agreementsPage({ pending: isPending });

  return (
    <div aria-busy={isPending} className={list()}>
      <Table size={2} variant="surface" layout="fixed">
        <TableHeader>
          <TableRow align="center">
            <TableColumnHeaderCell minWidth={acceptanceColumnWidth.email}>
              {t("acceptances.columns.email")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell minWidth={acceptanceColumnWidth.externalUserId}>
              {t("acceptances.columns.externalUserId")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell width={acceptanceColumnWidth.acceptedAt}>
              {t("acceptances.columns.acceptedAt")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell width={acceptanceColumnWidth.version}>
              {t("acceptances.columns.version")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell width={acceptanceColumnWidth.status}>
              {t("acceptances.columns.status")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell width={acceptanceColumnWidth.actions} />
          </TableRow>
        </TableHeader>
        <TableBody>
          {edges.length === 0
            ? (
                <TableRow>
                  <TableCell colSpan={6}>
                    <div className={empty()}>
                      <MagnifyingGlassIcon size={32} weight="duotone" aria-hidden />
                      <Heading level={2} size={4} weight="medium">
                        {t("acceptances.empty.title")}
                      </Heading>
                      <Text size={2} color="faint">
                        {t("acceptances.empty.description")}
                      </Text>
                    </div>
                  </TableCell>
                </TableRow>
              )
            : edges.map(({ node }) => (
                <AcceptanceListItem key={node.id} acceptanceKey={node} />
              ))}
        </TableBody>
      </Table>
      <div className={pager()}>
        <Pagination
          hasPrevious={pageInfo.hasPreviousPage}
          hasNext={pageInfo.hasNextPage}
          previousLabel={t("acceptances.actions.previous")}
          nextLabel={t("acceptances.actions.next")}
          showLabels
          disabled={isPending}
          onPrevious={goPrevious}
          onNext={goNext}
        />
      </div>
    </div>
  );
}
