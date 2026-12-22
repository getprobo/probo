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

import { Suspense, useEffect, useRef } from "react";
import { useQueryLoader } from "react-relay";
import { useParams, useSearchParams } from "react-router";

import type { RiskAnalysisTreatmentPlansPageQuery } from "#/__generated__/core/RiskAnalysisTreatmentPlansPageQuery.graphql";

import { RiskTabSkeleton } from "../../RiskTabSkeleton";
import { matrixAsOf, parseAsOfDate } from "../_lib/matrixAsOf";
import { parseMatrixCell, treatmentPlanFilterFromCell } from "../_lib/matrixCell";

import {
  riskAnalysisMitigationsPageQuery,
  RiskAnalysisTreatmentPlansPage,
} from "./RiskAnalysisTreatmentPlansPage";

export default function RiskAnalysisTreatmentPlansPageLoader() {
  const { riskAnalysisId } = useParams<{ riskAnalysisId: string }>();
  const [params] = useSearchParams();
  const paramsRef = useRef(params);
  const [queryRef, loadQuery]
    = useQueryLoader<RiskAnalysisTreatmentPlansPageQuery>(riskAnalysisMitigationsPageQuery);

  useEffect(() => {
    paramsRef.current = params;
  });

  // Loads once per analysis. The page refetches when the cell or date changes,
  // so that the matrices stay on screen and keep focus.
  useEffect(() => {
    if (riskAnalysisId) {
      const asOf = matrixAsOf(parseAsOfDate(paramsRef.current));
      loadQuery({
        riskAnalysisId,
        filter: treatmentPlanFilterFromCell(parseMatrixCell(paramsRef.current)),
        asOf,
        includeUnplanned: asOf == null,
      });
    }
  }, [loadQuery, riskAnalysisId]);

  if (queryRef == null || queryRef.variables.riskAnalysisId !== riskAnalysisId) {
    return <RiskTabSkeleton />;
  }

  return (
    <Suspense key={riskAnalysisId} fallback={<RiskTabSkeleton />}>
      <RiskAnalysisTreatmentPlansPage queryRef={queryRef} />
    </Suspense>
  );
}
