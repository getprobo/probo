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

import type { DiagramBoundaryListItem_analysis$key } from "#/__generated__/core/DiagramBoundaryListItem_analysis.graphql";
import type { DiagramBoundaryListItem_boundary$key } from "#/__generated__/core/DiagramBoundaryListItem_boundary.graphql";
import type { DiagramBoundaryListItem_diagram$key } from "#/__generated__/core/DiagramBoundaryListItem_diagram.graphql";
import type { DiagramBoundaryListItemDeleteMutation } from "#/__generated__/core/DiagramBoundaryListItemDeleteMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { diagramSection } from "../diagrams/variants";

import { DiagramBoundaryFormDialog } from "./DiagramBoundaryFormDialog";
import { DiagramPartMenu } from "./DiagramPartMenu";

const boundaryFragment = graphql`
  fragment DiagramBoundaryListItem_boundary on RiskAnalysisBoundary {
    id
    name
    parentBoundaryId
    ...DiagramBoundaryFormDialog_boundary
  }
`;

const diagramFragment = graphql`
  fragment DiagramBoundaryListItem_diagram on RiskAnalysisDiagram {
    boundaries(first: 100) @connection(key: "RiskAnalysisDiagram_boundaries", filters: []) {
      edges {
        node {
          id
          name
        }
      }
    }
    ...DiagramBoundaryFormDialog_diagram
  }
`;

const analysisFragment = graphql`
  fragment DiagramBoundaryListItem_analysis on RiskAnalysis {
    canUpdateBoundary: permission(action: "risk-management:boundary:update")
    canDeleteBoundary: permission(action: "risk-management:boundary:delete")
  }
`;

const deleteBoundaryMutation = graphql`
  mutation DiagramBoundaryListItemDeleteMutation(
    $input: DeleteRiskAnalysisBoundaryInput!
    $connections: [ID!]!
  ) {
    deleteRiskAnalysisBoundary(input: $input) {
      deletedRiskAnalysisBoundaryId @deleteEdge(connections: $connections)
    }
  }
`;

interface DiagramBoundaryListItemProps {
  boundaryKey: DiagramBoundaryListItem_boundary$key;
  diagramKey: DiagramBoundaryListItem_diagram$key;
  analysisKey: DiagramBoundaryListItem_analysis$key;
  connectionId: string;
}

export function DiagramBoundaryListItem(props: DiagramBoundaryListItemProps) {
  const { boundaryKey, diagramKey, analysisKey, connectionId } = props;
  const { t } = useTranslation();
  const boundary = useFragment(boundaryFragment, boundaryKey);
  const diagram = useFragment(diagramFragment, diagramKey);
  const { canUpdateBoundary, canDeleteBoundary } = useFragment(analysisFragment, analysisKey);
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleteBoundary, isDeleting] = useMutation<DiagramBoundaryListItemDeleteMutation>(deleteBoundaryMutation, {
    successMessage: t("diagramBoundaryListItem.messages.deleted"),
    errorToast: t("diagramBoundaryListItem.errors.delete"),
  });
  const { nameCell, cell } = diagramSection();
  const boundaries = diagram.boundaries?.edges.map(edge => edge.node) ?? [];

  function handleDelete() {
    void deleteBoundary({
      variables: { input: { riskAnalysisBoundaryId: boundary.id }, connections: [connectionId] },
    }).then(() => setDeleteOpen(false), () => {});
  }

  return (
    <TableRow align="center">
      <TableRowHeaderCell className={nameCell()}>{boundary.name}</TableRowHeaderCell>
      <TableCell className={cell()}>
        {boundaries.find(parent => parent.id === boundary.parentBoundaryId)?.name ?? "—"}
      </TableCell>
      {(canUpdateBoundary || canDeleteBoundary) && (
        <TableCell interactive justify="end">
          <DiagramPartMenu
            name={boundary.name}
            canUpdate={canUpdateBoundary}
            canDelete={canDeleteBoundary}
            onEdit={() => setEditOpen(true)}
            onDelete={() => setDeleteOpen(true)}
          />
          <DiagramBoundaryFormDialog
            open={editOpen}
            onOpenChange={setEditOpen}
            diagramKey={diagram}
            boundaryKey={boundary}
            connectionId={connectionId}
          />
          <ConfirmDialog
            open={deleteOpen}
            onOpenChange={setDeleteOpen}
            title={t("diagramBoundaryListItem.delete.title")}
            description={t("diagramBoundaryListItem.delete.description", { name: boundary.name })}
            cancelLabel={t("common.actions.cancel")}
            confirmLabel={t("diagramBoundaryListItem.delete.title")}
            confirmIcon={<TrashIcon />}
            loading={isDeleting}
            onConfirm={handleDelete}
          />
        </TableCell>
      )}
    </TableRow>
  );
}
