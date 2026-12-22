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

import { Suspense, useEffect, useMemo, useRef, useState } from "react";
import { type PreloadedQuery, useLazyLoadQuery, usePreloadedQuery, useQueryLoader } from "react-relay";
import { useLocation } from "react-router";
import { graphql } from "relay-runtime";

import type { AssetGraphListQuery } from "#/__generated__/core/AssetGraphListQuery.graphql";
import type { AssetsPageLoaderProvidersQuery } from "#/__generated__/core/AssetsPageLoaderProvidersQuery.graphql";
import type { AssetsPageLoaderQuery } from "#/__generated__/core/AssetsPageLoaderQuery.graphql";
import type { InventoryAssetsPageQuery } from "#/__generated__/core/InventoryAssetsPageQuery.graphql";
import { PageSkeleton } from "#/components/skeletons/PageSkeleton";
import { assetsQuery } from "#/hooks/graph/AssetGraph";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";

import {
  assetListPagination,
  ASSETS_REGISTER_PAGE_SIZE,
  useAssetListCursors,
} from "./_lib/assetListCursors";
import {
  ASSET_PAGE_SIZE,
  InventoryAssetProvidersProvider,
  useInventoryAssetListFilters,
} from "./_lib/useInventoryAssetListFilters";
import { AssetsPage } from "./AssetsPage";
import { AssetsPageSkeleton } from "./AssetsPageSkeleton";
import { InventoryAssetsPage, inventoryAssetsPageQuery } from "./InventoryAssetsPage";

const assetsPageFlagQuery = graphql`
  query AssetsPageLoaderQuery($organizationId: ID!) {
    node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        assetInventoryEnabled
      }
    }
  }
`;

const inventoryAssetProvidersQuery = graphql`
  query AssetsPageLoaderProvidersQuery($organizationId: ID!) {
    node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        inventoryAssetProviders @required(action: THROW) {
          provider
        }
      }
    }
  }
`;

function initialAssetListFetchPolicy(state: unknown): "store-and-network" | "network-only" {
  if (typeof state !== "object" || state == null || !("assetListFetch" in state)) {
    return "store-and-network";
  }
  return state.assetListFetch === "network-only" ? "network-only" : "store-and-network";
}

export default function AssetsPageLoader() {
  const organizationId = useOrganizationId();
  const { resetPagination } = useAssetListCursors(ASSETS_REGISTER_PAGE_SIZE);
  const resetPaginationRef = useRef(resetPagination);
  const [trackedOrganizationId, setTrackedOrganizationId] = useState(organizationId);
  const [dropCursors, setDropCursors] = useState(false);
  // The list loaders unmount while the organization flag reloads, so they
  // never observe the previous id. Drop cursors here, where the route stays
  // mounted, before those loaders read the URL.
  if (trackedOrganizationId !== organizationId) {
    setTrackedOrganizationId(organizationId);
    setDropCursors(true);
  }
  const [queryRef, loadQuery] = useQueryLoader<AssetsPageLoaderQuery>(assetsPageFlagQuery);

  useEffect(() => {
    resetPaginationRef.current = resetPagination;
  }, [resetPagination]);

  useEffect(() => {
    if (!dropCursors) {
      return;
    }
    resetPaginationRef.current();
  }, [dropCursors]);

  useEffect(() => {
    loadQuery({ organizationId }, { fetchPolicy: "store-and-network" });
  }, [loadQuery, organizationId]);

  const currentQueryRef = queryRef != null && queryRef.variables.organizationId === organizationId
    ? queryRef
    : null;

  if (currentQueryRef == null) {
    return <AssetsPageSkeleton />;
  }

  return (
    <Suspense fallback={<AssetsPageSkeleton />}>
      <AssetsPageSwitch
        queryRef={currentQueryRef}
        dropCursors={dropCursors}
        onCursorsDropped={() => {
          setDropCursors(false);
        }}
      />
    </Suspense>
  );
}

function AssetsPageSwitch(props: {
  queryRef: PreloadedQuery<AssetsPageLoaderQuery>;
  dropCursors: boolean;
  onCursorsDropped: () => void;
}) {
  const data = usePreloadedQuery<AssetsPageLoaderQuery>(assetsPageFlagQuery, props.queryRef);
  const organizationId = useOrganizationId();

  if (data.node.__typename !== "Organization") {
    throw new NotFoundError("invalid type for organization node");
  }

  if (!data.node.assetInventoryEnabled) {
    return (
      <LegacyAssetsLoader
        organizationId={organizationId}
        dropCursors={props.dropCursors}
        onCursorsDropped={props.onCursorsDropped}
      />
    );
  }

  return (
    <InventoryAssetsLoader
      organizationId={organizationId}
      dropCursors={props.dropCursors}
      onCursorsDropped={props.onCursorsDropped}
    />
  );
}

function LegacyAssetsLoader(props: {
  organizationId: string;
  dropCursors: boolean;
  onCursorsDropped: () => void;
}) {
  const { organizationId, dropCursors, onCursorsDropped } = props;
  const location = useLocation();
  const fetchPolicy = initialAssetListFetchPolicy(location.state);
  const { graphqlPagination } = useAssetListCursors(ASSETS_REGISTER_PAGE_SIZE);
  const paginationRef = useRef(graphqlPagination);
  const dropCursorsRef = useRef(dropCursors);
  const onCursorsDroppedRef = useRef(onCursorsDropped);
  const [queryRef, loadQuery] = useQueryLoader<AssetGraphListQuery>(assetsQuery);

  useEffect(() => {
    paginationRef.current = graphqlPagination;
  }, [graphqlPagination]);

  useEffect(() => {
    dropCursorsRef.current = dropCursors;
  }, [dropCursors]);

  useEffect(() => {
    onCursorsDroppedRef.current = onCursorsDropped;
  }, [onCursorsDropped]);

  useEffect(() => {
    const dropped = dropCursorsRef.current;
    const pagination = dropped
      ? assetListPagination(null, null, ASSETS_REGISTER_PAGE_SIZE)
      : paginationRef.current;

    loadQuery({
      organizationId,
      ...pagination,
    }, { fetchPolicy });

    if (dropped) {
      onCursorsDroppedRef.current();
    }
  }, [fetchPolicy, loadQuery, organizationId]);

  const currentQueryRef = queryRef != null && queryRef.variables.organizationId === organizationId
    ? queryRef
    : null;

  if (currentQueryRef == null) {
    return <PageSkeleton />;
  }

  return (
    <Suspense fallback={<PageSkeleton />}>
      <AssetsPage key={organizationId} queryRef={currentQueryRef} />
    </Suspense>
  );
}

function InventoryAssetsLoader(props: {
  organizationId: string;
  dropCursors: boolean;
  onCursorsDropped: () => void;
}) {
  return (
    <Suspense fallback={<AssetsPageSkeleton />}>
      <InventoryAssetsWithProviders
        organizationId={props.organizationId}
        dropCursors={props.dropCursors}
        onCursorsDropped={props.onCursorsDropped}
      />
    </Suspense>
  );
}

function InventoryAssetsWithProviders(props: {
  organizationId: string;
  dropCursors: boolean;
  onCursorsDropped: () => void;
}) {
  const { organizationId } = props;
  const data = useLazyLoadQuery<AssetsPageLoaderProvidersQuery>(
    inventoryAssetProvidersQuery,
    { organizationId },
  );

  if (data.node.__typename !== "Organization") {
    throw new NotFoundError("invalid type for organization node");
  }

  const listed = data.node.inventoryAssetProviders;
  const knownProviders = useMemo(
    () => listed.map(provider => provider.provider),
    [listed],
  );

  return (
    <InventoryAssetProvidersProvider providers={knownProviders}>
      <InventoryAssetsQuery
        organizationId={organizationId}
        dropCursors={props.dropCursors}
        onCursorsDropped={props.onCursorsDropped}
      />
    </InventoryAssetProvidersProvider>
  );
}

function InventoryAssetsQuery(props: {
  organizationId: string;
  dropCursors: boolean;
  onCursorsDropped: () => void;
}) {
  const { organizationId, dropCursors, onCursorsDropped } = props;
  const location = useLocation();
  const fetchPolicy = initialAssetListFetchPolicy(location.state);
  const { filter, order, graphqlPagination } = useInventoryAssetListFilters();
  const filterRef = useRef(filter);
  const orderRef = useRef(order);
  const paginationRef = useRef(graphqlPagination);
  const dropCursorsRef = useRef(dropCursors);
  const onCursorsDroppedRef = useRef(onCursorsDropped);
  const [queryRef, loadQuery] = useQueryLoader<InventoryAssetsPageQuery>(inventoryAssetsPageQuery);

  useEffect(() => {
    filterRef.current = filter;
  }, [filter]);

  useEffect(() => {
    dropCursorsRef.current = dropCursors;
  }, [dropCursors]);

  useEffect(() => {
    onCursorsDroppedRef.current = onCursorsDropped;
  }, [onCursorsDropped]);

  useEffect(() => {
    orderRef.current = order;
  }, [order]);

  useEffect(() => {
    paginationRef.current = graphqlPagination;
  }, [graphqlPagination]);

  useEffect(() => {
    const dropped = dropCursorsRef.current;
    const pagination = dropped
      ? assetListPagination(null, null, ASSET_PAGE_SIZE)
      : paginationRef.current;

    loadQuery({
      organizationId,
      ...pagination,
      filter: filterRef.current,
      order: orderRef.current,
    }, { fetchPolicy });

    if (dropped) {
      onCursorsDroppedRef.current();
    }
  }, [fetchPolicy, loadQuery, organizationId]);

  const currentQueryRef = queryRef != null && queryRef.variables.organizationId === organizationId
    ? queryRef
    : null;

  if (currentQueryRef == null) {
    return <AssetsPageSkeleton />;
  }

  return (
    <Suspense fallback={<AssetsPageSkeleton />}>
      <InventoryAssetsPage key={organizationId} queryRef={currentQueryRef} />
    </Suspense>
  );
}
