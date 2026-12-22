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
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DiagramNodeListItem_analysis$key } from "#/__generated__/core/DiagramNodeListItem_analysis.graphql";
import type { DiagramNodeListItem_diagram$key } from "#/__generated__/core/DiagramNodeListItem_diagram.graphql";
import type { DiagramNodeListItem_node$key } from "#/__generated__/core/DiagramNodeListItem_node.graphql";
import type { DiagramNodeListItemDeleteMutation } from "#/__generated__/core/DiagramNodeListItemDeleteMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { removeNodeProcesses } from "../diagrams/_lib/diagramStore";
import { nodeTypeLabelKey } from "../diagrams/_lib/nodeType";
import { diagramSection } from "../diagrams/variants";

import { DiagramNodeFormDialog } from "./DiagramNodeFormDialog";
import { DiagramPartMenu } from "./DiagramPartMenu";

const nodeFragment = graphql`
  fragment DiagramNodeListItem_node on RiskAnalysisNode {
    id
    name
    nodeType
    boundaryId
    ...DiagramNodeFormDialog_node
  }
`;

const diagramFragment = graphql`
  fragment DiagramNodeListItem_diagram on RiskAnalysisDiagram {
    id
    boundaries(first: 100) @connection(key: "RiskAnalysisDiagram_boundaries", filters: []) {
      edges {
        node {
          id
          name
        }
      }
    }
    ...DiagramNodeFormDialog_diagram
  }
`;

const analysisFragment = graphql`
  fragment DiagramNodeListItem_analysis on RiskAnalysis {
    canUpdateNode: permission(action: "risk-management:node:update")
    canDeleteNode: permission(action: "risk-management:node:delete")
  }
`;

const deleteNodeMutation = graphql`
  mutation DiagramNodeListItemDeleteMutation(
    $input: DeleteRiskAnalysisNodeInput!
    $connections: [ID!]!
  ) {
    deleteRiskAnalysisNode(input: $input) {
      deletedRiskAnalysisNodeId @deleteEdge(connections: $connections)
    }
  }
`;

interface DiagramNodeListItemProps {
  nodeKey: DiagramNodeListItem_node$key;
  diagramKey: DiagramNodeListItem_diagram$key;
  analysisKey: DiagramNodeListItem_analysis$key;
  connectionId: string;
}

export function DiagramNodeListItem(props: DiagramNodeListItemProps) {
  const { nodeKey, diagramKey, analysisKey, connectionId } = props;
  const { t } = useTranslation();
  const node = useFragment(nodeFragment, nodeKey);
  const diagram = useFragment(diagramFragment, diagramKey);
  const { canUpdateNode, canDeleteNode } = useFragment(analysisFragment, analysisKey);
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleteNode, isDeleting] = useMutation<DiagramNodeListItemDeleteMutation>(deleteNodeMutation, {
    successMessage: t("diagramNodeListItem.messages.deleted"),
    errorToast: t("diagramNodeListItem.errors.delete"),
  });
  const { nameCell, cell } = diagramSection();
  const boundaries = diagram.boundaries?.edges.map(edge => edge.node) ?? [];

  function handleDelete() {
    void deleteNode({
      variables: { input: { riskAnalysisNodeId: node.id }, connections: [connectionId] },
      updater: store => removeNodeProcesses(store, diagram.id, node.id),
    }).then(() => setDeleteOpen(false), () => {});
  }

  return (
    <TableRow align="center">
      <TableRowHeaderCell className={nameCell()}>{node.name}</TableRowHeaderCell>
      <TableCell>
        <Badge size={1} variant="soft" color="neutral">{t(nodeTypeLabelKey(node.nodeType))}</Badge>
      </TableCell>
      <TableCell className={cell()}>
        {boundaries.find(boundary => boundary.id === node.boundaryId)?.name ?? "—"}
      </TableCell>
      {(canUpdateNode || canDeleteNode) && (
        <TableCell interactive justify="end">
          <DiagramPartMenu
            name={node.name}
            canUpdate={canUpdateNode}
            canDelete={canDeleteNode}
            onEdit={() => setEditOpen(true)}
            onDelete={() => setDeleteOpen(true)}
          />
          <DiagramNodeFormDialog
            open={editOpen}
            onOpenChange={setEditOpen}
            diagramKey={diagram}
            nodeKey={node}
            connectionId={connectionId}
          />
          <ConfirmDialog
            open={deleteOpen}
            onOpenChange={setDeleteOpen}
            title={t("diagramNodeListItem.delete.title")}
            description={t("diagramNodeListItem.delete.description", { name: node.name })}
            cancelLabel={t("common.actions.cancel")}
            confirmLabel={t("diagramNodeListItem.delete.title")}
            confirmIcon={<TrashIcon />}
            loading={isDeleting}
            onConfirm={handleDelete}
          />
        </TableCell>
      )}
    </TableRow>
  );
}
