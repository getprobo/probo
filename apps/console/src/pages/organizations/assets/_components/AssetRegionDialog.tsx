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

import { ArchiveIcon, PackageIcon } from "@phosphor-icons/react";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { AssetRegionDialogDeactivateMutation } from "#/__generated__/core/AssetRegionDialogDeactivateMutation.graphql";
import type { AssetRegionDialogRestoreMutation } from "#/__generated__/core/AssetRegionDialogRestoreMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { assetKindLabel } from "../_lib/assetKindLabel";

const deactivateAssetRegionMutation = graphql`
  mutation AssetRegionDialogDeactivateMutation($input: SetAssetRegionStatusInput!) {
    deactivateAssetRegion(input: $input) {
      updatedCount
    }
  }
`;

const restoreAssetRegionMutation = graphql`
  mutation AssetRegionDialogRestoreMutation($input: SetAssetRegionStatusInput!) {
    restoreAssetRegion(input: $input) {
      updatedCount
    }
  }
`;

export interface AssetRegionDialogTarget {
  accountId: string;
  account: string;
  region: string;
  count: number;
  kinds: readonly { kind: string; count: number }[];
  otherCount: number;
}

interface AssetRegionDialogProps {
  open: boolean;
  mode: "deactivate" | "restore";
  organizationId: string;
  target: AssetRegionDialogTarget | null;
  onOpenChange: (open: boolean) => void;
  onChanged: () => void;
}

export function AssetRegionDialog(props: AssetRegionDialogProps) {
  const { open, mode, organizationId, target, onOpenChange, onChanged } = props;
  const { t } = useTranslation("organizations/assets");
  const toast = useToast();
  const [pending, setPending] = useState(false);
  const [deactivateRegion] = useMutation<AssetRegionDialogDeactivateMutation>(deactivateAssetRegionMutation);
  const [restoreRegion] = useMutation<AssetRegionDialogRestoreMutation>(restoreAssetRegionMutation);
  const restoring = mode === "restore";
  // The parent clears target as soon as the dialog starts closing. Keep the
  // last target so the exit animation does not render an empty confirmation.
  const [shown, setShown] = useState(target);
  if (target != null && target !== shown) {
    setShown(target);
  }
  const region = shown?.region ?? "";
  const account = shown?.account ?? "";
  const count = shown?.count ?? 0;

  return (
    <ConfirmDialog
      open={open}
      title={restoring ? t("list.actions.restore") : t("list.actions.deactivate")}
      description={(
        <div className="flex flex-col gap-2">
          <Text>
            {restoring
              ? t("regions.restoreConfirm", { region, account, count })
              : t("regions.deactivateConfirm", { region, account, count })}
          </Text>
          {shown != null && shown.kinds.length > 0 && (
            <Text>{kindLine(shown.kinds, t)}</Text>
          )}
          <Text>{t("regions.manualStay")}</Text>
          {shown != null && shown.otherCount > 0 && (
            <Text>
              {restoring
                ? t("regions.otherActive", { count: shown.otherCount })
                : t("regions.otherDeactivated", { count: shown.otherCount })}
            </Text>
          )}
        </div>
      )}
      cancelLabel={t("list.actions.cancel")}
      confirmLabel={restoring ? t("list.actions.restore") : t("list.actions.deactivate")}
      confirmIcon={restoring ? <PackageIcon /> : <ArchiveIcon />}
      confirmColor={restoring ? "green" : undefined}
      loading={pending}
      onOpenChange={onOpenChange}
      onConfirm={() => {
        if (target == null) {
          return;
        }

        setPending(true);
        void (async () => {
          try {
            const input = {
              organizationId,
              connectorAccountId: target.accountId,
              region: target.region,
            };
            const updated = restoring
              ? (await restoreRegion(
                  { variables: { input } },
                  { errorToast: t("regions.restoreFailed") },
                )).restoreAssetRegion.updatedCount
              : (await deactivateRegion(
                  { variables: { input } },
                  { errorToast: t("regions.deactivateFailed") },
                )).deactivateAssetRegion.updatedCount;
            toast.add({
              title: restoring
                ? t("regions.restoredToast", { count: updated, region: target.region })
                : t("regions.deactivatedToast", { count: updated, region: target.region }),
              type: "success",
            });
            onOpenChange(false);
            onChanged();
          } catch {
            // The mutation toast already reports the failure. The row stays.
          } finally {
            setPending(false);
          }
        })();
      }}
    />
  );
}

function kindLine(
  kinds: readonly { kind: string; count: number }[],
  t: ReturnType<typeof useTranslation>["t"],
): string {
  return [...kinds]
    .sort((left, right) => right.count - left.count || left.kind.localeCompare(right.kind))
    .map(kind => t("regions.kindCount", {
      count: kind.count,
      kind: assetKindLabel(kind.kind, t) ?? kind.kind,
    }))
    .join(", ");
}
