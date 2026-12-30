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

import type { DiagramProcessListItem_analysis$key } from "#/__generated__/core/DiagramProcessListItem_analysis.graphql";
import type { DiagramProcessListItem_diagram$key } from "#/__generated__/core/DiagramProcessListItem_diagram.graphql";
import type { DiagramProcessListItem_process$key } from "#/__generated__/core/DiagramProcessListItem_process.graphql";
import type { DiagramProcessListItemDeleteMutation } from "#/__generated__/core/DiagramProcessListItemDeleteMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { removeProcessThreats } from "../diagrams/_lib/diagramStore";
import { diagramSection } from "../diagrams/variants";

import { DiagramPartMenu } from "./DiagramPartMenu";
import { DiagramProcessFormDialog } from "./DiagramProcessFormDialog";

const processFragment = graphql`
  fragment DiagramProcessListItem_process on RiskAnalysisProcess {
    id
    name
    sourceNodeId
    targetNodeId
    ...DiagramProcessFormDialog_process
  }
`;

const diagramFragment = graphql`
  fragment DiagramProcessListItem_diagram on RiskAnalysisDiagram {
    id
    nodes(first: 100) @connection(key: "RiskAnalysisDiagram_nodes", filters: []) {
      edges {
        node {
          id
          name
        }
      }
    }
    ...DiagramProcessFormDialog_diagram
  }
`;

const analysisFragment = graphql`
  fragment DiagramProcessListItem_analysis on RiskAnalysis {
    canUpdateProcess: permission(action: "risk-management:process:update")
    canDeleteProcess: permission(action: "risk-management:process:delete")
  }
`;

const deleteProcessMutation = graphql`
  mutation DiagramProcessListItemDeleteMutation(
    $input: DeleteRiskAnalysisProcessInput!
    $connections: [ID!]!
  ) {
    deleteRiskAnalysisProcess(input: $input) {
      deletedRiskAnalysisProcessId @deleteEdge(connections: $connections)
    }
  }
`;

interface DiagramProcessListItemProps {
  processKey: DiagramProcessListItem_process$key;
  diagramKey: DiagramProcessListItem_diagram$key;
  analysisKey: DiagramProcessListItem_analysis$key;
  connectionId: string;
}

export function DiagramProcessListItem(props: DiagramProcessListItemProps) {
  const { processKey, diagramKey, analysisKey, connectionId } = props;
  const { t } = useTranslation();
  const process = useFragment(processFragment, processKey);
  const diagram = useFragment(diagramFragment, diagramKey);
  const { canUpdateProcess, canDeleteProcess } = useFragment(analysisFragment, analysisKey);
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleteProcess, isDeleting] = useMutation<DiagramProcessListItemDeleteMutation>(deleteProcessMutation, {
    successMessage: t("diagramProcessListItem.messages.deleted"),
    errorToast: t("diagramProcessListItem.errors.delete"),
  });
  const { nameCell, cell } = diagramSection();
  const nodes = diagram.nodes?.edges.map(edge => edge.node) ?? [];

  function handleDelete() {
    void deleteProcess({
      variables: { input: { riskAnalysisProcessId: process.id }, connections: [connectionId] },
      updater: store => removeProcessThreats(store, diagram.id, process.id),
    }).then(() => setDeleteOpen(false), () => {});
  }

  return (
    <TableRow align="center">
      <TableRowHeaderCell className={nameCell()}>{process.name}</TableRowHeaderCell>
      <TableCell className={cell()}>
        {nodes.find(node => node.id === process.sourceNodeId)?.name ?? "—"}
      </TableCell>
      <TableCell className={cell()}>
        {nodes.find(node => node.id === process.targetNodeId)?.name ?? "—"}
      </TableCell>
      {(canUpdateProcess || canDeleteProcess) && (
        <TableCell interactive justify="end">
          <DiagramPartMenu
            name={process.name}
            canUpdate={canUpdateProcess}
            canDelete={canDeleteProcess}
            onEdit={() => setEditOpen(true)}
            onDelete={() => setDeleteOpen(true)}
          />
          <DiagramProcessFormDialog
            open={editOpen}
            onOpenChange={setEditOpen}
            diagramKey={diagram}
            processKey={process}
            connectionId={connectionId}
          />
          <ConfirmDialog
            open={deleteOpen}
            onOpenChange={setDeleteOpen}
            title={t("diagramProcessListItem.delete.title")}
            description={t("diagramProcessListItem.delete.description", { name: process.name })}
            cancelLabel={t("common.actions.cancel")}
            confirmLabel={t("diagramProcessListItem.delete.title")}
            confirmIcon={<TrashIcon />}
            loading={isDeleting}
            onConfirm={handleDelete}
          />
        </TableCell>
      )}
    </TableRow>
  );
}
