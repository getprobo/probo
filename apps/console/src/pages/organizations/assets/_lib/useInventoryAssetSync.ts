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

import { useCallback, useEffect, useRef, useState } from "react";
import { useRelayEnvironment } from "react-relay";
import { fetchQuery, graphql } from "relay-runtime";

import type { useInventoryAssetSyncQuery } from "#/__generated__/core/useInventoryAssetSyncQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import {
  type InventoryAssetSyncSnapshot,
  noteSyncPoll,
  queueSyncWatch,
  watchFromInitial,
} from "./inventoryAssetSyncWatch";

export type { InventoryAssetSyncSnapshot } from "./inventoryAssetSyncWatch";

const pollMs = 3000;
const watchLimitMs = 10 * 60 * 1000;
const maxFailedPolls = 5;

export type InventoryAssetSyncWatchEnd = "failed" | "timedOut";

const inventoryAssetSyncQuery = graphql`
  query useInventoryAssetSyncQuery($organizationId: ID!) {
    node(id: $organizationId) {
      __typename
      ... on Organization {
        inventoryAssetSyncStatus {
          status
          at
        }
      }
    }
  }
`;

// useInventoryAssetSync shows the register's last sync, including a
// finished one that was already over when the page opened. No sync at
// all stays empty. Settling refreshes the rows once.
export function useInventoryAssetSync(
  initial: InventoryAssetSyncSnapshot | null | undefined,
  onSettled: () => void,
  onWatchEnded: (reason: InventoryAssetSyncWatchEnd) => void,
) {
  const environment = useRelayEnvironment();
  const organizationId = useOrganizationId();
  const [started] = useState(() => watchFromInitial(initial));
  const watchRef = useRef(started);
  const [visible, setVisible] = useState(started.visible);
  const [watching, setWatching] = useState(started.sawOpen);
  const onSettledRef = useRef(onSettled);
  const onWatchEndedRef = useRef(onWatchEnded);
  const [watchGeneration, setWatchGeneration] = useState(0);

  useEffect(() => {
    onSettledRef.current = onSettled;
    onWatchEndedRef.current = onWatchEnded;
  });

  const note = useCallback((next: InventoryAssetSyncSnapshot | null) => {
    const step = noteSyncPoll(watchRef.current, next);
    watchRef.current = step.watch;
    setVisible((current) => {
      const shown = step.watch.visible;
      if (current?.status === shown?.status && (current?.at ?? null) === (shown?.at ?? null)) {
        return current;
      }

      return shown;
    });
    if (step.refreshList) {
      onSettledRef.current();
    }

    return step.stop;
  }, []);

  useEffect(() => {
    if (!watching) {
      return;
    }

    let cancelled = false;
    let stopped = false;
    let inFlight = false;
    let failures = 0;
    const startedAt = Date.now();

    const stop = (reason: InventoryAssetSyncWatchEnd) => {
      if (cancelled || stopped) {
        return;
      }
      stopped = true;
      setWatching(false);
      onWatchEndedRef.current(reason);
    };

    const tick = () => {
      if (cancelled || stopped) {
        return;
      }
      if (Date.now() - startedAt >= watchLimitMs) {
        stop("timedOut");
        return;
      }
      if (inFlight) {
        return;
      }

      inFlight = true;
      fetchQuery<useInventoryAssetSyncQuery>(
        environment,
        inventoryAssetSyncQuery,
        { organizationId },
        { fetchPolicy: "network-only" },
      ).toPromise().then((data) => {
        if (cancelled || stopped) {
          return;
        }

        failures = 0;
        const node = data?.node;
        const next = node != null && node.__typename === "Organization"
          ? snapshot(node.inventoryAssetSyncStatus)
          : null;
        if (note(next)) {
          setWatching(false);
        }
      }).catch(() => {
        if (cancelled || stopped) {
          return;
        }
        failures += 1;
        if (failures >= maxFailedPolls) {
          stop("failed");
        }
      }).finally(() => {
        inFlight = false;
      });
    };

    tick();
    const timer = window.setInterval(tick, pollMs);

    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [environment, note, organizationId, watchGeneration, watching]);

  const queue = useCallback(() => {
    const next = queueSyncWatch(watchRef.current);
    watchRef.current = next;
    setVisible(next.visible);
    setWatching(true);
    setWatchGeneration(generation => generation + 1);
  }, []);

  return {
    status: visible?.status ?? null,
    at: visible?.at ?? null,
    queue,
  };
}

function snapshot(
  sync: { readonly status: InventoryAssetSyncSnapshot["status"]; readonly at: string } | null | undefined,
): InventoryAssetSyncSnapshot | null {
  if (sync == null) {
    return null;
  }

  return { status: sync.status, at: sync.at };
}
