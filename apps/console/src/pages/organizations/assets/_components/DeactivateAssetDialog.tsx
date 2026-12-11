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

import { ArchiveIcon } from "@phosphor-icons/react";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { DeactivateAssetDialogMutation } from "#/__generated__/core/DeactivateAssetDialogMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

const deactivateAssetMutation = graphql`
  mutation DeactivateAssetDialogMutation($input: DeleteAssetInput!) {
    deleteAsset(input: $input) {
      deletedAssetId
    }
  }
`;

interface DeactivateAssetDialogProps {
  open: boolean;
  assetId: string;
  name: string;
  onOpenChange: (open: boolean) => void;
  onDeactivated?: () => void;
}

export function DeactivateAssetDialog(props: DeactivateAssetDialogProps) {
  const { open, assetId, name, onOpenChange, onDeactivated } = props;
  const { t } = useTranslation("organizations/assets");
  const [deactivateAsset, isDeactivating] = useMutation<DeactivateAssetDialogMutation>(
    deactivateAssetMutation,
    {
      successMessage: t("list.messages.deactivated"),
      errorToast: t("list.errors.deactivate"),
    },
  );

  return (
    <ConfirmDialog
      open={open}
      title={t("list.actions.deactivate")}
      description={t("list.deactivateConfirmation", { name })}
      cancelLabel={t("list.actions.cancel")}
      confirmLabel={t("list.actions.deactivate")}
      confirmIcon={<ArchiveIcon />}
      loading={isDeactivating}
      onOpenChange={onOpenChange}
      onConfirm={() => {
        void deactivateAsset({
          variables: { input: { assetId } },
          updater: (store) => {
            store.get(assetId)?.setValue("DEACTIVATED", "status");
          },
        }).then(() => {
          onOpenChange(false);
          onDeactivated?.();
        }).catch(() => {});
      }}
    />
  );
}
