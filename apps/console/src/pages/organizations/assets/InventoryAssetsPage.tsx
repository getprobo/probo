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

import { ArchiveIcon, CheckIcon, DotsThreeVerticalIcon, EyeSlashIcon, FileTextIcon, GlobeIcon, ListChecksIcon, PackageIcon, PlusIcon, SpinnerGapIcon, UploadSimpleIcon, UserCircleDashedIcon } from "@phosphor-icons/react";
import { useList, usePageTitle } from "@probo/hooks";
import { hasThirdPartyLogo, ThirdPartyLogo } from "@probo/ui";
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
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useCallback, useLayoutEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery, useRelayEnvironment } from "react-relay";
import { Link, useLocation, useNavigate } from "react-router";
import { graphql } from "relay-runtime";

import type { InventoryAssetsPageAcknowledgeMutation } from "#/__generated__/core/InventoryAssetsPageAcknowledgeMutation.graphql";
import type {
  InventoryAssetFilter,
  InventoryAssetsPageQuery,
} from "#/__generated__/core/InventoryAssetsPageQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";
import { useMutation } from "#/lib/relay/useMutation";

import { ActivateAssetsDialog } from "./_components/ActivateAssetsDialog";
import { AssetSyncChip } from "./_components/AssetSyncChip";
import { DeactivateAssetsDialog, deactivateBatchCap } from "./_components/DeactivateAssetsDialog";
import { DeactivatedAssetList } from "./_components/DeactivatedAssetList";
import { InventoryAssetList } from "./_components/InventoryAssetList";
import { InventoryAssetListSearch } from "./_components/InventoryAssetListSearch";
import { InventoryAssetOwnerFilter } from "./_components/InventoryAssetOwnerFilter";
import { RefreshAssetInventoryItem } from "./_components/RefreshAssetInventoryItem";
import { UpdateAssetOwnersDialog } from "./_components/UpdateAssetOwnersDialog";
import { inventoryAssetsPage } from "./_components/variants";
import { assetKindLabel, assetKindProvider } from "./_lib/assetKindLabel";
import { assetListPaginationFrom } from "./_lib/assetListCursors";
import { assetRegionsPath, newAssetPath } from "./_lib/assetPath";
import {
  type InventoryAssetSelection,
  InventoryAssetSelectionLimitError,
  loadInventoryAssetIds,
} from "./_lib/loadInventoryAssetIds";
import {
  ASSET_PAGE_SIZE,
  defaultInventoryAssetListOrder,
  type InventoryAssetListFilter,
  type InventoryAssetListOrder,
  isActiveInventoryAssetListView,
  isInventoryAssetListView,
  useInventoryAssetListFilters,
} from "./_lib/useInventoryAssetListFilters";
import { useInventoryAssetSync } from "./_lib/useInventoryAssetSync";
import { PublishAssetListDialog } from "./dialogs/PublishAssetListDialog";

export const inventoryAssetsPageQuery = graphql`
  query InventoryAssetsPageQuery(
    $organizationId: ID!
    $first: Int
    $after: CursorKey
    $last: Int
    $before: CursorKey
    $filter: InventoryAssetFilter
    $order: AssetOrder
  ) {
    node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        canCreateAsset: permission(action: "core:asset:create")
        canUpdateAsset: permission(action: "core:asset:update")
        canDeleteAsset: permission(action: "core:asset:delete")
        canPublishAssets: permission(action: "core:asset:publish")
        canRefreshAssetInventory: permission(action: "core:asset:refresh")
        inventoryAssetSyncStatus {
          status
          at
        }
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
          orderBy: $order
          filter: $filter
        ) @required(action: THROW) {
          totalCount @required(action: THROW)
        }
        deactivatedAssets(
          first: $first
          after: $after
          last: $last
          before: $before
          orderBy: $order
          filter: $filter
        ) @required(action: THROW) {
          totalCount @required(action: THROW)
        }
        ...PublishAssetListDialog_organization
        ...InventoryAssetList_organization
          @arguments(first: $first, after: $after, last: $last, before: $before, filter: $filter, order: $order)
        ...DeactivatedAssetList_organization
          @arguments(first: $first, after: $after, last: $last, before: $before, filter: $filter, order: $order)
      }
    }
  }
`;

const acknowledgeAssetMutation = graphql`
  mutation InventoryAssetsPageAcknowledgeMutation($input: AcknowledgeAssetInput!) {
    acknowledgeAsset(input: $input) {
      asset {
        id
        acknowledgedAt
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
  const environment = useRelayEnvironment();
  const toast = useToast();
  const navigate = useNavigate();
  const location = useLocation();
  const listRefetchRef = useRef<(() => void) | null>(null);
  const { list: selection, toggle, reset } = useList<string>([]);
  const [visibleAssets, setVisibleAssets] = useState<readonly InventoryAssetSelection[]>([]);
  const [deactivateOpen, setDeactivateOpen] = useState(false);
  const [activateOpen, setActivateOpen] = useState(false);
  const [ownerOpen, setOwnerOpen] = useState(false);
  const [publishOpen, setPublishOpen] = useState(false);
  const [ownerAssetIds, setOwnerAssetIds] = useState<readonly string[]>([]);
  const [selecting, setSelecting] = useState(false);
  const [selectingFiltered, setSelectingFiltered] = useState(false);
  const [selectedNames, setSelectedNames] = useState<ReadonlyMap<string, string>>(() => new Map());
  const [selectedReview, setSelectedReview] = useState<ReadonlyMap<string, boolean>>(() => new Map());
  const [pendingSelection, setPendingSelection] = useState<{
    filterKey: string;
    assets: readonly InventoryAssetSelection[];
  } | null>(null);
  const [markingReviewed, setMarkingReviewed] = useState(false);
  const selectionRequest = useRef(0);
  // Null until the first commit, so mount does not invalidate a request.
  const selectionFilter = useRef<string | null>(null);
  const [reloadOnMount, setReloadOnMount] = useState(false);
  const handleVisibleAssets = useCallback((assets: readonly InventoryAssetSelection[]) => {
    setVisibleAssets((current) => {
      if (
        current.length === assets.length
        && current.every((asset, index) => (
          asset.id === assets[index]?.id
          && asset.name === assets[index]?.name
          && asset.unreviewed === assets[index]?.unreviewed
        ))
      ) {
        return current;
      }
      return assets;
    });
    setSelectedReview((current) => {
      let changed = false;
      const next = new Map(current);
      for (const asset of assets) {
        if (next.get(asset.id) !== asset.unreviewed) {
          next.set(asset.id, asset.unreviewed);
          changed = true;
        }
      }
      return changed ? next : current;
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
    order,
  } = useInventoryAssetListFilters();
  const loadedFilter = useMemo(
    () => inventoryFilterFromVariables(props.queryRef.variables.filter),
    [props.queryRef],
  );
  const loadedOrder = useMemo(
    () => inventoryOrderFromVariables(props.queryRef.variables.order),
    [props.queryRef],
  );
  const loadedPagination = useMemo(
    () => assetListPaginationFrom(props.queryRef.variables, ASSET_PAGE_SIZE),
    [props.queryRef],
  );
  const data = usePreloadedQuery<InventoryAssetsPageQuery>(inventoryAssetsPageQuery, props.queryRef);
  const [acknowledgeAsset] = useMutation<InventoryAssetsPageAcknowledgeMutation>(
    acknowledgeAssetMutation,
  );
  const sync = useInventoryAssetSync(
    data.node.__typename === "Organization"
      ? data.node.inventoryAssetSyncStatus
      : null,
    () => {
      listRefetchRef.current?.();
    },
    (reason) => {
      toast.add({
        title: t(reason === "failed" ? "list.errors.syncStatus" : "list.errors.syncStatusTimeout"),
        type: "error",
      });
    },
  );
  usePageTitle(t("list.title"));
  const queriedCount = data.node.__typename !== "Organization"
    ? 0
    : view === "deactivated"
      ? data.node.deactivatedAssets.totalCount
      : data.node.inventoryAssets.totalCount;
  const activeRegister = isActiveInventoryAssetListView(view);
  const [totalCount, setTotalCount] = useState(queriedCount);
  const [seenQueryCount, setSeenQueryCount] = useState(queriedCount);
  if (queriedCount !== seenQueryCount) {
    setSeenQueryCount(queriedCount);
    setTotalCount(queriedCount);
  }
  const filterKey = [
    view,
    filter.query ?? "",
    filter.providers?.join("\0") ?? "",
    filter.kinds?.join("\0") ?? "",
    filter.ownerId ?? "",
  ].join("\n");
  const [seenFilter, setSeenFilter] = useState(filterKey);
  // A filter change drops an in-flight select. The counter cannot move
  // during render; the layout effect still runs before that response applies.
  useLayoutEffect(() => {
    if (selectionFilter.current === filterKey) {
      return;
    }
    const previous = selectionFilter.current;
    selectionFilter.current = filterKey;
    if (previous != null) {
      selectionRequest.current += 1;
    }
  }, [filterKey]);
  if (seenFilter !== filterKey) {
    setSeenFilter(filterKey);
    if (selectingFiltered) {
      setSelectingFiltered(false);
    }
    if (pendingSelection != null) {
      setPendingSelection(null);
    }
    if (selection.length > 0) {
      reset([]);
    }
    if (visibleAssets.length > 0) {
      setVisibleAssets([]);
    }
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
  const canOfferSelection = activeRegister
    ? (canPublish || canDelete || canUpdate)
    : canUpdate;
  const canSelect = canOfferSelection && selecting;
  if (pendingSelection != null) {
    if (pendingSelection.filterKey === filterKey && selecting) {
      setPendingSelection(null);
      setSelectedNames(new Map(pendingSelection.assets.map(asset => [asset.id, asset.name])));
      setSelectedReview(new Map(pendingSelection.assets.map(asset => [asset.id, asset.unreviewed])));
      reset(pendingSelection.assets.map(asset => asset.id));
    } else {
      setPendingSelection(null);
    }
  }
  const selectedIds = canSelect ? [...selection] : [];
  const selectedAssets = selectedIds.map(id => ({
    id,
    name: visibleAssets.find(asset => asset.id === id)?.name
      ?? selectedNames.get(id)
      ?? t("list.selection.unnamed"),
  }));
  const hasSelection = selectedIds.length > 0;
  const selectedUnreviewedIds = selectedIds.filter((id) => {
    const visible = visibleAssets.find(asset => asset.id === id);
    if (visible != null) {
      return visible.unreviewed;
    }
    return selectedReview.get(id) === true;
  });

  function selectVisible(ids: readonly string[], checked: boolean) {
    if (checked) {
      const next = new Set(selection);
      for (const id of ids) {
        next.add(id);
      }
      reset([...next]);
      return;
    }
    const drop = new Set(ids);
    reset(selection.filter(id => !drop.has(id)));
  }

  const listSelection = canSelect
    ? {
        selectedIds,
        onSelectedChange: (id: string, checked: boolean) => {
          if (checked !== selection.includes(id)) {
            toggle(id);
          }
        },
        onSelectVisible: selectVisible,
        onVisibleAssetsChange: handleVisibleAssets,
      }
    : undefined;
  const showRegions = canDelete || canUpdate;
  const showPublish = activeRegister && canPublish;
  const showActionsMenu = canCreate || canRefresh || showRegions;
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
    selectionBar,
    selectionCount,
    selectionSwitch,
    selectionButton,
    selectionSpinner,
    selectionSizer,
    selectionValue,
    tableFilters,
    kindFilter,
    kindOption,
    kindOptionLogo,
    kindOptionLabel,
  } = inventoryAssetsPage();

  function refetchList() {
    listRefetchRef.current?.();
  }

  const publishLabel = selectedIds.length > 0
    ? t("list.actions.publishThese", { count: selectedIds.length })
    : t("list.actions.publish");

  const allSelected = totalCount > 0 && selectedIds.length === totalCount;

  function openDeactivate() {
    if (selectedIds.length > deactivateBatchCap) {
      toast.add({
        title: t("list.errors.deactivateLimit", { count: deactivateBatchCap }),
        type: "error",
      });
      return;
    }
    setDeactivateOpen(true);
  }

  function openActivate() {
    if (selectedIds.length > deactivateBatchCap) {
      toast.add({
        title: t("list.errors.activateLimit", { count: deactivateBatchCap }),
        type: "error",
      });
      return;
    }
    setActivateOpen(true);
  }

  function markSelectedReviewed() {
    if (selectedUnreviewedIds.length === 0 || markingReviewed) {
      return;
    }
    if (selectedUnreviewedIds.length > deactivateBatchCap) {
      toast.add({
        title: t("list.errors.markReviewedLimit", { count: deactivateBatchCap }),
        type: "error",
      });
      return;
    }

    const ids = selectedUnreviewedIds;
    setMarkingReviewed(true);
    void (async () => {
      try {
        for (const id of ids) {
          await acknowledgeAsset(
            { variables: { input: { assetId: id } } },
            { errorToast: t("list.errors.markReviewed") },
          );
        }
        toast.add({
          title: ids.length === 1
            ? t("list.messages.markedReviewed")
            : t("list.messages.markedReviewedMany", { count: ids.length }),
          type: "success",
        });
        reset([]);
        refetchList();
      } catch {
        refetchList();
      } finally {
        setMarkingReviewed(false);
      }
    })();
  }

  function unselectAll() {
    selectionRequest.current += 1;
    setSelectingFiltered(false);
    setPendingSelection(null);
    reset([]);
  }

  function selectFiltered() {
    const request = selectionRequest.current + 1;
    selectionRequest.current = request;
    const requestedFilter = filterKey;
    setSelecting(true);
    setSelectingFiltered(true);
    void loadInventoryAssetIds(
      environment,
      organizationId,
      {
        query: filter.query,
        providers: filter.providers,
        kinds: filter.kinds,
        ownerId: filter.ownerId,
        unacknowledged: filter.unacknowledged,
      },
      activeRegister,
    ).then((assets) => {
      if (selectionRequest.current !== request) {
        return;
      }
      setPendingSelection({ filterKey: requestedFilter, assets });
    }).catch((error: unknown) => {
      if (selectionRequest.current !== request) {
        return;
      }
      toast.add({
        title: t(error instanceof InventoryAssetSelectionLimitError
          ? "list.errors.selectFilteredLimit"
          : "list.errors.selectFiltered"),
        type: "error",
      });
    }).finally(() => {
      if (selectionRequest.current === request) {
        setSelectingFiltered(false);
      }
    });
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
            <AssetSyncChip status={sync.status} at={sync.at} />
          </div>
          <Text size={2} color="faint">{t("list.description")}</Text>
        </div>
        <div className={actions()}>
          {canOfferSelection && (
            <Button
              variant={selecting ? "soft" : "outline"}
              color="neutral"
              active={selecting}
              aria-pressed={selecting}
              iconStart={<ListChecksIcon />}
              onClick={() => {
                if (selecting) {
                  reset([]);
                }
                setSelecting(current => !current);
              }}
            >
              {selectLabel}
            </Button>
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
                {canRefresh && <RefreshAssetInventoryItem onQueued={sync.queue} />}
                {showRegions && (
                  <DropdownItem
                    iconStart={<GlobeIcon />}
                    render={(
                      <Link
                        to={{
                          pathname: assetRegionsPath(organizationId),
                          search: location.search,
                        }}
                      />
                    )}
                  >
                    {t("regions.action")}
                  </DropdownItem>
                )}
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
              </DropdownPopup>
            </Dropdown>
          )}
        </div>
      </div>
      {showPublish && hasSelection && (
        <PublishAssetListDialog
          open={publishOpen}
          onOpenChange={setPublishOpen}
          organizationKey={organization}
          title={publishLabel}
          assetIds={selectedIds}
          onPublished={(publishedDocumentId) => {
            void navigate(
              `/organizations/${organizationId}/governance/documents/${publishedDocumentId}`,
            );
          }}
        />
      )}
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
      <ActivateAssetsDialog
        open={activateOpen}
        assets={selectedAssets}
        onOpenChange={setActivateOpen}
        onChanged={refetchList}
        onActivated={() => {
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
            <SegmentedControlItem value="not-viewed">
              <EyeSlashIcon />
              {t("list.views.notViewed")}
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
                  {kindChoices.map((kind) => {
                    const provider = assetKindProvider(kind);
                    const label = assetKindLabel(kind, t) ?? kind;
                    return (
                      <SelectItem key={kind} value={kind}>
                        <span className={kindOption()}>
                          {provider != null && hasThirdPartyLogo(provider) && (
                            <ThirdPartyLogo
                              thirdParty={provider}
                              className={kindOptionLogo()}
                              aria-hidden
                            />
                          )}
                          <span className={kindOptionLabel()}>{label}</span>
                        </span>
                      </SelectItem>
                    );
                  })}
                </SelectPopup>
              </Select>
            </div>
            <InventoryAssetOwnerFilter />
          </div>
        </div>
        {canSelect && (
          <div className={selectionBar()}>
            <Text size={2} color="faint" className={selectionCount()}>
              <span className={selectionSizer()} aria-hidden>
                {t("list.selection.count", { selected: totalCount, total: totalCount })}
              </span>
              <span className={selectionValue()}>
                {t("list.selection.count", {
                  selected: selectedIds.length,
                  total: totalCount,
                })}
              </span>
            </Text>
            <Button
              className={selectionButton()}
              variant="soft"
              color="neutral"
              disabled={totalCount === 0 || selectingFiltered}
              aria-busy={selectingFiltered || undefined}
              onClick={allSelected ? unselectAll : selectFiltered}
            >
              <span className={selectionSwitch({ className: selectingFiltered ? "text-transparent" : undefined })}>
                <span className={selectionSizer()} aria-hidden>
                  {t("list.actions.selectAll")}
                </span>
                <span className={selectionSizer()} aria-hidden>
                  {t("list.actions.unselectAll")}
                </span>
                <span className={selectionValue()}>
                  {allSelected
                    ? t("list.actions.unselectAll")
                    : t("list.actions.selectAll")}
                </span>
              </span>
              {selectingFiltered && (
                <SpinnerGapIcon
                  className={selectionSpinner()}
                  aria-hidden
                />
              )}
            </Button>
            {activeRegister && canUpdate && (
              <Button
                variant="ghost"
                color="neutral"
                iconStart={<UserCircleDashedIcon />}
                disabled={!hasSelection}
                onClick={() => {
                  setOwnerAssetIds(selectedIds);
                  setOwnerOpen(true);
                }}
              >
                {t("list.actions.updateOwner")}
              </Button>
            )}
            {activeRegister && canUpdate && (
              <Button
                variant="ghost"
                color="neutral"
                iconStart={<CheckIcon />}
                disabled={selectedUnreviewedIds.length === 0 || markingReviewed}
                aria-busy={markingReviewed || undefined}
                onClick={markSelectedReviewed}
              >
                {t("list.actions.markAsReviewed")}
              </Button>
            )}
            {showPublish && (
              <Button
                variant="ghost"
                color="neutral"
                iconStart={<UploadSimpleIcon />}
                disabled={!hasSelection}
                onClick={() => {
                  setPublishOpen(true);
                }}
              >
                {t("list.actions.publish")}
              </Button>
            )}
            {activeRegister && canDelete && (
              <Button
                variant="ghost"
                color="red"
                iconStart={<ArchiveIcon />}
                disabled={!hasSelection}
                onClick={openDeactivate}
              >
                {t("list.actions.deactivate")}
              </Button>
            )}
            {view === "deactivated" && canUpdate && (
              <Button
                variant="ghost"
                color="green"
                iconStart={<PackageIcon />}
                disabled={!hasSelection}
                onClick={openActivate}
              >
                {t("list.actions.activate")}
              </Button>
            )}
          </div>
        )}
        {activeRegister
          ? (
              <InventoryAssetList
                organizationKey={organization}
                refetchRef={listRefetchRef}
                filter={filter}
                loadedFilter={loadedFilter}
                order={order}
                loadedOrder={loadedOrder}
                loadedPagination={loadedPagination}
                loadOnMount={reloadOnMount}
                hasFilter={hasFilter}
                notViewed={view === "not-viewed"}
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
                order={order}
                loadedOrder={loadedOrder}
                loadedPagination={loadedPagination}
                loadOnMount={reloadOnMount}
                hasFilter={hasFilter}
                selection={listSelection}
                onTotalCount={handleTotalCount}
              />
            )}
      </div>
    </div>
  );
}

function inventoryOrderFromVariables(
  order: { field: string; direction: string } | null | undefined,
): InventoryAssetListOrder {
  if (
    order?.field === "LAST_SEEN_AT"
    && (order.direction === "ASC" || order.direction === "DESC")
  ) {
    return { field: "LAST_SEEN_AT", direction: order.direction };
  }
  return defaultInventoryAssetListOrder;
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
    unacknowledged: filter?.unacknowledged === true ? true : null,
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
