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

import type { DiagramFormDialog_diagram$key } from "#/__generated__/core/DiagramFormDialog_diagram.graphql";
import type { DiagramFormDialogCreateMutation } from "#/__generated__/core/DiagramFormDialogCreateMutation.graphql";
import type { DiagramFormDialogUpdateMutation } from "#/__generated__/core/DiagramFormDialogUpdateMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { DiagramPartForm } from "./DiagramPartForm";
import { DiagramTextField } from "./DiagramTextField";

const diagramFragment = graphql`
  fragment DiagramFormDialog_diagram on RiskAnalysisDiagram {
    id
    name
  }
`;

const createDiagramMutation = graphql`
  mutation DiagramFormDialogCreateMutation(
    $input: CreateRiskAnalysisDiagramInput!
    $connections: [ID!]!
  ) {
    createRiskAnalysisDiagram(input: $input) {
      riskAnalysisDiagramEdge @appendEdge(connections: $connections) {
        node {
          ...DiagramCard_diagram
        }
      }
    }
  }
`;

const updateDiagramMutation = graphql`
  mutation DiagramFormDialogUpdateMutation($input: UpdateRiskAnalysisDiagramInput!) {
    updateRiskAnalysisDiagram(input: $input) {
      riskAnalysisDiagram {
        ...DiagramFormDialog_diagram
      }
    }
  }
`;

interface DiagramFormProps {
  onOpenChange: (open: boolean) => void;
  riskAnalysisId?: string;
  connectionId: string;
  // Edits this diagram. Without it, the dialog creates one in `riskAnalysisId`.
  diagramKey?: DiagramFormDialog_diagram$key;
}

interface DiagramFormDialogProps extends DiagramFormProps {
  open: boolean;
}

export function DiagramFormDialog({ open, ...formProps }: DiagramFormDialogProps) {
  return (
    <Dialog open={open} onOpenChange={formProps.onOpenChange}>
      <DialogPopup>
        <DiagramForm {...formProps} />
      </DialogPopup>
    </Dialog>
  );
}

function DiagramForm({ onOpenChange, riskAnalysisId, connectionId, diagramKey }: DiagramFormProps) {
  const { t } = useTranslation();
  const diagram = useFragment(diagramFragment, diagramKey ?? null);
  const { control, handleSubmit, formState: { isSubmitting } } = useForm({
    defaultValues: { name: diagram?.name ?? "" },
  });
  const [createDiagram] = useMutation<DiagramFormDialogCreateMutation>(createDiagramMutation, {
    successMessage: t("diagramFormDialog.messages.created"),
    errorToast: t("diagramFormDialog.errors.create"),
  });
  const [updateDiagram] = useMutation<DiagramFormDialogUpdateMutation>(updateDiagramMutation, {
    successMessage: t("diagramFormDialog.messages.updated"),
    errorToast: t("diagramFormDialog.errors.update"),
  });

  async function onSubmit(data: { name: string }) {
    const name = data.name.trim();
    try {
      if (diagram) {
        await updateDiagram({ variables: { input: { id: diagram.id, name } } });
      } else if (riskAnalysisId != null) {
        await createDiagram({
          variables: { input: { riskAnalysisId, name }, connections: [connectionId] },
        });
      }
      onOpenChange(false);
    } catch {
      // useMutation shows the error. The dialog stays open to retry.
    }
  }

  return (
    <DiagramPartForm
      title={diagram ? t("diagramFormDialog.title.edit") : t("diagramFormDialog.title.new")}
      submitLabel={diagram ? t("diagramPartForm.save") : t("diagramFormDialog.title.new")}
      loading={isSubmitting}
      onSubmit={event => void handleSubmit(onSubmit)(event)}
    >
      <DiagramTextField
        control={control}
        name="name"
        label={t("diagramPartForm.name")}
        placeholder={t("diagramFormDialog.placeholders.name")}
      />
    </DiagramPartForm>
  );
}
