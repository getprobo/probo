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

import { PathIcon } from "@phosphor-icons/react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DiagramScenarioList_analysis$key } from "#/__generated__/core/DiagramScenarioList_analysis.graphql";
import type { DiagramScenarioList_diagram$key } from "#/__generated__/core/DiagramScenarioList_diagram.graphql";

import { DiagramScenarioFormDialog } from "./DiagramScenarioFormDialog";
import { DiagramScenarioListItem } from "./DiagramScenarioListItem";
import { DiagramSection } from "./DiagramSection";

const diagramFragment = graphql`
  fragment DiagramScenarioList_diagram on RiskAnalysisDiagram {
    scenarios(first: 100) @connection(key: "RiskAnalysisDiagram_scenarios", filters: []) {
      __id
      edges {
        node {
          id
          ...DiagramScenarioListItem_scenario
        }
      }
    }
    ...DiagramScenarioListItem_diagram
    ...DiagramScenarioFormDialog_diagram
  }
`;

const analysisFragment = graphql`
  fragment DiagramScenarioList_analysis on RiskAnalysis {
    canCreateScenario: permission(action: "risk-management:scenario:create")
    canUpdateScenario: permission(action: "risk-management:scenario:update")
    canDeleteScenario: permission(action: "risk-management:scenario:delete")
    ...DiagramScenarioListItem_analysis
    ...DiagramScenarioFormDialog_analysis
  }
`;

interface DiagramScenarioListProps {
  diagramKey: DiagramScenarioList_diagram$key;
  analysisKey: DiagramScenarioList_analysis$key;
}

export function DiagramScenarioList({ diagramKey, analysisKey }: DiagramScenarioListProps) {
  const { t } = useTranslation();
  const diagram = useFragment(diagramFragment, diagramKey);
  const analysis = useFragment(analysisFragment, analysisKey);
  const [createOpen, setCreateOpen] = useState(false);
  const { canCreateScenario, canUpdateScenario, canDeleteScenario } = analysis;
  const scenarios = diagram.scenarios?.edges.map(edge => edge.node) ?? [];
  const connectionId = diagram.scenarios?.__id ?? "";

  return (
    <>
      <DiagramSection
        title={t("diagramCard.sectionTitle.scenarios", { count: scenarios.length })}
        hint={t("diagramCard.hints.scenarios")}
        columns={[
          t("diagramCard.columns.scenario"),
          t("diagramCard.columns.risks"),
          t("diagramCard.columns.threats"),
        ]}
        hasActions={canUpdateScenario || canDeleteScenario}
        empty={scenarios.length === 0
          ? {
              icon: <PathIcon weight="duotone" />,
              title: t("diagramCard.empty.scenarios"),
              description: canCreateScenario ? t("diagramCard.empty.scenariosDescription") : undefined,
            }
          : null}
        addLabel={t("diagramScenarioFormDialog.title.new")}
        onAdd={canCreateScenario ? () => setCreateOpen(true) : undefined}
      >
        {scenarios.map(scenario => (
          <DiagramScenarioListItem
            key={scenario.id}
            scenarioKey={scenario}
            diagramKey={diagram}
            analysisKey={analysis}
            connectionId={connectionId}
          />
        ))}
      </DiagramSection>
      <DiagramScenarioFormDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        diagramKey={diagram}
        analysisKey={analysis}
        connectionId={connectionId}
      />
    </>
  );
}
