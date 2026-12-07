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

import { ArrowCounterClockwiseIcon, DotsThreeIcon, TrashIcon } from "@phosphor-icons/react";
import { compactDateTimeFormat } from "@probo/i18n";
import { Avatar } from "@probo/ui/src/v2/Avatar/Avatar";
import { Checkbox } from "@probo/ui/src/v2/Checkbox/Checkbox";
import { Dropdown } from "@probo/ui/src/v2/Dropdown/Dropdown";
import { DropdownItem } from "@probo/ui/src/v2/Dropdown/DropdownItem";
import { DropdownPopup } from "@probo/ui/src/v2/Dropdown/DropdownPopup";
import { DropdownTrigger } from "@probo/ui/src/v2/Dropdown/DropdownTrigger";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableLink } from "@probo/ui/src/v2/Table/TableLink";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { type ReactNode, Suspense, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { useSearchParams } from "react-router";
import { graphql } from "relay-runtime";

import type { InventoryAssetListItem_asset$key } from "#/__generated__/core/InventoryAssetListItem_asset.graphql";
import type { InventoryAssetListItemRestoreMutation } from "#/__generated__/core/InventoryAssetListItemRestoreMutation.graphql";
import type { InventoryAssetListItemUpdateMutation } from "#/__generated__/core/InventoryAssetListItemUpdateMutation.graphql";
import { UserSelectOption } from "#/components/form/UserSelectOption";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useMutation } from "#/lib/relay/useMutation";

import { assetDetailSearch, assetPath } from "../_lib/assetPath";

import { AssetOwnerSelect } from "./AssetOwnerSelect";
import { AssetProviderMark } from "./AssetProviderMark";
import { AssetThirdParties } from "./AssetThirdParties";
import { AssetThirdPartySelect } from "./AssetThirdPartySelect";
import { DeactivateAssetDialog } from "./DeactivateAssetDialog";
import { TruncatedControl } from "./TruncatedControl";
import { TruncatedText } from "./TruncatedText";
import { assetInlineSelect, assetListRow } from "./variants";

const inventoryAssetListItemFragment = graphql`
  fragment InventoryAssetListItem_asset on Asset {
    id
    name
    assetType
    kind
    region
    lastSeenAt
    canUpdate: permission(action: "core:asset:update")
    canDelete: permission(action: "core:asset:delete")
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
    thirdParties(first: 100, orderBy: { direction: ASC, field: NAME }) @required(action: THROW) {
      totalCount @required(action: THROW)
      edges {
        node {
          id
          name
        }
      }
    }
  }
`;

const updateAssetMutation = graphql`
  mutation InventoryAssetListItemUpdateMutation($input: UpdateAssetInput!) {
    updateAsset(input: $input) {
      asset {
        id
        owner {
          id
          fullName
          emailAddress
          avatar {
            downloadUrl
          }
        }
        thirdParties(first: 100, orderBy: { direction: ASC, field: NAME }) {
          totalCount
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

const restoreAssetMutation = graphql`
  mutation InventoryAssetListItemRestoreMutation($input: UpdateAssetInput!) {
    updateAsset(input: $input) {
      asset {
        id
        status
      }
    }
  }
`;

interface InventoryAssetListItemProps {
  assetKey: InventoryAssetListItem_asset$key;
  deactivated: boolean;
  editing: boolean;
  selected?: boolean;
  onSelectedChange?: (checked: boolean) => void;
  onChanged: () => void;
}

export function InventoryAssetListItem(props: InventoryAssetListItemProps) {
  const { assetKey, deactivated, editing, selected, onSelectedChange, onChanged } = props;
  const asset = useFragment(inventoryAssetListItemFragment, assetKey);
  const { i18n, t } = useTranslation("organizations/assets");
  const organizationId = useOrganizationId();
  const [searchParams] = useSearchParams();
  const [deactivateOpen, setDeactivateOpen] = useState(false);
  const parties = asset.thirdParties?.edges.flatMap(edge => edge.node == null ? [] : [edge.node]) ?? [];
  const partyCount = asset.thirdParties?.totalCount ?? 0;
  const [ownerId, setOwnerId] = useState(asset.owner?.id ?? null);
  const [thirdPartyIds, setThirdPartyIds] = useState(parties.map(party => party.id));
  const thirdPartyIdsRef = useRef(thirdPartyIds);
  const savedThirdPartyIds = useRef(thirdPartyIds);
  const thirdPartyRequest = useRef(0);
  const [restoreAsset, isRestoring] = useMutation<InventoryAssetListItemRestoreMutation>(restoreAssetMutation, {
    successMessage: t("list.messages.restored"),
    errorToast: t("list.errors.restore"),
  });
  const [updateAsset, isUpdating] = useMutation<InventoryAssetListItemUpdateMutation>(updateAssetMutation, {
    errorToast: t("list.errors.save"),
  });
  const empty = t("list.emptyValue");
  const noOwner = t("details.placeholders.noOwner");
  const seenAt = asset.lastSeenAt == null ? empty : compactDateTimeFormat(i18n.language, asset.lastSeenAt);
  const canEdit = editing && asset.canUpdate === true;
  const thirdPartiesEditable = canEdit && partyCount <= parties.length;
  const showRestore = deactivated && asset.canUpdate;
  const showDeactivate = !deactivated && asset.canDelete;
  const hasActions = showRestore || showDeactivate;
  const { value: inlineValue } = assetInlineSelect();
  const { name, mark, link, owner, seen } = assetListRow();

  function saveOwner(next: string | null) {
    const previous = ownerId;
    setOwnerId(next);
    void updateAsset({
      variables: { input: { id: asset.id, ownerId: next } },
    }).catch(() => {
      setOwnerId(previous);
    });
  }

  function saveThirdParties(open: boolean) {
    if (open) {
      return;
    }
    const next = thirdPartyIdsRef.current;
    const previous = savedThirdPartyIds.current;
    if (sameIds(next, previous)) {
      return;
    }
    const requestId = ++thirdPartyRequest.current;
    void updateAsset({
      variables: { input: { id: asset.id, thirdPartyIds: [...next] } },
    }).then(() => {
      if (thirdPartyRequest.current === requestId) {
        savedThirdPartyIds.current = next;
      }
    }).catch(() => {
      if (thirdPartyRequest.current === requestId) {
        thirdPartyIdsRef.current = previous;
        setThirdPartyIds(previous);
      }
    });
  }

  return (
    <>
      <DeactivateAssetDialog
        open={deactivateOpen}
        assetId={asset.id}
        name={asset.name}
        onOpenChange={setDeactivateOpen}
        onDeactivated={onChanged}
      />
      <TableRow align="center" interactive>
        {onSelectedChange != null && (
          <TableCell interactive width="3rem">
            <Checkbox
              checked={selected ?? false}
              onCheckedChange={(checked) => {
                if (checked === true || checked === false) {
                  onSelectedChange(checked);
                }
              }}
              aria-label={t("list.actions.selectAsset", { name: asset.name })}
            />
          </TableCell>
        )}
        <TableRowHeaderCell overflow="truncate">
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
              <TruncatedText value={asset.name} color="current" focusable={false} />
            </TableLink>
          </span>
        </TableRowHeaderCell>
        <TableCell>
          <TruncatedText value={asset.kind ?? empty} label={asset.kind ?? null} />
        </TableCell>
        <TableCell>
          <TruncatedText value={asset.region ?? empty} label={asset.region ?? null} />
        </TableCell>
        {canEdit
          ? (
              <TableCell interactive>
                <TruncatedControl watch={ownerId ?? ""} empty={noOwner}>
                  <Suspense
                    fallback={(
                      <InlineSelectFallback
                        label={t("list.columns.owner")}
                        value={asset.owner == null
                          ? noOwner
                          : (
                              <UserSelectOption
                                fullName={asset.owner.fullName}
                                emailAddress={asset.owner.emailAddress}
                                avatarUrl={asset.owner.avatar?.downloadUrl}
                                size={1}
                              />
                            )}
                      />
                    )}
                  >
                    <AssetOwnerSelect
                      organizationId={organizationId}
                      value={ownerId}
                      currentName={asset.owner?.fullName ?? null}
                      currentEmail={asset.owner?.emailAddress ?? null}
                      currentAvatarUrl={asset.owner?.avatar?.downloadUrl ?? null}
                      disabled={isUpdating}
                      label={t("list.columns.owner")}
                      emptyLabel={noOwner}
                      onValueChange={saveOwner}
                    />
                  </Suspense>
                </TruncatedControl>
              </TableCell>
            )
          : (
              <TableCell>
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
            )}
        {thirdPartiesEditable
          ? (
              <TableCell interactive>
                <TruncatedControl watch={thirdPartyIds.join("\n")} empty={empty}>
                  <Suspense
                    fallback={(
                      <InlineSelectFallback
                        label={t("list.columns.thirdParties")}
                        value={thirdPartyLabel(parties.slice(0, 2), partyCount, empty)}
                      />
                    )}
                  >
                    <AssetThirdPartySelect
                      organizationId={organizationId}
                      value={thirdPartyIds}
                      disabled={isUpdating}
                      labeled={false}
                      size={1}
                      label={t("list.columns.thirdParties")}
                      placeholder={empty}
                      emptyLabel={t("list.placeholders.noThirdParties")}
                      known={parties}
                      onOpenChange={saveThirdParties}
                      onValueChange={(next) => {
                        thirdPartyIdsRef.current = next;
                        setThirdPartyIds(next);
                      }}
                    />
                  </Suspense>
                </TruncatedControl>
              </TableCell>
            )
          : (
              <TableCell>
                <div className={inlineValue()}>
                  <AssetThirdParties
                    thirdParties={parties.slice(0, 2)}
                    totalCount={partyCount}
                    emptyLabel={empty}
                  />
                </div>
              </TableCell>
            )}
        <TableCell className={seen()}>
          <Text size={2}>{seenAt}</Text>
        </TableCell>
        <TableCell interactive justify="end" width="3rem">
          {hasActions && (
            <Dropdown>
              <DropdownTrigger
                render={(
                  <IconButton variant="ghost" color="neutral" aria-label={t("list.actions.menu")}>
                    <DotsThreeIcon />
                  </IconButton>
                )}
              />
              <DropdownPopup>
                {showRestore && (
                  <DropdownItem
                    iconStart={<ArrowCounterClockwiseIcon />}
                    onClick={() => {
                      if (isRestoring) {
                        return;
                      }
                      void restoreAsset({
                        variables: { input: { id: asset.id, status: "ACTIVE" } },
                      }).then(onChanged).catch(() => {});
                    }}
                  >
                    {t("list.actions.restore")}
                  </DropdownItem>
                )}
                {showDeactivate && (
                  <DropdownItem
                    color="error"
                    iconStart={<TrashIcon />}
                    onClick={() => {
                      setDeactivateOpen(true);
                    }}
                  >
                    {t("list.actions.deactivate")}
                  </DropdownItem>
                )}
              </DropdownPopup>
            </Dropdown>
          )}
        </TableCell>
      </TableRow>
    </>
  );
}

function InlineSelectFallback(props: { label: string; value: ReactNode }) {
  const { root } = assetInlineSelect();

  return (
    <div className={root()}>
      <Select disabled>
        <SelectTrigger size={1} aria-label={props.label} placeholder={props.value}>
          {props.value}
        </SelectTrigger>
      </Select>
    </div>
  );
}

function thirdPartyLabel(
  parties: readonly { name: string }[],
  totalCount: number,
  empty: string,
): string {
  if (totalCount === 0) {
    return empty;
  }
  const extra = totalCount - parties.length;
  const names = parties.map(party => party.name).join(", ");
  return extra > 0 ? `${names} +${extra}` : names;
}

function sameIds(left: readonly string[], right: readonly string[]): boolean {
  if (left.length !== right.length) {
    return false;
  }
  const ids = new Set(right);
  return left.every(id => ids.has(id));
}
