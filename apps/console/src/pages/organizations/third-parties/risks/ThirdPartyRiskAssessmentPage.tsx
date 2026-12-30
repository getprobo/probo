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

import { PlusIcon, ShieldWarningIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePaginationFragment, usePreloadedQuery } from "react-relay";

import type { ThirdPartyRiskAssessmentPageFragment$key } from "#/__generated__/core/ThirdPartyRiskAssessmentPageFragment.graphql";
import type { ThirdPartyRiskAssessmentPageQuery } from "#/__generated__/core/ThirdPartyRiskAssessmentPageQuery.graphql";
import type { ThirdPartyRiskAssessmentPageRefetchQuery } from "#/__generated__/core/ThirdPartyRiskAssessmentPageRefetchQuery.graphql";
import { TableEmptyRow } from "#/components/table/TableEmptyRow";
import { useTableSort } from "#/components/table/useTableSort";

import { CreateRiskAssessmentDialog } from "../_components/CreateRiskAssessmentDialog";

import { ThirdPartyRiskAssessmentListItem } from "./_components/ThirdPartyRiskAssessmentListItem";
import { riskAssessmentsPage } from "./variants";

const riskAssessmentsFragment = graphql`
  fragment ThirdPartyRiskAssessmentPageFragment on ThirdParty
  @refetchable(queryName: "ThirdPartyRiskAssessmentPageRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    order: { type: "ThirdPartyRiskAssessmentOrder", defaultValue: null }
    after: { type: "CursorKey", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
  ) {
    id
    name
    canCreateRiskAssessment: permission(
      action: "core:thirdParty-risk-assessment:create"
    )
    riskAssessments(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: $order
    ) @connection(key: "ThirdPartyRiskAssessmentPage_riskAssessments") @required(action: THROW) {
      __id
      edges {
        node {
          id
          ...ThirdPartyRiskAssessmentListItem_assessment
        }
      }
    }
  }
`;

export const thirdPartyRiskAssessmentPageQuery = graphql`
  query ThirdPartyRiskAssessmentPageQuery($thirdPartyId: ID!) {
    node(id: $thirdPartyId) {
      __typename
      ... on ThirdParty {
        ...ThirdPartyRiskAssessmentPageFragment
      }
    }
  }
`;

const PAGE_SIZE = 50;

interface ThirdPartyRiskAssessmentPageProps {
  queryRef: PreloadedQuery<ThirdPartyRiskAssessmentPageQuery>;
}

export default function ThirdPartyRiskAssessmentPage(
  props: ThirdPartyRiskAssessmentPageProps,
) {
  const { t } = useTranslation();
  const [createOpen, setCreateOpen] = useState(false);
  const queryData = usePreloadedQuery<ThirdPartyRiskAssessmentPageQuery>(
    thirdPartyRiskAssessmentPageQuery,
    props.queryRef,
  );
  if (queryData.node?.__typename !== "ThirdParty") {
    throw new Error("Third party not found");
  }

  const { data: thirdParty, hasNext, isLoadingNext, loadNext, refetch } = usePaginationFragment<
    ThirdPartyRiskAssessmentPageRefetchQuery,
    ThirdPartyRiskAssessmentPageFragment$key
  >(riskAssessmentsFragment, queryData.node);
  const { sortProps, isPending } = useTableSort<"CREATED_AT" | "EXPIRES_AT">(
    { field: "CREATED_AT", direction: "DESC" },
    (order) => {
      refetch({ order }, { fetchPolicy: "network-only" });
    },
  );

  usePageTitle(t("thirdPartyRiskAssessmentPage.pageTitle", { name: thirdParty.name }));

  const assessments = thirdParty.riskAssessments.edges.map(edge => edge.node);
  const { root, header, list, loadMore } = riskAssessmentsPage({ pending: isPending });

  return (
    <section className={root()}>
      <div className={header()}>
        <Heading level={2} size={4} weight="medium" highContrast>
          {t("thirdPartyRiskAssessmentPage.title")}
        </Heading>
        {thirdParty.canCreateRiskAssessment && assessments.length > 0 && (
          <Button variant="solid" iconStart={<PlusIcon />} onClick={() => setCreateOpen(true)}>
            {t("thirdPartyRiskAssessmentPage.actions.add")}
          </Button>
        )}
      </div>
      <div className={list()} aria-busy={isPending}>
        <Table size={2} variant="surface">
          <TableHeader>
            <TableRow align="center">
              <TableColumnHeaderCell {...sortProps("CREATED_AT")}>
                {t("thirdPartyRiskAssessmentPage.columns.createdAt")}
              </TableColumnHeaderCell>
              <TableColumnHeaderCell {...sortProps("EXPIRES_AT")}>
                {t("thirdPartyRiskAssessmentPage.columns.expires")}
              </TableColumnHeaderCell>
              <TableColumnHeaderCell>
                {t("thirdPartyRiskAssessmentPage.columns.dataSensitivity")}
              </TableColumnHeaderCell>
              <TableColumnHeaderCell>
                {t("thirdPartyRiskAssessmentPage.columns.businessImpact")}
              </TableColumnHeaderCell>
            </TableRow>
          </TableHeader>
          <TableBody>
            {assessments.length === 0 && (
              <TableEmptyRow
                colSpan={4}
                icon={<ShieldWarningIcon weight="duotone" />}
                title={t("thirdPartyRiskAssessmentPage.empty")}
                description={t("thirdPartyRiskAssessmentPage.emptyDescription")}
              >
                {thirdParty.canCreateRiskAssessment && (
                  <Button variant="solid" iconStart={<PlusIcon />} onClick={() => setCreateOpen(true)}>
                    {t("thirdPartyRiskAssessmentPage.actions.add")}
                  </Button>
                )}
              </TableEmptyRow>
            )}
            {assessments.map(assessment => (
              <ThirdPartyRiskAssessmentListItem key={assessment.id} assessmentKey={assessment} />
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
      {thirdParty.canCreateRiskAssessment && (
        <CreateRiskAssessmentDialog
          open={createOpen}
          onOpenChange={setCreateOpen}
          thirdPartyId={thirdParty.id}
          connectionId={thirdParty.riskAssessments.__id}
        />
      )}
    </section>
  );
}
