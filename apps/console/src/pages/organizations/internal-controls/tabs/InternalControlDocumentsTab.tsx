// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import { graphql, usePaginationFragment } from "react-relay";
import { useOutletContext, useParams } from "react-router";

import type { InternalControlDocumentsTabFragment$key } from "#/__generated__/core/InternalControlDocumentsTabFragment.graphql";
import type { InternalControlDocumentsTabRefetchQuery } from "#/__generated__/core/InternalControlDocumentsTabRefetchQuery.graphql";
import { LinkedDocumentsCard } from "#/components/documents/LinkedDocumentsCard";
import { useMutationWithIncrement } from "#/hooks/useMutationWithIncrement";

export const documentsFragment = graphql`
  fragment InternalControlDocumentsTabFragment on InternalControl
  @refetchable(queryName: "InternalControlDocumentsTabRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    id
    canCreateDocumentMapping: permission(
      action: "core:internal-control:create-document-mapping"
    )
    canDeleteDocumentMapping: permission(
      action: "core:internal-control:delete-document-mapping"
    )
    documents(first: $first, after: $after)
      @connection(key: "Measure__documents") @required(action: THROW) {
      __id
      totalCount
      edges {
        node {
          id
          ...LinkedDocumentsCardFragment
        }
      }
    }
  }
`;

const attachDocumentMutation = graphql`
  mutation InternalControlDocumentsTabCreateMutation(
    $input: CreateInternalControlDocumentMappingInput!
    $connections: [ID!]!
  ) {
    createInternalControlDocumentMapping(input: $input) {
      documentEdge @prependEdge(connections: $connections) {
        node {
          id
          ...LinkedDocumentsCardFragment
        }
      }
    }
  }
`;

export const detachDocumentMutation = graphql`
  mutation InternalControlDocumentsTabDetachMutation(
    $input: DeleteInternalControlDocumentMappingInput!
    $connections: [ID!]!
  ) {
    deleteInternalControlDocumentMapping(input: $input) {
      deletedDocumentId @deleteEdge(connections: $connections)
    }
  }
`;

export default function InternalControlDocumentsTab() {
  const { internalControlId } = useParams<{ internalControlId: string }>();
  if (!internalControlId) {
    throw new Error("Missing :internalControlId param in route");
  }
  const { internalControl } = useOutletContext<{
    internalControl: InternalControlDocumentsTabFragment$key;
  }>();
  const { data, hasNext, isLoadingNext, loadNext } = usePaginationFragment<
    InternalControlDocumentsTabRefetchQuery,
    InternalControlDocumentsTabFragment$key
  >(documentsFragment, internalControl);
  const connectionId = data.documents.__id;
  const documents = data.documents?.edges?.map(edge => edge.node) ?? [];

  const canLinkDocument = data.canCreateDocumentMapping;
  const canUnlinkDocument = data.canDeleteDocumentMapping;

  const incrementOptions = {
    id: data.id,
    node: "documents(first:0)",
  };
  const [detachDocument] = useMutationWithIncrement(
    detachDocumentMutation,
    {
      ...incrementOptions,
      value: -1,
    },
  );
  const [attachDocument] = useMutationWithIncrement(
    attachDocumentMutation,
    {
      ...incrementOptions,
      value: 1,
    },
  );

  return (
    <LinkedDocumentsCard
      documents={documents}
      pagination={{ totalCount: data.documents.totalCount, hasNext, isLoadingNext, loadNext }}
      onAttach={attachDocument}
      onDetach={detachDocument}
      params={{ internalControlId }}
      connectionId={connectionId}
      canLink={canLinkDocument}
      canUnlink={canUnlinkDocument}
    />
  );
}
