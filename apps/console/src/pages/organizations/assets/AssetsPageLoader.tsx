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

import { Suspense, useEffect, useMemo, useRef } from "react";
import { type PreloadedQuery, useLazyLoadQuery, usePreloadedQuery, useQueryLoader } from "react-relay";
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
  LEGACY_ASSETS_PAGE_SIZE,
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

export default function AssetsPageLoader() {
  const organizationId = useOrganizationId();
  const [queryRef, loadQuery] = useQueryLoader<AssetsPageLoaderQuery>(assetsPageFlagQuery);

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
      <AssetsPageSwitch queryRef={currentQueryRef} />
    </Suspense>
  );
}

function AssetsPageSwitch(props: { queryRef: PreloadedQuery<AssetsPageLoaderQuery> }) {
  const data = usePreloadedQuery<AssetsPageLoaderQuery>(assetsPageFlagQuery, props.queryRef);
  const organizationId = useOrganizationId();

  if (data.node.__typename !== "Organization") {
    throw new NotFoundError("invalid type for organization node");
  }

  if (!data.node.assetInventoryEnabled) {
    return <LegacyAssetsLoader organizationId={organizationId} />;
  }

  return <InventoryAssetsLoader organizationId={organizationId} />;
}

function LegacyAssetsLoader(props: { organizationId: string }) {
  const { organizationId } = props;
  const { graphqlPagination, resetPagination } = useAssetListCursors(LEGACY_ASSETS_PAGE_SIZE);
  const paginationRef = useRef(graphqlPagination);
  const resetPaginationRef = useRef(resetPagination);
  const previousOrganizationId = useRef<string | undefined>(undefined);
  const [queryRef, loadQuery] = useQueryLoader<AssetGraphListQuery>(assetsQuery);

  useEffect(() => {
    paginationRef.current = graphqlPagination;
  }, [graphqlPagination]);

  useEffect(() => {
    resetPaginationRef.current = resetPagination;
  }, [resetPagination]);

  useEffect(() => {
    const switched = previousOrganizationId.current !== undefined
      && previousOrganizationId.current !== organizationId;
    previousOrganizationId.current = organizationId;
    const pagination = switched
      ? assetListPagination(null, null, LEGACY_ASSETS_PAGE_SIZE)
      : paginationRef.current;

    loadQuery({
      organizationId,
      ...pagination,
    }, { fetchPolicy: "store-and-network" });

    if (switched) {
      resetPaginationRef.current();
    }
  }, [loadQuery, organizationId]);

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

function InventoryAssetsLoader(props: { organizationId: string }) {
  return (
    <Suspense fallback={<AssetsPageSkeleton />}>
      <InventoryAssetsWithProviders organizationId={props.organizationId} />
    </Suspense>
  );
}

function InventoryAssetsWithProviders(props: { organizationId: string }) {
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
      <InventoryAssetsQuery organizationId={organizationId} />
    </InventoryAssetProvidersProvider>
  );
}

function InventoryAssetsQuery(props: { organizationId: string }) {
  const { organizationId } = props;
  const { filter, order, graphqlPagination, resetPagination } = useInventoryAssetListFilters();
  const filterRef = useRef(filter);
  const orderRef = useRef(order);
  const paginationRef = useRef(graphqlPagination);
  const resetPaginationRef = useRef(resetPagination);
  const previousOrganizationId = useRef<string | undefined>(undefined);
  const [queryRef, loadQuery] = useQueryLoader<InventoryAssetsPageQuery>(inventoryAssetsPageQuery);

  useEffect(() => {
    filterRef.current = filter;
  }, [filter]);

  useEffect(() => {
    orderRef.current = order;
  }, [order]);

  useEffect(() => {
    paginationRef.current = graphqlPagination;
  }, [graphqlPagination]);

  useEffect(() => {
    resetPaginationRef.current = resetPagination;
  }, [resetPagination]);

  useEffect(() => {
    const switched = previousOrganizationId.current !== undefined
      && previousOrganizationId.current !== organizationId;
    previousOrganizationId.current = organizationId;
    const pagination = switched
      ? assetListPagination(null, null, ASSET_PAGE_SIZE)
      : paginationRef.current;

    loadQuery({
      organizationId,
      ...pagination,
      filter: filterRef.current,
      order: orderRef.current,
    }, { fetchPolicy: "store-and-network" });

    if (switched) {
      resetPaginationRef.current();
    }
  }, [loadQuery, organizationId]);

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
