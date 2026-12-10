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
): Promise<string[]> {
  const ids: string[] = [];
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
      break;
    }

    for (const edge of node.inventoryAssets.edges) {
      ids.push(edge.node.id);
    }

    if (!node.inventoryAssets.pageInfo.hasNextPage) {
      return ids;
    }

    after = node.inventoryAssets.pageInfo.endCursor ?? null;
    if (after == null) {
      break;
    }
  }

  return ids;
}
