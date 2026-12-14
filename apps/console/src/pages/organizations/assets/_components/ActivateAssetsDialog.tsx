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

import { PackageIcon } from "@phosphor-icons/react";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { ActivateAssetsDialogMutation } from "#/__generated__/core/ActivateAssetsDialogMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { deactivateBatchCap } from "./DeactivateAssetsDialog";

const activateAssetsMutation = graphql`
  mutation ActivateAssetsDialogMutation($input: UpdateAssetInput!) {
    updateAsset(input: $input) {
      asset {
        id
        status
      }
    }
  }
`;

interface ActivateAssetsDialogProps {
  open: boolean;
  assets: readonly { id: string; name: string }[];
  onOpenChange: (open: boolean) => void;
  onActivated: () => void;
  onChanged: () => void;
}

export function ActivateAssetsDialog(props: ActivateAssetsDialogProps) {
  const { open, assets, onOpenChange, onActivated, onChanged } = props;
  const { t } = useTranslation("organizations/assets");
  const toast = useToast();
  const [pending, setPending] = useState(false);
  const [activateAsset] = useMutation<ActivateAssetsDialogMutation>(activateAssetsMutation);

  return (
    <ConfirmDialog
      open={open}
      title={t("list.actions.activate")}
      description={assets.length === 1
        ? t("list.activateConfirmation", { name: assets[0]?.name ?? "" })
        : t("list.activateManyConfirmation", { count: assets.length })}
      cancelLabel={t("list.actions.cancel")}
      confirmLabel={t("list.actions.activate")}
      confirmIcon={<PackageIcon />}
      confirmColor="green"
      loading={pending}
      onOpenChange={onOpenChange}
      onConfirm={() => {
        if (assets.length > deactivateBatchCap) {
          toast.add({
            title: t("list.errors.activateLimit", { count: deactivateBatchCap }),
            type: "error",
          });
          return;
        }

        setPending(true);
        void (async () => {
          try {
            for (const asset of assets) {
              await activateAsset(
                { variables: { input: { id: asset.id, status: "ACTIVE" } } },
                { errorToast: t("list.errors.restore") },
              );
            }
            toast.add({
              title: assets.length === 1
                ? t("list.messages.restored")
                : t("list.messages.restoredMany", { count: assets.length }),
              type: "success",
            });
            onOpenChange(false);
            onActivated();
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
