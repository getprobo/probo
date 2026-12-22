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

import { ConnectionHandler, type RecordProxy, type RecordSourceSelectorProxy } from "relay-runtime";

function connectionNodes(store: RecordSourceSelectorProxy, diagramId: string, key: string) {
  const diagram = store.get(diagramId);
  const connection = diagram && ConnectionHandler.getConnection(diagram, key);
  const nodes = connection?.getLinkedRecords("edges")
    ?.map(edge => edge?.getLinkedRecord("node"))
    .filter((node): node is RecordProxy => node != null) ?? [];

  return { connection, nodes };
}

// The API deletes the processes of a deleted node, the threats of a deleted
// process, and the scenario links of a deleted threat, but its payload only
// returns the deleted record. These updaters mirror that cascade.
export function removeThreatLinks(store: RecordSourceSelectorProxy, diagramId: string, threatId: string) {
  const { nodes: scenarios } = connectionNodes(store, diagramId, "RiskAnalysisDiagram_scenarios");

  for (const scenario of scenarios) {
    const threats = scenario.getLinkedRecord("threats", { first: 100 });
    const edges = threats?.getLinkedRecords("edges");
    const kept = edges?.filter(edge => edge?.getLinkedRecord("node")?.getDataID() !== threatId);
    if (threats == null || edges == null || kept == null || kept.length === edges.length) {
      continue;
    }
    threats.setLinkedRecords(kept, "edges");
    const total: unknown = threats.getValue("totalCount");
    if (typeof total === "number") {
      threats.setValue(total - 1, "totalCount");
    }
  }
}

export function removeProcessThreats(store: RecordSourceSelectorProxy, diagramId: string, processId: string) {
  const { connection, nodes: threats } = connectionNodes(store, diagramId, "RiskAnalysisDiagram_threats");

  for (const threat of threats) {
    if (connection != null && threat.getValue("processId") === processId) {
      ConnectionHandler.deleteNode(connection, threat.getDataID());
      removeThreatLinks(store, diagramId, threat.getDataID());
    }
  }
}

export function removeNodeProcesses(store: RecordSourceSelectorProxy, diagramId: string, nodeId: string) {
  const { connection, nodes: processes } = connectionNodes(store, diagramId, "RiskAnalysisDiagram_processes");

  for (const process of processes) {
    const isLinked = process.getValue("sourceNodeId") === nodeId || process.getValue("targetNodeId") === nodeId;
    if (connection != null && isLinked) {
      ConnectionHandler.deleteNode(connection, process.getDataID());
      removeProcessThreats(store, diagramId, process.getDataID());
    }
  }
}
