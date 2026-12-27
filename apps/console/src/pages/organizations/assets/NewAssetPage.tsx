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

import { CaretLeftIcon, UserCircleDashedIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { taskListItem, TaskListItemAssignee } from "@probo/tasks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { ButtonLink } from "@probo/ui/src/v2/Button/ButtonLink";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Field } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { TextFieldSkeleton } from "@probo/ui/src/v2/form/TextFieldSkeleton";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { type FormEvent, Suspense, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { Navigate, useNavigate, useSearchParams } from "react-router";

import type { NewAssetPageQuery } from "#/__generated__/core/NewAssetPageQuery.graphql";
import { PeopleMenu } from "#/components/people/PeopleMenu";
import { ThirdPartyMultiSelect } from "#/components/third-parties/ThirdPartyMultiSelect";
import { useCreateAsset } from "#/hooks/graph/AssetGraph";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";

import { newAssetPage } from "./_components/variants";
import { assetListSearch, assetsPath, isDeactivatedOrigin } from "./_lib/assetPath";

type AssetType = "PHYSICAL" | "VIRTUAL";

export const newAssetPageQuery = graphql`
  query NewAssetPageQuery($organizationId: ID!) {
    node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        canCreateAsset: permission(action: "core:asset:create")
      }
    }
  }
`;

interface NewAssetPageProps {
  queryRef: PreloadedQuery<NewAssetPageQuery>;
}

export function NewAssetPage(props: NewAssetPageProps) {
  const { queryRef } = props;
  const data = usePreloadedQuery<NewAssetPageQuery>(newAssetPageQuery, queryRef);
  const { t } = useTranslation("organizations/assets");
  const organizationId = useOrganizationId();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const title = t("createAssetDialog.breadcrumb.newAsset");
  const [name, setName] = useState("");
  const [amount, setAmount] = useState("");
  const [assetType, setAssetType] = useState<AssetType>("VIRTUAL");
  const [dataTypesStored, setDataTypesStored] = useState("");
  const [ownerId, setOwnerId] = useState<string | null>(null);
  const [ownerName, setOwnerName] = useState("");
  const [ownerEmail, setOwnerEmail] = useState("");
  const [thirdPartyIds, setThirdPartyIds] = useState<string[]>([]);
  const [nameError, setNameError] = useState<string>();
  const [amountError, setAmountError] = useState<string>();
  const [createAsset, isCreating] = useCreateAsset();
  const { root, back, form, actions } = newAssetPage();
  const { stateOption } = taskListItem({ field: true });
  const fromDeactivated = isDeactivatedOrigin(searchParams.get("view"))
    || isDeactivatedOrigin(searchParams.get("from"));
  const listTarget = {
    pathname: assetsPath(organizationId),
    search: assetListSearch(searchParams, fromDeactivated),
  };

  usePageTitle(title);

  if (data.node.__typename !== "Organization") {
    throw new NotFoundError("invalid type for organization node");
  }

  if (!data.node.canCreateAsset) {
    return <Navigate to={listTarget} replace />;
  }

  async function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmedName = name.trim();
    const parsedAmount = Number(amount);
    const nextNameError = trimmedName === ""
      ? t("createAssetDialog.validation.nameRequired")
      : undefined;
    const nextAmountError = !Number.isInteger(parsedAmount) || parsedAmount < 1
      ? t("createAssetDialog.validation.amountRequired")
      : undefined;
    setNameError(nextNameError);
    setAmountError(nextAmountError);
    if (nextNameError != null || nextAmountError != null) {
      return;
    }

    try {
      await createAsset({
        name: trimmedName,
        amount: parsedAmount,
        assetType,
        organizationId,
        ownerId: ownerId ?? undefined,
        thirdPartyIds,
        dataTypesStored,
      });
      void navigate(listTarget);
    } catch (error) {
      console.error("Failed to create asset:", error);
    }
  }

  return (
    <div className={root()}>
      <Link
        to={listTarget}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className={back()}
      >
        {fromDeactivated ? t("details.backDeactivated") : t("details.back")}
      </Link>
      <Heading level={1} size={6} weight="medium" highContrast>
        {title}
      </Heading>
      <Card variant="soft" size={2}>
        <form className={form()} onSubmit={event => void onSubmit(event)}>
          <Field
            label={t("createAssetDialog.fields.name")}
            required
            error={nameError}
          >
            <TextField
              value={name}
              required
              disabled={isCreating}
              onChange={(event) => {
                setName(event.currentTarget.value);
              }}
            />
          </Field>
          <Field
            label={t("createAssetDialog.fields.amount")}
            required
            error={amountError}
          >
            <TextField
              type="number"
              min={1}
              required
              value={amount}
              disabled={isCreating}
              onChange={(event) => {
                setAmount(event.currentTarget.value);
              }}
            />
          </Field>
          <Field label={t("createAssetDialog.fields.assetType")} required>
            <Select
              value={assetType}
              disabled={isCreating}
              onValueChange={(value) => {
                if (value === "PHYSICAL" || value === "VIRTUAL") {
                  setAssetType(value);
                }
              }}
            >
              <SelectTrigger>
                {value => (
                  value === "PHYSICAL"
                    ? t("createAssetDialog.assetTypes.physical")
                    : t("createAssetDialog.assetTypes.virtual")
                )}
              </SelectTrigger>
              <SelectPopup>
                <SelectItem value="VIRTUAL">
                  {t("createAssetDialog.assetTypes.virtual")}
                </SelectItem>
                <SelectItem value="PHYSICAL">
                  {t("createAssetDialog.assetTypes.physical")}
                </SelectItem>
              </SelectPopup>
            </Select>
          </Field>
          <Field label={t("createAssetDialog.fields.dataTypesStored")}>
            <TextField
              value={dataTypesStored}
              disabled={isCreating}
              onChange={(event) => {
                setDataTypesStored(event.currentTarget.value);
              }}
            />
          </Field>
          <Field label={t("createAssetDialog.fields.owner")}>
            <TaskListItemAssignee
              assignee={ownerId == null
                ? null
                : {
                    id: ownerId,
                    fullName: ownerName,
                    emailAddress: ownerEmail,
                  }}
              canUpdate={!isCreating}
              isUpdating={isCreating}
              showLabel
              placeholder={t("createAssetDialog.fields.owner")}
              className={stateOption()}
              renderAssigneeMenu={() => (
                <PeopleMenu
                  value={ownerId}
                  emptyLabel={t("createAssetDialog.fields.owner")}
                  emptyValue={null}
                  emptyIcon={<UserCircleDashedIcon />}
                  disabled={isCreating}
                  onValueChange={setOwnerId}
                  onSelect={(person) => {
                    setOwnerName(person?.fullName ?? "");
                    setOwnerEmail(person?.emailAddress ?? "");
                  }}
                />
              )}
            />
          </Field>
          <Suspense
            fallback={(
              <Field label={t("createAssetDialog.fields.thirdParties")}>
                <TextFieldSkeleton />
              </Field>
            )}
          >
            <ThirdPartyMultiSelect
              organizationId={organizationId}
              value={thirdPartyIds}
              disabled={isCreating}
              label={t("createAssetDialog.fields.thirdParties")}
              onValueChange={setThirdPartyIds}
            />
          </Suspense>
          <div className={actions()}>
            <ButtonLink
              to={listTarget}
              variant="soft"
              color="neutral"
            >
              {t("createAssetDialog.actions.cancel")}
            </ButtonLink>
            <Button type="submit" loading={isCreating}>
              {t("createAssetDialog.actions.create")}
            </Button>
          </div>
        </form>
      </Card>
    </div>
  );
}
