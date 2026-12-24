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
import { Field } from "@probo/ui/src/v2/form/Field";
import { Textarea } from "@probo/ui/src/v2/form/Textarea";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { useController, useForm } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DiagramScenarioFormDialog_analysis$key } from "#/__generated__/core/DiagramScenarioFormDialog_analysis.graphql";
import type { DiagramScenarioFormDialog_diagram$key } from "#/__generated__/core/DiagramScenarioFormDialog_diagram.graphql";
import type { DiagramScenarioFormDialog_scenario$key } from "#/__generated__/core/DiagramScenarioFormDialog_scenario.graphql";
import type { DiagramScenarioFormDialogCreateMutation } from "#/__generated__/core/DiagramScenarioFormDialogCreateMutation.graphql";
import type { DiagramScenarioFormDialogLinkRiskMutation } from "#/__generated__/core/DiagramScenarioFormDialogLinkRiskMutation.graphql";
import type { DiagramScenarioFormDialogLinkThreatMutation } from "#/__generated__/core/DiagramScenarioFormDialogLinkThreatMutation.graphql";
import type { DiagramScenarioFormDialogUnlinkRiskMutation } from "#/__generated__/core/DiagramScenarioFormDialogUnlinkRiskMutation.graphql";
import type { DiagramScenarioFormDialogUnlinkThreatMutation } from "#/__generated__/core/DiagramScenarioFormDialogUnlinkThreatMutation.graphql";
import type { DiagramScenarioFormDialogUpdateMutation } from "#/__generated__/core/DiagramScenarioFormDialogUpdateMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { DiagramLinkField, type DiagramLinkOption } from "./DiagramLinkField";
import { DiagramPartForm } from "./DiagramPartForm";
import { DiagramRiskCombobox } from "./DiagramRiskCombobox";
import { DiagramTextField } from "./DiagramTextField";
import { DiagramThreatCombobox } from "./DiagramThreatCombobox";

const scenarioFragment = graphql`
  fragment DiagramScenarioFormDialog_scenario on RiskAnalysisScenario {
    id
    name
    description
    risks(first: 100) {
      edges {
        node {
          id
          name
        }
      }
    }
    threats(first: 100) {
      edges {
        node {
          id
          name
        }
      }
    }
  }
`;

const diagramFragment = graphql`
  fragment DiagramScenarioFormDialog_diagram on RiskAnalysisDiagram {
    id
    threats(first: 100) @connection(key: "RiskAnalysisDiagram_threats", filters: []) {
      edges {
        node {
          id
          name
        }
      }
    }
  }
`;

const analysisFragment = graphql`
  fragment DiagramScenarioFormDialog_analysis on RiskAnalysis {
    canLinkThreat: permission(action: "risk-management:scenario-threat:create")
    canUnlinkThreat: permission(action: "risk-management:scenario-threat:delete")
    canLinkRisk: permission(action: "risk-management:scenario-risk:create")
    canUnlinkRisk: permission(action: "risk-management:scenario-risk:delete")
  }
`;

const createScenarioMutation = graphql`
  mutation DiagramScenarioFormDialogCreateMutation(
    $input: CreateRiskAnalysisScenarioInput!
    $connections: [ID!]!
  ) {
    createRiskAnalysisScenario(input: $input) {
      riskAnalysisScenarioEdge @appendEdge(connections: $connections) {
        node {
          id
          ...DiagramScenarioListItem_scenario
        }
      }
    }
  }
`;

const updateScenarioMutation = graphql`
  mutation DiagramScenarioFormDialogUpdateMutation($input: UpdateRiskAnalysisScenarioInput!) {
    updateRiskAnalysisScenario(input: $input) {
      riskAnalysisScenario {
        ...DiagramScenarioListItem_scenario
      }
    }
  }
`;

const linkThreatMutation = graphql`
  mutation DiagramScenarioFormDialogLinkThreatMutation($input: LinkRiskAnalysisScenarioThreatInput!) {
    linkRiskAnalysisScenarioThreat(input: $input) {
      riskAnalysisScenario {
        ...DiagramScenarioListItem_scenario
      }
    }
  }
`;

const unlinkThreatMutation = graphql`
  mutation DiagramScenarioFormDialogUnlinkThreatMutation($input: UnlinkRiskAnalysisScenarioThreatInput!) {
    unlinkRiskAnalysisScenarioThreat(input: $input) {
      riskAnalysisScenario {
        ...DiagramScenarioListItem_scenario
      }
    }
  }
`;

const linkRiskMutation = graphql`
  mutation DiagramScenarioFormDialogLinkRiskMutation($input: LinkRiskAnalysisScenarioRiskInput!) {
    linkRiskAnalysisScenarioRisk(input: $input) {
      riskAnalysisScenario {
        ...DiagramScenarioListItem_scenario
      }
    }
  }
`;

const unlinkRiskMutation = graphql`
  mutation DiagramScenarioFormDialogUnlinkRiskMutation($input: UnlinkRiskAnalysisScenarioRiskInput!) {
    unlinkRiskAnalysisScenarioRisk(input: $input) {
      riskAnalysisScenario {
        ...DiagramScenarioListItem_scenario
      }
    }
  }
`;

type ScenarioFormValues = {
  name: string;
  description: string;
  threats: DiagramLinkOption[];
  risks: DiagramLinkOption[];
};

interface ScenarioFormProps {
  onOpenChange: (open: boolean) => void;
  diagramKey: DiagramScenarioFormDialog_diagram$key;
  analysisKey: DiagramScenarioFormDialog_analysis$key;
  // Edits this scenario. Without it, the dialog creates one in `connectionId`.
  scenarioKey?: DiagramScenarioFormDialog_scenario$key;
  connectionId: string;
}

interface DiagramScenarioFormDialogProps extends ScenarioFormProps {
  open: boolean;
}

export function DiagramScenarioFormDialog({ open, ...formProps }: DiagramScenarioFormDialogProps) {
  return (
    <Dialog open={open} onOpenChange={formProps.onOpenChange}>
      <DialogPopup>
        <ScenarioForm {...formProps} />
      </DialogPopup>
    </Dialog>
  );
}

function ScenarioForm(props: ScenarioFormProps) {
  const { onOpenChange, diagramKey, analysisKey, scenarioKey, connectionId } = props;
  const { t } = useTranslation();
  const toast = useToast();
  const diagram = useFragment(diagramFragment, diagramKey);
  const analysis = useFragment(analysisFragment, analysisKey);
  const scenario = useFragment(scenarioFragment, scenarioKey ?? null);
  const savedThreats = scenario?.threats?.edges.map(edge => edge.node) ?? [];
  const savedRisks = scenario?.risks?.edges.map(edge => edge.node) ?? [];

  const { control, register, handleSubmit, formState: { isSubmitting } } = useForm<ScenarioFormValues>({
    defaultValues: {
      name: scenario?.name ?? "",
      description: scenario?.description ?? "",
      threats: savedThreats,
      risks: savedRisks,
    },
  });
  const { field: threats } = useController({ control, name: "threats" });
  const { field: risks } = useController({ control, name: "risks" });
  const selectedThreatIds = new Set(threats.value.map(threat => threat.id));
  const availableThreats = diagram.threats?.edges
    .map(edge => edge.node)
    .filter(threat => !selectedThreatIds.has(threat.id)) ?? [];
  const hasThreats = (diagram.threats?.edges.length ?? 0) > 0;

  const [createScenario] = useMutation<DiagramScenarioFormDialogCreateMutation>(createScenarioMutation, {
    errorToast: t("diagramScenarioFormDialog.errors.create"),
  });
  const [updateScenario] = useMutation<DiagramScenarioFormDialogUpdateMutation>(updateScenarioMutation, {
    errorToast: t("diagramScenarioFormDialog.errors.update"),
  });
  const [linkThreat] = useMutation<DiagramScenarioFormDialogLinkThreatMutation>(linkThreatMutation, {
    errorToast: false,
  });
  const [unlinkThreat] = useMutation<DiagramScenarioFormDialogUnlinkThreatMutation>(unlinkThreatMutation, {
    errorToast: false,
  });
  const [linkRisk] = useMutation<DiagramScenarioFormDialogLinkRiskMutation>(linkRiskMutation, {
    errorToast: false,
  });
  const [unlinkRisk] = useMutation<DiagramScenarioFormDialogUnlinkRiskMutation>(unlinkRiskMutation, {
    errorToast: false,
  });

  // Returns the names whose link could not be changed.
  async function saveLinks(riskAnalysisScenarioId: string, values: ScenarioFormValues) {
    const changes = [
      ...missingFrom(savedThreats, values.threats).map(({ id: threatId, name }) => ({
        name,
        save: () => linkThreat({ variables: { input: { riskAnalysisScenarioId, threatId } } }),
      })),
      ...missingFrom(values.threats, savedThreats).map(({ id: threatId, name }) => ({
        name,
        save: () => unlinkThreat({ variables: { input: { riskAnalysisScenarioId, threatId } } }),
      })),
      ...missingFrom(savedRisks, values.risks).map(({ id: riskId, name }) => ({
        name,
        save: () => linkRisk({ variables: { input: { riskAnalysisScenarioId, riskId } } }),
      })),
      ...missingFrom(values.risks, savedRisks).map(({ id: riskId, name }) => ({
        name,
        save: () => unlinkRisk({ variables: { input: { riskAnalysisScenarioId, riskId } } }),
      })),
    ];
    const failedNames: string[] = [];

    // Each response carries the full link list. In parallel, an older list
    // could arrive last and overwrite the store.
    for (const change of changes) {
      try {
        await change.save();
      } catch {
        failedNames.push(change.name);
      }
    }

    return failedNames;
  }

  async function onSubmit(values: ScenarioFormValues) {
    const data = { name: values.name.trim(), description: values.description.trim() || null };
    let failedNames: string[];

    try {
      if (scenario) {
        await updateScenario({ variables: { input: { id: scenario.id, ...data } } });
        failedNames = await saveLinks(scenario.id, values);
      } else {
        const response = await createScenario({
          variables: {
            input: { riskAnalysisDiagramId: diagram.id, ...data },
            connections: [connectionId],
          },
        });
        failedNames = await saveLinks(
          response.createRiskAnalysisScenario.riskAnalysisScenarioEdge.node.id,
          values,
        );
      }
    } catch {
      // useMutation shows the error. The dialog stays open to retry.
      return;
    }

    if (failedNames.length > 0) {
      const names = failedNames.join(", ");
      toast.add({
        title: scenario
          ? t("diagramScenarioFormDialog.errors.updateLinks")
          : t("diagramScenarioFormDialog.errors.createLinks"),
        description: scenario
          ? t("diagramScenarioFormDialog.errors.updateLinksDetail", { names })
          : t("diagramScenarioFormDialog.errors.createLinksDetail", { names }),
        type: "error",
      });
      // A new scenario already exists, so submitting again would duplicate it.
      if (scenario) {
        return;
      }
    } else {
      toast.add({
        title: scenario
          ? t("diagramScenarioFormDialog.messages.updated")
          : t("diagramScenarioFormDialog.messages.created"),
        type: "success",
      });
    }
    onOpenChange(false);
  }

  return (
    <DiagramPartForm
      title={scenario ? t("diagramScenarioFormDialog.title.edit") : t("diagramScenarioFormDialog.title.new")}
      submitLabel={scenario ? t("diagramPartForm.save") : t("diagramScenarioFormDialog.title.new")}
      loading={isSubmitting}
      onSubmit={event => void handleSubmit(onSubmit)(event)}
    >
      <DiagramTextField
        control={control}
        name="name"
        label={t("diagramPartForm.name")}
        placeholder={t("diagramScenarioFormDialog.placeholders.name")}
      />
      <Field label={t("diagramScenarioFormDialog.fields.description")}>
        <Textarea {...register("description")} rows={3} />
      </Field>
      {((analysis.canLinkThreat && hasThreats) || threats.value.length > 0) && (
        <DiagramLinkField
          label={t("diagramScenarioFormDialog.fields.threats")}
          selected={threats.value}
          canRemove={({ id }) => analysis.canUnlinkThreat || !savedThreats.some(threat => threat.id === id)}
          onRemove={({ id }) => threats.onChange(threats.value.filter(threat => threat.id !== id))}
        >
          {analysis.canLinkThreat && (
            <DiagramThreatCombobox
              threats={availableThreats}
              onSelect={threat => threats.onChange([...threats.value, threat])}
            />
          )}
        </DiagramLinkField>
      )}
      {(analysis.canLinkRisk || risks.value.length > 0) && (
        <DiagramLinkField
          label={t("diagramScenarioFormDialog.fields.risks")}
          selected={risks.value}
          canRemove={({ id }) => analysis.canUnlinkRisk || !savedRisks.some(risk => risk.id === id)}
          onRemove={({ id }) => risks.onChange(risks.value.filter(risk => risk.id !== id))}
        >
          {analysis.canLinkRisk && (
            <DiagramRiskCombobox
              excludedIds={new Set(risks.value.map(risk => risk.id))}
              onSelect={risk => risks.onChange([...risks.value, risk])}
            />
          )}
        </DiagramLinkField>
      )}
    </DiagramPartForm>
  );
}

function missingFrom(current: readonly DiagramLinkOption[], next: readonly DiagramLinkOption[]) {
  const currentIds = new Set(current.map(option => option.id));
  return next.filter(option => !currentIds.has(option.id));
}
