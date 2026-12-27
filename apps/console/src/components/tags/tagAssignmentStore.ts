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

// Same keys as the @connection directives on TagListFragment_taggable and
// ResourceTagEditorCatalog_organization.
const tagListConnectionKey = "TagListFragment_tags";
const tagCatalogConnectionKey = "ResourceTagEditorCatalog_tags";

function edgeName(edge: RecordProxy): string {
  const name: unknown = edge.getLinkedRecord("node")?.getValue("name");
  return typeof name === "string" ? name : "";
}

function insertEdge(
  store: RecordSourceSelectorProxy,
  parentId: string,
  key: string,
  tag: RecordProxy,
) {
  const connection = store.get(ConnectionHandler.getConnectionID(parentId, key));
  if (connection == null) {
    return;
  }

  const edges = connection.getLinkedRecords("edges") ?? [];
  const tagId = tag.getDataID();
  if (edges.some(edge => edge.getLinkedRecord("node")?.getDataID() === tagId)) {
    return;
  }

  const edge = ConnectionHandler.createEdge(store, connection, tag, "TagEdge");
  const next = [...edges, edge].sort((left, right) => edgeName(left).localeCompare(edgeName(right)));
  connection.setLinkedRecords(next, "edges");
}

export function insertTagOnResource(
  store: RecordSourceSelectorProxy,
  resourceId: string,
  tagId: string,
) {
  const tag = store.get(tagId);
  if (tag == null) {
    return;
  }

  insertEdge(store, resourceId, tagListConnectionKey, tag);
}

export function removeTagFromResource(
  store: RecordSourceSelectorProxy,
  resourceId: string,
  tagId: string,
) {
  const connection = store.get(ConnectionHandler.getConnectionID(resourceId, tagListConnectionKey));
  if (connection == null) {
    return;
  }

  ConnectionHandler.deleteNode(connection, tagId);
}

export function insertStoredTagOnResource(
  store: RecordSourceSelectorProxy,
  resourceId: string,
  tag: RecordProxy,
) {
  insertEdge(store, resourceId, tagListConnectionKey, tag);
}

export function insertStoredTagInCatalog(
  store: RecordSourceSelectorProxy,
  organizationId: string,
  tag: RecordProxy,
) {
  insertEdge(store, organizationId, tagCatalogConnectionKey, tag);
}
