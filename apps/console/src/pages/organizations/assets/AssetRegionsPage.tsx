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

import { ArchiveIcon, PackageIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { SegmentedControl } from "@probo/ui/src/v2/SegmentedControl/SegmentedControl";
import { SegmentedControlItem } from "@probo/ui/src/v2/SegmentedControl/SegmentedControlItem";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { useSearchParams } from "react-router";
import { graphql } from "relay-runtime";

import type { AssetRegionsPageQuery } from "#/__generated__/core/AssetRegionsPageQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";

import { AssetRegionDialog, type AssetRegionDialogTarget } from "./_components/AssetRegionDialog";
import { inventoryAssetsPage } from "./_components/variants";
import { assetsPath } from "./_lib/assetPath";
import { connectorAccountLabel } from "./_lib/connectorAccountLabel";
import {
  isInventoryAssetListView,
  useInventoryAssetListFilters,
} from "./_lib/useInventoryAssetListFilters";

export const assetRegionsPageQuery = graphql`
  query AssetRegionsPageQuery($organizationId: ID!) {
    node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        assetInventoryEnabled
        canDeleteAsset: permission(action: "core:asset:delete")
        canUpdateAsset: permission(action: "core:asset:update")
        assetRegions {
          region
          activeCount
          deactivatedCount
          activeKinds { kind count }
          deactivatedKinds { kind count }
          connectorAccount {
            id
            name
            externalAccountId
            connector {
              provider
              displayName
            }
          }
        }
      }
    }
  }
`;

interface AssetRegionsPageProps {
  queryRef: PreloadedQuery<AssetRegionsPageQuery>;
  onReload: () => void;
}

export function AssetRegionsPage(props: AssetRegionsPageProps) {
  const { queryRef, onReload } = props;
  const { t } = useTranslation("organizations/assets");
  const organizationId = useOrganizationId();
  const data = usePreloadedQuery<AssetRegionsPageQuery>(assetRegionsPageQuery, queryRef);
  const { view, setView } = useInventoryAssetListFilters();
  const [searchParams] = useSearchParams();
  const headingRef = useRef<HTMLHeadingElement>(null);
  const actionRefs = useRef(new Map<string, HTMLButtonElement>());
  const [target, setTarget] = useState<AssetRegionDialogTarget | null>(null);
  usePageTitle(t("regions.title"));

  useEffect(() => {
    headingRef.current?.focus();
  }, []);

  if (data.node.__typename !== "Organization") {
    throw new NotFoundError("invalid type for organization node");
  }

  const organization = data.node;
  if (!organization.assetInventoryEnabled) {
    throw new NotFoundError("asset inventory is disabled");
  }

  const restoring = view === "deactivated";
  const canAct = restoring
    ? (organization.canUpdateAsset ?? false)
    : (organization.canDeleteAsset ?? false);
  const rows = organization.assetRegions;
  const labels = accountLabels(rows);
  const showProvider = new Set(
    rows.flatMap((row) => {
      const provider = row.connectorAccount.connector?.provider;
      return provider == null ? [] : [provider];
    }),
  ).size > 1;
  const ignoresFilters = ["q", "provider", "kind", "owner"].some(name =>
    searchParams.getAll(name).some(value => value.trim() !== ""),
  );
  const { root, header, intro, back, results, views } = inventoryAssetsPage();

  return (
    <div className={root()}>
      <Link
        className={back()}
        to={{ pathname: assetsPath(organizationId), search: searchParams.toString() }}
      >
        {t("regions.back")}
      </Link>
      <div className={header()}>
        <div className={intro()}>
          <Heading ref={headingRef} tabIndex={-1}>
            {t("regions.title")}
          </Heading>
        </div>
      </div>
      <div className={results()}>
        <div className={views()}>
          <SegmentedControl
            size={2}
            value={view}
            aria-label={t("list.views.ariaLabel")}
            onValueChange={(value) => {
              if (!isInventoryAssetListView(value) || value === view) {
                return;
              }
              setView(value);
            }}
          >
            <SegmentedControlItem value="active">
              <PackageIcon />
              {t("list.views.active")}
            </SegmentedControlItem>
            <SegmentedControlItem value="deactivated">
              <ArchiveIcon />
              {t("list.views.deactivated")}
            </SegmentedControlItem>
          </SegmentedControl>
        </div>
        {ignoresFilters && (
          <Text size={2} color="faint">{t("regions.ignoresFilters")}</Text>
        )}
        {rows.length === 0
          ? <Text>{t("regions.empty")}</Text>
          : (
              <div className="flex flex-col">
                {rows.map((row) => {
                  const key = regionKey(row.connectorAccount.id, row.region);
                  const account = labels.get(key) ?? "";
                  const count = restoring ? row.deactivatedCount : row.activeCount;
                  const kinds = restoring ? row.deactivatedKinds : row.activeKinds;
                  const otherCount = restoring ? row.activeCount : row.deactivatedCount;
                  const provider = row.connectorAccount.connector?.displayName
                    ?? row.connectorAccount.connector?.provider
                    ?? null;

                  return (
                    <div
                      key={key}
                      className="flex flex-wrap items-center justify-between gap-3 border-b border-sand-6 py-3"
                    >
                      <div className="flex min-w-0 flex-col gap-1">
                        <span className="font-mono text-sand-12">{row.region}</span>
                        <Text>{account}</Text>
                        {showProvider && provider != null && (
                          <Text size={2} color="faint">{provider}</Text>
                        )}
                        <Text size={2} className="tabular-nums">{count}</Text>
                      </div>
                      {canAct && (
                        <div className="flex flex-col items-end gap-1">
                          <Button
                            ref={(node) => {
                              if (node == null) {
                                actionRefs.current.delete(key);
                                return;
                              }
                              actionRefs.current.set(key, node);
                            }}
                            variant="outline"
                            color="neutral"
                            disabled={count === 0}
                            aria-label={restoring
                              ? t("regions.restoreName", { region: row.region, account })
                              : t("regions.deactivateName", { region: row.region, account })}
                            onClick={() => {
                              setTarget({
                                accountId: row.connectorAccount.id,
                                account,
                                region: row.region,
                                count,
                                kinds,
                                otherCount,
                              });
                            }}
                          >
                            {restoring ? t("list.actions.restore") : t("list.actions.deactivate")}
                          </Button>
                          {count === 0 && (
                            <Text size={2} color="faint">
                              {restoring
                                ? t("regions.nothingToRestore")
                                : t("regions.nothingToDeactivate")}
                            </Text>
                          )}
                        </div>
                      )}
                    </div>
                  );
                })}
              </div>
            )}
      </div>
      <AssetRegionDialog
        open={target != null}
        mode={restoring ? "restore" : "deactivate"}
        organizationId={organizationId}
        target={target}
        onOpenChange={(open) => {
          if (open) {
            return;
          }
          const key = target == null
            ? null
            : regionKey(target.accountId, target.region);
          setTarget(null);
          if (key != null) {
            actionRefs.current.get(key)?.focus();
          }
        }}
        onChanged={onReload}
      />
    </div>
  );
}

function regionKey(accountId: string, region: string) {
  return `${accountId}\0${region}`;
}

function accountLabels(
  rows: readonly {
    region: string;
    connectorAccount: {
      id: string;
      name: string;
      externalAccountId: string;
    };
  }[],
) {
  const idsByLabel = new Map<string, Set<string>>();
  for (const row of rows) {
    const label = connectorAccountLabel(row.connectorAccount) ?? "";
    const ids = idsByLabel.get(label) ?? new Set<string>();
    ids.add(row.connectorAccount.id);
    idsByLabel.set(label, ids);
  }

  const labels = new Map<string, string>();
  for (const row of rows) {
    const label = connectorAccountLabel(row.connectorAccount) ?? "";
    const suffix = row.connectorAccount.id.slice(-8);
    const shared = (idsByLabel.get(label)?.size ?? 0) > 1;
    const shown = shared
      ? (label === "" ? suffix : `${label} (${suffix})`)
      : (label === "" ? suffix : label);
    labels.set(regionKey(row.connectorAccount.id, row.region), shown);
  }

  return labels;
}
