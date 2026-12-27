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

import type { TagEditorTag } from "@probo/ui/src/v2/TagEditor/TagEditor";
import type { ReactNode } from "react";
import { useEffect, useState } from "react";
import { graphql, useLazyLoadQuery, usePaginationFragment } from "react-relay";

import type { ResourceTagEditorCatalog_organization$key } from "#/__generated__/core/ResourceTagEditorCatalog_organization.graphql";
import type { ResourceTagEditorCatalogPaginationQuery } from "#/__generated__/core/ResourceTagEditorCatalogPaginationQuery.graphql";
import type { ResourceTagEditorCatalogQuery } from "#/__generated__/core/ResourceTagEditorCatalogQuery.graphql";

const pageSize = 100;
const maxPageAttempts = 4;

function pageRetryDelay(attempt: number): number {
  if (attempt === 0) {
    return 0;
  }
  return 300 * 2 ** (attempt - 1);
}

const resourceTagEditorCatalogQuery = graphql`
  query ResourceTagEditorCatalogQuery($organizationId: ID!) {
    node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        ...ResourceTagEditorCatalog_organization
      }
    }
  }
`;

const resourceTagEditorCatalogFragment = graphql`
  fragment ResourceTagEditorCatalog_organization on Organization
  @refetchable(queryName: "ResourceTagEditorCatalogPaginationQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 100 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    tags(first: $first, after: $after, orderBy: { direction: ASC, field: NAME })
      @connection(key: "ResourceTagEditorCatalog_tags", filters: []) {
      edges {
        node {
          id
          name
          color
        }
      }
    }
  }
`;

interface ResourceTagEditorCatalogProps {
  organizationId: string;
  children: (tags: readonly TagEditorTag[], catalogReady: boolean) => ReactNode;
}

export function ResourceTagEditorCatalog(props: ResourceTagEditorCatalogProps) {
  const data = useLazyLoadQuery<ResourceTagEditorCatalogQuery>(
    resourceTagEditorCatalogQuery,
    { organizationId: props.organizationId },
  );
  if (data.node.__typename !== "Organization") {
    return props.children([], true);
  }

  return (
    <CatalogPages organizationRef={data.node}>
      {props.children}
    </CatalogPages>
  );
}

function CatalogPages(props: {
  organizationRef: ResourceTagEditorCatalog_organization$key;
  children: (tags: readonly TagEditorTag[], catalogReady: boolean) => ReactNode;
}) {
  const { data, hasNext, isLoadingNext, loadNext } = usePaginationFragment<
    ResourceTagEditorCatalogPaginationQuery,
    ResourceTagEditorCatalog_organization$key
  >(resourceTagEditorCatalogFragment, props.organizationRef);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    if (attempt >= maxPageAttempts || !hasNext || isLoadingNext) {
      return;
    }

    const timer = setTimeout(() => {
      loadNext(pageSize, {
        onComplete: (error) => {
          setAttempt(current => (error == null ? 0 : current + 1));
        },
      });
    }, pageRetryDelay(attempt));

    return () => clearTimeout(timer);
  }, [attempt, hasNext, isLoadingNext, loadNext]);

  const tags = data.tags?.edges?.flatMap((edge) => {
    const node = edge?.node;
    if (node == null) {
      return [];
    }
    return [{
      id: node.id,
      name: node.name,
      color: node.color ?? null,
    }];
  }) ?? [];
  // Create stays hidden until every page is loaded, so a later name is not
  // offered as new. A failed page is retried before that stays blocked.
  const catalogReady = !hasNext && !isLoadingNext && attempt < maxPageAttempts;

  return props.children(tags, catalogReady);
}
