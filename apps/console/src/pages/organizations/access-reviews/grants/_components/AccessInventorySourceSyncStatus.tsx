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

import { dateTimeFormat } from "@probo/i18n";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { AccessInventorySourceSyncStatusMutation } from "#/__generated__/core/AccessInventorySourceSyncStatusMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { accessReviewSourceLabel } from "../../_lib/sourceLabel";

import { accessInventoryGrantsList } from "./variants";

const syncAccessInventoryMutation = graphql`
  mutation AccessInventorySourceSyncStatusMutation(
    $input: SyncAccessInventoryInput!
  ) {
    syncAccessInventory(input: $input) {
      accessReviewSource {
        id
        lastSuccessfulSyncAt
        nextSyncAt
        syncConsecutiveFailures
        latestSyncRun {
          id
          status
        }
      }
      accessSourceSyncRun {
        id
        status
      }
    }
  }
`;

export interface AccessInventorySourceSyncStatusSource {
  id: string;
  name: string;
  accountName?: string | null;
  lastSuccessfulSyncAt?: string | null;
  nextSyncAt?: string | null;
  syncConsecutiveFailures: number;
  canSync: boolean;
  latestSyncStatus?: string | null;
}

interface AccessInventorySourceSyncStatusProps {
  sources: readonly AccessInventorySourceSyncStatusSource[];
  onSynced?: () => void;
}

function syncStatusLabel(
  status: string,
  t: (key: string) => string,
): string {
  switch (status) {
    case "QUEUED":
      return t("grants.sync.statuses.queued");
    case "RUNNING":
      return t("grants.sync.statuses.running");
    case "SUCCESS":
      return t("grants.sync.statuses.success");
    case "FAILED":
      return t("grants.sync.statuses.failed");
    default:
      return status;
  }
}

export function AccessInventorySourceSyncStatus({
  sources,
  onSynced,
}: AccessInventorySourceSyncStatusProps) {
  const { i18n, t } = useTranslation("organizations/access-reviews");
  const [syncAccessInventory, isSyncing]
    = useMutation<AccessInventorySourceSyncStatusMutation>(syncAccessInventoryMutation, {
      errorToast: t("grants.sync.errors.sync"),
    });
  const { root } = accessInventoryGrantsList();

  if (sources.length === 0) {
    return null;
  }

  return (
    <div className={root()}>
      <Text size={2} weight="medium" highContrast>
        {t("grants.sync.title")}
      </Text>
      {sources.map((source) => {
        const label = accessReviewSourceLabel({
          name: source.name,
          accountName: source.accountName,
        });
        const lastSync = source.lastSuccessfulSyncAt
          ? dateTimeFormat(i18n.language, source.lastSuccessfulSyncAt)
          : t("grants.sync.never");
        const nextSync = source.nextSyncAt
          ? dateTimeFormat(i18n.language, source.nextSyncAt)
          : t("grants.values.unknown");

        return (
          <div key={source.id} className="flex flex-wrap items-center gap-3">
            <Text size={2} color="neutral">
              {label}
            </Text>
            <Text size={2} color="faint">
              {t("grants.sync.lastSuccess", { time: lastSync })}
            </Text>
            <Text size={2} color="faint">
              {t("grants.sync.next", { time: nextSync })}
            </Text>
            <Text size={2} color="faint">
              {t("grants.sync.failures", { count: source.syncConsecutiveFailures })}
            </Text>
            {source.latestSyncStatus != null && (
              <Text size={2} color="faint">
                {t("grants.sync.latest", {
                  status: syncStatusLabel(source.latestSyncStatus ?? "", t),
                })}
              </Text>
            )}
            {source.canSync && (
              <Button
                size={1}
                variant="soft"
                color="neutral"
                disabled={isSyncing}
                onClick={() => {
                  void syncAccessInventory({
                    variables: {
                      input: { accessReviewSourceId: source.id },
                    },
                  }).then(() => {
                    onSynced?.();
                  }).catch(() => {
                    // The mutation hook already reports the failure.
                  });
                }}
              >
                {t("grants.sync.action")}
              </Button>
            )}
          </div>
        );
      })}
    </div>
  );
}
