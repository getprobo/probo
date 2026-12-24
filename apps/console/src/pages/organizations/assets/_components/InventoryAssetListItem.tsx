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

import { dateFormat } from "@probo/i18n";
import { Avatar } from "@probo/ui/src/v2/Avatar/Avatar";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Checkbox } from "@probo/ui/src/v2/Checkbox/Checkbox";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableLink } from "@probo/ui/src/v2/Table/TableLink";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { useSearchParams } from "react-router";
import { graphql } from "relay-runtime";

import type { InventoryAssetListItem_asset$key } from "#/__generated__/core/InventoryAssetListItem_asset.graphql";
import { TagList } from "#/components/tags/TagList";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { assetKindLabel } from "../_lib/assetKindLabel";
import { assetDetailSearch, assetPath } from "../_lib/assetPath";
import { assetTagListLabels } from "../_lib/assetTagListLabels";
import { connectorAccountLabel } from "../_lib/connectorAccountLabel";
import { isRecentlyDiscoveredAsset } from "../_lib/recentlyDiscovered";

import { AssetProviderMark } from "./AssetProviderMark";
import { TruncatedText } from "./TruncatedText";
import { assetColumnWidth, assetListRow } from "./variants";

const inventoryAssetListItemFragment = graphql`
  fragment InventoryAssetListItem_asset on Asset {
    id
    displayName
    assetType
    kind
    createdAt
    lastSeenAt
    owner {
      id
      fullName
      emailAddress
      avatar {
        downloadUrl
      }
    }
    connector {
      provider
      displayName
    }
    connectorAccount {
      name
      externalAccountId
    }
    ...TagListFragment_taggable
  }
`;

interface InventoryAssetListItemProps {
  assetKey: InventoryAssetListItem_asset$key;
  deactivated: boolean;
  recentlyDiscoveredSince?: string | null;
  showDiscovered?: boolean;
  selected?: boolean;
  onSelectedChange?: (checked: boolean) => void;
}

export function InventoryAssetListItem(props: InventoryAssetListItemProps) {
  const {
    assetKey,
    deactivated,
    recentlyDiscoveredSince = null,
    showDiscovered = false,
    selected,
    onSelectedChange,
  } = props;
  const asset = useFragment(inventoryAssetListItemFragment, assetKey);
  const { i18n, t } = useTranslation("organizations/assets");
  const organizationId = useOrganizationId();
  const [searchParams] = useSearchParams();
  const empty = t("list.emptyValue");
  const seenAt = showDiscovered
    ? dateFormat(i18n.language, asset.createdAt, {
        month: "short",
        day: "numeric",
        year: "numeric",
      })
    : asset.lastSeenAt == null
      ? empty
      : dateFormat(i18n.language, asset.lastSeenAt, {
          month: "short",
          day: "numeric",
          year: "numeric",
        });
  const showNew = !deactivated && isRecentlyDiscoveredAsset(
    asset.createdAt,
    asset.kind,
    recentlyDiscoveredSince,
  );
  const { name, mark, link, owner, seen, nameColumn, tagsColumn, contentColumn } = assetListRow();
  const label = asset.displayName ?? "";
  const accountName = connectorAccountLabel(asset.connectorAccount);
  const kindName = assetKindLabel(asset.kind, t);

  return (
    <TableRow align="center" interactive>
      {onSelectedChange != null && (
        <TableCell interactive width={assetColumnWidth.select}>
          <Checkbox
            checked={selected ?? false}
            onCheckedChange={(checked) => {
              if (checked === true || checked === false) {
                onSelectedChange(checked);
              }
            }}
            aria-label={t("list.actions.selectAsset", { name: label })}
          />
        </TableCell>
      )}
      <TableRowHeaderCell className={nameColumn()} width={assetColumnWidth.name}>
        <span className={name()}>
          <span className={mark()}>
            <AssetProviderMark
              assetType={asset.assetType}
              provider={asset.connector?.provider ?? null}
              providerLabel={asset.connector?.displayName ?? null}
            />
          </span>
          <TableLink
            className={link()}
            to={{
              pathname: assetPath(organizationId, asset.id),
              search: assetDetailSearch(deactivated, searchParams),
            }}
          >
            <TruncatedText value={label} color="current" focusable={false} />
          </TableLink>
          {showNew && (
            <Badge variant="soft" color="neutral">
              {t("list.new")}
            </Badge>
          )}
        </span>
      </TableRowHeaderCell>
      <TableCell
        interactive
        className={tagsColumn()}
        minWidth={assetColumnWidth.tags}
        width={assetColumnWidth.tags}
      >
        <TagList taggableKey={asset} labels={assetTagListLabels(t)} />
      </TableCell>
      <TableCell className={contentColumn()} width={assetColumnWidth.content}>
        <TruncatedText value={kindName ?? empty} label={kindName} />
      </TableCell>
      <TableCell className={contentColumn()} width={assetColumnWidth.content}>
        <TruncatedText value={accountName ?? empty} label={accountName} />
      </TableCell>
      <TableCell className={contentColumn()} width={assetColumnWidth.content}>
        <span className={owner()}>
          {asset.owner != null && (
            <Avatar
              size={1}
              radius="full"
              name={asset.owner.fullName}
              email={asset.owner.emailAddress}
              src={asset.owner.avatar?.downloadUrl}
              alt=""
            />
          )}
          <TruncatedText
            value={asset.owner?.fullName ?? empty}
            label={asset.owner?.fullName ?? null}
          />
        </span>
      </TableCell>
      <TableCell className={contentColumn({ className: seen() })} width={assetColumnWidth.content}>
        <Text size={2}>{seenAt}</Text>
      </TableCell>
    </TableRow>
  );
}
