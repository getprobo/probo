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

import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { AssetRegionList_organization$key } from "#/__generated__/core/AssetRegionList_organization.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { connectorAccountLabel } from "../../_lib/connectorAccountLabel";
import { assetRegionList } from "../variants";

import { AssetRegionDialog, type AssetRegionDialogTarget } from "./AssetRegionDialog";
import { AssetRegionListEmpty } from "./AssetRegionListEmpty";
import { AssetRegionListItem } from "./AssetRegionListItem";

export const assetRegionListFragment = graphql`
  fragment AssetRegionList_organization on Organization {
    canDeleteAsset: permission(action: "core:asset:delete")
    canUpdateAsset: permission(action: "core:asset:update")
    assetRegions {
      region
      connectorAccount {
        id
        name
        externalAccountId
        connector {
          provider
        }
      }
      ...AssetRegionListItem_assetRegion
    }
  }
`;

interface AssetRegionListProps {
  organizationKey: AssetRegionList_organization$key;
  onChanged: () => void;
}

export function AssetRegionList(props: AssetRegionListProps) {
  const { organizationKey, onChanged } = props;
  const organization = useFragment(assetRegionListFragment, organizationKey);
  const { t } = useTranslation("organizations/assets");
  const organizationId = useOrganizationId();
  const actionRefs = useRef(new Map<string, HTMLButtonElement>());
  const [target, setTarget] = useState<AssetRegionDialogTarget | null>(null);
  const { actionColumn, contentColumn } = assetRegionList();
  const canDeactivate = organization.canDeleteAsset ?? false;
  const canRestore = organization.canUpdateAsset ?? false;
  const rows = organization.assetRegions;
  const suffixes = accountSuffixes(rows);
  const showProvider = new Set(
    rows.flatMap((row) => {
      const provider = row.connectorAccount.connector?.provider;
      return provider == null ? [] : [provider];
    }),
  ).size > 1;
  const showActions = canDeactivate || canRestore;

  if (rows.length === 0) {
    return <AssetRegionListEmpty />;
  }

  return (
    <>
      <Table size={2} variant="surface" layout="auto">
        <TableHeader>
          <TableRow align="center">
            <TableColumnHeaderCell>{t("list.columns.region")}</TableColumnHeaderCell>
            <TableColumnHeaderCell className={contentColumn()}>
              {t("list.columns.account")}
            </TableColumnHeaderCell>
            {showProvider && (
              <TableColumnHeaderCell className={contentColumn()}>
                {t("list.columns.provider")}
              </TableColumnHeaderCell>
            )}
            <TableColumnHeaderCell className={contentColumn()}>
              {t("list.columns.status")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell className={contentColumn()} justify="center">
              {t("list.statuses.active")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell className={contentColumn()} justify="center">
              {t("list.statuses.deactivated")}
            </TableColumnHeaderCell>
            {showActions && (
              <TableColumnHeaderCell
                className={actionColumn({ className: contentColumn() })}
                justify="end"
              >
                {t("regions.actions")}
              </TableColumnHeaderCell>
            )}
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.map((row) => {
            const key = regionKey(row.connectorAccount.id, row.region);
            return (
              <AssetRegionListItem
                key={key}
                assetRegionKey={row}
                accountSuffix={suffixes.get(key) ?? null}
                showProvider={showProvider}
                canDeactivate={canDeactivate}
                canRestore={canRestore}
                onAction={setTarget}
                onActionRef={(node) => {
                  if (node == null) {
                    actionRefs.current.delete(key);
                    return;
                  }
                  actionRefs.current.set(key, node);
                }}
              />
            );
          })}
        </TableBody>
      </Table>
      <AssetRegionDialog
        open={target != null}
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
        onChanged={onChanged}
      />
    </>
  );
}

function regionKey(accountId: string, region: string) {
  return `${accountId}\0${region}`;
}

function accountSuffixes(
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
    const label = connectorAccountLabel({
      name: row.connectorAccount.name,
      externalAccountId: row.connectorAccount.externalAccountId,
    }) ?? "";
    const ids = idsByLabel.get(label) ?? new Set<string>();
    ids.add(row.connectorAccount.id);
    idsByLabel.set(label, ids);
  }

  const suffixes = new Map<string, string>();
  for (const row of rows) {
    const label = connectorAccountLabel({
      name: row.connectorAccount.name,
      externalAccountId: row.connectorAccount.externalAccountId,
    }) ?? "";
    const suffix = row.connectorAccount.id.slice(-8);
    const shared = (idsByLabel.get(label)?.size ?? 0) > 1;
    if (shared || label === "") {
      suffixes.set(regionKey(row.connectorAccount.id, row.region), suffix);
    }
  }

  return suffixes;
}
