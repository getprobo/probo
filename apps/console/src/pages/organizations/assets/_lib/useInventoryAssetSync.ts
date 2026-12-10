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

import type { AssetSyncStatus } from "#/__generated__/core/InventoryAssetsPageQuery.graphql";
import type { useInventoryAssetSyncQuery } from "#/__generated__/core/useInventoryAssetSyncQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

const pollMs = 3000;
const watchLimitMs = 10 * 60 * 1000;
const maxFailedPolls = 5;

export type InventoryAssetSyncWatchEnd = "failed" | "timedOut";

const inventoryAssetSyncQuery = graphql`
  query useInventoryAssetSyncQuery($organizationId: ID!) {
    node(id: $organizationId) {
      __typename
      ... on Organization {
        inventoryAssetSyncStatus
      }
    }
  }
`;

// useInventoryAssetSync keeps queued, running, and the settled result on
// the register. A finished sync that was already over when the page opened
// stays quiet. Settling refreshes the rows once.
export function useInventoryAssetSync(
  initial: AssetSyncStatus | null | undefined,
  onSettled: () => void,
  onWatchEnded: (reason: InventoryAssetSyncWatchEnd) => void,
) {
  const environment = useRelayEnvironment();
  const organizationId = useOrganizationId();
  const [visible, setVisible] = useState<AssetSyncStatus | null>(isOpen(initial) ? initial : null);
  const [watching, setWatching] = useState(isOpen(initial));
  const sawOpen = useRef(isOpen(initial));
  const awaitingOpen = useRef(false);
  const settledPolls = useRef(0);
  const settled = useRef(false);
  const onSettledRef = useRef(onSettled);
  const onWatchEndedRef = useRef(onWatchEnded);
  const [watchGeneration, setWatchGeneration] = useState(0);

  useEffect(() => {
    onSettledRef.current = onSettled;
    onWatchEndedRef.current = onWatchEnded;
  });

  const note = useCallback((next: AssetSyncStatus | null) => {
    if (isOpen(next)) {
      awaitingOpen.current = false;
      settledPolls.current = 0;
      sawOpen.current = true;
      settled.current = false;
      setVisible(next);
      return;
    }

    // The row we just queued can still read as the previous finished sync
    // for one poll. A second settled read means this run already ended.
    if (awaitingOpen.current) {
      settledPolls.current += 1;
      if (settledPolls.current < 2) {
        return;
      }
      awaitingOpen.current = false;
    }

    if (sawOpen.current && isSettled(next) && !settled.current) {
      settled.current = true;
      setVisible(next);
      onSettledRef.current();
    }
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
      setVisible(null);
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
          ? node.inventoryAssetSyncStatus ?? null
          : null;
        note(next);
        if (!awaitingOpen.current && sawOpen.current && isSettled(next)) {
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
    awaitingOpen.current = true;
    settledPolls.current = 0;
    sawOpen.current = true;
    settled.current = false;
    setVisible("QUEUED");
    setWatching(true);
    setWatchGeneration(generation => generation + 1);
  }, []);

  return { status: visible, queue };
}

function isOpen(status: AssetSyncStatus | null | undefined): status is "QUEUED" | "RUNNING" {
  return status === "QUEUED" || status === "RUNNING";
}

function isSettled(status: AssetSyncStatus | null | undefined): status is "SUCCEEDED" | "FAILED" {
  return status === "SUCCEEDED" || status === "FAILED";
}
