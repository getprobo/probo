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

import { Suspense, useEffect } from "react";
import { type PreloadedQuery, usePreloadedQuery, useQueryLoader } from "react-relay";
import { useParams } from "react-router";
import { graphql } from "relay-runtime";

import type { AssetDetailsPageLoaderQuery } from "#/__generated__/core/AssetDetailsPageLoaderQuery.graphql";
import type { AssetGraphNodeQuery } from "#/__generated__/core/AssetGraphNodeQuery.graphql";
import type { InventoryAssetDetailsPageQuery } from "#/__generated__/core/InventoryAssetDetailsPageQuery.graphql";
import { PageSkeleton } from "#/components/skeletons/PageSkeleton";
import { assetNodeQuery } from "#/hooks/graph/AssetGraph";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";

import { AssetDetailsPage } from "./AssetDetailsPage";
import { AssetDetailsPageSkeleton } from "./AssetDetailsPageSkeleton";
import {
  InventoryAssetDetailsPage,
  inventoryAssetDetailsPageQuery,
} from "./InventoryAssetDetailsPage";

const assetDetailsPageFlagQuery = graphql`
  query AssetDetailsPageLoaderQuery($assetId: ID!) {
    node(id: $assetId) @required(action: THROW) {
      __typename
      ... on Asset {
        organization @required(action: THROW) {
          id
          assetInventoryEnabled
        }
      }
    }
  }
`;

export default function AssetDetailsPageLoader() {
  const { assetId } = useParams<{ assetId: string }>();
  const [queryRef, loadQuery] = useQueryLoader<AssetDetailsPageLoaderQuery>(assetDetailsPageFlagQuery);

  useEffect(() => {
    if (assetId == null) {
      return;
    }
    loadQuery({ assetId }, { fetchPolicy: "store-and-network" });
  }, [assetId, loadQuery]);

  const currentQueryRef = queryRef != null && assetId != null && queryRef.variables.assetId === assetId
    ? queryRef
    : null;

  if (currentQueryRef == null) {
    return <AssetDetailsPageSkeleton />;
  }

  return (
    <Suspense fallback={<AssetDetailsPageSkeleton />}>
      <AssetDetailsSwitch queryRef={currentQueryRef} />
    </Suspense>
  );
}

function AssetDetailsSwitch(props: { queryRef: PreloadedQuery<AssetDetailsPageLoaderQuery> }) {
  const organizationId = useOrganizationId();
  const data = usePreloadedQuery<AssetDetailsPageLoaderQuery>(
    assetDetailsPageFlagQuery,
    props.queryRef,
  );
  const assetId = props.queryRef.variables.assetId;

  if (data.node.__typename !== "Asset" || data.node.organization == null) {
    throw new NotFoundError("invalid type for asset node");
  }

  // The route can name an asset from another organization. Both the
  // inventory loader and the flag-off loader render only after this.
  if (data.node.organization.id !== organizationId) {
    throw new NotFoundError("asset organization does not match route");
  }

  if (!data.node.organization.assetInventoryEnabled) {
    return <LegacyAssetDetailsLoader assetId={assetId} />;
  }

  return <InventoryAssetDetailsLoader assetId={assetId} />;
}

function LegacyAssetDetailsLoader(props: { assetId: string }) {
  const { assetId } = props;
  const [queryRef, loadQuery] = useQueryLoader<AssetGraphNodeQuery>(assetNodeQuery);

  useEffect(() => {
    loadQuery({ assetId }, { fetchPolicy: "store-and-network" });
  }, [loadQuery, assetId]);

  const currentQueryRef = queryRef != null && queryRef.variables.assetId === assetId
    ? queryRef
    : null;

  if (currentQueryRef == null) {
    return <PageSkeleton />;
  }

  return (
    <Suspense fallback={<PageSkeleton />}>
      <AssetDetailsPage key={assetId} queryRef={currentQueryRef} />
    </Suspense>
  );
}

function InventoryAssetDetailsLoader(props: { assetId: string }) {
  const { assetId } = props;
  const [queryRef, loadQuery] = useQueryLoader<InventoryAssetDetailsPageQuery>(
    inventoryAssetDetailsPageQuery,
  );

  useEffect(() => {
    loadQuery({ assetId }, { fetchPolicy: "store-and-network" });
  }, [loadQuery, assetId]);

  const currentQueryRef = queryRef != null && queryRef.variables.assetId === assetId
    ? queryRef
    : null;

  if (currentQueryRef == null) {
    return <AssetDetailsPageSkeleton />;
  }

  return (
    <Suspense fallback={<AssetDetailsPageSkeleton />}>
      <InventoryAssetDetailsPage key={assetId} queryRef={currentQueryRef} />
    </Suspense>
  );
}
