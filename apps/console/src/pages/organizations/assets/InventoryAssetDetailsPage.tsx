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

import { CaretLeftIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { type BlockerFunction, useBlocker, useNavigate, useSearchParams } from "react-router";
import { graphql } from "relay-runtime";

import type { InventoryAssetDetailsPageQuery } from "#/__generated__/core/InventoryAssetDetailsPageQuery.graphql";
import type { InventoryAssetDetailsPageRestoreMutation } from "#/__generated__/core/InventoryAssetDetailsPageRestoreMutation.graphql";
import { NotFoundError } from "#/lib/relay/errors";
import { useMutation } from "#/lib/relay/useMutation";

import { AssetProviderMark } from "./_components/AssetProviderMark";
import { DeactivateAssetDialog } from "./_components/DeactivateAssetDialog";
import { DeleteAssetDialog } from "./_components/DeleteAssetDialog";
import { InventoryAssetConfiguration } from "./_components/InventoryAssetConfiguration";
import { InventoryAssetDetailsCard } from "./_components/InventoryAssetDetailsCard";
import { inventoryAssetsPage } from "./_components/variants";
import {
  assetListSearch,
  assetsPath,
  discoveredAssetsPath,
  isDeactivatedOrigin,
  isDiscoveredOrigin,
} from "./_lib/assetPath";
import { AssetChangeHistory } from "./AssetChangeHistory";

export const inventoryAssetDetailsPageQuery = graphql`
  query InventoryAssetDetailsPageQuery($assetId: ID!) {
    node(id: $assetId) @required(action: THROW) {
      __typename
      ... on Asset {
        id
        displayName
        assetType
        organization @required(action: THROW) {
          id
        }
        connector {
          provider
          displayName @required(action: THROW)
        }
        ...InventoryAssetDetailsCard_asset
        ...InventoryAssetConfiguration_asset
        ...AssetChangeHistory_asset
      }
    }
  }
`;

const restoreAssetMutation = graphql`
  mutation InventoryAssetDetailsPageRestoreMutation($input: UpdateAssetInput!) {
    updateAsset(input: $input) {
      asset {
        id
        status
        ...AssetChangeHistory_asset
      }
    }
  }
`;

interface InventoryAssetDetailsPageProps {
  queryRef: PreloadedQuery<InventoryAssetDetailsPageQuery>;
}

export function InventoryAssetDetailsPage(props: InventoryAssetDetailsPageProps) {
  const { t } = useTranslation("organizations/assets");
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const [deactivateOpen, setDeactivateOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const refreshHistoryRef = useRef<(() => void) | null>(null);
  const [dirty, setDirty] = useState(false);
  const [draftKey, setDraftKey] = useState(0);
  const skipBlock = useRef(false);
  const shouldBlock = useCallback<BlockerFunction>(
    () => dirty && !skipBlock.current,
    [dirty],
  );
  const blocker = useBlocker(shouldBlock);
  useEffect(() => {
    if (!dirty) {
      return;
    }

    const onLeave = (event: BeforeUnloadEvent) => {
      event.preventDefault();
    };
    window.addEventListener("beforeunload", onLeave);

    return () => {
      window.removeEventListener("beforeunload", onLeave);
    };
  }, [dirty]);
  const data = usePreloadedQuery<InventoryAssetDetailsPageQuery>(
    inventoryAssetDetailsPageQuery,
    props.queryRef,
  );
  const asset = data.node;
  usePageTitle(asset.__typename === "Asset"
    ? (asset.displayName ?? "")
    : "");
  const [restoreAsset, isRestoring] = useMutation<InventoryAssetDetailsPageRestoreMutation>(
    restoreAssetMutation,
    {
      successMessage: t("list.messages.restored"),
      errorToast: t("list.errors.restore"),
    },
  );

  if (asset.__typename !== "Asset" || asset.organization == null) {
    throw new NotFoundError("invalid type for asset node");
  }

  const fromDeactivated = isDeactivatedOrigin(searchParams.get("view"))
    || isDeactivatedOrigin(searchParams.get("from"));
  const fromDiscovered = isDiscoveredOrigin(searchParams.get("from"));
  const organizationId = asset.organization.id;
  const { root, back, header, intro, title, sections } = inventoryAssetsPage();
  function leaveWithoutPrompt(action: () => void) {
    skipBlock.current = true;
    action();
    queueMicrotask(() => {
      skipBlock.current = false;
    });
  }

  const listTarget = fromDiscovered
    ? { pathname: discoveredAssetsPath(organizationId) }
    : {
        pathname: assetsPath(organizationId),
        search: assetListSearch(searchParams, fromDeactivated),
      };

  return (
    <div className={root()}>
      <Link
        to={listTarget}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className={back()}
      >
        {fromDiscovered
          ? t("details.backDiscovered")
          : fromDeactivated
            ? t("details.backDeactivated")
            : t("details.back")}
      </Link>
      <div className={header()}>
        <div className={intro()}>
          <div className={title()}>
            <Heading level={1} size={6} weight="medium" highContrast>
              {asset.displayName ?? ""}
            </Heading>
            <AssetProviderMark
              assetType={asset.assetType}
              provider={asset.connector?.provider ?? null}
              providerLabel={asset.connector?.displayName ?? null}
            />
          </div>
        </div>
      </div>
      <ConfirmDialog
        open={blocker.state === "blocked"}
        onOpenChange={(open) => {
          if (!open && blocker.state === "blocked") {
            blocker.reset();
          }
        }}
        title={t("details.leave.title")}
        description={t("details.leave.description")}
        cancelLabel={t("details.leave.stay")}
        confirmLabel={t("details.leave.discard")}
        onConfirm={() => {
          setDraftKey(key => key + 1);
          setDirty(false);
          if (blocker.state === "blocked") {
            blocker.proceed();
          }
        }}
      />
      <DeactivateAssetDialog
        open={deactivateOpen}
        assetId={asset.id}
        name={asset.displayName ?? ""}
        onOpenChange={setDeactivateOpen}
        onDeactivated={() => {
          refreshHistoryRef.current?.();
        }}
      />
      <DeleteAssetDialog
        open={deleteOpen}
        assetId={asset.id}
        name={asset.displayName ?? ""}
        onOpenChange={setDeleteOpen}
        onDeleted={() => {
          leaveWithoutPrompt(() => {
            void navigate(listTarget);
          });
        }}
      />
      <div className={sections()}>
        <InventoryAssetDetailsCard
          key={draftKey}
          assetKey={asset}
          onDirtyChange={setDirty}
          onDeactivate={() => setDeactivateOpen(true)}
          onDelete={() => setDeleteOpen(true)}
          onTagsSaved={() => {
            refreshHistoryRef.current?.();
          }}
          onRestore={() => {
            void restoreAsset({
              variables: { input: { id: asset.id, status: "ACTIVE" } },
            }).then(() => {
              leaveWithoutPrompt(() => {
                setSearchParams(
                  previous => new URLSearchParams(assetListSearch(previous, false)),
                  { replace: true },
                );
              });
            }).catch(() => {});
          }}
          restoring={isRestoring}
        />
        <InventoryAssetConfiguration assetKey={asset} />
        <AssetChangeHistory asset={asset} refreshHistoryRef={refreshHistoryRef} />
      </div>
    </div>
  );
}
