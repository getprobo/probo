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
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DiagramThreatListItem_analysis$key } from "#/__generated__/core/DiagramThreatListItem_analysis.graphql";
import type { DiagramThreatListItem_diagram$key } from "#/__generated__/core/DiagramThreatListItem_diagram.graphql";
import type { DiagramThreatListItem_threat$key } from "#/__generated__/core/DiagramThreatListItem_threat.graphql";
import type { DiagramThreatListItemDeleteMutation } from "#/__generated__/core/DiagramThreatListItemDeleteMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { removeThreatLinks } from "../diagrams/_lib/diagramStore";
import { diagramSection } from "../diagrams/variants";

import { DiagramPartMenu } from "./DiagramPartMenu";
import { DiagramThreatFormDialog } from "./DiagramThreatFormDialog";

const threatFragment = graphql`
  fragment DiagramThreatListItem_threat on RiskAnalysisThreat {
    id
    name
    category
    processId
    ...DiagramThreatFormDialog_threat
  }
`;

const diagramFragment = graphql`
  fragment DiagramThreatListItem_diagram on RiskAnalysisDiagram {
    id
    processes(first: 100) @connection(key: "RiskAnalysisDiagram_processes", filters: []) {
      edges {
        node {
          id
          name
        }
      }
    }
    ...DiagramThreatFormDialog_diagram
  }
`;

const analysisFragment = graphql`
  fragment DiagramThreatListItem_analysis on RiskAnalysis {
    canUpdateThreat: permission(action: "risk-management:threat:update")
    canDeleteThreat: permission(action: "risk-management:threat:delete")
  }
`;

const deleteThreatMutation = graphql`
  mutation DiagramThreatListItemDeleteMutation(
    $input: DeleteRiskAnalysisThreatInput!
    $connections: [ID!]!
  ) {
    deleteRiskAnalysisThreat(input: $input) {
      deletedRiskAnalysisThreatId @deleteEdge(connections: $connections)
    }
  }
`;

interface DiagramThreatListItemProps {
  threatKey: DiagramThreatListItem_threat$key;
  diagramKey: DiagramThreatListItem_diagram$key;
  analysisKey: DiagramThreatListItem_analysis$key;
  connectionId: string;
}

export function DiagramThreatListItem(props: DiagramThreatListItemProps) {
  const { threatKey, diagramKey, analysisKey, connectionId } = props;
  const { t } = useTranslation();
  const threat = useFragment(threatFragment, threatKey);
  const diagram = useFragment(diagramFragment, diagramKey);
  const { canUpdateThreat, canDeleteThreat } = useFragment(analysisFragment, analysisKey);
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleteThreat, isDeleting] = useMutation<DiagramThreatListItemDeleteMutation>(deleteThreatMutation, {
    successMessage: t("diagramThreatListItem.messages.deleted"),
    errorToast: t("diagramThreatListItem.errors.delete"),
  });
  const { nameCell, cell } = diagramSection();
  const processes = diagram.processes?.edges.map(edge => edge.node) ?? [];

  function handleDelete() {
    void deleteThreat({
      variables: { input: { riskAnalysisThreatId: threat.id }, connections: [connectionId] },
      updater: store => removeThreatLinks(store, diagram.id, threat.id),
    }).then(() => setDeleteOpen(false), () => {});
  }

  return (
    <TableRow align="center">
      <TableRowHeaderCell className={nameCell()}>{threat.name}</TableRowHeaderCell>
      <TableCell className={cell()}>{threat.category}</TableCell>
      <TableCell className={cell()}>
        {processes.find(process => process.id === threat.processId)?.name ?? "—"}
      </TableCell>
      {(canUpdateThreat || canDeleteThreat) && (
        <TableCell interactive justify="end">
          <DiagramPartMenu
            name={threat.name}
            canUpdate={canUpdateThreat}
            canDelete={canDeleteThreat}
            onEdit={() => setEditOpen(true)}
            onDelete={() => setDeleteOpen(true)}
          />
          <DiagramThreatFormDialog
            open={editOpen}
            onOpenChange={setEditOpen}
            diagramKey={diagram}
            threatKey={threat}
            connectionId={connectionId}
          />
          <ConfirmDialog
            open={deleteOpen}
            onOpenChange={setDeleteOpen}
            title={t("diagramThreatListItem.delete.title")}
            description={t("diagramThreatListItem.delete.description", { name: threat.name })}
            cancelLabel={t("common.actions.cancel")}
            confirmLabel={t("diagramThreatListItem.delete.title")}
            confirmIcon={<TrashIcon />}
            loading={isDeleting}
            onConfirm={handleDelete}
          />
        </TableCell>
      )}
    </TableRow>
  );
}
