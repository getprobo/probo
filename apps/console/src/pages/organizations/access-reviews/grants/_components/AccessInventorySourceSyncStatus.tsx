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

import {
  ArrowsClockwiseIcon,
  CaretDownIcon,
  CheckCircleIcon,
  ClockIcon,
  WarningCircleIcon,
} from "@phosphor-icons/react";
import { dateTimeFormat } from "@probo/i18n";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Callout } from "@probo/ui/src/v2/Callout/Callout";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Collapsible } from "@probo/ui/src/v2/Collapsible/Collapsible";
import { CollapsiblePanel } from "@probo/ui/src/v2/Collapsible/CollapsiblePanel";
import { CollapsibleTrigger } from "@probo/ui/src/v2/Collapsible/CollapsibleTrigger";
import { List } from "@probo/ui/src/v2/List/List";
import { ListItem } from "@probo/ui/src/v2/List/ListItem";
import { Spinner } from "@probo/ui/src/v2/Spinner/Spinner";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { AccessInventorySourceSyncStatusMutation } from "#/__generated__/core/AccessInventorySourceSyncStatusMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { accessReviewSourceLabel } from "../../_lib/sourceLabel";

import { accessInventorySourceSyncStatus } from "./variants";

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
  totalSourcesCount?: number | null;
  hasMoreSources?: boolean;
  loadingSources?: boolean;
  onLoadMoreSources?: () => void;
  onSynced?: () => void;
}

function syncStatusMeta(
  status: string,
  t: (key: string) => string,
): {
  label: string;
  color: "green" | "red" | "sky" | "neutral";
  icon: React.ReactNode;
} {
  switch (status) {
    case "QUEUED":
      return {
        label: t("grants.sync.statuses.queued"),
        color: "neutral",
        icon: <ClockIcon />,
      };
    case "RUNNING":
      return {
        label: t("grants.sync.statuses.running"),
        color: "sky",
        icon: <Spinner size={1} />,
      };
    case "SUCCESS":
      return {
        label: t("grants.sync.statuses.success"),
        color: "green",
        icon: <CheckCircleIcon />,
      };
    case "FAILED":
      return {
        label: t("grants.sync.statuses.failed"),
        color: "red",
        icon: <WarningCircleIcon />,
      };
    default:
      return {
        label: status,
        color: "neutral",
        icon: null,
      };
  }
}

export function AccessInventorySourceSyncStatus({
  sources,
  totalSourcesCount = null,
  hasMoreSources = false,
  loadingSources = false,
  onLoadMoreSources,
  onSynced,
}: AccessInventorySourceSyncStatusProps) {
  const { i18n, t } = useTranslation("organizations/access-reviews");
  const toast = useToast();
  const [syncingSourceIds, setSyncingSourceIds] = useState<ReadonlySet<string>>(
    () => new Set(),
  );
  const [syncAccessInventory]
    = useMutation<AccessInventorySourceSyncStatusMutation>(syncAccessInventoryMutation, {
      errorToast: t("grants.sync.errors.sync"),
    });

  if (sources.length === 0) {
    return null;
  }

  const isSourceSyncing = (status: string | null | undefined) =>
    status === "RUNNING" || status === "QUEUED";

  const syncingCount = sources.filter(
    source => isSourceSyncing(source.latestSyncStatus),
  ).length;
  const failingCount = sources.filter(
    source =>
      !isSourceSyncing(source.latestSyncStatus)
      && (source.syncConsecutiveFailures > 0 || source.latestSyncStatus === "FAILED"),
  ).length;
  const health = failingCount > 0
    ? "failing"
    : syncingCount > 0
      ? "syncing"
      : "healthy";

  const summaryText = hasMoreSources
    ? totalSourcesCount != null
      ? t("grants.sync.summaryPartial", {
          loaded: sources.length,
          total: totalSourcesCount,
        })
      : t("grants.sync.summaryLoaded", { count: sources.length })
    : t("grants.sync.summary", { count: sources.length });

  const {
    trigger,
    triggerMain,
    triggerIcon,
    triggerBadges,
    triggerCaret,
    panel,
    row,
    rowMain,
    rowHeader,
    rowMeta,
    rowAction,
    footer,
  } = accessInventorySourceSyncStatus({ health });

  return (
    <Card variant="surface" size={2}>
      <Collapsible>
        <CollapsibleTrigger className={trigger()}>
          <span className={triggerMain()}>
            <span aria-hidden className={triggerIcon()}>
              {health === "failing"
                ? <WarningCircleIcon size={16} weight="fill" />
                : health === "syncing"
                  ? <ArrowsClockwiseIcon size={16} />
                  : <CheckCircleIcon size={16} weight="fill" />}
            </span>
            <Text size={2} weight="medium" highContrast>
              {t("grants.sync.title")}
            </Text>
            <Text size={2} color="faint">
              {summaryText}
            </Text>
            <span className={triggerBadges()}>
              {failingCount > 0 && (
                <Badge size={1} variant="soft" color="red" iconStart={<WarningCircleIcon />}>
                  {t("grants.sync.failingBadge", { count: failingCount })}
                </Badge>
              )}
              {syncingCount > 0 && (
                <Badge size={1} variant="soft" color="sky" iconStart={<Spinner size={1} />}>
                  {t("grants.sync.syncingBadge", { count: syncingCount })}
                </Badge>
              )}
            </span>
          </span>
          <CaretDownIcon size={16} aria-hidden className={triggerCaret()} />
        </CollapsibleTrigger>
        <CollapsiblePanel>
          <div className={panel()}>
            {failingCount > 0 && (
              <Callout
                size={1}
                color="red"
                icon={<WarningCircleIcon weight="fill" />}
                role="alert"
              >
                {t("grants.sync.failureCallout", { count: failingCount })}
              </Callout>
            )}
            <List>
              {sources.map((source) => {
                const label = accessReviewSourceLabel({
                  name: source.name,
                  accountName: source.accountName,
                });
                const lastSync = source.lastSuccessfulSyncAt
                  ? t("grants.sync.lastSuccess", {
                      time: dateTimeFormat(i18n.language, source.lastSuccessfulSyncAt),
                    })
                  : t("grants.sync.never");
                const nextSync = source.nextSyncAt
                  ? t("grants.sync.next", {
                      time: dateTimeFormat(i18n.language, source.nextSyncAt),
                    })
                  : null;
                const statusMeta = source.latestSyncStatus != null
                  ? syncStatusMeta(source.latestSyncStatus, t)
                  : null;
                const isRowSyncing = syncingSourceIds.has(source.id);

                return (
                  <ListItem key={source.id}>
                    <div className={row()}>
                      <div className={rowMain()}>
                        <div className={rowHeader()}>
                          <Text size={2} weight="medium" highContrast>
                            {label}
                          </Text>
                          {statusMeta != null && (
                            <Badge
                              size={1}
                              variant="soft"
                              color={statusMeta.color}
                              iconStart={statusMeta.icon}
                            >
                              {statusMeta.label}
                            </Badge>
                          )}
                          {source.syncConsecutiveFailures > 0 && (
                            <Badge size={1} variant="soft" color="red">
                              {t("grants.sync.failures", {
                                count: source.syncConsecutiveFailures,
                              })}
                            </Badge>
                          )}
                        </div>
                        <div className={rowMeta()}>
                          <Text size={1} color="faint">
                            {lastSync}
                          </Text>
                          {nextSync != null && (
                            <Text size={1} color="faint">
                              {nextSync}
                            </Text>
                          )}
                        </div>
                      </div>
                      {source.canSync && (
                        <div className={rowAction()}>
                          <Button
                            size={1}
                            variant="soft"
                            color="neutral"
                            iconStart={<ArrowsClockwiseIcon />}
                            loading={isRowSyncing}
                            disabled={isRowSyncing}
                            onClick={() => {
                              setSyncingSourceIds((current) => {
                                const next = new Set(current);
                                next.add(source.id);
                                return next;
                              });
                              void syncAccessInventory({
                                variables: {
                                  input: { accessReviewSourceId: source.id },
                                },
                              }).then(() => {
                                toast.add({
                                  title: t("grants.sync.started"),
                                  type: "success",
                                });
                                onSynced?.();
                              }).catch(() => {
                                // The mutation hook already reports the failure.
                              }).finally(() => {
                                setSyncingSourceIds((current) => {
                                  if (!current.has(source.id)) {
                                    return current;
                                  }
                                  const next = new Set(current);
                                  next.delete(source.id);
                                  return next;
                                });
                              });
                            }}
                          >
                            {t("grants.sync.action")}
                          </Button>
                        </div>
                      )}
                    </div>
                  </ListItem>
                );
              })}
            </List>
            {hasMoreSources && onLoadMoreSources != null && (
              <div className={footer()}>
                <Button
                  size={1}
                  variant="soft"
                  color="neutral"
                  loading={loadingSources}
                  disabled={loadingSources}
                  onClick={onLoadMoreSources}
                >
                  {t("grants.actions.loadMoreSources")}
                </Button>
              </div>
            )}
          </div>
        </CollapsiblePanel>
      </Collapsible>
    </Card>
  );
}
