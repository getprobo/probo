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

import { ArrowsLeftRightIcon } from "@phosphor-icons/react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DiagramProcessList_analysis$key } from "#/__generated__/core/DiagramProcessList_analysis.graphql";
import type { DiagramProcessList_diagram$key } from "#/__generated__/core/DiagramProcessList_diagram.graphql";

import { DiagramProcessFormDialog } from "./DiagramProcessFormDialog";
import { DiagramProcessListItem } from "./DiagramProcessListItem";
import { DiagramSection } from "./DiagramSection";

const diagramFragment = graphql`
  fragment DiagramProcessList_diagram on RiskAnalysisDiagram {
    processes(first: 100) @connection(key: "RiskAnalysisDiagram_processes", filters: []) {
      __id
      edges {
        node {
          id
          ...DiagramProcessListItem_process
        }
      }
    }
    nodes(first: 100) @connection(key: "RiskAnalysisDiagram_nodes", filters: []) {
      edges {
        node {
          id
        }
      }
    }
    ...DiagramProcessListItem_diagram
    ...DiagramProcessFormDialog_diagram
  }
`;

const analysisFragment = graphql`
  fragment DiagramProcessList_analysis on RiskAnalysis {
    canCreateProcess: permission(action: "risk-management:process:create")
    canUpdateProcess: permission(action: "risk-management:process:update")
    canDeleteProcess: permission(action: "risk-management:process:delete")
    ...DiagramProcessListItem_analysis
  }
`;

interface DiagramProcessListProps {
  diagramKey: DiagramProcessList_diagram$key;
  analysisKey: DiagramProcessList_analysis$key;
}

export function DiagramProcessList({ diagramKey, analysisKey }: DiagramProcessListProps) {
  const { t } = useTranslation();
  const diagram = useFragment(diagramFragment, diagramKey);
  const analysis = useFragment(analysisFragment, analysisKey);
  const [createOpen, setCreateOpen] = useState(false);
  const { canCreateProcess, canUpdateProcess, canDeleteProcess } = analysis;
  const processes = diagram.processes?.edges.map(edge => edge.node) ?? [];
  const connectionId = diagram.processes?.__id ?? "";
  const hasPrerequisite = (diagram.nodes?.edges.length ?? 0) >= 2;
  const emptyDescription = hasPrerequisite
    ? t("diagramCard.empty.processesDescription")
    : t("diagramCard.empty.processesPrerequisite");

  return (
    <>
      <DiagramSection
        title={t("diagramCard.sectionTitle.processes", { count: processes.length })}
        hint={t("diagramCard.hints.processes")}
        columns={[
          t("diagramCard.columns.name"),
          t("diagramCard.columns.from"),
          t("diagramCard.columns.to"),
        ]}
        hasActions={canUpdateProcess || canDeleteProcess}
        empty={processes.length === 0
          ? {
              icon: <ArrowsLeftRightIcon weight="duotone" />,
              title: t("diagramCard.empty.processes"),
              description: canCreateProcess ? emptyDescription : undefined,
            }
          : null}
        addLabel={t("diagramProcessFormDialog.title.new")}
        onAdd={canCreateProcess && hasPrerequisite ? () => setCreateOpen(true) : undefined}
      >
        {processes.map(process => (
          <DiagramProcessListItem
            key={process.id}
            processKey={process}
            diagramKey={diagram}
            analysisKey={analysis}
            connectionId={connectionId}
          />
        ))}
      </DiagramSection>
      <DiagramProcessFormDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        diagramKey={diagram}
        connectionId={connectionId}
      />
    </>
  );
}
