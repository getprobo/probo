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

import { GraphIcon, PlusIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Card } from "@probo/ui/src/v2/Card/Card";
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

import type { RiskAnalysisDiagramsPage_analysis$key } from "#/__generated__/core/RiskAnalysisDiagramsPage_analysis.graphql";
import type { RiskAnalysisDiagramsPagePaginationQuery } from "#/__generated__/core/RiskAnalysisDiagramsPagePaginationQuery.graphql";
import type { RiskAnalysisDiagramsPageQuery } from "#/__generated__/core/RiskAnalysisDiagramsPageQuery.graphql";
import { NotFoundError } from "#/lib/relay/errors";

import { risksPage } from "../../variants";
import { DiagramCard } from "../_components/DiagramCard";
import { DiagramFormDialog } from "../_components/DiagramFormDialog";

import { diagramsPage } from "./variants";

const PAGE_SIZE = 50;

export const riskAnalysisDiagramsPageQuery = graphql`
  query RiskAnalysisDiagramsPageQuery($riskAnalysisId: ID!) {
    node(id: $riskAnalysisId) {
      __typename
      ... on RiskAnalysis {
        ...RiskAnalysisDiagramsPage_analysis
      }
    }
  }
`;

const diagramsFragment = graphql`
  fragment RiskAnalysisDiagramsPage_analysis on RiskAnalysis
  @refetchable(queryName: "RiskAnalysisDiagramsPagePaginationQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    id
    canCreateDiagram: permission(action: "risk-management:diagram:create")
    ...DiagramCard_analysis
    diagrams(first: $first, after: $after)
      @connection(key: "RiskAnalysisDiagramsPage_diagrams", filters: []) {
      __id
      edges {
        node {
          id
          ...DiagramCard_diagram
        }
      }
    }
  }
`;

interface RiskAnalysisDiagramsPageProps {
  queryRef: PreloadedQuery<RiskAnalysisDiagramsPageQuery>;
}

export default function RiskAnalysisDiagramsPage({ queryRef }: RiskAnalysisDiagramsPageProps) {
  const data = usePreloadedQuery<RiskAnalysisDiagramsPageQuery>(
    riskAnalysisDiagramsPageQuery,
    queryRef,
  );
  if (data.node?.__typename !== "RiskAnalysis") {
    throw new NotFoundError("Risk analysis not found");
  }

  return <RiskAnalysisDiagramsList analysisKey={data.node} />;
}

interface RiskAnalysisDiagramsListProps {
  analysisKey: RiskAnalysisDiagramsPage_analysis$key;
}

function RiskAnalysisDiagramsList({ analysisKey }: RiskAnalysisDiagramsListProps) {
  const { t } = useTranslation();
  const [createOpen, setCreateOpen] = useState(false);
  const { data: analysis, hasNext, isLoadingNext, loadNext } = usePaginationFragment<
    RiskAnalysisDiagramsPagePaginationQuery,
    RiskAnalysisDiagramsPage_analysis$key
  >(diagramsFragment, analysisKey);
  const { list, sectionHeader, loadMore } = risksPage();
  const { empty, emptyIcon, emptyCopy } = diagramsPage();

  const diagrams = analysis.diagrams?.edges.map(edge => edge.node) ?? [];
  const connectionId = analysis.diagrams?.__id ?? "";

  const createButton = analysis.canCreateDiagram && (
    <Button variant="solid" iconStart={<PlusIcon />} onClick={() => setCreateOpen(true)}>
      {t("diagramFormDialog.title.new")}
    </Button>
  );

  return (
    <div className={list()}>
      <div className={sectionHeader()}>
        <Heading level={2} size={4} weight="medium" highContrast>
          {t("riskAnalysisDetailPage.diagrams")}
        </Heading>
        {diagrams.length > 0 && createButton}
      </div>

      {diagrams.length === 0 && (
        <Card size={2} variant="soft">
          <div className={empty()}>
            <span aria-hidden className={emptyIcon()}><GraphIcon weight="duotone" /></span>
            <div className={emptyCopy()}>
              <Heading level={3} size={3} weight="medium" highContrast>
                {t("riskAnalysisDiagramsPage.empty.title")}
              </Heading>
              <Text size={2}>{t("riskAnalysisDiagramsPage.empty.description")}</Text>
            </div>
            {createButton}
          </div>
        </Card>
      )}

      {diagrams.map(diagram => (
        <DiagramCard
          key={diagram.id}
          diagramKey={diagram}
          analysisKey={analysis}
          connectionId={connectionId}
        />
      ))}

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

      {analysis.canCreateDiagram && (
        <DiagramFormDialog
          open={createOpen}
          onOpenChange={setCreateOpen}
          riskAnalysisId={analysis.id}
          connectionId={connectionId}
        />
      )}
    </div>
  );
}
