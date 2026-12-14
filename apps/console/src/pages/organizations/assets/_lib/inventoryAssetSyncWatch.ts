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

import type { AssetSyncStatus } from "#/__generated__/core/InventoryAssetsPageQuery.graphql";

export type InventoryAssetSyncSnapshot = {
  status: AssetSyncStatus;
  at: string | null;
};

// The worker claims a queued row on its own loop, which is slower than
// the page poll. A finished status with the previous run's time is that
// earlier run, not this one. Running stays until a later poll says the
// status changed.
export type SyncWatch = {
  visible: InventoryAssetSyncSnapshot | null;
  awaitingOpen: boolean;
  sawOpen: boolean;
  settled: boolean;
  baselineAt: string | null;
};

export type SyncWatchStep = {
  watch: SyncWatch;
  refreshList: boolean;
  stop: boolean;
};

export function watchFromInitial(
  initial: InventoryAssetSyncSnapshot | null | undefined,
): SyncWatch {
  const visible = initial ?? null;

  return {
    visible,
    awaitingOpen: false,
    sawOpen: isOpen(visible?.status),
    settled: false,
    baselineAt: isSettled(visible?.status) ? visible.at : null,
  };
}

export function queueSyncWatch(watch: SyncWatch): SyncWatch {
  const baselineAt = isSettled(watch.visible?.status) && hasAt(watch.visible?.at)
    ? watch.visible.at
    : watch.baselineAt;

  return {
    visible: { status: "QUEUED", at: null },
    awaitingOpen: true,
    sawOpen: false,
    settled: false,
    baselineAt,
  };
}

export function noteSyncPoll(
  watch: SyncWatch,
  next: InventoryAssetSyncSnapshot | null,
): SyncWatchStep {
  if (isOpen(next?.status)) {
    return {
      watch: {
        visible: next,
        awaitingOpen: false,
        sawOpen: true,
        settled: false,
        baselineAt: watch.baselineAt,
      },
      refreshList: false,
      stop: false,
    };
  }

  if (isPreviousRun(watch, next)) {
    return { watch, refreshList: false, stop: false };
  }

  if (
    isSettled(next?.status)
    && !watch.settled
    && (watch.sawOpen || watch.awaitingOpen)
  ) {
    return {
      watch: {
        visible: next,
        awaitingOpen: false,
        sawOpen: watch.sawOpen,
        settled: true,
        baselineAt: next.at,
      },
      refreshList: true,
      stop: true,
    };
  }

  return { watch, refreshList: false, stop: false };
}

function isPreviousRun(
  watch: SyncWatch,
  next: InventoryAssetSyncSnapshot | null,
): boolean {
  return isSettled(next?.status) && watch.baselineAt != null && next.at === watch.baselineAt;
}

function hasAt(at: string | null | undefined): at is string {
  return at != null && at !== "";
}

function isOpen(status: AssetSyncStatus | null | undefined): status is "QUEUED" | "RUNNING" {
  return status === "QUEUED" || status === "RUNNING";
}

function isSettled(status: AssetSyncStatus | null | undefined): status is "SUCCEEDED" | "FAILED" {
  return status === "SUCCEEDED" || status === "FAILED";
}
