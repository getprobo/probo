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

import { ArchiveIcon } from "@phosphor-icons/react";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { DeactivateAssetsDialogMutation } from "#/__generated__/core/DeactivateAssetsDialogMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

// deleteAsset updates one asset. A filtered selection can be much larger
// than a page, and stopping halfway would leave the register half changed.
export const deactivateBatchCap = 100;

const deactivateAssetsMutation = graphql`
  mutation DeactivateAssetsDialogMutation($input: DeleteAssetInput!) {
    deleteAsset(input: $input) {
      deletedAssetId
    }
  }
`;

interface DeactivateAssetsDialogProps {
  open: boolean;
  assets: readonly { id: string; name: string }[];
  onOpenChange: (open: boolean) => void;
  onDeactivated: () => void;
  onChanged: () => void;
}

export function DeactivateAssetsDialog(props: DeactivateAssetsDialogProps) {
  const { open, assets, onOpenChange, onDeactivated, onChanged } = props;
  const { t } = useTranslation("organizations/assets");
  const toast = useToast();
  const [pending, setPending] = useState(false);
  const [deactivateAsset] = useMutation<DeactivateAssetsDialogMutation>(deactivateAssetsMutation);

  return (
    <ConfirmDialog
      open={open}
      title={t("list.actions.deactivate")}
      description={assets.length === 1
        ? t("list.deactivateConfirmation", { name: assets[0]?.name ?? "" })
        : t("list.deactivateManyConfirmation", { count: assets.length })}
      cancelLabel={t("list.actions.cancel")}
      confirmLabel={t("list.actions.deactivate")}
      confirmIcon={<ArchiveIcon />}
      loading={pending}
      onOpenChange={onOpenChange}
      onConfirm={() => {
        if (assets.length > deactivateBatchCap) {
          toast.add({
            title: t("list.errors.deactivateLimit", { count: deactivateBatchCap }),
            type: "error",
          });
          return;
        }

        setPending(true);
        void (async () => {
          try {
            for (const asset of assets) {
              await deactivateAsset(
                { variables: { input: { assetId: asset.id } } },
                { errorToast: t("list.errors.deactivate") },
              );
            }
            toast.add({
              title: assets.length === 1
                ? t("list.messages.deactivated")
                : t("list.messages.deactivatedMany", { count: assets.length }),
              type: "success",
            });
            onOpenChange(false);
            onDeactivated();
          } catch {
            onChanged();
          } finally {
            setPending(false);
          }
        })();
      }}
    />
  );
}
