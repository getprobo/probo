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

import { graphql, type PreloadedQuery, usePaginationFragment, usePreloadedQuery } from "react-relay";

import type { ThirdPartyInternalControlsPage_thirdParty$key } from "#/__generated__/core/ThirdPartyInternalControlsPage_thirdParty.graphql";
import type { ThirdPartyInternalControlsPageAttachMutation } from "#/__generated__/core/ThirdPartyInternalControlsPageAttachMutation.graphql";
import type { ThirdPartyInternalControlsPageDetachMutation } from "#/__generated__/core/ThirdPartyInternalControlsPageDetachMutation.graphql";
import type { ThirdPartyInternalControlsPageQuery } from "#/__generated__/core/ThirdPartyInternalControlsPageQuery.graphql";
import type { ThirdPartyInternalControlsPageRefetchQuery } from "#/__generated__/core/ThirdPartyInternalControlsPageRefetchQuery.graphql";
import { LinkedInternalControlsCard } from "#/components/internal-controls/LinkedInternalControlsCard";
import { useMutation } from "#/lib/relay/useMutation";

export const thirdPartyInternalControlsPageQuery = graphql`
  query ThirdPartyInternalControlsPageQuery($thirdPartyId: ID!) {
    node(id: $thirdPartyId) {
      __typename
      ... on ThirdParty {
        ...ThirdPartyInternalControlsPage_thirdParty
      }
    }
  }
`;

const thirdPartyFragment = graphql`
  fragment ThirdPartyInternalControlsPage_thirdParty on ThirdParty
  @refetchable(queryName: "ThirdPartyInternalControlsPageRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    id
    canCreateInternalControlThirdPartyMapping: permission(
      action: "core:internal-control:create-third-party-mapping"
    )
    canDeleteInternalControlThirdPartyMapping: permission(
      action: "core:internal-control:delete-third-party-mapping"
    )
    internalControls(first: $first, after: $after)
      @connection(key: "ThirdPartyInternalControlsPage_internalControls") @required(action: THROW) {
      __id
      totalCount
      edges {
        node {
          id
          ...LinkedInternalControlsCardFragment
        }
      }
    }
  }
`;

const attachInternalControlMutation = graphql`
  mutation ThirdPartyInternalControlsPageAttachMutation(
    $input: CreateInternalControlThirdPartyMappingInput!
    $connections: [ID!]!
  ) {
    createInternalControlThirdPartyMapping(input: $input) {
      internalControlEdge @prependEdge(connections: $connections) {
        node {
          id
          ...LinkedInternalControlsCardFragment
        }
      }
    }
  }
`;

const detachInternalControlMutation = graphql`
  mutation ThirdPartyInternalControlsPageDetachMutation(
    $input: DeleteInternalControlThirdPartyMappingInput!
    $connections: [ID!]!
  ) {
    deleteInternalControlThirdPartyMapping(input: $input) {
      deletedInternalControlId @deleteEdge(connections: $connections)
    }
  }
`;

interface ThirdPartyInternalControlsPageProps {
  queryRef: PreloadedQuery<ThirdPartyInternalControlsPageQuery>;
}

export default function ThirdPartyInternalControlsPage(props: ThirdPartyInternalControlsPageProps) {
  const data = usePreloadedQuery<ThirdPartyInternalControlsPageQuery>(
    thirdPartyInternalControlsPageQuery,
    props.queryRef,
  );
  if (data.node?.__typename !== "ThirdParty") {
    throw new Error("Third party not found");
  }
  const { data: thirdParty, hasNext, isLoadingNext, loadNext } = usePaginationFragment<
    ThirdPartyInternalControlsPageRefetchQuery,
    ThirdPartyInternalControlsPage_thirdParty$key
  >(thirdPartyFragment, data.node);

  const connectionId = thirdParty.internalControls.__id;
  const internalControls = thirdParty.internalControls.edges.map(edge => edge.node);

  const canLink = thirdParty.canCreateInternalControlThirdPartyMapping;
  const canUnlink = thirdParty.canDeleteInternalControlThirdPartyMapping;

  const [detachInternalControl] = useMutation<ThirdPartyInternalControlsPageDetachMutation>(
    detachInternalControlMutation,
  );
  const [attachInternalControl] = useMutation<ThirdPartyInternalControlsPageAttachMutation>(
    attachInternalControlMutation,
  );

  return (
    <LinkedInternalControlsCard
      internalControls={internalControls}
      pagination={{ totalCount: thirdParty.internalControls.totalCount, hasNext, isLoadingNext, loadNext }}
      onAttach={(args) => {
        void attachInternalControl(args).catch(() => undefined);
      }}
      onDetach={(args) => {
        void detachInternalControl(args).catch(() => undefined);
      }}
      params={{ thirdPartyId: thirdParty.id }}
      connectionId={connectionId}
      canLink={canLink}
      canUnlink={canUnlink}
    />
  );
}
