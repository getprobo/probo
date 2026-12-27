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

import { ClockCounterClockwiseIcon, FunnelIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { ButtonLink } from "@probo/ui/src/v2/Button/ButtonLink";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Pagination } from "@probo/ui/src/v2/Pagination/Pagination";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useCallback, useEffect, useMemo, useRef, useState, useTransition } from "react";
import { useTranslation } from "react-i18next";
import { useRefetchableFragment, useRelayEnvironment } from "react-relay";
import { fetchQuery, graphql } from "relay-runtime";

import type { AccessInventoryChangeEventsList_organization$key } from "#/__generated__/core/AccessInventoryChangeEventsList_organization.graphql";
import type { AccessInventoryChangeEventsListRefetchQuery } from "#/__generated__/core/AccessInventoryChangeEventsListRefetchQuery.graphql";
import type { AccessInventoryChangeEventsListSourcesQuery } from "#/__generated__/core/AccessInventoryChangeEventsListSourcesQuery.graphql";
import type { CursorPaginationVariables } from "#/lib/relay/useCursorPagination";
import { useCursorPagination } from "#/lib/relay/useCursorPagination";

import { ACCESS_INVENTORY_CHANGE_EVENTS_PAGE_SIZE } from "../_lib/pageSize";
import { useAccessInventoryChangeEventsFilters } from "../_lib/useAccessInventoryChangeEventsFilters";

import { AccessInventoryChangeEventListItem } from "./AccessInventoryChangeEventListItem";
import { AccessInventoryChangeEventsFilters } from "./AccessInventoryChangeEventsFilters";
import { accessInventoryChangeEventsList } from "./variants";

const accessInventoryChangeEventsListSourcesQuery = graphql`
  query AccessInventoryChangeEventsListSourcesQuery(
    $organizationId: ID!
    $after: CursorKey
  ) {
    organization: node(id: $organizationId) {
      ... on Organization {
        accessReviewSources(
          first: 50
          after: $after
          orderBy: { direction: ASC, field: CREATED_AT }
        ) {
          pageInfo {
            hasNextPage
            endCursor
          }
          edges {
            node {
              id
              name
              connectorAccount {
                name
              }
            }
          }
        }
      }
    }
  }
`;

interface ChangeFeedSourceOption {
  id: string;
  name: string;
  accountName?: string | null;
}

export const accessInventoryChangeEventsListFragment = graphql`
  fragment AccessInventoryChangeEventsList_organization on Organization
  @refetchable(queryName: "AccessInventoryChangeEventsListRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 25 }
    after: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    filter: { type: "AccessInventoryChangeEventFilter", defaultValue: null }
  ) {
    id
    accessReviewSources(
      first: 50
      orderBy: { direction: ASC, field: CREATED_AT }
    ) {
      pageInfo {
        hasNextPage
        endCursor
      }
      edges {
        node {
          id
          name
          connectorAccount {
            name
          }
        }
      }
    }
    accessInventoryChangeEvents(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: { direction: DESC, field: EFFECTIVE_AT }
      filter: $filter
    ) @required(action: THROW) {
      pageInfo {
        hasNextPage
        hasPreviousPage
        startCursor
        endCursor
      }
      edges {
        node {
          id
          ...AccessInventoryChangeEventListItem_event
        }
      }
    }
  }
`;

interface AccessInventoryChangeEventsListProps {
  organizationKey: AccessInventoryChangeEventsList_organization$key;
}

export function AccessInventoryChangeEventsList({
  organizationKey,
}: AccessInventoryChangeEventsListProps) {
  const { t } = useTranslation("organizations/access-reviews");
  const { graphqlFilter, hasActiveFilters, clearFilters }
    = useAccessInventoryChangeEventsFilters();
  const [isRefetchPending, startRefetchTransition] = useTransition();
  const skipFirstRefetch = useRef(true);
  const [organization, refetch] = useRefetchableFragment<
    AccessInventoryChangeEventsListRefetchQuery,
    AccessInventoryChangeEventsList_organization$key
  >(accessInventoryChangeEventsListFragment, organizationKey);

  const pageVariablesRef = useRef<CursorPaginationVariables>({
    first: ACCESS_INVENTORY_CHANGE_EVENTS_PAGE_SIZE,
    after: null,
    last: null,
    before: null,
  });

  const refetchPage = useCallback((variables: CursorPaginationVariables) => {
    pageVariablesRef.current = variables;
    refetch(
      { ...variables, filter: graphqlFilter },
      { fetchPolicy: "store-or-network" },
    );
  }, [graphqlFilter, refetch]);

  const { isPending: isPagePending, goPrevious, goNext } = useCursorPagination(
    refetchPage,
    organization.accessInventoryChangeEvents.pageInfo,
    ACCESS_INVENTORY_CHANGE_EVENTS_PAGE_SIZE,
  );

  useEffect(() => {
    if (skipFirstRefetch.current) {
      skipFirstRefetch.current = false;
      return;
    }

    pageVariablesRef.current = {
      first: ACCESS_INVENTORY_CHANGE_EVENTS_PAGE_SIZE,
      after: null,
      last: null,
      before: null,
    };
    startRefetchTransition(() => {
      refetch(
        { ...pageVariablesRef.current, filter: graphqlFilter },
        { fetchPolicy: "network-only" },
      );
    });
  }, [graphqlFilter, refetch]);

  const environment = useRelayEnvironment();
  const toast = useToast();
  const [extraSources, setExtraSources] = useState<ChangeFeedSourceOption[]>([]);
  const [sourceCursor, setSourceCursor] = useState<string | null>(
    organization.accessReviewSources?.pageInfo.endCursor ?? null,
  );
  const [hasMoreSources, setHasMoreSources] = useState(
    organization.accessReviewSources?.pageInfo.hasNextPage ?? false,
  );
  const [loadingSources, setLoadingSources] = useState(false);

  const sources = useMemo(() => {
    const initial = (organization.accessReviewSources?.edges ?? []).map(({ node }) => ({
      id: node.id,
      name: node.name,
      accountName: node.connectorAccount?.name,
    }));
    const seen = new Set(initial.map(source => source.id));
    return [
      ...initial,
      ...extraSources.filter(source => !seen.has(source.id)),
    ];
  }, [extraSources, organization.accessReviewSources?.edges]);

  const loadMoreSources = useCallback(() => {
    if (!hasMoreSources || loadingSources || sourceCursor == null) {
      return;
    }

    setLoadingSources(true);
    fetchQuery<AccessInventoryChangeEventsListSourcesQuery>(
      environment,
      accessInventoryChangeEventsListSourcesQuery,
      { organizationId: organization.id, after: sourceCursor },
      { fetchPolicy: "network-only" },
    ).subscribe({
      next: (data) => {
        const connection = data.organization?.accessReviewSources;
        if (connection == null) {
          setLoadingSources(false);
          return;
        }

        setExtraSources(previous => [
          ...previous,
          ...connection.edges.map(({ node }) => ({
            id: node.id,
            name: node.name,
            accountName: node.connectorAccount?.name,
          })),
        ]);
        setSourceCursor(connection.pageInfo.endCursor ?? null);
        setHasMoreSources(connection.pageInfo.hasNextPage);
        setLoadingSources(false);
      },
      error: () => {
        setLoadingSources(false);
        toast.add({
          title: t("changes.errors.loadSources"),
          type: "error",
        });
      },
    });
  }, [
    environment,
    hasMoreSources,
    loadingSources,
    organization.id,
    sourceCursor,
    t,
    toast,
  ]);

  const edges = organization.accessInventoryChangeEvents.edges;
  const pageInfo = organization.accessInventoryChangeEvents.pageInfo;
  const isPending = isRefetchPending || isPagePending;
  const showPager = pageInfo.hasPreviousPage || pageInfo.hasNextPage;
  const { root, results, empty, emptyIcon, emptyBody, emptyActions, pager }
    = accessInventoryChangeEventsList({ pending: isPending });

  return (
    <div className={root()}>
      <AccessInventoryChangeEventsFilters
        sources={sources}
        hasMoreSources={hasMoreSources}
        loadingSources={loadingSources}
        onLoadMoreSources={loadMoreSources}
      />
      {edges.length === 0
        ? (
            <Card variant="soft" size={2}>
              <div className={empty()} role="status">
                <span aria-hidden className={emptyIcon()}>
                  {hasActiveFilters
                    ? <FunnelIcon size={32} weight="duotone" />
                    : <ClockCounterClockwiseIcon size={32} weight="duotone" />}
                </span>
                <div className={emptyBody()}>
                  <Heading level={2} size={4} weight="medium" highContrast>
                    {t(hasActiveFilters ? "changes.emptyFiltered" : "changes.empty")}
                  </Heading>
                  <Text size={2} color="neutral">
                    {t(
                      hasActiveFilters
                        ? "changes.emptyFilteredDescription"
                        : "changes.emptyDescription",
                    )}
                  </Text>
                </div>
                <div className={emptyActions()}>
                  {hasActiveFilters
                    ? (
                        <Button
                          size={2}
                          variant="soft"
                          color="neutral"
                          onClick={clearFilters}
                        >
                          {t("changes.actions.clearFilters")}
                        </Button>
                      )
                    : (
                        <ButtonLink
                          to="../sources"
                          size={2}
                          variant="soft"
                          color="neutral"
                        >
                          {t("changes.actions.manageSources")}
                        </ButtonLink>
                      )}
                </div>
              </div>
            </Card>
          )
        : (
            <>
              <div aria-busy={isPending} className={results()}>
                <Table variant="surface" layout="fixed">
                  <TableHeader>
                    <TableRow>
                      <TableColumnHeaderCell width="10rem" minWidth="10rem">
                        {t("changes.columns.changeType")}
                      </TableColumnHeaderCell>
                      <TableColumnHeaderCell overflow="truncate">
                        {t("changes.columns.principal")}
                      </TableColumnHeaderCell>
                      <TableColumnHeaderCell overflow="truncate">
                        {t("changes.columns.resource")}
                      </TableColumnHeaderCell>
                      <TableColumnHeaderCell width="8rem" minWidth="8rem">
                        {t("changes.columns.entitlement")}
                      </TableColumnHeaderCell>
                      <TableColumnHeaderCell width="10rem" minWidth="10rem">
                        {t("changes.columns.source")}
                      </TableColumnHeaderCell>
                      <TableColumnHeaderCell width="10rem" minWidth="10rem">
                        {t("changes.columns.effectiveAt")}
                      </TableColumnHeaderCell>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {edges.map(({ node }) => (
                      <AccessInventoryChangeEventListItem
                        key={node.id}
                        eventKey={node}
                      />
                    ))}
                  </TableBody>
                </Table>
              </div>
              {showPager && (
                <div className={pager()}>
                  <Pagination
                    hasPrevious={pageInfo.hasPreviousPage}
                    hasNext={pageInfo.hasNextPage}
                    previousLabel={t("changes.actions.previous")}
                    nextLabel={t("changes.actions.next")}
                    showLabels
                    disabled={isPending}
                    onPrevious={goPrevious}
                    onNext={goNext}
                  />
                </div>
              )}
            </>
          )}
    </div>
  );
}
