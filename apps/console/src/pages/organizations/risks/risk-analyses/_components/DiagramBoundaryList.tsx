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

import { BoundingBoxIcon } from "@phosphor-icons/react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DiagramBoundaryList_analysis$key } from "#/__generated__/core/DiagramBoundaryList_analysis.graphql";
import type { DiagramBoundaryList_diagram$key } from "#/__generated__/core/DiagramBoundaryList_diagram.graphql";

import { DiagramBoundaryFormDialog } from "./DiagramBoundaryFormDialog";
import { DiagramBoundaryListItem } from "./DiagramBoundaryListItem";
import { DiagramSection } from "./DiagramSection";

const diagramFragment = graphql`
  fragment DiagramBoundaryList_diagram on RiskAnalysisDiagram {
    boundaries(first: 100) @connection(key: "RiskAnalysisDiagram_boundaries", filters: []) {
      __id
      edges {
        node {
          id
          ...DiagramBoundaryListItem_boundary
        }
      }
    }
    ...DiagramBoundaryListItem_diagram
    ...DiagramBoundaryFormDialog_diagram
  }
`;

const analysisFragment = graphql`
  fragment DiagramBoundaryList_analysis on RiskAnalysis {
    canCreateBoundary: permission(action: "risk-management:boundary:create")
    canUpdateBoundary: permission(action: "risk-management:boundary:update")
    canDeleteBoundary: permission(action: "risk-management:boundary:delete")
    ...DiagramBoundaryListItem_analysis
  }
`;

interface DiagramBoundaryListProps {
  diagramKey: DiagramBoundaryList_diagram$key;
  analysisKey: DiagramBoundaryList_analysis$key;
}

export function DiagramBoundaryList({ diagramKey, analysisKey }: DiagramBoundaryListProps) {
  const { t } = useTranslation();
  const diagram = useFragment(diagramFragment, diagramKey);
  const analysis = useFragment(analysisFragment, analysisKey);
  const [createOpen, setCreateOpen] = useState(false);
  const { canCreateBoundary, canUpdateBoundary, canDeleteBoundary } = analysis;
  const boundaries = diagram.boundaries?.edges.map(edge => edge.node) ?? [];
  const connectionId = diagram.boundaries?.__id ?? "";

  return (
    <>
      <DiagramSection
        title={t("diagramCard.sectionTitle.boundaries", { count: boundaries.length })}
        hint={t("diagramCard.hints.boundaries")}
        columns={[
          t("diagramCard.columns.name"),
          t("diagramCard.columns.parent"),
        ]}
        hasActions={canUpdateBoundary || canDeleteBoundary}
        empty={boundaries.length === 0
          ? {
              icon: <BoundingBoxIcon weight="duotone" />,
              title: t("diagramCard.empty.boundaries"),
              description: canCreateBoundary ? t("diagramCard.empty.boundariesDescription") : undefined,
            }
          : null}
        addLabel={t("diagramBoundaryFormDialog.title.new")}
        onAdd={canCreateBoundary ? () => setCreateOpen(true) : undefined}
      >
        {boundaries.map(boundary => (
          <DiagramBoundaryListItem
            key={boundary.id}
            boundaryKey={boundary}
            diagramKey={diagram}
            analysisKey={analysis}
            connectionId={connectionId}
          />
        ))}
      </DiagramSection>
      <DiagramBoundaryFormDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        diagramKey={diagram}
        connectionId={connectionId}
      />
    </>
  );
}
