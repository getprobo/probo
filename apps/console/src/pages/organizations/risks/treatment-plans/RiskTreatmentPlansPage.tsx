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

import { ShieldCheckIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { useTranslation } from "react-i18next";
import {
  graphql,
  type PreloadedQuery,
  usePaginationFragment,
  usePreloadedQuery,
} from "react-relay";

import type { RiskTreatmentPlansPageFragment$key } from "#/__generated__/core/RiskTreatmentPlansPageFragment.graphql";
import type { RiskTreatmentPlansPageQuery } from "#/__generated__/core/RiskTreatmentPlansPageQuery.graphql";
import type { RiskTreatmentPlansPageRefetchQuery } from "#/__generated__/core/RiskTreatmentPlansPageRefetchQuery.graphql";
import { TableEmptyRow } from "#/components/table/TableEmptyRow";

import { treatmentPlansSection } from "../risk-analyses/treatment-plans/variants";

import { RiskTreatmentPlanListItem } from "./_components/RiskTreatmentPlanListItem";

const PAGE_SIZE = 50;

export const riskMitigationsPageQuery = graphql`
  query RiskTreatmentPlansPageQuery($riskId: ID!) {
    node(id: $riskId) {
      __typename
      ... on Risk {
        ...RiskTreatmentPlansPageFragment
      }
    }
  }
`;

const riskMitigationsPageFragment = graphql`
  fragment RiskTreatmentPlansPageFragment on Risk
  @refetchable(queryName: "RiskTreatmentPlansPageRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
  ) {
    id
    mitigations(first: $first, after: $after, last: $last, before: $before)
      @connection(key: "RiskTreatmentPlansPage_mitigations", filters: []) @required(action: THROW) {
      __id
      edges {
        node {
          id
          ...RiskTreatmentPlanListItem_treatmentPlan
        }
      }
    }
  }
`;

interface RiskTreatmentPlansPageProps {
  queryRef: PreloadedQuery<RiskTreatmentPlansPageQuery>;
}

export function RiskTreatmentPlansPage({ queryRef }: RiskTreatmentPlansPageProps) {
  const { t } = useTranslation();
  const data = usePreloadedQuery<RiskTreatmentPlansPageQuery>(
    riskMitigationsPageQuery,
    queryRef,
  );
  const riskRef: RiskTreatmentPlansPageFragment$key | null
    = data.node?.__typename === "Risk" ? data.node : null;
  const { data: risk, hasNext, isLoadingNext, loadNext } = usePaginationFragment<
    RiskTreatmentPlansPageRefetchQuery,
    RiskTreatmentPlansPageFragment$key
  >(riskMitigationsPageFragment, riskRef);
  if (!risk) {
    throw new Error("Risk not found");
  }
  const plans = risk.mitigations.edges.map(edge => edge.node);
  const connectionId = risk.mitigations.__id;

  const { list, headerCell, loadMore } = treatmentPlansSection();

  return (
    <div className={list()}>
      <Table size={2} variant="surface">
        <TableHeader>
          <TableRow align="center">
            <TableColumnHeaderCell>{t("riskMitigationsPage.columns.analysis")}</TableColumnHeaderCell>
            <TableColumnHeaderCell>{t("riskMitigationsPage.columns.treatment")}</TableColumnHeaderCell>
            <TableColumnHeaderCell>{t("riskMitigationsPage.columns.owner")}</TableColumnHeaderCell>
            <TableColumnHeaderCell className={headerCell()}>{t("ui.risk.inherent")}</TableColumnHeaderCell>
            <TableColumnHeaderCell className={headerCell()}>{t("ui.risk.residual")}</TableColumnHeaderCell>
            <TableColumnHeaderCell aria-label={t("common.actions.moreActions")} />
          </TableRow>
        </TableHeader>
        <TableBody>
          {plans.length === 0
            ? (
                <TableEmptyRow
                  colSpan={6}
                  icon={<ShieldCheckIcon weight="duotone" />}
                  title={t("riskMitigationsPage.empty.title")}
                  description={t("riskMitigationsPage.empty.description")}
                />
              )
            : plans.map(plan => (
                <RiskTreatmentPlanListItem
                  key={plan.id}
                  treatmentPlanKey={plan}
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
  );
}
