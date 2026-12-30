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

import { ChartScatterIcon, PlusIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import {
  graphql,
  type PreloadedQuery,
  usePaginationFragment,
  usePreloadedQuery,
} from "react-relay";

import type { RiskAnalysesPageFragment$key } from "#/__generated__/core/RiskAnalysesPageFragment.graphql";
import type { RiskAnalysesPageQuery } from "#/__generated__/core/RiskAnalysesPageQuery.graphql";
import type { RiskAnalysesPageRefetchQuery } from "#/__generated__/core/RiskAnalysesPageRefetchQuery.graphql";
import { TableEmptyRow } from "#/components/table/TableEmptyRow";
import { useTableSort } from "#/components/table/useTableSort";

import { riskColumnWidth, risksPage } from "../variants";

import { CreateRiskAnalysisDialog } from "./_components/CreateRiskAnalysisDialog";
import { RiskAnalysisListItem } from "./_components/RiskAnalysisListItem";

export const riskAnalysesPageQuery = graphql`
  query RiskAnalysesPageQuery($organizationId: ID!) {
    organization: node(id: $organizationId) {
      id
      ...RiskAnalysesPageFragment
    }
  }
`;

const riskAnalysesFragment = graphql`
  fragment RiskAnalysesPageFragment on Organization
  @refetchable(queryName: "RiskAnalysesPageRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    order: {
      type: "RiskAnalysisOrder"
      defaultValue: { direction: DESC, field: CREATED_AT }
    }
    after: { type: "CursorKey", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
  ) {
    canCreateRiskAnalysis: permission(
      action: "risk-management:risk-analysis:create"
    )
    riskAnalyses(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: $order
    )
      @connection(
        key: "RiskAnalysesPage_riskAnalyses"
        filters: []
      ) @required(action: THROW) {
      __id
      edges {
        node {
          id
          ...RiskAnalysisListItem_riskAnalysis
        }
      }
    }
  }
`;

const PAGE_SIZE = 50;

interface RiskAnalysesPageProps {
  queryRef: PreloadedQuery<RiskAnalysesPageQuery>;
}

export function RiskAnalysesPage({ queryRef }: RiskAnalysesPageProps) {
  const { t } = useTranslation();
  const [createOpen, setCreateOpen] = useState(false);
  const data = usePreloadedQuery<RiskAnalysesPageQuery>(riskAnalysesPageQuery, queryRef);
  const { data: organization, hasNext, isLoadingNext, loadNext, refetch } = usePaginationFragment<
    RiskAnalysesPageRefetchQuery,
    RiskAnalysesPageFragment$key
  >(riskAnalysesFragment, data.organization);
  // Matches the order the connection is first fetched with.
  const { sortProps, isPending } = useTableSort<"NAME" | "CREATED_AT">(
    { field: "CREATED_AT", direction: "DESC" },
    (order) => {
      refetch({ order }, { fetchPolicy: "network-only" });
    },
  );

  usePageTitle(t("riskAnalysesPage.title"));

  const riskAnalyses = organization.riskAnalyses.edges.map(edge => edge.node);
  const connectionId = organization.riskAnalyses.__id;
  const canCreate = organization.canCreateRiskAnalysis;
  const { root, header, intro, description, actions, list, nameCell, loadMore } = risksPage({ pending: isPending });

  const createButton = canCreate && (
    <Button variant="solid" iconStart={<PlusIcon />} onClick={() => setCreateOpen(true)}>
      {t("riskAnalysesPage.actions.create")}
    </Button>
  );

  return (
    <div className={root()}>
      <div className={header()}>
        <div className={intro()}>
          <Heading level={1} size={6} weight="medium" highContrast>{t("riskAnalysesPage.title")}</Heading>
          <Text size={2} className={description()}>{t("riskAnalysesPage.description")}</Text>
        </div>
        <div className={actions()}>{riskAnalyses.length > 0 && createButton}</div>
      </div>

      <div className={list()} aria-busy={isPending}>
        <Table size={2} variant="surface" layout="fixed">
          <TableHeader>
            <TableRow align="center">
              <TableColumnHeaderCell className={nameCell()} minWidth="16rem" {...sortProps("NAME")}>
                {t("riskAnalysesPage.columns.name")}
              </TableColumnHeaderCell>
              <TableColumnHeaderCell minWidth="16rem">
                {t("riskAnalysesPage.columns.description")}
              </TableColumnHeaderCell>
              <TableColumnHeaderCell width="10.5rem">{t("riskAnalysesPage.columns.period")}</TableColumnHeaderCell>
              <TableColumnHeaderCell width="6rem">{t("riskAnalysesPage.columns.matrixSize")}</TableColumnHeaderCell>
              <TableColumnHeaderCell width="11rem" {...sortProps("CREATED_AT")}>
                {t("riskAnalysesPage.columns.created")}
              </TableColumnHeaderCell>
              <TableColumnHeaderCell width={riskColumnWidth.actions} aria-label={t("common.actions.moreActions")} />
            </TableRow>
          </TableHeader>
          <TableBody>
            {riskAnalyses.length === 0
              ? (
                  <TableEmptyRow
                    colSpan={6}
                    icon={<ChartScatterIcon weight="duotone" />}
                    title={t("riskAnalysesPage.empty.title")}
                    description={t("riskAnalysesPage.empty.description")}
                  >
                    {createButton}
                  </TableEmptyRow>
                )
              : riskAnalyses.map(riskAnalysis => (
                  <RiskAnalysisListItem
                    key={riskAnalysis.id}
                    riskAnalysisKey={riskAnalysis}
                    connectionId={connectionId}
                  />
                ))}
          </TableBody>
        </Table>
        {hasNext && (
          <Button
            variant="ghost"
            color="neutral"
            className={loadMore()}
            loading={isLoadingNext}
            onClick={() => loadNext(PAGE_SIZE)}
          >
            {t("common.actions.loadMore")}
          </Button>
        )}
      </div>

      {canCreate && (
        <CreateRiskAnalysisDialog open={createOpen} onOpenChange={setCreateOpen} connectionId={connectionId} />
      )}
    </div>
  );
}
