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

import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { TextFieldSkeleton } from "@probo/ui/src/v2/form/TextFieldSkeleton";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Suspense, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { UpdateAssetOwnersDialogMutation } from "#/__generated__/core/UpdateAssetOwnersDialogMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { AssetOwnerSelect } from "./AssetOwnerSelect";

const updateAssetOwnerMutation = graphql`
  mutation UpdateAssetOwnersDialogMutation($input: UpdateAssetInput!) {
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
      }
    }
  }
`;

interface UpdateAssetOwnersDialogProps {
  open: boolean;
  organizationId: string;
  assetIds: readonly string[];
  onOpenChange: (open: boolean) => void;
  onUpdated: () => void;
  onChanged: () => void;
}

export function UpdateAssetOwnersDialog(props: UpdateAssetOwnersDialogProps) {
  const { open, organizationId, assetIds, onOpenChange, onUpdated, onChanged } = props;
  const { t } = useTranslation("organizations/assets");
  const toast = useToast();
  const [ownerId, setOwnerId] = useState<string | null>(null);
  const [ownerName, setOwnerName] = useState<string | null>(null);
  const [ownerEmail, setOwnerEmail] = useState<string | null>(null);
  const [ownerAvatarUrl, setOwnerAvatarUrl] = useState<string | null>(null);
  const [chosen, setChosen] = useState(false);
  const [pending, setPending] = useState(false);
  const [prevOpen, setPrevOpen] = useState(open);
  const [updateAsset] = useMutation<UpdateAssetOwnersDialogMutation>(updateAssetOwnerMutation);

  if (open !== prevOpen) {
    setPrevOpen(open);
    if (open) {
      setOwnerId(null);
      setOwnerName(null);
      setOwnerEmail(null);
      setOwnerAvatarUrl(null);
      setChosen(false);
    }
  }

  function save() {
    if (!chosen || pending) {
      return;
    }

    setPending(true);
    void (async () => {
      let updated = 0;
      try {
        for (const id of assetIds) {
          await updateAsset(
            { variables: { input: { id, ownerId } } },
            { errorToast: updated > 0 ? false : t("list.errors.updateOwner") },
          );
          updated += 1;
        }
        toast.add({
          title: assetIds.length === 1
            ? t("list.messages.ownerUpdated")
            : t("list.messages.ownerUpdatedMany", { count: assetIds.length }),
          type: "success",
        });
        onOpenChange(false);
        onUpdated();
      } catch {
        if (updated > 0) {
          toast.add({
            title: t("list.errors.updateOwnerPartial", {
              updated,
              count: assetIds.length,
            }),
            type: "error",
          });
          onChanged();
        }
      } finally {
        setPending(false);
      }
    })();
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogPopup>
        <DialogHeader>
          <DialogTitle>{t("list.actions.updateOwner")}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          <Suspense fallback={<TextFieldSkeleton />}>
            <AssetOwnerSelect
              organizationId={organizationId}
              value={ownerId}
              currentName={ownerName}
              currentEmail={ownerEmail}
              currentAvatarUrl={ownerAvatarUrl}
              disabled={pending}
              label={t("list.columns.owner")}
              emptyLabel={t("details.placeholders.noOwner")}
              onValueChange={(next, owner) => {
                setOwnerId(next);
                setOwnerName(owner?.fullName ?? null);
                setOwnerEmail(owner?.emailAddress ?? null);
                setOwnerAvatarUrl(owner?.avatarUrl ?? null);
                setChosen(true);
              }}
            />
          </Suspense>
        </DialogBody>
        <DialogFooter>
          <Button loading={pending} disabled={!chosen || pending} onClick={save}>
            {t("list.actions.save")}
          </Button>
        </DialogFooter>
      </DialogPopup>
    </Dialog>
  );
}
