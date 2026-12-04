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

import { UserCircleDashedIcon } from "@phosphor-icons/react";
import { taskListItem, TaskListItemAssignee } from "@probo/tasks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { DialogTrigger } from "@probo/ui/src/v2/Dialog/DialogTrigger";
import { Field } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { TextFieldSkeleton } from "@probo/ui/src/v2/form/TextFieldSkeleton";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { type FormEvent, type ReactElement, Suspense, useState } from "react";
import { useTranslation } from "react-i18next";

import { PeopleMenu } from "#/components/people/PeopleMenu";
import { useCreateAsset } from "#/hooks/graph/AssetGraph";

import { AssetThirdPartySelect } from "../_components/AssetThirdPartySelect";
import { inventoryAssetsPage } from "../_components/variants";

type AssetType = "PHYSICAL" | "VIRTUAL";

interface CreateAssetDialogProps {
  children?: ReactElement;
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  connection?: string;
  organizationId: string;
  onCreated?: () => void;
}

export function CreateAssetDialog({
  children,
  open: openProp,
  onOpenChange,
  connection,
  organizationId,
  onCreated,
}: CreateAssetDialogProps) {
  const [uncontrolledOpen, setUncontrolledOpen] = useState(false);
  const [session, setSession] = useState(0);
  const open = openProp ?? uncontrolledOpen;

  function handleOpenChange(next: boolean) {
    onOpenChange?.(next);
    if (openProp == null) {
      setUncontrolledOpen(next);
    }
    if (next) {
      setSession(current => current + 1);
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      {children != null && <DialogTrigger render={children} />}
      <DialogPopup>
        {open && (
          <CreateAssetForm
            key={session}
            connection={connection}
            organizationId={organizationId}
            onCreated={onCreated}
            onDone={() => handleOpenChange(false)}
          />
        )}
      </DialogPopup>
    </Dialog>
  );
}

type FormProps = {
  connection?: string;
  organizationId: string;
  onCreated?: () => void;
  onDone: () => void;
};

function CreateAssetForm({
  connection,
  organizationId,
  onCreated,
  onDone,
}: FormProps) {
  const { t } = useTranslation("organizations/assets");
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
  const [createAsset, isCreating] = useCreateAsset(connection);
  const { dialogForm, dialogBody } = inventoryAssetsPage();
  const { stateOption } = taskListItem({ field: true });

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
      onDone();
      onCreated?.();
    } catch (error) {
      console.error("Failed to create asset:", error);
    }
  }

  return (
    <form className={dialogForm()} onSubmit={event => void onSubmit(event)}>
      <DialogHeader>
        <DialogTitle>{t("createAssetDialog.breadcrumb.newAsset")}</DialogTitle>
      </DialogHeader>
      <DialogBody>
        <div className={dialogBody()}>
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
            <AssetThirdPartySelect
              organizationId={organizationId}
              value={thirdPartyIds}
              disabled={isCreating}
              label={t("createAssetDialog.fields.thirdParties")}
              onValueChange={setThirdPartyIds}
            />
          </Suspense>
        </div>
      </DialogBody>
      <DialogFooter>
        <DialogClose
          render={(
            <Button type="button" variant="soft" color="neutral">
              {t("createAssetDialog.actions.cancel")}
            </Button>
          )}
        />
        <Button type="submit" loading={isCreating}>
          {t("createAssetDialog.actions.create")}
        </Button>
      </DialogFooter>
    </form>
  );
}
