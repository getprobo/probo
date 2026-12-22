// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import { usePageTitle } from "@probo/hooks";
import {
  Button,
  IconPageTextLine,
  IconPlusLarge,
  IconUpload,
  PageHeader,
} from "@probo/ui";
import { useEffect, useRef, useTransition } from "react";
import { useTranslation } from "react-i18next";
import {
  graphql,
  type PreloadedQuery,
  usePreloadedQuery,
  useRefetchableFragment,
} from "react-relay";
import { Link, useLocation, useNavigate } from "react-router";

import type { AssetGraphListQuery } from "#/__generated__/core/AssetGraphListQuery.graphql";
import type { AssetsListQuery } from "#/__generated__/core/AssetsListQuery.graphql";
import type { AssetsPageFragment$key } from "#/__generated__/core/AssetsPageFragment.graphql";
import { assetsQuery } from "#/hooks/graph/AssetGraph";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { AssetsTable } from "../../../components/assets/AssetsTable";
import { ReadOnlyAssetsTable } from "../../../components/assets/ReadOnlyAssetsTable";

import {
  ASSETS_REGISTER_PAGE_SIZE,
  sameAssetListPagination,
  useAssetListCursors,
} from "./_lib/assetListCursors";
import { newAssetPath } from "./_lib/assetPath";
import { PublishAssetListDialog } from "./dialogs/PublishAssetListDialog";

const paginatedAssetsFragment = graphql`
  fragment AssetsPageFragment on Organization
  @refetchable(queryName: "AssetsListQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 10 }
    orderBy: { type: "AssetOrder", defaultValue: null }
    after: { type: "CursorKey", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
  ) {
    ...PublishAssetListDialog_organization
    assets(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: $orderBy
    ) @required(action: THROW) {
      pageInfo {
        hasNextPage
        hasPreviousPage
        startCursor
        endCursor
      }
      edges {
        node {
          # eslint-disable-next-line relay/unused-fields
          id
          # eslint-disable-next-line relay/unused-fields
          name
          # eslint-disable-next-line relay/unused-fields
          displayName
          # eslint-disable-next-line relay/unused-fields
          amount
          # eslint-disable-next-line relay/unused-fields
          assetType
          # eslint-disable-next-line relay/unused-fields
          dataTypesStored
          # eslint-disable-next-line relay/unused-fields
          owner {
            id
            # eslint-disable-next-line relay/unused-fields
            fullName
            # eslint-disable-next-line relay/unused-fields
            emailAddress
          }
          # eslint-disable-next-line relay/unused-fields
          thirdParties(first: 50) @required(action: THROW) {
            edges {
              node {
                # eslint-disable-next-line relay/unused-fields
                id
                # eslint-disable-next-line relay/unused-fields
                name
                # eslint-disable-next-line relay/unused-fields
                websiteUrl
              }
            }
          }
          canUpdate: permission(action: "core:asset:update")
          canDelete: permission(action: "core:asset:delete")
        }
      }
    }
  }
`;

type Props = {
  queryRef: PreloadedQuery<AssetGraphListQuery>;
};

export function AssetsPage(props: Props) {
  const { t } = useTranslation();
  const { t: tList } = useTranslation("organizations/assets");
  const organizationId = useOrganizationId();
  const navigate = useNavigate();
  const location = useLocation();
  const { graphqlPagination, setAfter, setBefore } = useAssetListCursors(ASSETS_REGISTER_PAGE_SIZE);
  const [isPending, startTransition] = useTransition();
  const appliedPagination = useRef(graphqlPagination);

  const data = usePreloadedQuery<AssetGraphListQuery>(
    assetsQuery,
    props.queryRef,
  );
  const [organization, refetch] = useRefetchableFragment<
    AssetsListQuery,
    AssetsPageFragment$key
  >(paginatedAssetsFragment, data.node as AssetsPageFragment$key);
  const pageInfo = organization.assets.pageInfo;
  const assets = organization.assets.edges.map(edge => edge.node);

  useEffect(() => {
    if (sameAssetListPagination(appliedPagination.current, graphqlPagination)) {
      return;
    }
    appliedPagination.current = graphqlPagination;
    startTransition(() => {
      refetch(graphqlPagination, { fetchPolicy: "store-or-network" });
    });
  }, [graphqlPagination, refetch]);

  const canWrite = assets.some(asset => asset.canDelete || asset.canUpdate);
  usePageTitle(t("assetsPage.title"));

  function refetchCurrent() {
    startTransition(() => {
      refetch(graphqlPagination, { fetchPolicy: "network-only" });
    });
  }

  function handleDeleted() {
    if (
      assets.length === 1
      && pageInfo.hasPreviousPage
      && pageInfo.startCursor != null
    ) {
      setBefore(pageInfo.startCursor);
      return;
    }
    refetchCurrent();
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title={t("assetsPage.title")}
        description={t("assetsPage.description")}
      >
        <div className="flex gap-2">
          {data.node.assetListDocument?.id && (
            <Button variant="secondary" asChild>
              <Link
                to={`/organizations/${organizationId}/governance/documents/${data.node.assetListDocument.id}`}
              >
                <IconPageTextLine size={16} />
                {t("assetsPage.actions.document")}
              </Link>
            </Button>
          )}
          {data.node.canPublishAssets && (
            <PublishAssetListDialog
              organizationKey={organization}
              onPublished={(documentId) => {
                void navigate(
                  `/organizations/${organizationId}/governance/documents/${documentId}`,
                );
              }}
            >
              <Button variant="secondary" icon={IconUpload}>
                {t("assetsPage.actions.publish")}
              </Button>
            </PublishAssetListDialog>
          )}
          {data.node.canCreateAsset && (
            <Button asChild>
              <Link
                to={{
                  pathname: newAssetPath(organizationId),
                  search: location.search,
                }}
              >
                <IconPlusLarge size={16} />
                {t("assetsPage.actions.addAsset")}
              </Link>
            </Button>
          )}
        </div>
      </PageHeader>
      <div
        aria-busy={isPending}
        className={isPending ? "space-y-6 opacity-60" : "space-y-6"}
      >
        {!canWrite
          ? (
              <ReadOnlyAssetsTable assets={assets} />
            )
          : (
              <AssetsTable
                assets={assets}
                onCreated={refetchCurrent}
                onDeleted={handleDeleted}
              />
            )}
        {(pageInfo.hasPreviousPage || pageInfo.hasNextPage) && (
          <div className="flex justify-center gap-2">
            <Button
              variant="tertiary"
              disabled={!pageInfo.hasPreviousPage || isPending}
              onClick={() => {
                if (pageInfo.startCursor != null) {
                  setBefore(pageInfo.startCursor);
                }
              }}
            >
              {tList("list.actions.previous")}
            </Button>
            <Button
              variant="tertiary"
              disabled={!pageInfo.hasNextPage || isPending}
              onClick={() => {
                if (pageInfo.endCursor != null) {
                  setAfter(pageInfo.endCursor);
                }
              }}
            >
              {tList("list.actions.next")}
            </Button>
          </div>
        )}
      </div>
    </div>
  );
}
