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

import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { useForm } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DiagramNodeFormDialog_diagram$key } from "#/__generated__/core/DiagramNodeFormDialog_diagram.graphql";
import type { DiagramNodeFormDialog_node$key } from "#/__generated__/core/DiagramNodeFormDialog_node.graphql";
import type { DiagramNodeFormDialogCreateMutation } from "#/__generated__/core/DiagramNodeFormDialogCreateMutation.graphql";
import type { DiagramNodeFormDialogUpdateMutation } from "#/__generated__/core/DiagramNodeFormDialogUpdateMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { type NodeType, nodeTypeLabelKey, nodeTypes } from "../diagrams/_lib/nodeType";

import { DiagramPartForm } from "./DiagramPartForm";
import { DiagramSelectField } from "./DiagramSelectField";
import { DiagramTextField } from "./DiagramTextField";

const nodeFragment = graphql`
  fragment DiagramNodeFormDialog_node on RiskAnalysisNode {
    id
    name
    nodeType
    boundaryId
  }
`;

const diagramFragment = graphql`
  fragment DiagramNodeFormDialog_diagram on RiskAnalysisDiagram {
    id
    boundaries(first: 100) @connection(key: "RiskAnalysisDiagram_boundaries", filters: []) {
      edges {
        node {
          id
          name
        }
      }
    }
  }
`;

const createNodeMutation = graphql`
  mutation DiagramNodeFormDialogCreateMutation(
    $input: CreateRiskAnalysisNodeInput!
    $connections: [ID!]!
  ) {
    createRiskAnalysisNode(input: $input) {
      riskAnalysisNodeEdge @appendEdge(connections: $connections) {
        node {
          ...DiagramNodeListItem_node
        }
      }
    }
  }
`;

const updateNodeMutation = graphql`
  mutation DiagramNodeFormDialogUpdateMutation($input: UpdateRiskAnalysisNodeInput!) {
    updateRiskAnalysisNode(input: $input) {
      riskAnalysisNode {
        ...DiagramNodeListItem_node
      }
    }
  }
`;

const noBoundary = "none";

type NodeFormValues = { name: string; nodeType: NodeType; boundaryId: string };

interface NodeFormProps {
  onOpenChange: (open: boolean) => void;
  diagramKey: DiagramNodeFormDialog_diagram$key;
  // Edits this node. Without it, the dialog creates one in `connectionId`.
  nodeKey?: DiagramNodeFormDialog_node$key;
  connectionId: string;
}

interface DiagramNodeFormDialogProps extends NodeFormProps {
  open: boolean;
}

export function DiagramNodeFormDialog({ open, ...formProps }: DiagramNodeFormDialogProps) {
  return (
    <Dialog open={open} onOpenChange={formProps.onOpenChange}>
      <DialogPopup>
        <NodeForm {...formProps} />
      </DialogPopup>
    </Dialog>
  );
}

function NodeForm({ onOpenChange, diagramKey, nodeKey, connectionId }: NodeFormProps) {
  const { t } = useTranslation();
  const diagram = useFragment(diagramFragment, diagramKey);
  const node = useFragment(nodeFragment, nodeKey ?? null);
  const boundaries = diagram.boundaries?.edges.map(edge => edge.node) ?? [];
  // Deleting a boundary leaves its ID on the nodes in the Relay store.
  const savedBoundary = boundaries.find(boundary => boundary.id === node?.boundaryId);
  const { control, handleSubmit, formState: { isSubmitting } } = useForm<NodeFormValues>({
    defaultValues: {
      name: node?.name ?? "",
      nodeType: (node?.nodeType ?? "ASSET"),
      boundaryId: savedBoundary?.id ?? noBoundary,
    },
  });
  const [createNode] = useMutation<DiagramNodeFormDialogCreateMutation>(createNodeMutation, {
    successMessage: t("diagramNodeFormDialog.messages.created"),
    errorToast: t("diagramNodeFormDialog.errors.create"),
  });
  const [updateNode] = useMutation<DiagramNodeFormDialogUpdateMutation>(updateNodeMutation, {
    successMessage: t("diagramNodeFormDialog.messages.updated"),
    errorToast: t("diagramNodeFormDialog.errors.update"),
  });

  async function onSubmit(values: NodeFormValues) {
    const data = {
      name: values.name.trim(),
      nodeType: values.nodeType,
      boundaryId: values.boundaryId === noBoundary ? null : values.boundaryId,
    };
    try {
      if (node) {
        await updateNode({ variables: { input: { id: node.id, ...data } } });
      } else {
        await createNode({
          variables: {
            input: { riskAnalysisDiagramId: diagram.id, ...data },
            connections: [connectionId],
          },
        });
      }
      onOpenChange(false);
    } catch {
      // useMutation shows the error. The dialog stays open to retry.
    }
  }

  return (
    <DiagramPartForm
      title={node ? t("diagramNodeFormDialog.title.edit") : t("diagramNodeFormDialog.title.new")}
      submitLabel={node ? t("diagramPartForm.save") : t("diagramNodeFormDialog.title.new")}
      loading={isSubmitting}
      onSubmit={event => void handleSubmit(onSubmit)(event)}
    >
      <DiagramSelectField
        control={control}
        name="nodeType"
        label={t("diagramNodeFormDialog.fields.type")}
        options={nodeTypes.map(nodeType => ({ id: nodeType, name: t(nodeTypeLabelKey(nodeType)) }))}
        required
      />
      <DiagramTextField
        control={control}
        name="name"
        label={t("diagramPartForm.name")}
      />
      {boundaries.length > 0 && (
        <DiagramSelectField
          control={control}
          name="boundaryId"
          label={t("diagramNodeFormDialog.fields.boundary")}
          options={[{ id: noBoundary, name: t("diagramNodeFormDialog.none") }, ...boundaries]}
        />
      )}
    </DiagramPartForm>
  );
}
