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

import { useEffect, useRef, useTransition } from "react";
import { useTranslation } from "react-i18next";
import type { PreloadedQuery } from "react-relay";
import { graphql, usePreloadedQuery, useRefetchableFragment } from "react-relay";

import { ListErrorBoundary } from "#/components/errors/ListErrorBoundary";
import { PageHeader } from "#/components/PageHeader/PageHeader";

import type { ControlsPage_query$key } from "./__generated__/ControlsPage_query.graphql";
import type { ControlsPageQuery } from "./__generated__/ControlsPageQuery.graphql";
import type { ControlsPageRefetchQuery } from "./__generated__/ControlsPageRefetchQuery.graphql";
import type { ControlNode } from "./_components/ControlCategorySection";
import { ControlCategorySection } from "./_components/ControlCategorySection";
import { ControlsEmpty } from "./_components/ControlsEmpty";
import { ControlsToolbar } from "./_components/ControlsToolbar";
import { groupByCategory } from "./_lib/groupByCategory";
import { toQueryVariables } from "./_lib/toQueryVariables";
import { useControlFilters } from "./_lib/useControlFilters";

export const controlsPageQuery = graphql`
  query ControlsPageQuery($query: String, $category: String) {
    ...ControlsPage_query @arguments(query: $query, category: $category)
    ...ControlsToolbar_query
  }
`;

const controlsPageFragment = graphql`
  fragment ControlsPage_query on Query
  @refetchable(queryName: "ControlsPageRefetchQuery")
  @argumentDefinitions(
    query: { type: "String" }
    category: { type: "String" }
  ) {
    currentCompliancePortal @required(action: THROW) {
      controls(first: 250, filter: { query: $query, category: $category }) {
        totalCount
        edges {
          node {
            id
            category
            ...ControlListItem_control
          }
        }
      }
    }
  }
`;

interface ControlsPageProps {
  queryRef: PreloadedQuery<ControlsPageQuery>;
}

export function ControlsPage({ queryRef }: ControlsPageProps) {
  const { t } = useTranslation("controls");
  const root = usePreloadedQuery<ControlsPageQuery>(controlsPageQuery, queryRef);
  const [data, refetch] = useRefetchableFragment<ControlsPageRefetchQuery, ControlsPage_query$key>(
    controlsPageFragment,
    root,
  );

  const filters = useControlFilters();
  const { query, category } = filters;
  const [isRefetching, startTransition] = useTransition();

  const isFirstRender = useRef(true);
  useEffect(() => {
    if (isFirstRender.current) {
      isFirstRender.current = false;
      return;
    }
    startTransition(() => {
      refetch(toQueryVariables({ query, category }), { fetchPolicy: "store-or-network" });
    });
  }, [refetch, query, category]);

  const { controls } = data.currentCompliancePortal;
  const nodes: ControlNode[] = controls.edges.map(edge => edge.node);
  const groups = groupByCategory(nodes);

  return (
    <>
      <PageHeader title={t("title")} count={controls.totalCount} flushBottomSpace>
        <ControlsToolbar queryKey={root} />
      </PageHeader>
      <div className="flex w-full flex-col items-center px-8 py-8 max-md:px-4">
        <div
          aria-busy={isRefetching}
          className={`flex w-full max-w-5xl flex-col gap-8 transition-opacity duration-150 ${isRefetching ? "opacity-60" : ""}`}
        >
          <ListErrorBoundary
            onRetry={done => startTransition(() => {
              refetch(
                toQueryVariables({ query, category }),
                { fetchPolicy: "network-only", onComplete: done },
              );
            })}
          >
            {groups.length === 0
              ? <ControlsEmpty />
              : groups.map(group => (
                  <ControlCategorySection
                    key={group.category}
                    category={group.category}
                    controls={group.nodes}
                  />
                ))}
          </ListErrorBoundary>
        </div>
      </div>
    </>
  );
}
