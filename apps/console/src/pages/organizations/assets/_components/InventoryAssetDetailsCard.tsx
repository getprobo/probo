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

import { Field } from "@base-ui/react/field";
import { Form } from "@base-ui/react/form";
import { ArchiveIcon, ArrowCounterClockwiseIcon, PackageIcon, TrashIcon, UserCircleDashedIcon } from "@phosphor-icons/react";
import { dateTimeFormat } from "@probo/i18n";
import { taskListItem, TaskListItemAssignee } from "@probo/tasks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Field as InputField } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { TextFieldSkeleton } from "@probo/ui/src/v2/form/TextFieldSkeleton";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { type ReactNode, Suspense, useEffect, useId, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { InventoryAssetDetailsCard_asset$key } from "#/__generated__/core/InventoryAssetDetailsCard_asset.graphql";
import type { InventoryAssetDetailsCardMutation } from "#/__generated__/core/InventoryAssetDetailsCardMutation.graphql";
import { PeopleMenu } from "#/components/people/PeopleMenu";
import { ResourceTagEditor, type ResourceTagEditorHandle } from "#/components/tags/ResourceTagEditor";
import { TagList } from "#/components/tags/TagList";
import { ThirdPartyMultiSelect } from "#/components/third-parties/ThirdPartyMultiSelect";
import { TonedCard } from "#/components/TonedCard/TonedCard";
import { useMutation } from "#/lib/relay/useMutation";

import { assetKindLabel } from "../_lib/assetKindLabel";
import { assetTagListLabels } from "../_lib/assetTagListLabels";

import { AssetStatusBadge } from "./AssetStatusBadge";
import { assetCardFields } from "./variants";

const inventoryAssetDetailsCardFragment = graphql`
  fragment InventoryAssetDetailsCard_asset on Asset {
    id
    displayName
    amount
    assetType
    dataTypesStored
    kind
    externalId
    region
    ...TagListFragment_taggable
    ...ResourceTagEditor_taggable
    status
    lastSeenAt
    canUpdate: permission(action: "core:asset:update")
    canDelete: permission(action: "core:asset:delete")
    canAttachTag: permission(action: "tag:assignment:attach")
    canDetachTag: permission(action: "tag:assignment:detach")
    organization @required(action: THROW) {
      id
      canCreateTag: permission(action: "tag:catalog:create")
      canListTags: permission(action: "tag:catalog:list")
    }
    owner {
      id
      fullName
      emailAddress
    }
    connector {
      name
      displayName @required(action: THROW)
    }
    thirdParties(first: 50) @required(action: THROW) {
      edges {
        node {
          id
          name
          websiteUrl
        }
      }
    }
  }
`;

const updateInventoryAssetMutation = graphql`
  mutation InventoryAssetDetailsCardMutation($input: UpdateAssetInput!) {
    updateAsset(input: $input) {
      asset {
        ...InventoryAssetDetailsCard_asset
        ...AssetChangeHistory_asset
      }
    }
  }
`;

interface InventoryAssetDetailsCardProps {
  assetKey: InventoryAssetDetailsCard_asset$key;
  onDirtyChange?: (dirty: boolean) => void;
  onDeactivate?: () => void;
  onDelete?: () => void;
  onRestore?: () => void;
  onTagsSaved?: () => void;
  restoring?: boolean;
}

export function InventoryAssetDetailsCard(props: InventoryAssetDetailsCardProps) {
  const { onDirtyChange, onDeactivate, onDelete, onRestore, onTagsSaved, restoring } = props;
  const asset = useFragment(inventoryAssetDetailsCardFragment, props.assetKey);
  const { i18n, t } = useTranslation("organizations/assets");
  const formId = useId();
  const nameId = useId();
  const typeId = useId();
  const thirdPartyId = useId();
  const amountId = useId();
  const dataTypesId = useId();
  const tagsId = useId();
  const [name, setName] = useState(asset.displayName ?? "");
  const [amount, setAmount] = useState(String(asset.amount));
  const [assetType, setAssetType] = useState(asset.assetType);
  const [dataTypesStored, setDataTypesStored] = useState(asset.dataTypesStored ?? "");
  const [ownerId, setOwnerId] = useState<string | null>(asset.owner?.id ?? null);
  const [ownerName, setOwnerName] = useState(asset.owner?.fullName ?? "");
  const [ownerEmail, setOwnerEmail] = useState(asset.owner?.emailAddress ?? "");
  const loadedThirdPartyIds = asset.thirdParties?.edges.flatMap(edge => edge.node == null ? [] : [edge.node.id]) ?? [];
  const [thirdPartyIds, setThirdPartyIds] = useState(loadedThirdPartyIds);
  const [tagsDirty, setTagsDirty] = useState(false);
  const [saving, setSaving] = useState(false);
  const savingRef = useRef(false);
  const tagEditorRef = useRef<ResourceTagEditorHandle>(null);
  const toast = useToast();
  const [updateAsset, isUpdating] = useMutation<InventoryAssetDetailsCardMutation>(
    updateInventoryAssetMutation,
    {
      successMessage: t("list.messages.saved"),
      errorToast: t("list.errors.save"),
    },
  );
  const { root, property, wide, group, controls } = assetCardFields();
  const fieldsDirty = assetDraftDirty({
    name,
    amount,
    assetType,
    dataTypesStored,
    ownerId,
    thirdPartyIds,
    asset,
    loadedThirdPartyIds,
  });
  const dirty = fieldsDirty || tagsDirty;
  useEffect(() => {
    onDirtyChange?.(dirty);
  }, [dirty, onDirtyChange]);
  const { stateOption } = taskListItem({ field: true });
  const canUpdate = asset.canUpdate ?? false;
  const canDeactivate = (asset.canDelete ?? false) && asset.status !== "DEACTIVATED";
  const canRestore = canUpdate && asset.status === "DEACTIVATED";
  const manual = asset.connector == null && asset.kind == null && asset.externalId == null;
  const showDelete = (asset.canDelete ?? false) && manual && onDelete != null;
  const showDeactivate = canDeactivate && onDeactivate != null && !showDelete;
  const showRestore = canRestore && onRestore != null;
  const canAttachTag = asset.canAttachTag ?? false;
  const canDetachTag = asset.canDetachTag ?? false;
  const canEditTags = canAttachTag || canDetachTag;
  const showSave = canUpdate || canEditTags;
  const savingChanges = saving || isUpdating;
  const empty = t("list.emptyValue");
  const amountError = invalidAssetAmount(amount)
    ? t("details.validation.amountRequired")
    : undefined;
  const connector = asset.connector;

  function onSubmit() {
    if (savingRef.current) {
      return;
    }

    const trimmedName = name.trim();
    const trimmedDataTypes = dataTypesStored.trim();
    const parsedAmount = Number(amount);
    if (canUpdate && (trimmedName === "" || invalidAssetAmount(amount))) {
      return;
    }

    // A clean asset still saves, matching the button's previous behavior.
    // Tag-only edits skip that write so they do not bump the asset row.
    const saveFields = canUpdate && (fieldsDirty || !tagsDirty);
    const saveTags = tagsDirty;
    if (!saveFields && !saveTags) {
      return;
    }

    if (saveFields) {
      setName(trimmedName);
      setAmount(String(parsedAmount));
      setDataTypesStored(trimmedDataTypes);
    }
    const thirdPartiesChanged = !sameIds(thirdPartyIds, loadedThirdPartyIds);
    savingRef.current = true;
    setSaving(true);
    void (async () => {
      try {
        if (saveFields) {
          // The asset payload includes the tag connection. Write it first so
          // that response cannot restore tags this save is about to change.
          await updateAsset({
            variables: {
              input: {
                id: asset.id,
                name: trimmedName,
                amount: parsedAmount,
                assetType,
                ownerId,
                dataTypesStored: trimmedDataTypes,
                ...(thirdPartiesChanged ? { thirdPartyIds } : {}),
              },
            },
          }, saveTags ? { successMessage: "" } : undefined);
        }
        if (saveTags) {
          const editor = tagEditorRef.current;
          if (editor == null) {
            throw new Error(t("details.tagsEditor.errors.save"));
          }
          await editor.save();
          toast.add({
            title: t("list.messages.saved"),
            type: "success",
          });
          // Tag writes are not in the asset payload, so the history list
          // stays stale until the same refresh deactivate uses.
          onTagsSaved?.();
        }
      } catch {
        // The mutation reports its own error toast.
      } finally {
        savingRef.current = false;
        setSaving(false);
      }
    })();
  }

  return (
    <TonedCard
      tone="sand"
      fill={false}
      icon={<PackageIcon weight="duotone" />}
      lead={(
        <span className={group()}>
          <Heading level={2} size={4} weight="medium" highContrast>
            {t("details.title")}
          </Heading>
          <AssetStatusBadge status={asset.status} />
        </span>
      )}
      control={showSave || showDeactivate || showDelete || showRestore
        ? (
            <div className={controls()}>
              {showDeactivate && (
                <Button
                  variant="ghost"
                  color="red"
                  iconStart={<ArchiveIcon />}
                  onClick={onDeactivate}
                >
                  {t("list.actions.deactivate")}
                </Button>
              )}
              {showDelete && (
                <Button
                  variant="ghost"
                  color="red"
                  iconStart={<TrashIcon />}
                  onClick={() => {
                    onDelete?.();
                  }}
                >
                  {t("list.actions.delete")}
                </Button>
              )}
              {canRestore && onRestore != null && (
                <Button
                  variant="soft"
                  color="neutral"
                  iconStart={<ArrowCounterClockwiseIcon />}
                  loading={restoring}
                  onClick={onRestore}
                >
                  {t("list.actions.restore")}
                </Button>
              )}
              {showSave && (
                <Button type="submit" form={formId} loading={savingChanges}>
                  {savingChanges ? t("list.actions.saving") : t("list.actions.save")}
                </Button>
              )}
            </div>
          )
        : undefined}
    >
      <Form id={formId} onFormSubmit={onSubmit}>
        <div className={root()}>
          <div className={wide()}>
            <Heading level={3} size={2} weight="medium">
              {t("details.groups.record")}
            </Heading>
          </div>
          <AssetProperty className={property()} label={t("details.fields.name")} controlId={nameId}>
            <Field.Root name="name" className="flex flex-col gap-1">
              <TextField
                id={nameId}
                name="name"
                value={name}
                required
                disabled={!canUpdate}
                onChange={event => setName(event.currentTarget.value)}
              />
              <Field.Error className="text-1 text-red-a11" match="valueMissing">
                {t("details.validation.nameRequired")}
              </Field.Error>
            </Field.Root>
          </AssetProperty>
          <AssetProperty className={property()} label={t("details.fields.type")} controlId={typeId}>
            <Select
              id={typeId}
              value={assetType}
              disabled={!canUpdate}
              onValueChange={(value) => {
                if (value === "PHYSICAL" || value === "VIRTUAL") {
                  setAssetType(value);
                }
              }}
            >
              <SelectTrigger>
                {value => (
                  value === "PHYSICAL"
                    ? t("list.types.physical")
                    : t("list.types.virtual")
                )}
              </SelectTrigger>
              <SelectPopup>
                <SelectItem value="VIRTUAL">{t("list.types.virtual")}</SelectItem>
                <SelectItem value="PHYSICAL">{t("list.types.physical")}</SelectItem>
              </SelectPopup>
            </Select>
          </AssetProperty>
          <AssetProperty className={property()} label={t("details.fields.owner")}>
            <TaskListItemAssignee
              assignee={ownerId == null
                ? null
                : {
                    id: ownerId,
                    fullName: ownerName,
                    emailAddress: ownerEmail,
                  }}
              canUpdate={canUpdate}
              isUpdating={isUpdating}
              showLabel
              placeholder={t("details.placeholders.owner")}
              className={stateOption()}
              renderAssigneeMenu={canUpdate
                ? () => (
                    <PeopleMenu
                      value={ownerId}
                      emptyLabel={t("details.placeholders.noOwner")}
                      emptyValue={null}
                      emptyIcon={<UserCircleDashedIcon />}
                      disabled={isUpdating}
                      onValueChange={setOwnerId}
                      onSelect={(person) => {
                        setOwnerName(person?.fullName ?? "");
                        setOwnerEmail(person?.emailAddress ?? "");
                      }}
                    />
                  )
                : undefined}
            />
          </AssetProperty>
          <AssetProperty className={property()} label={t("details.fields.thirdParties")} controlId={thirdPartyId}>
            <Suspense fallback={<TextFieldSkeleton />}>
              <ThirdPartyMultiSelect
                id={thirdPartyId}
                organizationId={asset.organization.id}
                value={thirdPartyIds}
                disabled={isUpdating}
                selectionDisplay="inline"
                readOnly={!canUpdate}
                labeled={false}
                label={t("details.fields.thirdParties")}
                known={asset.thirdParties?.edges.flatMap(edge => (
                  edge.node == null
                    ? []
                    : [{ id: edge.node.id, name: edge.node.name, websiteUrl: edge.node.websiteUrl }]
                )) ?? []}
                onValueChange={setThirdPartyIds}
              />
            </Suspense>
          </AssetProperty>
          <AssetProperty className={property()} label={t("details.fields.amount")} controlId={amountId}>
            <InputField error={amountError}>
              <TextField
                id={amountId}
                type="number"
                min={1}
                required
                value={amount}
                disabled={!canUpdate}
                onChange={event => setAmount(event.currentTarget.value)}
              />
            </InputField>
          </AssetProperty>
          <AssetProperty className={property()} label={t("details.fields.dataTypes")} controlId={dataTypesId}>
            <TextField
              id={dataTypesId}
              value={dataTypesStored}
              disabled={!canUpdate}
              onChange={event => setDataTypesStored(event.currentTarget.value)}
            />
          </AssetProperty>
          <AssetProperty
            className={wide()}
            label={t("details.fields.tags")}
            controlId={canEditTags ? tagsId : undefined}
          >
            {canEditTags
              ? (
                  <ResourceTagEditor
                    ref={tagEditorRef}
                    id={tagsId}
                    taggableKey={asset}
                    organizationId={asset.organization.id}
                    canAttach={canAttachTag}
                    canDetach={canDetachTag}
                    canCreate={asset.organization.canCreateTag ?? false}
                    canList={asset.organization.canListTags ?? false}
                    disabled={savingChanges}
                    onDirtyChange={setTagsDirty}
                  />
                )
              : <TagList taggableKey={asset} labels={assetTagListLabels(t)} />}
          </AssetProperty>
          <div className={wide()}>
            <Heading level={3} size={2} weight="medium">
              {t("details.groups.discovery")}
            </Heading>
          </div>
          <AssetProperty className={property()} label={t("list.columns.kind")}>
            <Text size={2}>{assetKindLabel(asset.kind, t) ?? empty}</Text>
          </AssetProperty>
          <AssetProperty className={property()} label={t("details.fields.region")}>
            <Text size={2}>{asset.region ?? empty}</Text>
          </AssetProperty>
          <AssetProperty className={property()} label={t("details.fields.externalId")}>
            <Text size={2}>{asset.externalId ?? empty}</Text>
          </AssetProperty>
          <AssetProperty className={property()} label={t("list.columns.lastSeen")}>
            <Text size={2}>
              {asset.lastSeenAt == null
                ? empty
                : dateTimeFormat(i18n.language, asset.lastSeenAt)}
            </Text>
          </AssetProperty>
          <AssetProperty className={property()} label={t("details.connector.title")}>
            <Text size={2}>
              {connector == null
                ? t("details.connector.empty")
                : `${connector.displayName} · ${connector.name}`}
            </Text>
          </AssetProperty>
        </div>
      </Form>
    </TonedCard>
  );
}

function AssetProperty(props: {
  className: string;
  label: string;
  // Ties the visible caption to a control. Read-only values omit it.
  controlId?: string;
  children: ReactNode;
}) {
  const caption = <Text size={1} color="faint">{props.label}</Text>;

  return (
    <div className={props.className}>
      {props.controlId == null
        ? caption
        : <label htmlFor={props.controlId}>{caption}</label>}
      {props.children}
    </div>
  );
}

function assetDraftDirty(draft: {
  name: string;
  amount: string;
  assetType: string;
  dataTypesStored: string;
  ownerId: string | null;
  thirdPartyIds: readonly string[];
  asset: {
    displayName?: string | null;
    amount: number;
    assetType: string;
    dataTypesStored: string | null | undefined;
    owner: { id: string } | null | undefined;
  };
  loadedThirdPartyIds: readonly string[];
}): boolean {
  return draft.name.trim() !== (draft.asset.displayName ?? "").trim()
    || amountChanged(draft.amount, draft.asset.amount)
    || draft.assetType !== draft.asset.assetType
    || draft.dataTypesStored.trim() !== (draft.asset.dataTypesStored ?? "").trim()
    || draft.ownerId !== (draft.asset.owner?.id ?? null)
    || !sameIds(draft.thirdPartyIds, draft.loadedThirdPartyIds);
}

function amountChanged(draft: string, saved: number): boolean {
  const parsed = Number(draft);
  if (!Number.isInteger(parsed)) {
    return true;
  }

  return parsed !== saved;
}

function invalidAssetAmount(amount: string): boolean {
  const parsedAmount = Number(amount);
  return !Number.isInteger(parsedAmount) || parsedAmount < 1;
}

function sameIds(left: readonly string[], right: readonly string[]): boolean {
  if (left.length !== right.length) {
    return false;
  }
  const ids = new Set(right);
  return left.every(id => ids.has(id));
}
