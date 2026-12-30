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

import { TrashIcon } from "@phosphor-icons/react";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DiagramScenarioListItem_analysis$key } from "#/__generated__/core/DiagramScenarioListItem_analysis.graphql";
import type { DiagramScenarioListItem_diagram$key } from "#/__generated__/core/DiagramScenarioListItem_diagram.graphql";
import type { DiagramScenarioListItem_scenario$key } from "#/__generated__/core/DiagramScenarioListItem_scenario.graphql";
import type { DiagramScenarioListItemDeleteMutation } from "#/__generated__/core/DiagramScenarioListItemDeleteMutation.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useMutation } from "#/lib/relay/useMutation";

import { diagramSection } from "../diagrams/variants";

import { DiagramPartMenu } from "./DiagramPartMenu";
import { DiagramScenarioFormDialog } from "./DiagramScenarioFormDialog";
import { DiagramScenarioLinks } from "./DiagramScenarioLinks";

const scenarioFragment = graphql`
  fragment DiagramScenarioListItem_scenario on RiskAnalysisScenario {
    id
    name
    risks(first: 100) {
      totalCount
      edges {
        node {
          id
          name
        }
      }
    }
    threats(first: 100) {
      totalCount
      edges {
        node {
          id
          name
        }
      }
    }
    ...DiagramScenarioFormDialog_scenario
  }
`;

const diagramFragment = graphql`
  fragment DiagramScenarioListItem_diagram on RiskAnalysisDiagram {
    ...DiagramScenarioFormDialog_diagram
  }
`;

const analysisFragment = graphql`
  fragment DiagramScenarioListItem_analysis on RiskAnalysis {
    canUpdateScenario: permission(action: "risk-management:scenario:update")
    canDeleteScenario: permission(action: "risk-management:scenario:delete")
    ...DiagramScenarioFormDialog_analysis
  }
`;

const deleteScenarioMutation = graphql`
  mutation DiagramScenarioListItemDeleteMutation(
    $input: DeleteRiskAnalysisScenarioInput!
    $connections: [ID!]!
  ) {
    deleteRiskAnalysisScenario(input: $input) {
      deletedRiskAnalysisScenarioId @deleteEdge(connections: $connections)
    }
  }
`;

interface DiagramScenarioListItemProps {
  scenarioKey: DiagramScenarioListItem_scenario$key;
  diagramKey: DiagramScenarioListItem_diagram$key;
  analysisKey: DiagramScenarioListItem_analysis$key;
  connectionId: string;
}

export function DiagramScenarioListItem(props: DiagramScenarioListItemProps) {
  const { scenarioKey, diagramKey, analysisKey, connectionId } = props;
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const scenario = useFragment(scenarioFragment, scenarioKey);
  const diagram = useFragment(diagramFragment, diagramKey);
  const analysis = useFragment(analysisFragment, analysisKey);
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleteScenario, isDeleting] = useMutation<DiagramScenarioListItemDeleteMutation>(deleteScenarioMutation, {
    successMessage: t("diagramScenarioListItem.messages.deleted"),
    errorToast: t("diagramScenarioListItem.errors.delete"),
  });
  const { nameCell, cell } = diagramSection();
  const { canUpdateScenario, canDeleteScenario } = analysis;

  function handleDelete() {
    void deleteScenario({
      variables: { input: { riskAnalysisScenarioId: scenario.id }, connections: [connectionId] },
    }).then(() => setDeleteOpen(false), () => {});
  }

  return (
    <TableRow>
      <TableRowHeaderCell className={nameCell()}>{scenario.name}</TableRowHeaderCell>
      <TableCell className={cell()}>
        <DiagramScenarioLinks
          totalCount={scenario.risks?.totalCount ?? 0}
          links={scenario.risks?.edges.map(({ node }) => (
            <Link
              key={node.id}
              size={2}
              to={`/organizations/${organizationId}/risk-management/risks/${node.id}`}
            >
              {node.name}
            </Link>
          )) ?? []}
        />
      </TableCell>
      <TableCell className={cell()}>
        <DiagramScenarioLinks
          totalCount={scenario.threats?.totalCount ?? 0}
          links={scenario.threats?.edges.map(({ node }) => (
            <Text key={node.id} size={2} highContrast>{node.name}</Text>
          )) ?? []}
        />
      </TableCell>
      {(canUpdateScenario || canDeleteScenario) && (
        <TableCell interactive justify="end">
          <DiagramPartMenu
            name={scenario.name}
            canUpdate={canUpdateScenario}
            canDelete={canDeleteScenario}
            onEdit={() => setEditOpen(true)}
            onDelete={() => setDeleteOpen(true)}
          />
          <DiagramScenarioFormDialog
            open={editOpen}
            onOpenChange={setEditOpen}
            diagramKey={diagram}
            analysisKey={analysis}
            scenarioKey={scenario}
            connectionId={connectionId}
          />
          <ConfirmDialog
            open={deleteOpen}
            onOpenChange={setDeleteOpen}
            title={t("diagramScenarioListItem.delete.title")}
            description={t("diagramScenarioListItem.delete.description", { name: scenario.name })}
            cancelLabel={t("common.actions.cancel")}
            confirmLabel={t("diagramScenarioListItem.delete.title")}
            confirmIcon={<TrashIcon />}
            loading={isDeleting}
            onConfirm={handleDelete}
          />
        </TableCell>
      )}
    </TableRow>
  );
}
