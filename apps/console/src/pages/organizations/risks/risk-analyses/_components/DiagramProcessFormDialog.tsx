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

import type { DiagramProcessFormDialog_diagram$key } from "#/__generated__/core/DiagramProcessFormDialog_diagram.graphql";
import type { DiagramProcessFormDialog_process$key } from "#/__generated__/core/DiagramProcessFormDialog_process.graphql";
import type { DiagramProcessFormDialogCreateMutation } from "#/__generated__/core/DiagramProcessFormDialogCreateMutation.graphql";
import type { DiagramProcessFormDialogUpdateMutation } from "#/__generated__/core/DiagramProcessFormDialogUpdateMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { DiagramPartForm } from "./DiagramPartForm";
import { DiagramSelectField } from "./DiagramSelectField";
import { DiagramTextField } from "./DiagramTextField";

const processFragment = graphql`
  fragment DiagramProcessFormDialog_process on RiskAnalysisProcess {
    id
    name
    sourceNodeId
    targetNodeId
  }
`;

const diagramFragment = graphql`
  fragment DiagramProcessFormDialog_diagram on RiskAnalysisDiagram {
    id
    nodes(first: 100) @connection(key: "RiskAnalysisDiagram_nodes", filters: []) {
      edges {
        node {
          id
          name
        }
      }
    }
  }
`;

const createProcessMutation = graphql`
  mutation DiagramProcessFormDialogCreateMutation(
    $input: CreateRiskAnalysisProcessInput!
    $connections: [ID!]!
  ) {
    createRiskAnalysisProcess(input: $input) {
      riskAnalysisProcessEdge @appendEdge(connections: $connections) {
        node {
          ...DiagramProcessListItem_process
        }
      }
    }
  }
`;

const updateProcessMutation = graphql`
  mutation DiagramProcessFormDialogUpdateMutation($input: UpdateRiskAnalysisProcessInput!) {
    updateRiskAnalysisProcess(input: $input) {
      riskAnalysisProcess {
        ...DiagramProcessListItem_process
      }
    }
  }
`;

type ProcessFormValues = { name: string; sourceNodeId: string; targetNodeId: string };

interface ProcessFormProps {
  onOpenChange: (open: boolean) => void;
  diagramKey: DiagramProcessFormDialog_diagram$key;
  // Edits this process. Without it, the dialog creates one in `connectionId`.
  processKey?: DiagramProcessFormDialog_process$key;
  connectionId: string;
}

interface DiagramProcessFormDialogProps extends ProcessFormProps {
  open: boolean;
}

export function DiagramProcessFormDialog({ open, ...formProps }: DiagramProcessFormDialogProps) {
  return (
    <Dialog open={open} onOpenChange={formProps.onOpenChange}>
      <DialogPopup>
        <ProcessForm {...formProps} />
      </DialogPopup>
    </Dialog>
  );
}

function ProcessForm({ onOpenChange, diagramKey, processKey, connectionId }: ProcessFormProps) {
  const { t } = useTranslation();
  const diagram = useFragment(diagramFragment, diagramKey);
  const process = useFragment(processFragment, processKey ?? null);
  const nodes = diagram.nodes?.edges.map(edge => edge.node) ?? [];
  const { control, handleSubmit, formState: { isSubmitting } } = useForm<ProcessFormValues>({
    defaultValues: {
      name: process?.name ?? "",
      sourceNodeId: process?.sourceNodeId ?? "",
      targetNodeId: process?.targetNodeId ?? "",
    },
  });
  const [createProcess] = useMutation<DiagramProcessFormDialogCreateMutation>(createProcessMutation, {
    successMessage: t("diagramProcessFormDialog.messages.created"),
    errorToast: t("diagramProcessFormDialog.errors.create"),
  });
  const [updateProcess] = useMutation<DiagramProcessFormDialogUpdateMutation>(updateProcessMutation, {
    successMessage: t("diagramProcessFormDialog.messages.updated"),
    errorToast: t("diagramProcessFormDialog.errors.update"),
  });

  async function onSubmit(values: ProcessFormValues) {
    const data = {
      name: values.name.trim(),
      sourceNodeId: values.sourceNodeId,
      targetNodeId: values.targetNodeId,
    };
    try {
      if (process) {
        await updateProcess({ variables: { input: { id: process.id, ...data } } });
      } else {
        await createProcess({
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
      title={process ? t("diagramProcessFormDialog.title.edit") : t("diagramProcessFormDialog.title.new")}
      submitLabel={process ? t("diagramPartForm.save") : t("diagramProcessFormDialog.title.new")}
      loading={isSubmitting}
      onSubmit={event => void handleSubmit(onSubmit)(event)}
    >
      <DiagramSelectField
        control={control}
        name="sourceNodeId"
        label={t("diagramProcessFormDialog.fields.source")}
        placeholder={t("diagramProcessFormDialog.placeholders.source")}
        options={nodes}
        required
      />
      <DiagramSelectField
        control={control}
        name="targetNodeId"
        label={t("diagramProcessFormDialog.fields.target")}
        placeholder={t("diagramProcessFormDialog.placeholders.target")}
        options={nodes}
        required
      />
      <DiagramTextField
        control={control}
        name="name"
        label={t("diagramPartForm.name")}
        placeholder={t("diagramProcessFormDialog.placeholders.name")}
      />
    </DiagramPartForm>
  );
}
