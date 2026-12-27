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

import { FunnelIcon, KeyIcon, PlusIcon } from "@phosphor-icons/react";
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

import type { AccessInventoryGrantsList_organization$key } from "#/__generated__/core/AccessInventoryGrantsList_organization.graphql";
import type { AccessInventoryGrantsListRefetchQuery } from "#/__generated__/core/AccessInventoryGrantsListRefetchQuery.graphql";
import type { AccessInventoryGrantsListSourcesQuery } from "#/__generated__/core/AccessInventoryGrantsListSourcesQuery.graphql";
import type { CursorPaginationVariables } from "#/lib/relay/useCursorPagination";
import { useCursorPagination } from "#/lib/relay/useCursorPagination";

import { ACCESS_INVENTORY_GRANTS_PAGE_SIZE } from "../_lib/pageSize";
import {
  accessInventoryGrantsFilterKey,
  useAccessInventoryGrantsFilters,
} from "../_lib/useAccessInventoryGrantsFilters";

import { AccessInventoryGrantListItem } from "./AccessInventoryGrantListItem";
import { AccessInventoryGrantsFilters } from "./AccessInventoryGrantsFilters";
import { AccessInventorySourceSyncStatus } from "./AccessInventorySourceSyncStatus";
import { accessInventoryGrantsList } from "./variants";

const accessInventoryGrantsListSourcesQuery = graphql`
  query AccessInventoryGrantsListSourcesQuery(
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
              lastSuccessfulSyncAt
              nextSyncAt
              syncConsecutiveFailures
              canSync: permission(action: "access-review:source:sync")
              latestSyncRun {
                status
              }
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

interface InventorySourceOption {
  id: string;
  name: string;
  accountName?: string | null;
  lastSuccessfulSyncAt?: string | null;
  nextSyncAt?: string | null;
  syncConsecutiveFailures: number;
  canSync: boolean;
  latestSyncStatus?: string | null;
}

export const accessInventoryGrantsListFragment = graphql`
  fragment AccessInventoryGrantsList_organization on Organization
  @refetchable(queryName: "AccessInventoryGrantsListRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 25 }
    after: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    filter: { type: "AccessInventoryGrantFilter", defaultValue: null }
  ) {
    id
    accessReviewSources(
      first: 50
      orderBy: { direction: ASC, field: CREATED_AT }
    ) {
      totalCount
      pageInfo {
        hasNextPage
        endCursor
      }
      edges {
        node {
          id
          name
          lastSuccessfulSyncAt
          nextSyncAt
          syncConsecutiveFailures
          canSync: permission(action: "access-review:source:sync")
          latestSyncRun {
            status
          }
          connectorAccount {
            name
          }
        }
      }
    }
    accessInventoryGrants(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: { direction: DESC, field: CREATED_AT }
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
          ...AccessInventoryGrantListItem_grant
        }
      }
    }
  }
`;

interface AccessInventoryGrantsListProps {
  organizationKey: AccessInventoryGrantsList_organization$key;
  loadedFilterKey: string;
}

export function AccessInventoryGrantsList({
  organizationKey,
  loadedFilterKey,
}: AccessInventoryGrantsListProps) {
  const { t } = useTranslation("organizations/access-reviews");
  const { graphqlFilter, hasActiveFilters, clearFilters }
    = useAccessInventoryGrantsFilters();
  const [isRefetchPending, startRefetchTransition] = useTransition();
  const skipFirstRefetch = useRef(true);
  const [organization, refetch] = useRefetchableFragment<
    AccessInventoryGrantsListRefetchQuery,
    AccessInventoryGrantsList_organization$key
  >(accessInventoryGrantsListFragment, organizationKey);

  const pageVariablesRef = useRef<CursorPaginationVariables>({
    first: ACCESS_INVENTORY_GRANTS_PAGE_SIZE,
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
    organization.accessInventoryGrants.pageInfo,
    ACCESS_INVENTORY_GRANTS_PAGE_SIZE,
  );

  useEffect(() => {
    const matchesLoaded
      = accessInventoryGrantsFilterKey(graphqlFilter) === loadedFilterKey;
    if (skipFirstRefetch.current) {
      skipFirstRefetch.current = false;
      if (matchesLoaded) {
        return;
      }
    }

    pageVariablesRef.current = {
      first: ACCESS_INVENTORY_GRANTS_PAGE_SIZE,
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
  }, [graphqlFilter, loadedFilterKey, refetch]);

  const environment = useRelayEnvironment();
  const toast = useToast();
  const [extraSources, setExtraSources] = useState<InventorySourceOption[]>([]);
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
      lastSuccessfulSyncAt: node.lastSuccessfulSyncAt,
      nextSyncAt: node.nextSyncAt,
      syncConsecutiveFailures: node.syncConsecutiveFailures,
      canSync: node.canSync,
      latestSyncStatus: node.latestSyncRun?.status ?? null,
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
    fetchQuery<AccessInventoryGrantsListSourcesQuery>(
      environment,
      accessInventoryGrantsListSourcesQuery,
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
            lastSuccessfulSyncAt: node.lastSuccessfulSyncAt,
            nextSyncAt: node.nextSyncAt,
            syncConsecutiveFailures: node.syncConsecutiveFailures,
            canSync: node.canSync,
            latestSyncStatus: node.latestSyncRun?.status ?? null,
          })),
        ]);
        setSourceCursor(connection.pageInfo.endCursor ?? null);
        setHasMoreSources(connection.pageInfo.hasNextPage);
        setLoadingSources(false);
      },
      error: () => {
        setLoadingSources(false);
        toast.add({
          title: t("grants.sync.errors.loadSources"),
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

  const refreshExtraSources = useCallback(() => {
    const firstCursor = organization.accessReviewSources?.pageInfo.endCursor ?? null;
    if (extraSources.length === 0 || firstCursor == null) {
      return;
    }

    const wanted = extraSources.length;

    const loadPage = (after: string, collected: InventorySourceOption[]) => {
      fetchQuery<AccessInventoryGrantsListSourcesQuery>(
        environment,
        accessInventoryGrantsListSourcesQuery,
        { organizationId: organization.id, after },
        { fetchPolicy: "network-only" },
      ).subscribe({
        next: (data) => {
          const connection = data.organization?.accessReviewSources;
          if (connection == null) {
            return;
          }

          const next = [
            ...collected,
            ...connection.edges.map(({ node }) => ({
              id: node.id,
              name: node.name,
              accountName: node.connectorAccount?.name,
              lastSuccessfulSyncAt: node.lastSuccessfulSyncAt,
              nextSyncAt: node.nextSyncAt,
              syncConsecutiveFailures: node.syncConsecutiveFailures,
              canSync: node.canSync,
              latestSyncStatus: node.latestSyncRun?.status ?? null,
            })),
          ];

          if (
            connection.pageInfo.hasNextPage
            && next.length < wanted
            && connection.pageInfo.endCursor != null
          ) {
            loadPage(connection.pageInfo.endCursor, next);
            return;
          }

          setExtraSources(next);
        },
        error: () => {
          toast.add({
            title: t("grants.sync.errors.loadSources"),
            type: "error",
          });
        },
      });
    };

    loadPage(firstCursor, []);
  }, [
    environment,
    extraSources.length,
    organization.accessReviewSources?.pageInfo.endCursor,
    organization.id,
    t,
    toast,
  ]);

  const edges = organization.accessInventoryGrants.edges;
  const pageInfo = organization.accessInventoryGrants.pageInfo;
  const isPending = isRefetchPending || isPagePending;
  const { root, results, empty, emptyIcon, emptyBody, emptyActions, pager }
    = accessInventoryGrantsList({ pending: isPending });
  const showPager = pageInfo.hasPreviousPage || pageInfo.hasNextPage;

  return (
    <div className={root()}>
      <AccessInventoryGrantsFilters sources={sources} />
      <AccessInventorySourceSyncStatus
        sources={sources}
        totalSourcesCount={organization.accessReviewSources?.totalCount ?? null}
        hasMoreSources={hasMoreSources}
        loadingSources={loadingSources}
        onLoadMoreSources={loadMoreSources}
        onSynced={refreshExtraSources}
      />
      {edges.length === 0
        ? (
            <Card variant="soft" size={2}>
              <div className={empty()} role="status">
                <span aria-hidden className={emptyIcon()}>
                  {hasActiveFilters
                    ? <FunnelIcon size={32} weight="duotone" />
                    : <KeyIcon size={32} weight="duotone" />}
                </span>
                <div className={emptyBody()}>
                  <Heading level={2} size={4} weight="medium" highContrast>
                    {t(hasActiveFilters ? "grants.emptyFiltered" : "grants.empty")}
                  </Heading>
                  <Text size={2} color="neutral">
                    {t(
                      hasActiveFilters
                        ? "grants.emptyFilteredDescription"
                        : sources.length === 0
                          ? "grants.emptyDescription"
                          : "grants.emptyWithSourcesDescription",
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
                          {t("grants.actions.clearFilters")}
                        </Button>
                      )
                    : sources.length === 0
                      ? (
                          <ButtonLink
                            to="../sources"
                            size={2}
                            variant="solid"
                            iconStart={<PlusIcon />}
                          >
                            {t("grants.actions.connectSource")}
                          </ButtonLink>
                        )
                      : (
                          <ButtonLink
                            to="../sources"
                            size={2}
                            variant="soft"
                            color="neutral"
                          >
                            {t("grants.actions.manageSources")}
                          </ButtonLink>
                        )}
                </div>
              </div>
            </Card>
          )
        : (
            <div aria-busy={isPending} className={results()}>
              <Table variant="surface" layout="fixed">
                <TableHeader>
                  <TableRow>
                    <TableColumnHeaderCell overflow="truncate">
                      {t("grants.columns.principal")}
                    </TableColumnHeaderCell>
                    <TableColumnHeaderCell overflow="truncate">
                      {t("grants.columns.resource")}
                    </TableColumnHeaderCell>
                    <TableColumnHeaderCell width="8rem" minWidth="8rem">
                      {t("grants.columns.entitlement")}
                    </TableColumnHeaderCell>
                    <TableColumnHeaderCell width="12rem" minWidth="12rem">
                      {t("grants.columns.source")}
                    </TableColumnHeaderCell>
                    <TableColumnHeaderCell width="9rem" minWidth="9rem">
                      {t("grants.columns.presence")}
                    </TableColumnHeaderCell>
                    <TableColumnHeaderCell width="10rem" minWidth="10rem">
                      {t("grants.columns.lastSeen")}
                    </TableColumnHeaderCell>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {edges.map(({ node }) => (
                    <AccessInventoryGrantListItem
                      key={node.id}
                      grantKey={node}
                    />
                  ))}
                </TableBody>
              </Table>
            </div>
          )}
      {showPager && (
        <div className={pager()}>
          <Pagination
            hasPrevious={pageInfo.hasPreviousPage}
            hasNext={pageInfo.hasNextPage}
            previousLabel={t("grants.actions.previous")}
            nextLabel={t("grants.actions.next")}
            showLabels
            disabled={isPending}
            onPrevious={goPrevious}
            onNext={goNext}
          />
        </div>
      )}
    </div>
  );
}
