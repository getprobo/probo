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

import { getRiskImpacts, getRiskLikelihoods } from "@probo/helpers";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { DateField } from "@probo/ui/src/v2/form/DateField";
import { Field } from "@probo/ui/src/v2/form/Field";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { RiskAnalysisMatrices_analysis$key } from "#/__generated__/core/RiskAnalysisMatrices_analysis.graphql";
import { RiskMatrix } from "#/components/risks/RiskMatrix";
import { RiskMatrixLegend } from "#/components/risks/RiskMatrixLegend";

import { asOfDateBounds, clampDateInput, matrixAsOf } from "../_lib/matrixAsOf";
import { graphqlScoreTypes, matrixScoreTypes } from "../_lib/matrixCell";
import { useMatrixCellFilter } from "../_lib/useMatrixCellFilter";
import { treatmentPlanMatrices } from "../treatment-plans/variants";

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

export const riskAnalysisMatricesQuery = graphql`
  query RiskAnalysisMatricesQuery($riskAnalysisId: ID!, $asOf: Datetime) {
    node(id: $riskAnalysisId) {
      ...RiskAnalysisMatrices_analysis @arguments(asOf: $asOf)
    }
  }
`;

interface RiskAnalysisMatricesProps {
  analysisKey: RiskAnalysisMatrices_analysis$key;
  asOfDate: string;
  isPending: boolean;
  onAsOfDateChange: (date: string) => void;
}

export function RiskAnalysisMatrices({
  analysisKey,
  asOfDate,
  isPending,
  onAsOfDateChange,
}: RiskAnalysisMatricesProps) {
  const { i18n, t } = useTranslation();
  const { cell, toggleCell } = useMatrixCellFilter();
  const analysis = useFragment(riskAnalysisMatricesFragment, analysisKey);
  if (!analysis.matrixSize) {
    return null;
  }

  const { content, header, note, asOf, scroller, grid, legend }
    = treatmentPlanMatrices({ pending: isPending });
  const { matrixSize, matrixCells, scoreLevels } = analysis;
  const { minDate, maxDate } = asOfDateBounds(analysis.createdAt);
  const hasAsOf = matrixAsOf(asOfDate) != null;
  const formatScale = (items: ReadonlyArray<{ value: number; label: string }>) =>
    items
      .map(item => t("riskAnalysisMitigationsPage.legend.level", {
        value: item.value,
        label: item.label,
      }))
      .join(" · ");

  return (
    <Card variant="soft" size={2}>
      <div className={content()}>
        <div className={header()}>
          <Text size={2} className={note()}>{t("riskAnalysisMitigationsPage.netRiskHint")}</Text>
          <Field label={t("riskAnalysisMitigationsPage.asOf")} className={asOf()}>
            <DateField
              name="asOf"
              nullable
              value={hasAsOf ? asOfDate : ""}
              placeholder={t("riskAnalysisMitigationsPage.today")}
              min={minDate}
              max={maxDate}
              locale={i18n.language}
              onValueChange={value => onAsOfDateChange(clampDateInput(value, minDate, maxDate))}
            />
          </Field>
        </div>
        <div aria-busy={isPending} className={scroller()}>
          <div className={grid()}>
            {matrixScoreTypes.map(type => (
              <RiskMatrix
                key={type}
                title={t(`ui.risk.${type}`)}
                matrixSize={matrixSize}
                scoreLevels={scoreLevels}
                cells={matrixCells.filter(item => item.type === graphqlScoreTypes[type])}
                selectedCell={cell?.type === type ? cell : null}
                onCellSelect={({ likelihood, impact }) => toggleCell({ type, likelihood, impact })}
              />
            ))}
          </div>
        </div>
        <div className={legend()}>
          <RiskMatrixLegend levels={scoreLevelRanges(scoreLevels, matrixSize.rows * matrixSize.cols)} />
          <Text size={1}>
            {t("riskAnalysisMitigationsPage.legend.likelihood", {
              levels: formatScale(getRiskLikelihoods(t, matrixSize.rows)),
            })}
          </Text>
          <Text size={1}>
            {t("riskAnalysisMitigationsPage.legend.impact", {
              levels: formatScale(getRiskImpacts(t, matrixSize.cols)),
            })}
          </Text>
        </div>
      </div>
    </Card>
  );
}
