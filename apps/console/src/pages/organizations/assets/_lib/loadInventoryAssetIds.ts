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

import type { Environment } from "react-relay";
import { fetchQuery, graphql } from "relay-runtime";

import type {
  InventoryAssetFilter,
  loadInventoryAssetIdsQuery$data,
  loadInventoryAssetIdsQuery$variables,
} from "#/__generated__/core/loadInventoryAssetIdsQuery.graphql";

const pageSize = 500;
const pageCap = 40;

export interface InventoryAssetSelection {
  id: string;
  name: string;
}

// InventoryAssetSelectionLimitError means the filter has more rows than
// this read will collect. Callers must not act on a prefix of that set.
export class InventoryAssetSelectionLimitError extends Error {
  constructor() {
    super("inventory asset selection exceeds the page cap");
    this.name = "InventoryAssetSelectionLimitError";
  }
}

const inventoryAssetIdsQuery = graphql`
  query loadInventoryAssetIdsQuery(
    $organizationId: ID!
    $first: Int!
    $after: CursorKey
    $filter: InventoryAssetFilter
  ) {
    node(id: $organizationId) {
      __typename
      ... on Organization {
        inventoryAssets(first: $first, after: $after, filter: $filter) {
          pageInfo {
            hasNextPage
            endCursor
          }
          edges {
            node {
              id
              name
            }
          }
        }
      }
    }
  }
`;

// loadInventoryAssetIds reads every active asset id in the current filter.
// The header checkbox only covers the page on screen.
export async function loadInventoryAssetIds(
  environment: Environment,
  organizationId: string,
  filter: InventoryAssetFilter,
): Promise<InventoryAssetSelection[]> {
  const assets: InventoryAssetSelection[] = [];
  let after: string | null = null;

  for (let page = 0; page < pageCap; page += 1) {
    const variables: loadInventoryAssetIdsQuery$variables = {
      organizationId,
      first: pageSize,
      after,
      filter,
    };
    const data = await fetchQuery(
      environment,
      inventoryAssetIdsQuery,
      variables,
      { fetchPolicy: "network-only" },
    ).toPromise() as loadInventoryAssetIdsQuery$data | undefined;

    const node = data?.node;
    if (node == null || node.__typename !== "Organization" || node.inventoryAssets == null) {
      throw new Error("inventory asset selection is unavailable");
    }

    for (const edge of node.inventoryAssets.edges) {
      assets.push({ id: edge.node.id, name: edge.node.name });
    }

    if (!node.inventoryAssets.pageInfo.hasNextPage) {
      return assets;
    }

    after = node.inventoryAssets.pageInfo.endCursor ?? null;
    if (after == null) {
      throw new InventoryAssetSelectionLimitError();
    }
  }

  throw new InventoryAssetSelectionLimitError();
}
