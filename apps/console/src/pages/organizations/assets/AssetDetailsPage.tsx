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

import { getAssetTypeVariant } from "@probo/helpers";
import {
  ActionDropdown,
  Badge,
  Button,
  DropdownItem,
  Field,
  IconTrashCan,
  Option,
} from "@probo/ui";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { useNavigate } from "react-router";

import type { AssetGraphNodeQuery } from "#/__generated__/core/AssetGraphNodeQuery.graphql";
import { ControlledField } from "#/components/form/ControlledField";
import { PeopleSelectField } from "#/components/form/PeopleSelectField";
import { ThirdPartiesMultiSelectField } from "#/components/form/ThirdPartiesMultiSelectField";
import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { z } from "#/lib/zod";

import {
  assetNodeQuery,
  useDeleteAsset,
  useUpdateAsset,
} from "../../../hooks/graph/AssetGraph";

import { assetsPath } from "./_lib/assetPath";

type Props = {
  queryRef: PreloadedQuery<AssetGraphNodeQuery>;
};

export function AssetDetailsPage(props: Props) {
  const asset = usePreloadedQuery<AssetGraphNodeQuery>(
    assetNodeQuery,
    props.queryRef,
  );
  const assetEntry = asset.node;
  const { t } = useTranslation();
  const navigate = useNavigate();
  const organizationId = useOrganizationId();

  const updateAssetSchema = z.object({
    name: z.string().min(1, t("assetDetailsPage.validation.nameRequired")),
    amount: z.number().min(1, t("assetDetailsPage.validation.amountRequired")),
    assetType: z.enum(["PHYSICAL", "VIRTUAL"]),
    dataTypesStored: z.string(),
    ownerId: z.string().nullable(),
    thirdPartyIds: z.array(z.string()).optional(),
  });

  const deleteAsset = useDeleteAsset(assetEntry, undefined, () => {
    void navigate(assetsPath(organizationId), {
      state: { assetListFetch: "network-only" },
    });
  });

  const thirdParties = assetEntry.thirdParties?.edges.map(edge => edge.node) ?? [];
  const thirdPartyIds = thirdParties.map(thirdParty => thirdParty.id);

  const { control, formState, handleSubmit, register, reset }
    = useFormWithSchema(updateAssetSchema, {
      defaultValues: {
        name: assetEntry.displayName ?? "",
        amount: assetEntry.amount || 0,
        assetType: assetEntry.assetType || "VIRTUAL",
        dataTypesStored: assetEntry.dataTypesStored || "",
        ownerId: assetEntry.owner?.id ?? null,
        thirdPartyIds: thirdPartyIds,
      },
    });

  const updateAsset = useUpdateAsset();

  const onSubmit = handleSubmit(async (formData) => {
    const saved = {
      ...formData,
      ownerId: formData.ownerId || null,
      dataTypesStored: formData.dataTypesStored.trim(),
    };

    const { thirdPartyIds: editedThirdPartyIds, ...fields } = saved;
    await updateAsset({
      id: assetEntry.id!,
      ...fields,
      ...(sameIds(editedThirdPartyIds ?? [], thirdPartyIds)
        ? {}
        : { thirdPartyIds: editedThirdPartyIds ?? [] }),
    });
    reset(saved);
  });

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-start">
        <div className="flex items-center gap-4">
          <div className="text-2xl">
            {assetEntry.displayName ?? ""}
          </div>
          <Badge
            variant={getAssetTypeVariant(assetEntry?.assetType ?? "VIRTUAL")}
          >
            {assetEntry?.assetType === "PHYSICAL"
              ? t("assetDetailsPage.assetTypes.physical")
              : t("assetDetailsPage.assetTypes.virtual")}
          </Badge>
        </div>
        {asset.node.canDelete && (
          <ActionDropdown variant="secondary">
            <DropdownItem
              variant="danger"
              icon={IconTrashCan}
              onClick={deleteAsset}
            >
              {t("assetDetailsPage.actions.delete")}
            </DropdownItem>
          </ActionDropdown>
        )}
      </div>

      <form onSubmit={e => void onSubmit(e)} className="space-y-6 max-w-2xl">
        <Field
          label={t("assetDetailsPage.fields.name")}
          {...register("name")}
          type="text"
          disabled={!assetEntry.canUpdate}
        />

        <Field
          label={t("assetDetailsPage.fields.amount")}
          {...register("amount", { valueAsNumber: true })}
          type="number"
          disabled={!assetEntry.canUpdate}
        />

        <ControlledField
          control={control}
          name="assetType"
          type="select"
          label={t("assetDetailsPage.fields.assetType")}
          disabled={!assetEntry.canUpdate}
        >
          <Option value="VIRTUAL">
            {t("assetDetailsPage.assetTypes.virtual")}
          </Option>
          <Option value="PHYSICAL">
            {t("assetDetailsPage.assetTypes.physical")}
          </Option>
        </ControlledField>

        <Field
          label={t("assetDetailsPage.fields.dataTypesStored")}
          {...register("dataTypesStored")}
          type="text"
          disabled={!assetEntry.canUpdate}
        />

        <PeopleSelectField
          organizationId={organizationId}
          control={control}
          name="ownerId"
          label={t("assetDetailsPage.fields.owner")}
          optional
          disabled={!assetEntry.canUpdate}
        />

        <ThirdPartiesMultiSelectField
          organizationId={organizationId}
          control={control}
          name="thirdPartyIds"
          selectedThirdParties={thirdParties}
          label={t("assetDetailsPage.fields.thirdParties")}
          readOnly={!assetEntry.canUpdate}
        />

        <div className="flex justify-end">
          {formState.isDirty && assetEntry.canUpdate && (
            <Button type="submit" disabled={formState.isSubmitting}>
              {formState.isSubmitting
                ? t("assetDetailsPage.actions.updating")
                : t("assetDetailsPage.actions.update")}
            </Button>
          )}
        </div>
      </form>
    </div>
  );
}

function sameIds(left: readonly string[], right: readonly string[]): boolean {
  if (left.length !== right.length) {
    return false;
  }
  const ids = new Set(right);
  return left.every(id => ids.has(id));
}
