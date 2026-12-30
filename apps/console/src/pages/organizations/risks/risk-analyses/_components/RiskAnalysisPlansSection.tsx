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

import { ClockCounterClockwiseIcon, FunnelXIcon, TreeStructureIcon, WarningIcon, XIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { ButtonLink } from "@probo/ui/src/v2/Button/ButtonLink";
import { Callout } from "@probo/ui/src/v2/Callout/Callout";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell, type TableColumnHeaderCellProps } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { type ReactNode, Suspense, useEffect, useMemo, useRef, useState, useTransition } from "react";
import { useTranslation } from "react-i18next";
import { fetchQuery, graphql, usePaginationFragment, useRefetchableFragment, useRelayEnvironment } from "react-relay";

import type { RiskAnalysisMatricesQuery } from "#/__generated__/core/RiskAnalysisMatricesQuery.graphql";
import type {
  RiskAnalysisPlansSection_analysis$data,
  RiskAnalysisPlansSection_analysis$key,
} from "#/__generated__/core/RiskAnalysisPlansSection_analysis.graphql";
import type { RiskAnalysisPlansSection_plans$key } from "#/__generated__/core/RiskAnalysisPlansSection_plans.graphql";
import type {
  RiskAnalysisPlansSection_unplanned$data,
  RiskAnalysisPlansSection_unplanned$key,
} from "#/__generated__/core/RiskAnalysisPlansSection_unplanned.graphql";
import type { MitigationFilter, RiskAnalysisPlansSectionPlansQuery } from "#/__generated__/core/RiskAnalysisPlansSectionPlansQuery.graphql";
import type { RiskAnalysisPlansSectionRefetchQuery } from "#/__generated__/core/RiskAnalysisPlansSectionRefetchQuery.graphql";
import type { RiskAnalysisPlansSectionUnplannedQuery } from "#/__generated__/core/RiskAnalysisPlansSectionUnplannedQuery.graphql";
import { TableEmptyRow } from "#/components/table/TableEmptyRow";
import { type TableSortOrder, useTableSort } from "#/components/table/useTableSort";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { RiskTabSkeleton } from "../../RiskTabSkeleton";
import { asOfDateBounds, clampDateInput, matrixAsOf } from "../_lib/matrixAsOf";
import { sameTreatmentPlanFilter, treatmentPlanFilterFromCell } from "../_lib/matrixCell";
import { useMatrixAsOf } from "../_lib/useMatrixAsOf";
import { useMatrixCellFilter } from "../_lib/useMatrixCellFilter";
import { LinkedRiskListItem } from "../treatment-plans/_components/LinkedRiskListItem";
import { TreatmentPlanListItem } from "../treatment-plans/_components/TreatmentPlanListItem";
import { TREATMENT_PLAN_PAGE_SIZE } from "../treatment-plans/_lib/treatmentPlanPageSize";
import { treatmentPlansSection } from "../treatment-plans/variants";

import { AnalysisSectionError } from "./AnalysisSectionError";
import { RiskAnalysisMatrices, riskAnalysisMatricesQuery } from "./RiskAnalysisMatrices";

const riskAnalysisPlansSectionPlansFragment = graphql`
  fragment RiskAnalysisPlansSection_plans on RiskAnalysis
  @refetchable(queryName: "RiskAnalysisPlansSectionPlansQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    filter: { type: "MitigationFilter", defaultValue: null }
    orderBy: { type: "MitigationOrder", defaultValue: null }
    asOf: { type: "Datetime", defaultValue: null }
  ) {
    mitigations(
      first: $first
      after: $after
      last: $last
      before: $before
      filter: $filter
      orderBy: $orderBy
      asOf: $asOf
    )
      @connection(key: "RiskAnalysisPlansSection_mitigations", filters: ["filter", "orderBy", "asOf"]) @required(action: THROW) {
      __id
      totalCount @required(action: THROW)
      edges {
        node {
          id
          ...TreatmentPlanListItem_treatmentPlan @arguments(asOf: $asOf)
        }
      }
    }
  }
`;

const riskAnalysisPlansSectionUnplannedFragment = graphql`
  fragment RiskAnalysisPlansSection_unplanned on RiskAnalysis
  @refetchable(queryName: "RiskAnalysisPlansSectionUnplannedQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    orderBy: { type: "RiskOrder", defaultValue: null }
  ) {
    scenarioRisks(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: $orderBy
    ) @connection(key: "RiskAnalysisPlansSection_scenarioRisks", filters: ["orderBy"]) @required(action: THROW) {
      totalCount @required(action: THROW)
      edges {
        node {
          id
          ...LinkedRiskListItem_risk
        }
      }
    }
  }
`;

export const riskAnalysisPlansSectionFragment = graphql`
  fragment RiskAnalysisPlansSection_analysis on RiskAnalysis
  @refetchable(queryName: "RiskAnalysisPlansSectionRefetchQuery")
  @argumentDefinitions(
    filter: { type: "MitigationFilter", defaultValue: null }
    asOf: { type: "Datetime", defaultValue: null }
    includeUnplanned: { type: "Boolean!" }
    orderBy: { type: "MitigationOrder", defaultValue: null }
  ) {
    id
    createdAt
    matrixSize {
      rows
      cols
    }
    scoreLevels {
      level
      minScore
    }
    ...RiskAnalysisMatrices_analysis @arguments(asOf: $asOf)
    ...LinkedRiskListItem_analysis
    ...RiskAnalysisPlansSection_plans @arguments(filter: $filter, asOf: $asOf, orderBy: $orderBy)
    ...RiskAnalysisPlansSection_unplanned @include(if: $includeUnplanned)
  }
`;

type CategoryOrder = TableSortOrder<"CATEGORY">;

// What the rows on screen were loaded with. It trails the URL while the rows
// for a new cell, date or order load.
type AppliedPlansQuery = {
  filter: MitigationFilter | null;
  asOf: string | null;
  orderBy: CategoryOrder | null;
};

type UnplannedPlans = {
  risks: ReadonlyArray<
    RiskAnalysisPlansSection_unplanned$data["scenarioRisks"]["edges"][number]["node"]
  >;
  totalCount: number;
  hasNext: boolean;
  isLoadingNext: boolean;
  loadNext: (count: number) => void;
  refetch: () => void;
};

interface RiskAnalysisPlansSectionProps {
  analysisKey: RiskAnalysisPlansSection_analysis$key;
  loadedFilter: MitigationFilter | null;
  loadedAsOf: string | null;
}

export function RiskAnalysisPlansSection(props: RiskAnalysisPlansSectionProps) {
  return (
    <AnalysisSectionError>
      <RiskAnalysisPlansSectionContent {...props} />
    </AnalysisSectionError>
  );
}

function RiskAnalysisPlansSectionContent({
  analysisKey,
  loadedFilter,
  loadedAsOf,
}: RiskAnalysisPlansSectionProps) {
  const { i18n, t } = useTranslation();
  const { cell, clear } = useMatrixCellFilter();
  const { asOfDate, setAsOfDate } = useMatrixAsOf();
  const [isPending, startTransition] = useTransition();
  const [orderBy, setOrderBy] = useState<CategoryOrder | null>(null);
  const { sortProps } = useTableSort<"CATEGORY">(null, setOrderBy);
  const [analysis, refetch] = useRefetchableFragment<
    RiskAnalysisPlansSectionRefetchQuery,
    RiskAnalysisPlansSection_analysis$key
  >(riskAnalysisPlansSectionFragment, analysisKey);
  const { minDate, maxDate } = asOfDateBounds(analysis.createdAt);
  const clampedAsOfDate = clampDateInput(asOfDate, minDate, maxDate);
  const asOfNeedsClamp = clampedAsOfDate !== asOfDate;
  const asOfPending = isPending || asOfNeedsClamp;
  const asOf = matrixAsOf(clampedAsOfDate);
  const wanted = useMemo(
    () => ({ filter: treatmentPlanFilterFromCell(cell), asOf, orderBy }),
    [cell, asOf, orderBy],
  );
  const [applied, setApplied] = useState<AppliedPlansQuery>({
    filter: loadedFilter,
    asOf: loadedAsOf,
    orderBy: null,
  });

  useEffect(() => {
    if (asOfNeedsClamp) {
      setAsOfDate(clampedAsOfDate, { clearCellFilter: false });
    }
  }, [asOfNeedsClamp, clampedAsOfDate, setAsOfDate]);

  useEffect(() => {
    if (wanted.asOf === applied.asOf) {
      return;
    }

    startTransition(() => {
      setApplied(wanted);
      refetch({ ...wanted, includeUnplanned: wanted.asOf == null });
    });
  }, [applied.asOf, refetch, wanted]);

  if (!analysis.id || !analysis.matrixSize) {
    return null;
  }

  const { root, filter, history } = treatmentPlansSection();

  return (
    <div className={root()}>
      {asOf != null && (
        <Callout icon={<ClockCounterClockwiseIcon />}>
          <div className={history()}>
            {t("riskAnalysisMitigationsPage.history", {
              date: new Intl.DateTimeFormat(i18n.language, { dateStyle: "long", timeZone: "UTC" })
                .format(new Date(clampedAsOfDate)),
            })}
            <Button variant="soft" color="neutral" onClick={() => setAsOfDate(maxDate)}>
              {t("riskAnalysisMitigationsPage.actions.backToToday")}
            </Button>
          </div>
        </Callout>
      )}
      <RiskAnalysisMatrices
        analysisKey={analysis}
        asOfDate={clampedAsOfDate}
        isPending={asOfPending}
        onAsOfDateChange={setAsOfDate}
      />
      {cell && (
        <Button
          variant="soft"
          color="neutral"
          className={filter()}
          iconEnd={<XIcon />}
          title={t("riskAnalysisMitigationsPage.actions.clearFilter")}
          onClick={clear}
        >
          {t("riskAnalysisMitigationsPage.filter", {
            state: t(`ui.risk.${cell.type}`),
            position: t("ui.risk.position", { likelihood: cell.likelihood, impact: cell.impact }),
          })}
        </Button>
      )}
      <Suspense fallback={<RiskTabSkeleton />}>
        <RiskAnalysisPlansTable
          analysis={analysis}
          wanted={wanted}
          applied={applied}
          isAsOfPending={asOfPending}
          onApplied={setApplied}
          categorySort={sortProps("CATEGORY")}
        />
      </Suspense>
    </div>
  );
}

function RiskAnalysisPlansTable({
  analysis,
  wanted,
  applied,
  isAsOfPending,
  categorySort,
  onApplied,
}: {
  analysis: RiskAnalysisPlansSection_analysis$data;
  wanted: AppliedPlansQuery;
  applied: AppliedPlansQuery;
  isAsOfPending: boolean;
  categorySort: Pick<TableColumnHeaderCellProps, "sort" | "onSort">;
  onApplied: (query: AppliedPlansQuery) => void;
}) {
  const { t } = useTranslation();
  const environment = useRelayEnvironment();
  const organizationId = useOrganizationId();
  const { clear } = useMatrixCellFilter();
  const [isRowsPending, startRowsTransition] = useTransition();
  const [, startReloadTransition] = useTransition();
  const isPending = isAsOfPending || isRowsPending;
  const { filter, asOf, orderBy } = applied;
  const hasAsOf = asOf != null;
  const {
    data: plansData,
    hasNext: plansHasNext,
    isLoadingNext: plansLoadingNext,
    loadNext: loadNextPlans,
    refetch: refetchPlans,
  } = usePaginationFragment<
    RiskAnalysisPlansSectionPlansQuery,
    RiskAnalysisPlansSection_plans$key
  >(riskAnalysisPlansSectionPlansFragment, analysis);
  const listRef = useRef<HTMLElement>(null);
  const shownRef = useRef({ filter, asOf });

  useEffect(() => {
    // A new date reloads the whole section, these rows included.
    if (wanted.asOf !== applied.asOf) {
      return;
    }
    if (wanted.orderBy === applied.orderBy && sameTreatmentPlanFilter(wanted.filter, applied.filter)) {
      return;
    }

    startRowsTransition(() => {
      onApplied(wanted);
      refetchPlans({ ...wanted });
    });
  }, [applied, onApplied, refetchPlans, wanted]);

  // The controls that clear the cell or the date go away once used. Without
  // this, keyboard focus would fall back to the page body.
  useEffect(() => {
    const shown = shownRef.current;
    if (shown.filter === filter && shown.asOf === asOf) {
      return;
    }
    shownRef.current = { filter, asOf };
    if (document.activeElement === document.body) {
      listRef.current?.focus({ preventScroll: true });
    }
  }, [filter, asOf]);

  if (!analysis.matrixSize) {
    return null;
  }

  const { matrixSize } = analysis;
  const plans = plansData.mitigations?.edges.map(edge => edge.node) ?? [];
  const connectionId = plansData.mitigations?.__id ?? "";

  const renderTable = (unplanned: UnplannedPlans | null) => {
    const visibleUnplannedRisks = hasAsOf || filter ? [] : (unplanned?.risks ?? []);
    const unplannedTotal = unplanned?.totalCount ?? 0;
    const showMore = hasAsOf || filter
      ? plansHasNext
      : plansHasNext || (unplanned?.hasNext ?? false);
    const loadingMore = plansLoadingNext || (unplanned?.isLoadingNext ?? false);
    const reload = () => {
      startReloadTransition(() => {
        refetchPlans({ filter, orderBy, asOf }, { fetchPolicy: "network-only" });
        unplanned?.refetch();
      });
      fetchQuery<RiskAnalysisMatricesQuery>(
        environment,
        riskAnalysisMatricesQuery,
        { riskAnalysisId: analysis.id, asOf },
      ).subscribe({});
    };
    const isEmpty = plans.length === 0 && visibleUnplannedRisks.length === 0;

    const { list, headerCell, loadMore } = treatmentPlansSection({ pending: isPending });

    return (
      <section
        ref={listRef}
        tabIndex={-1}
        aria-label={t("riskAnalysisDetailPage.tabs.mitigations")}
        aria-busy={isPending}
        className={list()}
      >
        {unplannedTotal > 0 && filter == null && (
          <Callout color="amber" highContrast icon={<WarningIcon weight="fill" />}>
            {t("riskAnalysisMitigationsPage.unplannedWarning", {
              count: unplannedTotal,
            })}
          </Callout>
        )}
        <Table size={2} variant="surface">
          <TableHeader>
            <TableRow align="center">
              <TableColumnHeaderCell>{t("riskAnalysisMitigationsPage.columns.risk")}</TableColumnHeaderCell>
              <TableColumnHeaderCell {...categorySort}>
                {t("riskAnalysisMitigationsPage.columns.category")}
              </TableColumnHeaderCell>
              <TableColumnHeaderCell>{t("riskAnalysisMitigationsPage.columns.treatment")}</TableColumnHeaderCell>
              <TableColumnHeaderCell>{t("riskAnalysisMitigationsPage.columns.owner")}</TableColumnHeaderCell>
              <TableColumnHeaderCell className={headerCell()}>{t("ui.risk.inherent")}</TableColumnHeaderCell>
              <TableColumnHeaderCell className={headerCell()}>{t("ui.risk.residual")}</TableColumnHeaderCell>
              <TableColumnHeaderCell>{t("riskAnalysisMitigationsPage.columns.progress")}</TableColumnHeaderCell>
              <TableColumnHeaderCell aria-label={t("common.actions.moreActions")} />
            </TableRow>
          </TableHeader>
          <TableBody>
            {isEmpty && (
              filter
                ? (
                    <TableEmptyRow
                      colSpan={8}
                      icon={<FunnelXIcon weight="duotone" />}
                      title={t("riskAnalysisMitigationsPage.emptyFilter.title")}
                      description={t("riskAnalysisMitigationsPage.emptyFilter.description")}
                    >
                      <Button variant="soft" color="neutral" onClick={clear}>
                        {t("riskAnalysisMitigationsPage.actions.clearFilter")}
                      </Button>
                    </TableEmptyRow>
                  )
                : hasAsOf
                  ? (
                      <TableEmptyRow
                        colSpan={8}
                        icon={<WarningIcon weight="duotone" />}
                        title={t("riskAnalysisMitigationsPage.emptyAsOf.title")}
                        description={t("riskAnalysisMitigationsPage.emptyAsOf.description")}
                      />
                    )
                  : (
                      <TableEmptyRow
                        colSpan={8}
                        icon={<WarningIcon weight="duotone" />}
                        title={t("riskAnalysisMitigationsPage.empty.title")}
                        description={t("riskAnalysisMitigationsPage.empty.description")}
                      >
                        <ButtonLink
                          to={`/organizations/${organizationId}/risk-management/risk-analyses/${analysis.id}/diagrams`}
                          variant="soft"
                          color="neutral"
                          iconStart={<TreeStructureIcon />}
                        >
                          {t("riskAnalysisMitigationsPage.actions.openDiagrams")}
                        </ButtonLink>
                      </TableEmptyRow>
                    )
            )}
            {plans.map(plan => (
              <TreatmentPlanListItem
                key={plan.id}
                treatmentPlanKey={plan}
                connectionId={connectionId}
                matrixSize={matrixSize}
                scoreLevels={analysis.scoreLevels}
                readOnly={hasAsOf}
                onChanged={reload}
              />
            ))}
            {visibleUnplannedRisks.map(risk => (
              <LinkedRiskListItem
                key={risk.id}
                riskKey={risk}
                analysisKey={analysis}
                connectionId={connectionId}
                matrixSize={matrixSize}
                scoreLevels={analysis.scoreLevels}
                onCreated={reload}
              />
            ))}
          </TableBody>
        </Table>
        {showMore && (
          <Button
            variant="ghost"
            color="neutral"
            className={loadMore()}
            loading={loadingMore}
            onClick={() => {
              if (plansHasNext) {
                loadNextPlans(TREATMENT_PLAN_PAGE_SIZE);
                return;
              }
              unplanned?.loadNext(TREATMENT_PLAN_PAGE_SIZE);
            }}
          >
            {t("common.actions.loadMore")}
          </Button>
        )}
      </section>
    );
  };

  if (hasAsOf) {
    return renderTable(null);
  }

  return (
    <RiskAnalysisUnplannedPlans
      analysisKey={analysis}
      orderBy={orderBy}
    >
      {unplanned => renderTable(unplanned)}
    </RiskAnalysisUnplannedPlans>
  );
}

function RiskAnalysisUnplannedPlans({
  analysisKey,
  orderBy,
  children,
}: {
  analysisKey: RiskAnalysisPlansSection_unplanned$key;
  orderBy: CategoryOrder | null;
  children: (unplanned: UnplannedPlans) => ReactNode;
}) {
  const [, startTransition] = useTransition();
  const {
    data,
    hasNext,
    isLoadingNext,
    loadNext,
    refetch,
  } = usePaginationFragment<
    RiskAnalysisPlansSectionUnplannedQuery,
    RiskAnalysisPlansSection_unplanned$key
  >(riskAnalysisPlansSectionUnplannedFragment, analysisKey);
  const skipFirstRefetch = useRef(true);

  useEffect(() => {
    if (skipFirstRefetch.current) {
      skipFirstRefetch.current = false;
      return;
    }
    startTransition(() => {
      refetch({ orderBy });
    });
  }, [orderBy, refetch, startTransition]);

  const risks = data.scenarioRisks?.edges.map(edge => edge.node) ?? [];

  return children({
    risks,
    totalCount: data.scenarioRisks?.totalCount ?? 0,
    hasNext,
    isLoadingNext,
    loadNext,
    refetch: () => {
      refetch({ orderBy }, { fetchPolicy: "network-only" });
    },
  });
}
