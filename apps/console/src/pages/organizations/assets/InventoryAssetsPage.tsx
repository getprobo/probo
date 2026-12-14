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

import { ArchiveIcon, DotsThreeVerticalIcon, FileTextIcon, ListChecksIcon, PackageIcon, PencilSimpleIcon, PlusIcon, TrashIcon, UploadSimpleIcon, UserCircleIcon } from "@phosphor-icons/react";
import { useList, usePageTitle } from "@probo/hooks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { ButtonLink } from "@probo/ui/src/v2/Button/ButtonLink";
import { Dropdown } from "@probo/ui/src/v2/Dropdown/Dropdown";
import { DropdownItem } from "@probo/ui/src/v2/Dropdown/DropdownItem";
import { DropdownPopup } from "@probo/ui/src/v2/Dropdown/DropdownPopup";
import { DropdownTrigger } from "@probo/ui/src/v2/Dropdown/DropdownTrigger";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { SegmentedControl } from "@probo/ui/src/v2/SegmentedControl/SegmentedControl";
import { SegmentedControlItem } from "@probo/ui/src/v2/SegmentedControl/SegmentedControlItem";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { Tooltip } from "@probo/ui/src/v2/Tooltip/Tooltip";
import { TooltipPopup } from "@probo/ui/src/v2/Tooltip/TooltipPopup";
import { TooltipTrigger } from "@probo/ui/src/v2/Tooltip/TooltipTrigger";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useCallback, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { Link, useLocation, useNavigate } from "react-router";
import { graphql } from "relay-runtime";

import type {
  InventoryAssetFilter,
  InventoryAssetsPageQuery,
} from "#/__generated__/core/InventoryAssetsPageQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";

import { DeactivateAssetsDialog } from "./_components/DeactivateAssetsDialog";
import { DeactivatedAssetList } from "./_components/DeactivatedAssetList";
import { InventoryAssetList } from "./_components/InventoryAssetList";
import { InventoryAssetListSearch } from "./_components/InventoryAssetListSearch";
import { InventoryAssetOwnerFilter } from "./_components/InventoryAssetOwnerFilter";
import { RefreshAssetInventoryItem } from "./_components/RefreshAssetInventoryItem";
import { UpdateAssetOwnersDialog } from "./_components/UpdateAssetOwnersDialog";
import { inventoryAssetsPage } from "./_components/variants";
import { assetKindLabel } from "./_lib/assetKindLabel";
import { newAssetPath } from "./_lib/assetPath";
import {
  type InventoryAssetListFilter,
  isInventoryAssetListView,
  useInventoryAssetListFilters,
} from "./_lib/useInventoryAssetListFilters";
import { PublishAssetListDialog } from "./dialogs/PublishAssetListDialog";

export const inventoryAssetsPageQuery = graphql`
  query InventoryAssetsPageQuery(
    $organizationId: ID!
    $first: Int
    $after: CursorKey
    $last: Int
    $before: CursorKey
    $filter: InventoryAssetFilter
  ) {
    node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        canCreateAsset: permission(action: "core:asset:create")
        canUpdateAsset: permission(action: "core:asset:update")
        canDeleteAsset: permission(action: "core:asset:delete")
        canPublishAssets: permission(action: "core:asset:publish")
        canRefreshAssetInventory: permission(action: "core:asset:refresh")
        assetListDocument {
          id
        }
        inventoryAssetKinds @required(action: THROW)
        inventoryAssetProviders @required(action: THROW) {
          provider
          displayName
        }
        inventoryAssets(
          first: $first
          after: $after
          last: $last
          before: $before
          orderBy: { field: CREATED_AT, direction: DESC }
          filter: $filter
        ) @required(action: THROW) {
          totalCount @required(action: THROW)
        }
        deactivatedAssets(
          first: $first
          after: $after
          last: $last
          before: $before
          orderBy: { field: CREATED_AT, direction: DESC }
          filter: $filter
        ) @required(action: THROW) {
          totalCount @required(action: THROW)
        }
        ...PublishAssetListDialog_organization
        ...InventoryAssetList_organization
          @arguments(first: $first, after: $after, last: $last, before: $before, filter: $filter)
        ...DeactivatedAssetList_organization
          @arguments(first: $first, after: $after, last: $last, before: $before, filter: $filter)
      }
    }
  }
`;

interface InventoryAssetsPageProps {
  queryRef: PreloadedQuery<InventoryAssetsPageQuery>;
}

export function InventoryAssetsPage(props: InventoryAssetsPageProps) {
  const { t } = useTranslation("organizations/assets");
  const organizationId = useOrganizationId();
  const navigate = useNavigate();
  const location = useLocation();
  const listRefetchRef = useRef<(() => void) | null>(null);
  const { list: selection, toggle, reset } = useList<string>([]);
  const [visibleAssets, setVisibleAssets] = useState<readonly { id: string; name: string }[]>([]);
  const [deactivateOpen, setDeactivateOpen] = useState(false);
  const [ownerOpen, setOwnerOpen] = useState(false);
  const [ownerAssetIds, setOwnerAssetIds] = useState<readonly string[]>([]);
  const [editing, setEditing] = useState(false);
  const [selecting, setSelecting] = useState(false);
  const [reloadOnMount, setReloadOnMount] = useState(false);
  const handleVisibleAssets = useCallback((assets: readonly { id: string; name: string }[]) => {
    setVisibleAssets((current) => {
      if (
        current.length === assets.length
        && current.every((asset, index) => asset.id === assets[index]?.id && asset.name === assets[index]?.name)
      ) {
        return current;
      }
      return assets;
    });
  }, []);
  const {
    view,
    providers,
    kinds,
    filter,
    hasFilter,
    setView,
    setProviders,
    setKinds,
  } = useInventoryAssetListFilters();
  const loadedFilter = useMemo(
    () => inventoryFilterFromVariables(props.queryRef.variables.filter),
    [props.queryRef],
  );
  const data = usePreloadedQuery<InventoryAssetsPageQuery>(inventoryAssetsPageQuery, props.queryRef);
  usePageTitle(t("list.title"));
  const queriedCount = data.node.__typename !== "Organization"
    ? 0
    : view === "deactivated"
      ? data.node.deactivatedAssets.totalCount
      : data.node.inventoryAssets.totalCount;
  const [totalCount, setTotalCount] = useState(queriedCount);
  const [seenQueryCount, setSeenQueryCount] = useState(queriedCount);
  if (queriedCount !== seenQueryCount) {
    setSeenQueryCount(queriedCount);
    setTotalCount(queriedCount);
  }
  const handleTotalCount = useCallback((count: number) => {
    setTotalCount(count);
  }, []);

  if (data.node.__typename !== "Organization") {
    throw new NotFoundError("invalid type for organization node");
  }

  const organization = data.node;
  const canCreate = organization.canCreateAsset ?? false;
  const canUpdate = organization.canUpdateAsset ?? false;
  const canDelete = organization.canDeleteAsset ?? false;
  const canPublish = organization.canPublishAssets ?? false;
  const canRefresh = organization.canRefreshAssetInventory ?? false;
  const canOfferSelection = view === "active" && (canPublish || canDelete || canUpdate);
  const canSelect = canOfferSelection && selecting;
  const visibleIds = visibleAssets.map(asset => asset.id);
  const visibleIdSet = new Set(visibleIds);
  const selectedIds = canSelect ? selection.filter(id => visibleIdSet.has(id)) : [];
  const selectedAssets = visibleAssets.filter(asset => selectedIds.includes(asset.id));
  const hasSelection = selectedIds.length > 0;
  const listSelection = canSelect
    ? {
        selectedIds,
        onSelectedChange: (id: string, checked: boolean) => {
          if (checked !== selection.includes(id)) {
            toggle(id);
          }
        },
        onSelectVisible: (ids: readonly string[], checked: boolean) => {
          reset(checked ? [...ids] : []);
        },
        onVisibleAssetsChange: handleVisibleAssets,
      }
    : undefined;
  const showActionsMenu = canCreate
    || canRefresh
    || (view === "active" && (canDelete || (canUpdate && hasSelection)));
  const editLabel = editing ? t("list.actions.doneEditing") : t("list.actions.editFields");
  const selectLabel = selecting ? t("list.actions.doneSelecting") : t("list.actions.select");
  const kindChoices = kindOptions(organization.inventoryAssetKinds, kinds);
  const knownProviders = organization.inventoryAssetProviders;
  const providerChoices = providerOptions(knownProviders, providers);
  const providerLabels = new Map(providerChoices.map(provider => [provider.provider, provider.displayName]));
  const {
    root,
    header,
    intro,
    title,
    actions,
    results,
    views,
    tools,
    tableFilters,
    kindFilter,
  } = inventoryAssetsPage();

  function refetchList() {
    listRefetchRef.current?.();
  }

  return (
    <div className={root()}>
      <div className={header()}>
        <div className={intro()}>
          <div className={title()}>
            <Heading level={1} size={6} weight="medium" highContrast>
              {t("list.title")}
            </Heading>
            <Text size={2} color="faint">{totalCount}</Text>
          </div>
          <Text size={2} color="faint">{t("list.description")}</Text>
        </div>
        <div className={actions()}>
          {canOfferSelection && (
            <Tooltip>
              <TooltipTrigger
                render={(
                  <IconButton
                    variant={selecting ? "solid" : "soft"}
                    color="neutral"
                    aria-label={selectLabel}
                    aria-pressed={selecting}
                    onClick={() => {
                      if (selecting) {
                        reset([]);
                      }
                      setSelecting(current => !current);
                    }}
                  />
                )}
              >
                <ListChecksIcon />
              </TooltipTrigger>
              <TooltipPopup>{selectLabel}</TooltipPopup>
            </Tooltip>
          )}
          {canUpdate && (
            <Tooltip>
              <TooltipTrigger
                render={(
                  <IconButton
                    variant={editing ? "solid" : "soft"}
                    color="neutral"
                    aria-label={editLabel}
                    aria-pressed={editing}
                    onClick={() => setEditing(current => !current)}
                  />
                )}
              >
                <PencilSimpleIcon />
              </TooltipTrigger>
              <TooltipPopup>{editLabel}</TooltipPopup>
            </Tooltip>
          )}
          {organization.assetListDocument?.id != null && (
            <ButtonLink
              to={`/organizations/${organizationId}/governance/documents/${organization.assetListDocument.id}`}
              variant="soft"
              color="neutral"
              iconStart={<FileTextIcon />}
            >
              {t("list.actions.document")}
            </ButtonLink>
          )}
          {view === "active" && canPublish && (
            <PublishAssetListDialog
              organizationKey={organization}
              assetIds={view === "active" && hasSelection ? selectedIds : undefined}
              onPublished={(publishedDocumentId) => {
                void navigate(
                  `/organizations/${organizationId}/governance/documents/${publishedDocumentId}`,
                );
              }}
            >
              <Button variant="solid" iconStart={<UploadSimpleIcon />}>
                {view === "active" && hasSelection
                  ? t("list.actions.publishCount", { count: selectedIds.length })
                  : t("list.actions.publish")}
              </Button>
            </PublishAssetListDialog>
          )}
          {showActionsMenu && (
            <Dropdown>
              <DropdownTrigger
                render={(
                  <IconButton
                    variant="soft"
                    color="neutral"
                    aria-label={t("list.actions.more")}
                  >
                    <DotsThreeVerticalIcon />
                  </IconButton>
                )}
              />
              <DropdownPopup align="end">
                {canRefresh && <RefreshAssetInventoryItem />}
                {canCreate && (
                  <DropdownItem
                    iconStart={<PlusIcon />}
                    render={(
                      <Link
                        to={{
                          pathname: newAssetPath(organizationId),
                          search: location.search,
                        }}
                      />
                    )}
                  >
                    {t("list.actions.add")}
                  </DropdownItem>
                )}
                {canUpdate && hasSelection && (
                  <DropdownItem
                    iconStart={<UserCircleIcon />}
                    onClick={() => {
                      setOwnerAssetIds(selectedIds);
                      setOwnerOpen(true);
                    }}
                  >
                    {t("list.actions.updateOwner")}
                  </DropdownItem>
                )}
                {canDelete && view === "active" && (
                  <DropdownItem
                    color="error"
                    iconStart={<TrashIcon />}
                    disabled={!hasSelection}
                    onClick={() => setDeactivateOpen(true)}
                  >
                    {t("list.actions.deactivate")}
                  </DropdownItem>
                )}
              </DropdownPopup>
            </Dropdown>
          )}
        </div>
      </div>
      <UpdateAssetOwnersDialog
        open={ownerOpen}
        organizationId={organizationId}
        assetIds={ownerAssetIds}
        onOpenChange={setOwnerOpen}
        onChanged={refetchList}
        onUpdated={() => {
          reset([]);
          refetchList();
        }}
      />
      <DeactivateAssetsDialog
        open={deactivateOpen}
        assets={selectedAssets}
        onOpenChange={setDeactivateOpen}
        onChanged={refetchList}
        onDeactivated={() => {
          reset([]);
          refetchList();
        }}
      />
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
              setReloadOnMount(true);
              reset([]);
              setSelecting(false);
              setVisibleAssets([]);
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
        <div className={tools()}>
          <InventoryAssetListSearch />
          <div className={tableFilters()}>
            <div className={kindFilter()}>
              <Select
                multiple
                value={providers}
                onValueChange={setProviders}
              >
                <SelectTrigger
                  size={2}
                  placeholder={t("list.filters.allProviders")}
                  aria-label={t("list.columns.provider")}
                >
                  {(value: readonly string[]) => selectedFilterLabel(
                    value,
                    t("list.filters.allProviders"),
                    provider => providerLabels.get(provider) ?? provider,
                    t("list.filters.selectedProviderCount", { count: value.length }),
                  )}
                </SelectTrigger>
                <SelectPopup align="end">
                  {providerChoices.map(provider => (
                    <SelectItem key={provider.provider} value={provider.provider}>
                      {provider.displayName}
                    </SelectItem>
                  ))}
                </SelectPopup>
              </Select>
            </div>
            <div className={kindFilter()}>
              <Select
                multiple
                value={kinds}
                onValueChange={setKinds}
              >
                <SelectTrigger
                  size={2}
                  placeholder={t("list.filters.allKinds")}
                  aria-label={t("list.columns.kind")}
                >
                  {(value: readonly string[]) => selectedFilterLabel(
                    value,
                    t("list.filters.allKinds"),
                    kind => assetKindLabel(kind, t) ?? kind,
                    t("list.filters.selectedKindCount", { count: value.length }),
                  )}
                </SelectTrigger>
                <SelectPopup align="end">
                  {kindChoices.map(kind => (
                    <SelectItem key={kind} value={kind}>
                      {assetKindLabel(kind, t) ?? kind}
                    </SelectItem>
                  ))}
                </SelectPopup>
              </Select>
            </div>
            <InventoryAssetOwnerFilter />
          </div>
        </div>
        {view === "active"
          ? (
              <InventoryAssetList
                organizationKey={organization}
                refetchRef={listRefetchRef}
                filter={filter}
                loadedFilter={loadedFilter}
                loadOnMount={reloadOnMount}
                hasFilter={hasFilter}
                editing={editing}
                selection={listSelection}
                onTotalCount={handleTotalCount}
              />
            )
          : (
              <DeactivatedAssetList
                organizationKey={organization}
                refetchRef={listRefetchRef}
                filter={filter}
                loadedFilter={loadedFilter}
                loadOnMount={reloadOnMount}
                hasFilter={hasFilter}
                editing={editing}
                selection={listSelection}
                onTotalCount={handleTotalCount}
              />
            )}
      </div>
    </div>
  );
}

function inventoryFilterFromVariables(
  filter: InventoryAssetFilter | null | undefined,
): InventoryAssetListFilter {
  const providers = filter?.providers ?? null;
  const kinds = filter?.kinds ?? null;
  return {
    query: filter?.query ?? null,
    providers: providers == null || providers.length === 0 ? null : [...providers],
    kinds: kinds == null || kinds.length === 0 ? null : [...kinds],
    ownerId: filter?.ownerId ?? null,
  };
}

function providerOptions(
  available: readonly { provider: string; displayName: string }[],
  selected: readonly string[],
): { provider: string; displayName: string }[] {
  const options = available.map(provider => ({ ...provider }));
  const known = new Set(available.map(provider => provider.provider));
  for (const provider of selected) {
    if (!known.has(provider)) {
      options.push({
        provider,
        displayName: provider.replaceAll("_", " "),
      });
    }
  }
  return options;
}

function kindOptions(available: readonly string[], selected: readonly string[]): string[] {
  const options = [...available];
  const known = new Set(available);
  for (const kind of selected) {
    if (!known.has(kind)) {
      options.push(kind);
    }
  }
  return options;
}

function selectedFilterLabel(
  values: readonly string[],
  emptyLabel: string,
  label: (value: string) => string,
  countLabel: string,
): string {
  if (values.length === 0) {
    return emptyLabel;
  }
  if (values.length === 1) {
    return label(values[0] ?? "");
  }
  return countLabel;
}
