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

import type { RiskMatrixSize, RiskScoreLevelMapping } from "@probo/helpers";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { Fragment } from "react";
import { useTranslation } from "react-i18next";

import { riskScoreLevel } from "./riskLevels";
import { riskMatrix, riskMatrixCell } from "./variants";

export interface RiskMatrixPosition {
  likelihood: number;
  impact: number;
}

export interface RiskMatrixProps {
  title: string;
  matrixSize: RiskMatrixSize;
  scoreLevels?: ReadonlyArray<RiskScoreLevelMapping> | null;
  cells: ReadonlyArray<RiskMatrixPosition & { count: number }>;
  selectedCell?: RiskMatrixPosition | null;
  // Makes the cells that hold risks selectable. Without it the matrix is static.
  onCellSelect?: (cell: RiskMatrixPosition) => void;
}

function positionKey({ likelihood, impact }: RiskMatrixPosition): string {
  return `${likelihood}-${impact}`;
}

export function RiskMatrix(props: RiskMatrixProps) {
  const { title, matrixSize, scoreLevels, cells, selectedCell, onCellSelect } = props;
  const { t } = useTranslation();
  const {
    root,
    body,
    impactAxis,
    plot,
    grid,
    impactValue,
    likelihoodValue,
    likelihoodAxis,
  } = riskMatrix();

  const likelihoods = Array.from({ length: matrixSize.rows }, (_, index) => index + 1);
  const impacts = Array.from({ length: matrixSize.cols }, (_, index) => matrixSize.cols - index);
  const counts = new Map(cells.map(cell => [positionKey(cell), cell.count]));
  const selectedKey = selectedCell == null ? null : positionKey(selectedCell);

  return (
    <section className={root()} aria-label={title}>
      <Heading level={3} size={2} weight="medium" highContrast>{title}</Heading>
      <div className={body()}>
        <Text size={1} className={impactAxis()}>{t("ui.risk.impact.label")}</Text>
        <div className={plot()}>
          <div
            className={grid()}
            style={{ gridTemplateColumns: `1.25rem repeat(${likelihoods.length}, minmax(0, 1fr))` }}
          >
            {impacts.map(impact => (
              <Fragment key={impact}>
                <Text size={1} className={impactValue()}>{impact}</Text>
                {likelihoods.map((likelihood) => {
                  const position = { likelihood, impact };
                  const key = positionKey(position);
                  const count = counts.get(key) ?? 0;
                  const selected = key === selectedKey;
                  const level = riskScoreLevel(likelihood * impact, matrixSize, scoreLevels);

                  // An empty cell filters to nothing, so it is not a control.
                  // A selected one stays pressable so the filter can be cleared.
                  if (count === 0 && !selected) {
                    return <div key={key} className={riskMatrixCell({ level })} />;
                  }

                  if (onCellSelect == null) {
                    return (
                      <div
                        key={key}
                        role="img"
                        aria-label={t("ui.risk.cell", { count, likelihood, impact })}
                        className={riskMatrixCell({ level, filled: true })}
                      >
                        {count}
                      </div>
                    );
                  }

                  return (
                    <button
                      key={key}
                      type="button"
                      aria-pressed={selected}
                      aria-label={t("ui.risk.cell", { count, likelihood, impact })}
                      className={riskMatrixCell({ level, filled: true, interactive: true, selected })}
                      onClick={() => onCellSelect(position)}
                    >
                      {count}
                    </button>
                  );
                })}
              </Fragment>
            ))}
            <div />
            {likelihoods.map(likelihood => (
              <Text key={likelihood} size={1} className={likelihoodValue()}>{likelihood}</Text>
            ))}
          </div>
          <Text size={1} className={likelihoodAxis()}>{t("ui.risk.likelihood.label")}</Text>
        </div>
      </div>
    </section>
  );
}
