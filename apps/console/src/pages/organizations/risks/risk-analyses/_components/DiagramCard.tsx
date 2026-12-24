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

import { CaretRightIcon, TrashIcon } from "@phosphor-icons/react";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Collapsible } from "@probo/ui/src/v2/Collapsible/Collapsible";
import { CollapsiblePanel } from "@probo/ui/src/v2/Collapsible/CollapsiblePanel";
import { CollapsibleTrigger } from "@probo/ui/src/v2/Collapsible/CollapsibleTrigger";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DiagramCard_analysis$key } from "#/__generated__/core/DiagramCard_analysis.graphql";
import type { DiagramCard_diagram$key } from "#/__generated__/core/DiagramCard_diagram.graphql";
import type { DiagramCardDeleteMutation } from "#/__generated__/core/DiagramCardDeleteMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { diagramCard } from "../diagrams/variants";

import { AnalysisSectionError } from "./AnalysisSectionError";
import { DiagramBoundaryList } from "./DiagramBoundaryList";
import { DiagramChart } from "./DiagramChart";
import { DiagramFormDialog } from "./DiagramFormDialog";
import { DiagramNodeList } from "./DiagramNodeList";
import { DiagramPartMenu } from "./DiagramPartMenu";
import { DiagramProcessList } from "./DiagramProcessList";
import { DiagramScenarioList } from "./DiagramScenarioList";
import { DiagramThreatList } from "./DiagramThreatList";

const diagramFragment = graphql`
  fragment DiagramCard_diagram on RiskAnalysisDiagram {
    id
    name
    nodes(first: 100) @connection(key: "RiskAnalysisDiagram_nodes", filters: []) {
      edges { __typename }
    }
    processes(first: 100) @connection(key: "RiskAnalysisDiagram_processes", filters: []) {
      edges { __typename }
    }
    threats(first: 100) @connection(key: "RiskAnalysisDiagram_threats", filters: []) {
      edges { __typename }
    }
    scenarios(first: 100) @connection(key: "RiskAnalysisDiagram_scenarios", filters: []) {
      edges { __typename }
    }
    ...DiagramFormDialog_diagram
    ...DiagramChart_diagram
    ...DiagramScenarioList_diagram
    ...DiagramNodeList_diagram
    ...DiagramProcessList_diagram
    ...DiagramBoundaryList_diagram
    ...DiagramThreatList_diagram
  }
`;

// The parts of a diagram have no permission field. Their policies depend only
// on the organization and role, so the analysis gives the same answer.
const analysisFragment = graphql`
  fragment DiagramCard_analysis on RiskAnalysis {
    canUpdateDiagram: permission(action: "risk-management:diagram:update")
    canDeleteDiagram: permission(action: "risk-management:diagram:delete")
    ...DiagramScenarioList_analysis
    ...DiagramNodeList_analysis
    ...DiagramProcessList_analysis
    ...DiagramBoundaryList_analysis
    ...DiagramThreatList_analysis
  }
`;

const deleteDiagramMutation = graphql`
  mutation DiagramCardDeleteMutation(
    $input: DeleteRiskAnalysisDiagramInput!
    $connections: [ID!]!
  ) {
    deleteRiskAnalysisDiagram(input: $input) {
      deletedRiskAnalysisDiagramId @deleteEdge(connections: $connections)
    }
  }
`;

interface DiagramCardProps {
  diagramKey: DiagramCard_diagram$key;
  analysisKey: DiagramCard_analysis$key;
  connectionId: string;
}

export function DiagramCard(props: DiagramCardProps) {
  return (
    <AnalysisSectionError>
      <DiagramCardContent {...props} />
    </AnalysisSectionError>
  );
}

function DiagramCardContent({ diagramKey, analysisKey, connectionId }: DiagramCardProps) {
  const { t } = useTranslation();
  const diagram = useFragment(diagramFragment, diagramKey);
  const analysis = useFragment(analysisFragment, analysisKey);
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleteDiagram, isDeleting] = useMutation<DiagramCardDeleteMutation>(deleteDiagramMutation, {
    successMessage: t("diagramCard.messages.deleted"),
    errorToast: t("diagramCard.errors.delete"),
  });
  const { header, intro, trigger, caret, name, panel, body, structure, columns } = diagramCard();

  function handleDelete() {
    void deleteDiagram({
      variables: { input: { riskAnalysisDiagramId: diagram.id }, connections: [connectionId] },
    }).then(() => setDeleteOpen(false), () => {});
  }

  return (
    <Card size={2} variant="soft">
      <Collapsible defaultOpen>
        <div className={header()}>
          <div className={intro()}>
            <Heading level={3} size={3} weight="medium" highContrast>
              <CollapsibleTrigger className={trigger()}>
                <CaretRightIcon className={caret()} aria-hidden />
                <span className={name()}>{diagram.name}</span>
              </CollapsibleTrigger>
            </Heading>
            <Text size={2}>
              {t("diagramCard.summary", {
                nodes: diagram.nodes?.edges.length ?? 0,
                processes: diagram.processes?.edges.length ?? 0,
                threats: diagram.threats?.edges.length ?? 0,
                scenarios: diagram.scenarios?.edges.length ?? 0,
              })}
            </Text>
          </div>
          <DiagramPartMenu
            name={diagram.name}
            canUpdate={analysis.canUpdateDiagram}
            canDelete={analysis.canDeleteDiagram}
            onEdit={() => setEditOpen(true)}
            onDelete={() => setDeleteOpen(true)}
          />
        </div>
        <CollapsiblePanel className={panel()}>
          <div className={body()}>
            <DiagramChart diagramKey={diagram} />
            <DiagramScenarioList diagramKey={diagram} analysisKey={analysis} />
            <Collapsible className={structure()}>
              <div className={intro()}>
                <Heading level={4} size={2} weight="medium" highContrast>
                  <CollapsibleTrigger className={trigger()}>
                    <CaretRightIcon className={caret()} aria-hidden />
                    <span className={name()}>{t("diagramCard.schema.title")}</span>
                  </CollapsibleTrigger>
                </Heading>
                <Text size={2}>{t("diagramCard.schema.hint")}</Text>
              </div>
              <CollapsiblePanel className={panel()}>
                <div className={body()}>
                  <div className={columns()}>
                    <DiagramNodeList diagramKey={diagram} analysisKey={analysis} />
                    <DiagramProcessList diagramKey={diagram} analysisKey={analysis} />
                  </div>
                  <DiagramBoundaryList diagramKey={diagram} analysisKey={analysis} />
                  <DiagramThreatList diagramKey={diagram} analysisKey={analysis} />
                </div>
              </CollapsiblePanel>
            </Collapsible>
          </div>
        </CollapsiblePanel>
      </Collapsible>

      <DiagramFormDialog
        open={editOpen}
        onOpenChange={setEditOpen}
        diagramKey={diagram}
        connectionId={connectionId}
      />
      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title={t("diagramCard.delete.title")}
        description={t("diagramCard.delete.description", { name: diagram.name })}
        cancelLabel={t("common.actions.cancel")}
        confirmLabel={t("diagramCard.delete.title")}
        confirmIcon={<TrashIcon />}
        loading={isDeleting}
        onConfirm={handleDelete}
      />
    </Card>
  );
}
