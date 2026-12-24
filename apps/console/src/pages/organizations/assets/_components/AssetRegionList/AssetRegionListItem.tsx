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
import { Button } from "@probo/ui/src/v2/Button/Button";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Code } from "@probo/ui/src/v2/typography/Code";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { AssetRegionListItem_assetRegion$key } from "#/__generated__/core/AssetRegionListItem_assetRegion.graphql";

import { connectorAccountLabel } from "../../_lib/connectorAccountLabel";
import { AssetProviderMark } from "../AssetProviderMark";
import { AssetStatusBadge } from "../AssetStatusBadge";
import { assetRegionList } from "../variants";

import type { AssetRegionDialogTarget } from "./AssetRegionDialog";

const assetRegionListItemFragment = graphql`
  fragment AssetRegionListItem_assetRegion on AssetRegion {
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
`;

interface AssetRegionListItemProps {
  assetRegionKey: AssetRegionListItem_assetRegion$key;
  accountSuffix: string | null;
  showProvider: boolean;
  canDeactivate: boolean;
  canRestore: boolean;
  onAction: (target: AssetRegionDialogTarget) => void;
  onActionRef: (node: HTMLButtonElement | null) => void;
}

export function AssetRegionListItem(props: AssetRegionListItemProps) {
  const {
    assetRegionKey,
    accountSuffix,
    showProvider,
    canDeactivate,
    canRestore,
    onAction,
    onActionRef,
  } = props;
  const region = useFragment(assetRegionListItemFragment, assetRegionKey);
  const { t } = useTranslation("organizations/assets");
  const { actionColumn, count, contentColumn, mark, name } = assetRegionList();
  const restoring = region.activeCount === 0;
  const canAct = restoring ? canRestore : canDeactivate;
  const actionCount = restoring ? region.deactivatedCount : region.activeCount;
  const kinds = restoring ? region.deactivatedKinds : region.activeKinds;
  const otherCount = restoring ? region.activeCount : region.deactivatedCount;
  const baseLabel = connectorAccountLabel({
    name: region.connectorAccount.name,
    externalAccountId: region.connectorAccount.externalAccountId,
  }) ?? "";
  const account = accountSuffix == null
    ? baseLabel
    : (baseLabel === "" ? accountSuffix : `${baseLabel} (${accountSuffix})`);
  const provider = region.connectorAccount.connector?.provider ?? null;
  const providerLabel = region.connectorAccount.connector?.displayName ?? null;
  const providerName = providerLabel ?? provider;

  return (
    <TableRow align="center">
      <TableRowHeaderCell>
        <span className={name()}>
          <span className={mark()}>
            <AssetProviderMark
              provider={provider}
              providerLabel={providerLabel}
            />
          </span>
          <Code size={2}>{region.region}</Code>
        </span>
      </TableRowHeaderCell>
      <TableCell className={contentColumn()}>
        <Text size={2}>{account === "" ? t("list.emptyValue") : account}</Text>
      </TableCell>
      {showProvider && (
        <TableCell className={contentColumn()}>
          <Text size={2}>{providerName ?? t("list.emptyValue")}</Text>
        </TableCell>
      )}
      <TableCell className={contentColumn()}>
        <AssetStatusBadge status={restoring ? "DEACTIVATED" : "ACTIVE"} />
      </TableCell>
      <TableCell className={contentColumn()} justify="center">
        <Text size={2} className={count()}>{region.activeCount}</Text>
      </TableCell>
      <TableCell className={contentColumn()} justify="center">
        <Text size={2} className={count()}>{region.deactivatedCount}</Text>
      </TableCell>
      {(canDeactivate || canRestore) && (
        <TableCell className={actionColumn({ className: contentColumn() })} justify="end">
          {canAct && actionCount > 0 && (
            <Button
              ref={onActionRef}
              variant="ghost"
              color={restoring ? "green" : "red"}
              iconStart={restoring ? <PackageIcon /> : <ArchiveIcon />}
              aria-label={restoring
                ? t("regions.restoreName", { region: region.region, account })
                : t("regions.deactivateName", { region: region.region, account })}
              onClick={() => {
                onAction({
                  accountId: region.connectorAccount.id,
                  account,
                  region: region.region,
                  count: actionCount,
                  kinds: kinds.map(kind => ({ kind: kind.kind, count: kind.count })),
                  otherCount,
                  mode: restoring ? "restore" : "deactivate",
                });
              }}
            >
              {restoring ? t("list.actions.restore") : t("list.actions.deactivate")}
            </Button>
          )}
        </TableCell>
      )}
    </TableRow>
  );
}
