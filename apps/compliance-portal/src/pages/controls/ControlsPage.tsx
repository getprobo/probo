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

import { Button } from "@probo/ui/src/v2/Button/Button";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useEffect, useRef, useTransition } from "react";
import { useTranslation } from "react-i18next";
import type { PreloadedQuery } from "react-relay";
import { graphql, usePaginationFragment, usePreloadedQuery } from "react-relay";

import { ListErrorBoundary } from "#/components/errors/ListErrorBoundary";
import { PageHeader } from "#/components/PageHeader/PageHeader";
import { formatRelativeTime } from "#/lib/datetime/relativeTime";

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

const PAGE_SIZE = 100;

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
    count: { type: "Int", defaultValue: 100 }
    cursor: { type: "CursorKey" }
    query: { type: "String" }
    category: { type: "String" }
  ) {
    currentCompliancePortal @required(action: THROW) {
      controlsUpdatedAt
      controls(
        first: $count
        after: $cursor
        filter: { query: $query, category: $category }
      ) @connection(key: "ControlsPage_controls", filters: ["filter"]) {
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
  const { t, i18n } = useTranslation("controls");
  const root = usePreloadedQuery<ControlsPageQuery>(controlsPageQuery, queryRef);
  const {
    data,
    loadNext,
    hasNext,
    isLoadingNext,
    refetch,
  } = usePaginationFragment<ControlsPageRefetchQuery, ControlsPage_query$key>(
    controlsPageFragment,
    root,
  );

  const filters = useControlFilters();
  const { query, category } = filters;
  const [isRefetching, startTransition] = useTransition();

  const lastLoadedRef = useRef<{ query?: string | null; category?: string | null }>({
    query: queryRef.variables.query ?? null,
    category: queryRef.variables.category ?? null,
  });

  useEffect(() => {
    const nextVariables = toQueryVariables({ query, category });
    const nextQuery = nextVariables.query ?? null;
    const nextCategory = nextVariables.category ?? null;

    if (
      lastLoadedRef.current.query === nextQuery
      && lastLoadedRef.current.category === nextCategory
    ) {
      return;
    }

    lastLoadedRef.current = { query: nextQuery, category: nextCategory };
    startTransition(() => {
      refetch(nextVariables, { fetchPolicy: "network-only" });
    });
  }, [refetch, query, category]);

  const { controls, controlsUpdatedAt } = data.currentCompliancePortal;
  const nodes: ControlNode[] = controls.edges.map(edge => edge.node);
  const groups = groupByCategory(nodes);

  return (
    <>
      <PageHeader
        title={t("title")}
        count={controls.totalCount}
        flushBottomSpace
        actions={controlsUpdatedAt && (
          <Text size={2} color="neutral">
            {t("home.controls.updated", { time: formatRelativeTime(controlsUpdatedAt, i18n.language) })}
          </Text>
        )}
      >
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
              : (
                  <>
                    {groups.map(group => (
                      <ControlCategorySection
                        key={group.category}
                        category={group.category}
                        controls={group.nodes}
                      />
                    ))}
                    {hasNext && (
                      <div className="flex justify-center pt-2">
                        <Button
                          variant="soft"
                          color="neutral"
                          size={2}
                          loading={isLoadingNext}
                          onClick={() => loadNext(PAGE_SIZE)}
                        >
                          {t("loadMore")}
                        </Button>
                      </div>
                    )}
                  </>
                )}
          </ListErrorBoundary>
        </div>
      </div>
    </>
  );
}
