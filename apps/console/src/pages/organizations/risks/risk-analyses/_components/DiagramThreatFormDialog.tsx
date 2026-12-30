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

import type { DiagramThreatFormDialog_diagram$key } from "#/__generated__/core/DiagramThreatFormDialog_diagram.graphql";
import type { DiagramThreatFormDialog_threat$key } from "#/__generated__/core/DiagramThreatFormDialog_threat.graphql";
import type { DiagramThreatFormDialogCreateMutation } from "#/__generated__/core/DiagramThreatFormDialogCreateMutation.graphql";
import type { DiagramThreatFormDialogUpdateMutation } from "#/__generated__/core/DiagramThreatFormDialogUpdateMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { DiagramPartForm } from "./DiagramPartForm";
import { DiagramSelectField } from "./DiagramSelectField";
import { DiagramTextField } from "./DiagramTextField";

const threatFragment = graphql`
  fragment DiagramThreatFormDialog_threat on RiskAnalysisThreat {
    id
    name
    category
    processId
  }
`;

const diagramFragment = graphql`
  fragment DiagramThreatFormDialog_diagram on RiskAnalysisDiagram {
    id
    processes(first: 100) @connection(key: "RiskAnalysisDiagram_processes", filters: []) {
      edges {
        node {
          id
          name
        }
      }
    }
  }
`;

const createThreatMutation = graphql`
  mutation DiagramThreatFormDialogCreateMutation(
    $input: CreateRiskAnalysisThreatInput!
    $connections: [ID!]!
  ) {
    createRiskAnalysisThreat(input: $input) {
      riskAnalysisThreatEdge @appendEdge(connections: $connections) {
        node {
          ...DiagramThreatListItem_threat
        }
      }
    }
  }
`;

const updateThreatMutation = graphql`
  mutation DiagramThreatFormDialogUpdateMutation($input: UpdateRiskAnalysisThreatInput!) {
    updateRiskAnalysisThreat(input: $input) {
      riskAnalysisThreat {
        ...DiagramThreatListItem_threat
      }
    }
  }
`;

type ThreatFormValues = { name: string; processId: string; category: string };

interface ThreatFormProps {
  onOpenChange: (open: boolean) => void;
  diagramKey: DiagramThreatFormDialog_diagram$key;
  // Edits this threat. Without it, the dialog creates one in `connectionId`.
  threatKey?: DiagramThreatFormDialog_threat$key;
  connectionId: string;
}

interface DiagramThreatFormDialogProps extends ThreatFormProps {
  open: boolean;
}

export function DiagramThreatFormDialog({ open, ...formProps }: DiagramThreatFormDialogProps) {
  return (
    <Dialog open={open} onOpenChange={formProps.onOpenChange}>
      <DialogPopup>
        <ThreatForm {...formProps} />
      </DialogPopup>
    </Dialog>
  );
}

function ThreatForm({ onOpenChange, diagramKey, threatKey, connectionId }: ThreatFormProps) {
  const { t } = useTranslation();
  const diagram = useFragment(diagramFragment, diagramKey);
  const threat = useFragment(threatFragment, threatKey ?? null);
  const processes = diagram.processes?.edges.map(edge => edge.node) ?? [];
  const { control, handleSubmit, formState: { isSubmitting } } = useForm<ThreatFormValues>({
    defaultValues: {
      name: threat?.name ?? "",
      processId: threat?.processId ?? "",
      category: threat?.category ?? "Confidentiality",
    },
  });
  const [createThreat] = useMutation<DiagramThreatFormDialogCreateMutation>(createThreatMutation, {
    successMessage: t("diagramThreatFormDialog.messages.created"),
    errorToast: t("diagramThreatFormDialog.errors.create"),
  });
  const [updateThreat] = useMutation<DiagramThreatFormDialogUpdateMutation>(updateThreatMutation, {
    successMessage: t("diagramThreatFormDialog.messages.updated"),
    errorToast: t("diagramThreatFormDialog.errors.update"),
  });

  async function onSubmit(values: ThreatFormValues) {
    const data = {
      name: values.name.trim(),
      category: values.category.trim(),
    };
    try {
      if (threat) {
        await updateThreat({ variables: { input: { id: threat.id, ...data } } });
      } else {
        await createThreat({
          variables: {
            input: { riskAnalysisDiagramId: diagram.id, processId: values.processId, ...data },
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
      title={threat ? t("diagramThreatFormDialog.title.edit") : t("diagramThreatFormDialog.title.new")}
      submitLabel={threat ? t("diagramPartForm.save") : t("diagramThreatFormDialog.title.new")}
      loading={isSubmitting}
      onSubmit={event => void handleSubmit(onSubmit)(event)}
    >
      {threat == null && (
        <DiagramSelectField
          control={control}
          name="processId"
          label={t("diagramThreatFormDialog.fields.process")}
          placeholder={t("diagramThreatFormDialog.placeholders.process")}
          options={processes}
          required
        />
      )}
      <DiagramTextField
        control={control}
        name="name"
        label={t("diagramPartForm.name")}
        placeholder={t("diagramThreatFormDialog.placeholders.name")}
      />
      <DiagramTextField
        control={control}
        name="category"
        label={t("diagramThreatFormDialog.fields.category")}
        placeholder={t("diagramThreatFormDialog.placeholders.category")}
      />
    </DiagramPartForm>
  );
}
