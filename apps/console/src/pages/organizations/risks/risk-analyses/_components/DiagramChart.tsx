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

import { CheckIcon, CopyIcon } from "@phosphor-icons/react";
import { MermaidDiagram } from "@probo/ui";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useEffect, useEffectEvent, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { fetchQuery, graphql, useFragment, useRelayEnvironment } from "react-relay";

import type { DiagramChart_diagram$key } from "#/__generated__/core/DiagramChart_diagram.graphql";
import type { DiagramChartMermaidQuery } from "#/__generated__/core/DiagramChartMermaidQuery.graphql";

import { diagramChart } from "../diagrams/variants";

const diagramChartFragment = graphql`
  fragment DiagramChart_diagram on RiskAnalysisDiagram {
    id
    name
    mermaidChart @required(action: THROW)
    nodes(first: 100)
      @connection(key: "RiskAnalysisDiagram_nodes", filters: []) {
      edges {
        node {
          id
          name
          nodeType
          boundaryId
        }
      }
    }
    boundaries(first: 100)
      @connection(key: "RiskAnalysisDiagram_boundaries", filters: []) {
      edges {
        node {
          id
          name
          parentBoundaryId
        }
      }
    }
    processes(first: 100)
      @connection(key: "RiskAnalysisDiagram_processes", filters: []) {
      edges {
        node {
          id
          name
          sourceNodeId
          targetNodeId
        }
      }
    }
    threats(first: 100)
      @connection(key: "RiskAnalysisDiagram_threats", filters: []) {
      edges {
        node {
          id
          name
          processId
          category
        }
      }
    }
  }
`;

const diagramChartMermaidQuery = graphql`
  query DiagramChartMermaidQuery($diagramId: ID!) {
    node(id: $diagramId) {
      ... on RiskAnalysisDiagram {
        id
        mermaidChart @required(action: THROW)
      }
    }
  }
`;

interface DiagramChartProps {
  diagramKey: DiagramChart_diagram$key;
}

export function DiagramChart({ diagramKey }: DiagramChartProps) {
  const { t } = useTranslation();
  const toast = useToast();
  const environment = useRelayEnvironment();
  const diagram = useFragment(diagramChartFragment, diagramKey);
  const { root, copy, canvas } = diagramChart();
  const mermaidChart = diagram.mermaidChart;

  const nodeSignature = diagram.nodes?.edges
    .map(e => `${e.node.id}|${e.node.name}|${e.node.nodeType}|${e.node.boundaryId ?? ""}`)
    .join(";") ?? "";
  const boundarySignature = diagram.boundaries?.edges
    .map(e => `${e.node.id}|${e.node.name}|${e.node.parentBoundaryId ?? ""}`)
    .join(";") ?? "";
  const processSignature = diagram.processes?.edges
    .map(e => `${e.node.id}|${e.node.name}|${e.node.sourceNodeId}|${e.node.targetNodeId}`)
    .join(";") ?? "";
  const threatSignature = diagram.threats?.edges
    .map(e => `${e.node.id}|${e.node.name}|${e.node.processId}|${e.node.category}`)
    .join(";") ?? "";
  const signature = `${nodeSignature}::${boundarySignature}::${processSignature}::${threatSignature}`;
  const previousSignature = useRef(signature);

  // The toast manager changes with every toast. As an effect dependency it
  // would cancel the refetch when the mutation's own success toast appears.
  const onRefreshError = useEffectEvent(() => {
    toast.add({
      title: t("diagramChart.refreshError.title"),
      description: t("diagramChart.refreshError.description"),
      type: "error",
    });
  });

  useEffect(() => {
    if (previousSignature.current === signature) {
      return;
    }
    previousSignature.current = signature;
    const subscription = fetchQuery<DiagramChartMermaidQuery>(
      environment,
      diagramChartMermaidQuery,
      { diagramId: diagram.id },
      { fetchPolicy: "network-only" },
    ).subscribe({ error: () => onRefreshError() });
    return () => subscription.unsubscribe();
  }, [signature, environment, diagram.id]);

  if (!mermaidChart) {
    return (
      <div className="py-6 text-center">
        <Text size={2}>{t("diagramChart.empty")}</Text>
      </div>
    );
  }

  // The API bakes light-only colors into the source, and Mermaid turns them
  // into inline styles that CSS cannot override. Without them, the classes on
  // each shape take theme colors.
  const themedChart = mermaidChart.replace(/^\s*(?:classDef|style)\s.*$/gm, "");

  return (
    <div className={root()}>
      <div className={copy()}>
        <CopyChartButton chart={mermaidChart} />
      </div>
      <div
        role="img"
        aria-label={t("diagramChart.label", { name: diagram.name })}
        className={canvas()}
      >
        <MermaidDiagram chart={themedChart} />
      </div>
      <ChartLegend />
    </div>
  );
}

interface CopyChartButtonProps {
  chart: string;
}

function CopyChartButton({ chart }: CopyChartButtonProps) {
  const { t } = useTranslation();
  const toast = useToast();
  const [copied, setCopied] = useState(false);

  const onClick = () => {
    const onFailure = () => {
      toast.add({
        title: t("diagramChart.errorTitle"),
        description: t("diagramChart.copyError"),
        type: "error",
      });
    };

    if (!navigator.clipboard?.writeText) {
      onFailure();
      return;
    }

    try {
      navigator.clipboard.writeText(chart).then(
        () => {
          setCopied(true);
          setTimeout(() => setCopied(false), 1500);
        },
        onFailure,
      );
    } catch {
      onFailure();
    }
  };

  return (
    <IconButton
      variant="soft"
      color="neutral"
      onClick={onClick}
      aria-label={copied ? t("diagramChart.copied") : t("diagramChart.copyMermaidSource")}
      title={t("diagramChart.copyMermaidSource")}
    >
      {copied ? <CheckIcon /> : <CopyIcon />}
    </IconButton>
  );
}

function ChartLegend() {
  const { t } = useTranslation();
  const { legend, legendItem } = diagramChart();
  const items = [
    { kind: "entity", label: t("diagramChart.legend.entity"), shape: <rect x="1" y="1" width="26" height="14" rx="7" /> },
    { kind: "boundary", label: t("diagramChart.legend.boundary"), shape: <rect x="1" y="1" width="26" height="14" /> },
    { kind: "asset", label: t("diagramChart.legend.asset"), shape: <rect x="1" y="1" width="26" height="14" /> },
    {
      kind: "data",
      label: t("diagramChart.legend.data"),
      shape: (
        <>
          <path d="M1 4 A13 3 0 0 1 27 4 V12 A13 3 0 0 1 1 12 Z" />
          <path d="M1 4 A13 3 0 0 0 27 4" />
        </>
      ),
    },
    { kind: "threat", label: t("diagramChart.legend.threat"), shape: <polygon points="1,8 6,1 22,1 27,8 22,15 6,15" /> },
  ] as const;

  return (
    <ul className={legend()}>
      {items.map(({ kind, label, shape }) => (
        <li key={kind} className={legendItem()}>
          <svg viewBox="0 0 28 16" className={diagramChart({ kind }).swatch()} aria-hidden>{shape}</svg>
          <Text size={1}>{label}</Text>
        </li>
      ))}
    </ul>
  );
}
