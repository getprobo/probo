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

import { CirclesThreeIcon } from "@phosphor-icons/react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DiagramNodeList_analysis$key } from "#/__generated__/core/DiagramNodeList_analysis.graphql";
import type { DiagramNodeList_diagram$key } from "#/__generated__/core/DiagramNodeList_diagram.graphql";

import { DiagramNodeFormDialog } from "./DiagramNodeFormDialog";
import { DiagramNodeListItem } from "./DiagramNodeListItem";
import { DiagramSection } from "./DiagramSection";

const diagramFragment = graphql`
  fragment DiagramNodeList_diagram on RiskAnalysisDiagram {
    nodes(first: 100) @connection(key: "RiskAnalysisDiagram_nodes", filters: []) {
      __id
      edges {
        node {
          id
          ...DiagramNodeListItem_node
        }
      }
    }
    ...DiagramNodeListItem_diagram
    ...DiagramNodeFormDialog_diagram
  }
`;

const analysisFragment = graphql`
  fragment DiagramNodeList_analysis on RiskAnalysis {
    canCreateNode: permission(action: "risk-management:node:create")
    canUpdateNode: permission(action: "risk-management:node:update")
    canDeleteNode: permission(action: "risk-management:node:delete")
    ...DiagramNodeListItem_analysis
  }
`;

interface DiagramNodeListProps {
  diagramKey: DiagramNodeList_diagram$key;
  analysisKey: DiagramNodeList_analysis$key;
}

export function DiagramNodeList({ diagramKey, analysisKey }: DiagramNodeListProps) {
  const { t } = useTranslation();
  const diagram = useFragment(diagramFragment, diagramKey);
  const analysis = useFragment(analysisFragment, analysisKey);
  const [createOpen, setCreateOpen] = useState(false);
  const { canCreateNode, canUpdateNode, canDeleteNode } = analysis;
  const nodes = diagram.nodes?.edges.map(edge => edge.node) ?? [];
  const connectionId = diagram.nodes?.__id ?? "";

  return (
    <>
      <DiagramSection
        title={t("diagramCard.sectionTitle.nodes", { count: nodes.length })}
        hint={t("diagramCard.hints.nodes")}
        columns={[
          t("diagramCard.columns.name"),
          t("diagramCard.columns.type"),
          t("diagramCard.columns.boundary"),
        ]}
        hasActions={canUpdateNode || canDeleteNode}
        empty={nodes.length === 0
          ? {
              icon: <CirclesThreeIcon weight="duotone" />,
              title: t("diagramCard.empty.nodes"),
              description: canCreateNode ? t("diagramCard.empty.nodesDescription") : undefined,
            }
          : null}
        addLabel={t("diagramNodeFormDialog.title.new")}
        onAdd={canCreateNode ? () => setCreateOpen(true) : undefined}
      >
        {nodes.map(node => (
          <DiagramNodeListItem
            key={node.id}
            nodeKey={node}
            diagramKey={diagram}
            analysisKey={analysis}
            connectionId={connectionId}
          />
        ))}
      </DiagramSection>
      <DiagramNodeFormDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        diagramKey={diagram}
        connectionId={connectionId}
      />
    </>
  );
}
