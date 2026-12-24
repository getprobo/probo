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

import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";

import type { RiskAnalysisTreatmentPlansPageQuery } from "#/__generated__/core/RiskAnalysisTreatmentPlansPageQuery.graphql";
import { NotFoundError } from "#/lib/relay/errors";

import { RiskAnalysisPlansSection } from "../_components/RiskAnalysisPlansSection";

export const riskAnalysisMitigationsPageQuery = graphql`
  query RiskAnalysisTreatmentPlansPageQuery(
    $riskAnalysisId: ID!
    $filter: MitigationFilter
    $asOf: Datetime
    $includeUnplanned: Boolean!
  ) {
    node(id: $riskAnalysisId) {
      __typename
      ... on RiskAnalysis {
        ...RiskAnalysisPlansSection_analysis
          @arguments(filter: $filter, asOf: $asOf, includeUnplanned: $includeUnplanned)
      }
    }
  }
`;

interface RiskAnalysisTreatmentPlansPageProps {
  queryRef: PreloadedQuery<RiskAnalysisTreatmentPlansPageQuery>;
}

export function RiskAnalysisTreatmentPlansPage({
  queryRef,
}: RiskAnalysisTreatmentPlansPageProps) {
  const data = usePreloadedQuery<RiskAnalysisTreatmentPlansPageQuery>(
    riskAnalysisMitigationsPageQuery,
    queryRef,
  );
  if (data.node?.__typename !== "RiskAnalysis") {
    throw new NotFoundError("Risk analysis not found");
  }

  const { filter, asOf } = queryRef.variables;

  return (
    <RiskAnalysisPlansSection
      analysisKey={data.node}
      loadedFilter={filter ?? null}
      loadedAsOf={asOf ?? null}
    />
  );
}
