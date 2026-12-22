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

import { ShieldWarningIcon } from "@phosphor-icons/react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DiagramThreatList_analysis$key } from "#/__generated__/core/DiagramThreatList_analysis.graphql";
import type { DiagramThreatList_diagram$key } from "#/__generated__/core/DiagramThreatList_diagram.graphql";

import { DiagramSection } from "./DiagramSection";
import { DiagramThreatFormDialog } from "./DiagramThreatFormDialog";
import { DiagramThreatListItem } from "./DiagramThreatListItem";

const diagramFragment = graphql`
  fragment DiagramThreatList_diagram on RiskAnalysisDiagram {
    threats(first: 100) @connection(key: "RiskAnalysisDiagram_threats", filters: []) {
      __id
      edges {
        node {
          id
          ...DiagramThreatListItem_threat
        }
      }
    }
    processes(first: 100) @connection(key: "RiskAnalysisDiagram_processes", filters: []) {
      edges {
        node {
          id
        }
      }
    }
    ...DiagramThreatListItem_diagram
    ...DiagramThreatFormDialog_diagram
  }
`;

const analysisFragment = graphql`
  fragment DiagramThreatList_analysis on RiskAnalysis {
    canCreateThreat: permission(action: "risk-management:threat:create")
    canUpdateThreat: permission(action: "risk-management:threat:update")
    canDeleteThreat: permission(action: "risk-management:threat:delete")
    ...DiagramThreatListItem_analysis
  }
`;

interface DiagramThreatListProps {
  diagramKey: DiagramThreatList_diagram$key;
  analysisKey: DiagramThreatList_analysis$key;
}

export function DiagramThreatList({ diagramKey, analysisKey }: DiagramThreatListProps) {
  const { t } = useTranslation();
  const diagram = useFragment(diagramFragment, diagramKey);
  const analysis = useFragment(analysisFragment, analysisKey);
  const [createOpen, setCreateOpen] = useState(false);
  const { canCreateThreat, canUpdateThreat, canDeleteThreat } = analysis;
  const threats = diagram.threats?.edges.map(edge => edge.node) ?? [];
  const connectionId = diagram.threats?.__id ?? "";
  const hasPrerequisite = (diagram.processes?.edges.length ?? 0) >= 1;
  const emptyDescription = hasPrerequisite
    ? t("diagramCard.empty.threatsDescription")
    : t("diagramCard.empty.threatsPrerequisite");

  return (
    <>
      <DiagramSection
        title={t("diagramCard.sectionTitle.threats", { count: threats.length })}
        hint={t("diagramCard.hints.threats")}
        columns={[
          t("diagramCard.columns.threat"),
          t("diagramCard.columns.category"),
          t("diagramCard.columns.process"),
        ]}
        hasActions={canUpdateThreat || canDeleteThreat}
        empty={threats.length === 0
          ? {
              icon: <ShieldWarningIcon weight="duotone" />,
              title: t("diagramCard.empty.threats"),
              description: canCreateThreat ? emptyDescription : undefined,
            }
          : null}
        addLabel={t("diagramThreatFormDialog.title.new")}
        onAdd={canCreateThreat && hasPrerequisite ? () => setCreateOpen(true) : undefined}
      >
        {threats.map(threat => (
          <DiagramThreatListItem
            key={threat.id}
            threatKey={threat}
            diagramKey={diagram}
            analysisKey={analysis}
            connectionId={connectionId}
          />
        ))}
      </DiagramSection>
      <DiagramThreatFormDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        diagramKey={diagram}
        connectionId={connectionId}
      />
    </>
  );
}
