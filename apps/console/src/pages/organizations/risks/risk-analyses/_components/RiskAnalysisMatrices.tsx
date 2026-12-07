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

import { getRiskImpacts, getRiskLikelihoods, type RiskScoreLevel } from "@probo/helpers";
import { Card, IconClock, Input, levelColors, RisksChart } from "@probo/ui";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { RiskAnalysisMatrices_analysis$key } from "#/__generated__/core/RiskAnalysisMatrices_analysis.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { asOfDateBounds, clampDateInput, matrixAsOf } from "../_lib/matrixAsOf";
import {
  graphqlScoreTypes,
  type MatrixCell,
  type MatrixScoreType,
} from "../_lib/matrixCell";
import { useMatrixCellFilter } from "../_lib/useMatrixCellFilter";

import { scoreLevelRanges } from "./scoreLevels";

export const riskAnalysisMatricesFragment = graphql`
  fragment RiskAnalysisMatrices_analysis on RiskAnalysis
  @argumentDefinitions(
    asOf: { type: "Datetime", defaultValue: null }
  ) {
    createdAt
    matrixSize {
      rows
      cols
    }
    scoreLevels {
      level
      minScore
    }
    matrixCells(asOf: $asOf) @required(action: THROW) {
      type
      likelihood
      impact
      count
    }
  }
`;

interface RiskAnalysisMatricesProps {
  analysisKey: RiskAnalysisMatrices_analysis$key;
  asOfDate: string;
  isPending: boolean;
  onAsOfDateChange: (date: string) => void;
}

function selectedChartCell(
  cell: MatrixCell | null,
  type: MatrixScoreType,
): { likelihood: number; impact: number } | null {
  if (cell == null || cell.type !== type) {
    return null;
  }

  return { likelihood: cell.likelihood, impact: cell.impact };
}

function cellCountsForType(
  cells: ReadonlyArray<{
    type: string;
    likelihood: number;
    impact: number;
    count: number;
  }>,
  type: MatrixScoreType,
) {
  const scoreType = graphqlScoreTypes[type];
  return cells
    .filter(cell => cell.type === scoreType)
    .map(cell => ({
      likelihood: cell.likelihood,
      impact: cell.impact,
      count: cell.count,
    }));
}

export function RiskAnalysisMatrices({
  analysisKey,
  asOfDate,
  isPending,
  onAsOfDateChange,
}: RiskAnalysisMatricesProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const { cell, toggleCell } = useMatrixCellFilter();
  const analysis = useFragment(riskAnalysisMatricesFragment, analysisKey);
  if (!analysis.matrixSize) {
    return null;
  }

  const matrixSize = { rows: analysis.matrixSize.rows, cols: analysis.matrixSize.cols };
  const { minDate, maxDate } = asOfDateBounds(analysis.createdAt);
  const cells = analysis.matrixCells;
  const hasAsOf = matrixAsOf(asOfDate) != null;

  const handleAsOfDateChange = (value: string) => {
    onAsOfDateChange(clampDateInput(value, minDate, maxDate));
  };

  const impacts = getRiskImpacts(t, matrixSize.cols);
  const likelihoods = getRiskLikelihoods(t, matrixSize.rows);
  const formatScale = (items: ReadonlyArray<{ value: number; label: string }>) =>
    items
      .map(item => t("riskAnalysisTreatmentPlansPage.legend.level", {
        value: item.value,
        label: item.label,
      }))
      .join(" · ");
  const scoreLevels = analysis.scoreLevels.map(level => ({
    level: level.level,
    minScore: level.minScore,
  }));
  const levelIndex: Record<RiskScoreLevel, 0 | 1 | 2 | 3> = {
    LOW: 0,
    MEDIUM: 1,
    HIGH: 2,
    CRITICAL: 3,
  };

  return (
    <Card padded className="space-y-6 overflow-visible">
      <div className="flex items-center justify-end gap-2">
        <IconClock size={16} className="text-txt-secondary" />
        <label htmlFor="asOf" className="text-sm font-medium text-txt-primary whitespace-nowrap">
          {t("riskAnalysisTreatmentPlansPage.asOf")}
        </label>
        <Input
          type="date"
          name="asOf"
          id="asOf"
          className={hasAsOf ? "w-40" : "w-40 text-txt-secondary"}
          value={hasAsOf ? asOfDate : ""}
          min={minDate}
          max={maxDate}
          onChange={event => handleAsOfDateChange(event.target.value)}
        />
      </div>
      <div
        aria-busy={isPending}
        className={`grid grid-cols-3 gap-6 transition-opacity ${isPending ? "opacity-60" : ""}`}
      >
        <RisksChart
          organizationId={organizationId}
          type="inherent"
          cellCounts={cellCountsForType(cells, "inherent")}
          matrixSize={matrixSize}
          scoreLevels={scoreLevels}
          variant="bare"
          selectedCell={selectedChartCell(cell, "inherent")}
          onCellSelect={next => toggleCell({ type: "inherent", ...next })}
        />
        <RisksChart
          organizationId={organizationId}
          type="net"
          cellCounts={cellCountsForType(cells, "net")}
          matrixSize={matrixSize}
          scoreLevels={scoreLevels}
          variant="bare"
          selectedCell={selectedChartCell(cell, "net")}
          onCellSelect={next => toggleCell({ type: "net", ...next })}
        />
        <RisksChart
          organizationId={organizationId}
          type="residual"
          cellCounts={cellCountsForType(cells, "residual")}
          matrixSize={matrixSize}
          scoreLevels={scoreLevels}
          variant="bare"
          selectedCell={selectedChartCell(cell, "residual")}
          onCellSelect={next => toggleCell({ type: "residual", ...next })}
        />
      </div>
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-1 text-xs text-txt-secondary">
          <div>
            {t("riskAnalysisTreatmentPlansPage.legend.impact", {
              levels: formatScale(impacts),
            })}
          </div>
          <div>
            {t("riskAnalysisTreatmentPlansPage.legend.likelihood", {
              levels: formatScale(likelihoods),
            })}
          </div>
        </div>
        <div className="flex gap-3">
          {scoreLevelRanges(scoreLevels, matrixSize.rows * matrixSize.cols).map(entry => (
            <div key={entry.level} className="flex items-center gap-1 text-xs text-txt-secondary">
              <div className={`size-[10px] rounded-xs ${levelColors[levelIndex[entry.level]].color}`} />
              <span>
                {`${t(`ui.risk.severity.${entry.level.toLowerCase()}`)} (${entry.range})`}
              </span>
            </div>
          ))}
        </div>
      </div>
    </Card>
  );
}
