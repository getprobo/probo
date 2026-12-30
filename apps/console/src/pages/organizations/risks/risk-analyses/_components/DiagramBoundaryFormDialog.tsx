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

import type { DiagramBoundaryFormDialog_boundary$key } from "#/__generated__/core/DiagramBoundaryFormDialog_boundary.graphql";
import type { DiagramBoundaryFormDialog_diagram$key } from "#/__generated__/core/DiagramBoundaryFormDialog_diagram.graphql";
import type { DiagramBoundaryFormDialogCreateMutation } from "#/__generated__/core/DiagramBoundaryFormDialogCreateMutation.graphql";
import type { DiagramBoundaryFormDialogUpdateMutation } from "#/__generated__/core/DiagramBoundaryFormDialogUpdateMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { DiagramPartForm } from "./DiagramPartForm";
import { DiagramSelectField } from "./DiagramSelectField";
import { DiagramTextField } from "./DiagramTextField";

const boundaryFragment = graphql`
  fragment DiagramBoundaryFormDialog_boundary on RiskAnalysisBoundary {
    id
    name
    parentBoundaryId
  }
`;

const diagramFragment = graphql`
  fragment DiagramBoundaryFormDialog_diagram on RiskAnalysisDiagram {
    id
    boundaries(first: 100) @connection(key: "RiskAnalysisDiagram_boundaries", filters: []) {
      edges {
        node {
          id
          name
          parentBoundaryId
        }
      }
    }
  }
`;

const createBoundaryMutation = graphql`
  mutation DiagramBoundaryFormDialogCreateMutation(
    $input: CreateRiskAnalysisBoundaryInput!
    $connections: [ID!]!
  ) {
    createRiskAnalysisBoundary(input: $input) {
      riskAnalysisBoundaryEdge @appendEdge(connections: $connections) {
        node {
          ...DiagramBoundaryListItem_boundary
        }
      }
    }
  }
`;

const updateBoundaryMutation = graphql`
  mutation DiagramBoundaryFormDialogUpdateMutation($input: UpdateRiskAnalysisBoundaryInput!) {
    updateRiskAnalysisBoundary(input: $input) {
      riskAnalysisBoundary {
        ...DiagramBoundaryListItem_boundary
      }
    }
  }
`;

const noParent = "none";

type BoundaryFormValues = { name: string; parentBoundaryId: string };

interface BoundaryFormProps {
  onOpenChange: (open: boolean) => void;
  diagramKey: DiagramBoundaryFormDialog_diagram$key;
  // Edits this boundary. Without it, the dialog creates one in `connectionId`.
  boundaryKey?: DiagramBoundaryFormDialog_boundary$key;
  connectionId: string;
}

interface DiagramBoundaryFormDialogProps extends BoundaryFormProps {
  open: boolean;
}

export function DiagramBoundaryFormDialog({ open, ...formProps }: DiagramBoundaryFormDialogProps) {
  return (
    <Dialog open={open} onOpenChange={formProps.onOpenChange}>
      <DialogPopup>
        <BoundaryForm {...formProps} />
      </DialogPopup>
    </Dialog>
  );
}

function BoundaryForm({ onOpenChange, diagramKey, boundaryKey, connectionId }: BoundaryFormProps) {
  const { t } = useTranslation();
  const diagram = useFragment(diagramFragment, diagramKey);
  const boundary = useFragment(boundaryFragment, boundaryKey ?? null);
  const allBoundaries = diagram.boundaries?.edges.map(edge => edge.node) ?? [];
  const excludedIds = new Set<string>();
  if (boundary) {
    excludedIds.add(boundary.id);
    let added = true;
    while (added) {
      added = false;
      for (const candidate of allBoundaries) {
        if (candidate.parentBoundaryId && excludedIds.has(candidate.parentBoundaryId) && !excludedIds.has(candidate.id)) {
          excludedIds.add(candidate.id);
          added = true;
        }
      }
    }
  }
  const parents = allBoundaries.filter(parent => !excludedIds.has(parent.id));
  // Deleting a boundary leaves its ID on the nested boundaries in the Relay store.
  const savedParent = parents.find(parent => parent.id === boundary?.parentBoundaryId);
  const { control, handleSubmit, formState: { isSubmitting } } = useForm<BoundaryFormValues>({
    defaultValues: {
      name: boundary?.name ?? "",
      parentBoundaryId: savedParent?.id ?? noParent,
    },
  });
  const [createBoundary] = useMutation<DiagramBoundaryFormDialogCreateMutation>(createBoundaryMutation, {
    successMessage: t("diagramBoundaryFormDialog.messages.created"),
    errorToast: t("diagramBoundaryFormDialog.errors.create"),
  });
  const [updateBoundary] = useMutation<DiagramBoundaryFormDialogUpdateMutation>(updateBoundaryMutation, {
    successMessage: t("diagramBoundaryFormDialog.messages.updated"),
    errorToast: t("diagramBoundaryFormDialog.errors.update"),
  });

  async function onSubmit(values: BoundaryFormValues) {
    const data = {
      name: values.name.trim(),
      parentBoundaryId: values.parentBoundaryId === noParent ? null : values.parentBoundaryId,
    };
    try {
      if (boundary) {
        await updateBoundary({ variables: { input: { id: boundary.id, ...data } } });
      } else {
        await createBoundary({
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
      title={boundary ? t("diagramBoundaryFormDialog.title.edit") : t("diagramBoundaryFormDialog.title.new")}
      submitLabel={boundary ? t("diagramPartForm.save") : t("diagramBoundaryFormDialog.title.new")}
      loading={isSubmitting}
      onSubmit={event => void handleSubmit(onSubmit)(event)}
    >
      <DiagramTextField
        control={control}
        name="name"
        label={t("diagramPartForm.name")}
      />
      {parents.length > 0 && (
        <DiagramSelectField
          control={control}
          name="parentBoundaryId"
          label={t("diagramBoundaryFormDialog.fields.parent")}
          options={[{ id: noParent, name: t("diagramBoundaryFormDialog.none") }, ...parents]}
        />
      )}
    </DiagramPartForm>
  );
}
