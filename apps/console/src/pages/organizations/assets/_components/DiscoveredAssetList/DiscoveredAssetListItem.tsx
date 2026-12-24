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

import { CheckIcon } from "@phosphor-icons/react";
import { dateFormat } from "@probo/i18n";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { DiscoveredAssetListItem_asset$key } from "#/__generated__/core/DiscoveredAssetListItem_asset.graphql";
import type { DiscoveredAssetListItemAcknowledgeMutation } from "#/__generated__/core/DiscoveredAssetListItemAcknowledgeMutation.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useMutation } from "#/lib/relay/useMutation";

import { assetKindLabel } from "../../_lib/assetKindLabel";
import { assetDetailSearch, assetPath } from "../../_lib/assetPath";
import { connectorAccountLabel } from "../../_lib/connectorAccountLabel";
import { AssetProviderMark } from "../AssetProviderMark";
import { discoveredAssetList } from "../variants";

const discoveredAssetListItemFragment = graphql`
  fragment DiscoveredAssetListItem_asset on Asset {
    id
    displayName
    assetType
    kind
    region
    createdAt
    canUpdate: permission(action: "core:asset:update")
    connector {
      provider
      displayName
    }
    connectorAccount {
      name
      externalAccountId
    }
  }
`;

const acknowledgeMutation = graphql`
  mutation DiscoveredAssetListItemAcknowledgeMutation($input: AcknowledgeAssetInput!) {
    acknowledgeAsset(input: $input) {
      asset {
        id
        acknowledgedAt
      }
    }
  }
`;

interface DiscoveredAssetListItemProps {
  assetKey: DiscoveredAssetListItem_asset$key;
  onAcknowledged: () => void;
}

export function DiscoveredAssetListItem(props: DiscoveredAssetListItemProps) {
  const { assetKey, onAcknowledged } = props;
  const asset = useFragment(discoveredAssetListItemFragment, assetKey);
  const { i18n, t } = useTranslation("organizations/assets");
  const organizationId = useOrganizationId();
  const [acknowledge, isAcknowledging] = useMutation<DiscoveredAssetListItemAcknowledgeMutation>(
    acknowledgeMutation,
    {
      successMessage: t("discovered.messages.acknowledged"),
      errorToast: t("discovered.errors.acknowledge"),
    },
  );
  const empty = t("list.emptyValue");
  const name = asset.displayName ?? empty;
  const kindName = assetKindLabel(asset.kind, t);
  const accountName = connectorAccountLabel(
    asset.connectorAccount == null
      ? null
      : {
          name: asset.connectorAccount.name,
          externalAccountId: asset.connectorAccount.externalAccountId,
        },
  );
  const discoveredAt = dateFormat(i18n.language, asset.createdAt, {
    month: "short",
    day: "numeric",
    year: "numeric",
  });
  const canUpdate = asset.canUpdate ?? false;
  const { actionColumn, contentColumn, mark, name: nameSlot } = discoveredAssetList();
  const detailSearch = assetDetailSearch(false, new URLSearchParams(), true);

  return (
    <TableRow align="center">
      <TableRowHeaderCell>
        <span className={nameSlot()}>
          <span className={mark()}>
            <AssetProviderMark
              assetType={asset.assetType}
              provider={asset.connector?.provider ?? null}
              providerLabel={asset.connector?.displayName ?? null}
            />
          </span>
          <Link
            to={{
              pathname: assetPath(organizationId, asset.id),
              search: detailSearch,
            }}
            size={2}
            color="neutral"
            underline={false}
          >
            {name}
          </Link>
        </span>
      </TableRowHeaderCell>
      <TableCell className={contentColumn()}>
        <Text size={2}>{kindName ?? empty}</Text>
      </TableCell>
      <TableCell className={contentColumn()}>
        <Text size={2}>{accountName ?? empty}</Text>
      </TableCell>
      <TableCell className={contentColumn()}>
        <Text size={2}>{asset.region ?? empty}</Text>
      </TableCell>
      <TableCell className={contentColumn()}>
        <Text size={2}>{discoveredAt}</Text>
      </TableCell>
      {canUpdate && (
        <TableCell className={actionColumn({ className: contentColumn() })} justify="end">
          <Button
            variant="solid"
            color="indigo"
            iconStart={<CheckIcon />}
            disabled={isAcknowledging}
            aria-label={t("discovered.acknowledgeName", { name })}
            onClick={() => {
              void acknowledge({
                variables: { input: { assetId: asset.id } },
              }).then(() => {
                onAcknowledged();
              });
            }}
          >
            {t("discovered.acknowledge")}
          </Button>
        </TableCell>
      )}
    </TableRow>
  );
}
