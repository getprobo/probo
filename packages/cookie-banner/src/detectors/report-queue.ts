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

import { NotFoundError } from "../errors";
import { fetchJSON } from "../http";
import type {
  CookieSource,
  DetectedCookieEntry,
  DetectedResourceEntry,
  DetectedStorageEntry,
  StorageSource,
} from "./types";

const DEBOUNCE_MS = 2_000;

// FTR: Must match `maxDetectedTrackersPerRequest` in
// pkg/server/api/cookiebanner/v1/handler.go. Bumping requires a
// coordinated server-side change; sending more in one request will be
// rejected with 400.
const MAX_ITEMS_PER_REQUEST = 100;

type QueuedItem =
  | { kind: "cookie"; entry: DetectedCookieEntry }
  | { kind: "storage"; entry: DetectedStorageEntry }
  | { kind: "resource"; entry: DetectedResourceEntry };

interface Batch {
  page_view?: boolean;
  consent_action?: string;
  cookies?: DetectedCookieEntry[];
  storage?: DetectedStorageEntry[];
  resources?: DetectedResourceEntry[];
}

function sourceRank(source: CookieSource | StorageSource): number {
  switch (source) {
    case "script":
      return 3;
    case "extension":
      return 2;
    case "http":
      return 1;
    default:
      return 0;
  }
}

function cookieScopeKey(entry: DetectedCookieEntry): string {
  if (entry.host_only === false && entry.cookie_domain != null) {
    return `c:${entry.name}@${entry.cookie_domain}`;
  }

  return `c:${entry.name}@`;
}

function cookieRicher(next: DetectedCookieEntry, prev: DetectedCookieEntry): boolean {
  if (sourceRank(next.source) > sourceRank(prev.source)) return true;
  if (next.host_only != null && prev.host_only == null) return true;
  if (next.initiator_url != null && prev.initiator_url == null) return true;
  if (next.max_age_seconds != null && prev.max_age_seconds == null) return true;
  return false;
}

function mergeCookie(prev: DetectedCookieEntry, next: DetectedCookieEntry): DetectedCookieEntry {
  const nextStronger = sourceRank(next.source) > sourceRank(prev.source);
  const merged: DetectedCookieEntry = {
    name: prev.name,
    max_age_seconds: nextStronger
      ? next.max_age_seconds
      : next.max_age_seconds ?? prev.max_age_seconds,
    source: nextStronger ? next.source : prev.source,
  };

  const initiator = next.initiator_url ?? prev.initiator_url;
  if (initiator != null) merged.initiator_url = initiator;

  const domain = next.cookie_domain ?? prev.cookie_domain;
  if (domain != null) merged.cookie_domain = domain;

  const hostOnly = next.host_only ?? prev.host_only;
  if (hostOnly != null) merged.host_only = hostOnly;

  return merged;
}

function storageRicher(next: DetectedStorageEntry, prev: DetectedStorageEntry): boolean {
  if (sourceRank(next.source) > sourceRank(prev.source)) return true;
  if (next.initiator_url != null && prev.initiator_url == null) return true;
  if (next.value_size != null && prev.value_size == null) return true;
  return false;
}

function mergeStorage(prev: DetectedStorageEntry, next: DetectedStorageEntry): DetectedStorageEntry {
  const merged: DetectedStorageEntry = {
    key: prev.key,
    storage_type: prev.storage_type,
    value_size: next.value_size ?? prev.value_size,
    source: sourceRank(next.source) > sourceRank(prev.source) ? next.source : prev.source,
  };

  const initiator = next.initiator_url ?? prev.initiator_url;
  if (initiator != null) merged.initiator_url = initiator;

  return merged;
}

// FTR: ReportQueue centralises debounce, batching, retry, dedup and the
// page-lifecycle drain for the three tracker detectors. Every reported
// item lives in a single `pending` Map keyed with a type-namespaced
// dedup key (`c:`, `s:`, `r:`) so that, e.g., a cookie literally named
// `s:local_storage:foo` cannot collide with a localStorage entry whose
// key is `foo`. Cookie keys include the Domain (`c:name@example.com`)
// or an empty scope (`c:name@`) for host-only/unknown, matching the
// server unique index. `accepted` holds the richest payload already
// taken for each key; a later observation replaces it only when it is
// stronger or more detailed. Resources stay first-write-wins.
export class ReportQueue {
  private readonly reportUrl: URL;
  private readonly pending: Map<string, QueuedItem> = new Map();
  private readonly accepted: Map<string, QueuedItem> = new Map();
  private readonly notFoundListeners: Set<() => void> = new Set();
  private timer: ReturnType<typeof setTimeout> | null = null;
  private flushing = false;
  private stopped = false;
  private pageHideHandler: (() => void) | null = null;
  private visibilityHandler: (() => void) | null = null;
  private readonly uncounted: Set<string> = new Set();
  private pageViewPending = false;
  private pageViewSent = false;
  private consentAction: string | null = null;
  private categoryGrant: (kind: "cookie" | "storage", name: string) => boolean = () => false;

  constructor(reportUrl: URL) {
    this.reportUrl = reportUrl;
    this.attachLifecycleListeners();
  }

  reportCookie(entry: DetectedCookieEntry): void {
    this.enqueue(cookieScopeKey(entry), { kind: "cookie", entry });
  }

  reportStorage(entry: DetectedStorageEntry): void {
    this.enqueue(`s:${entry.storage_type}:${entry.key}`, { kind: "storage", entry });
  }

  reportResource(entry: DetectedResourceEntry): void {
    this.enqueue(`r:${entry.resource_type}:${entry.url}`, { kind: "resource", entry });
  }

  reportPageView(): void {
    if (this.stopped || this.pageViewSent || this.pageViewPending) return;

    this.pageViewPending = true;
    this.scheduleFlush();
  }

  setConsentAction(action: string | null): void {
    this.consentAction = action;
  }

  setCategoryGrant(grant: (kind: "cookie" | "storage", name: string) => boolean): void {
    this.categoryGrant = grant;
  }

  onNotFound(cb: () => void): void {
    this.notFoundListeners.add(cb);
  }

  stop(): void {
    if (this.stopped) return;
    this.stopped = true;
    this.clearSchedule();

    if (this.pending.size > 0 || this.pageViewPending) {
      this.flushSync();
    }
  }

  // FTR: Drops queued tracker observations and sends the page view. A failed
  // config load must not inventory trackers, but the visit still counts.
  discardTrackers(): void {
    if (this.stopped) return;
    this.clearSchedule();
    this.pending.clear();
    if (!this.pageViewSent) {
      this.pageViewPending = true;
    }
    this.flushSync();
    this.stopped = true;
  }

  private clearSchedule(): void {
    if (this.timer) {
      clearTimeout(this.timer);
      this.timer = null;
    }

    this.detachLifecycleListeners();
  }

  private enqueue(key: string, item: QueuedItem): void {
    if (this.stopped) return;

    if (!this.accepted.has(key) && item.kind !== "resource") {
      this.uncounted.add(key);
    }

    if (item.kind === "resource") {
      if (this.accepted.has(key)) return;
      this.accepted.set(key, item);
      this.pending.set(key, item);
      this.scheduleFlush();
      return;
    }

    const previous = this.accepted.get(key);
    const next = previous == null ? item : this.mergeItem(previous, item);
    if (previous != null && !this.itemRicher(next, previous)) return;

    this.accepted.set(key, next);
    this.pending.set(key, next);
    this.scheduleFlush();
  }

  private mergeItem(previous: QueuedItem, incoming: QueuedItem): QueuedItem {
    if (previous.kind === "cookie" && incoming.kind === "cookie") {
      return { kind: "cookie", entry: mergeCookie(previous.entry, incoming.entry) };
    }
    if (previous.kind === "storage" && incoming.kind === "storage") {
      return { kind: "storage", entry: mergeStorage(previous.entry, incoming.entry) };
    }
    return incoming;
  }

  private itemRicher(next: QueuedItem, previous: QueuedItem): boolean {
    if (next.kind === "cookie" && previous.kind === "cookie") {
      return cookieRicher(next.entry, previous.entry);
    }
    if (next.kind === "storage" && previous.kind === "storage") {
      return storageRicher(next.entry, previous.entry);
    }
    return false;
  }

  private scheduleFlush(): void {
    if (this.timer || this.flushing || this.stopped) return;

    this.timer = setTimeout(() => {
      this.timer = null;
      this.flush();
    }, DEBOUNCE_MS);
  }

  // FTR: flush sends one batch from `pending` and only removes entries on
  // success. Transient failures leave entries in `pending` so they are
  // retried on the next flush. `flushing` guards against re-sending an
  // in-flight batch when new entries arrive mid-request.
  private flush(): void {
    if (this.flushing || this.stopped) return;
    if (this.pending.size === 0 && !this.pageViewPending) return;

    const { sent, body, pageView, counted } = this.takeBatch();

    this.flushing = true;
    void fetchJSON(this.reportUrl, {
      method: "POST",
      body,
    })
      .then(() => {
        this.releaseSent(sent);
        this.commitDiscovery(pageView, counted);
      })
      .catch((err) => {
        if (err instanceof NotFoundError) {
          this.pending.clear();
          this.pageViewPending = false;
          this.notifyNotFound();
        }
      })
      .finally(() => {
        this.flushing = false;
        if (!this.stopped && (this.pending.size > 0 || this.pageViewPending)) {
          this.scheduleFlush();
        }
      });
  }

  // FTR: takeBatch pulls up to MAX_ITEMS_PER_REQUEST items in insertion
  // order (Map preserves it) and partitions them into the three arrays
  // the server expects. Insertion-order is naturally fair: items are
  // sent in the order the detectors observed them.
  private takeBatch(): {
    sent: Map<string, QueuedItem>;
    body: Batch;
    pageView: boolean;
    counted: string[];
  } {
    const sent: Map<string, QueuedItem> = new Map();
    const counted: string[] = [];
    const cookies: DetectedCookieEntry[] = [];
    const storage: DetectedStorageEntry[] = [];
    const resources: DetectedResourceEntry[] = [];

    for (const [key, item] of this.pending) {
      sent.set(key, item);
      const hit = this.uncounted.has(key);
      if (hit) counted.push(key);

      switch (item.kind) {
        case "cookie":
          cookies.push(hit
            ? {
                ...item.entry,
                discovery_hit: true,
                category_granted: this.categoryGrant("cookie", item.entry.name),
              }
            : item.entry);
          break;
        case "storage":
          storage.push(hit
            ? {
                ...item.entry,
                discovery_hit: true,
                category_granted: this.categoryGrant("storage", item.entry.key),
              }
            : item.entry);
          break;
        case "resource":
          resources.push(item.entry);
          break;
      }
      if (sent.size >= MAX_ITEMS_PER_REQUEST) break;
    }

    const pageView = this.pageViewPending;
    const body: Batch = {};
    if (pageView) body.page_view = true;
    if (this.consentAction) body.consent_action = this.consentAction;
    if (cookies.length > 0) body.cookies = cookies;
    if (storage.length > 0) body.storage = storage;
    if (resources.length > 0) body.resources = resources;

    return { sent, body, pageView, counted };
  }

  private commitDiscovery(pageView: boolean, counted: string[]): void {
    if (pageView) {
      this.pageViewPending = false;
      this.pageViewSent = true;
    }

    for (const key of counted) {
      this.uncounted.delete(key);
    }
  }

  // FTR: releaseSent drops a pending key only when the queued value is still
  // the snapshot that was sent. A richer replacement that arrived
  // mid-request stays queued for the next flush.
  private releaseSent(sent: Map<string, QueuedItem>): void {
    for (const [key, item] of sent) {
      if (this.pending.get(key) === item) {
        this.pending.delete(key);
      }
    }
  }

  private notifyNotFound(): void {
    for (const cb of this.notFoundListeners) {
      try {
        cb();
      } catch {
        // FTR: Listeners must not throw across the queue; swallow so other
        // detectors still get notified.
      }
    }
  }

  // FTR: attachLifecycleListeners wires the queue to `pagehide` and
  // `visibilitychange:hidden` so a tab close, navigation, or
  // mobile-Safari background drains the queue synchronously instead of
  // losing the last 0--DEBOUNCE_MS window of detections. Both events
  // are listened to because:
  //   - `pagehide` is the canonical "page is going away" signal but
  //     does not always fire when an iOS tab is backgrounded;
  //   - `visibilitychange` to `hidden` covers the iOS background case
  //     and most mobile browsers.
  // `flushSync` is idempotent (no-op when pending is empty), so firing
  // twice is harmless.
  //
  // We deliberately avoid `unload`: it disables bfcache and is
  // unreliable on mobile Safari.
  private attachLifecycleListeners(): void {
    if (typeof window === "undefined") return;

    this.pageHideHandler = () => this.flushSync();
    window.addEventListener("pagehide", this.pageHideHandler, { capture: true });

    if (typeof document !== "undefined") {
      this.visibilityHandler = () => {
        if (document.visibilityState === "hidden") this.flushSync();
      };
      document.addEventListener("visibilitychange", this.visibilityHandler);
    }
  }

  private detachLifecycleListeners(): void {
    if (this.pageHideHandler && typeof window !== "undefined") {
      window.removeEventListener("pagehide", this.pageHideHandler, { capture: true });
      this.pageHideHandler = null;
    }
    if (this.visibilityHandler && typeof document !== "undefined") {
      document.removeEventListener("visibilitychange", this.visibilityHandler);
      this.visibilityHandler = null;
    }
  }

  // FTR: flushSync drains up to MAX_ITEMS_PER_REQUEST items via a transport
  // that survives the document unloading. `navigator.sendBeacon` is
  // tried first; if it is unavailable or refuses the payload (queue
  // full / size cap exceeded), we fall back to `fetch` with
  // `keepalive: true`. Both transports cap the total in-flight body
  // size at ~64 KB across all requests, so we send at most one batch
  // and accept losing the tail on pages with > 100 pending items at
  // unload time -- still strictly better than the previous behaviour,
  // which lost the entire last debounce window.
  //
  // sendBeacon is always attempted even when an async `flush()` is
  // in-flight (`this.flushing === true`). The server handles
  // duplicates idempotently. The keepalive-fetch fallback is only
  // used when the async flush mutex is free to avoid concurrent
  // fetch lifecycles conflicting over the `flushing` flag.
  //
  // Items are only removed from `pending` once the transport
  // confirms delivery: sendBeacon synchronously returns true when
  // the browser has accepted ownership of the request, and the
  // keepalive fetch removes items in its `.then` on an `ok`
  // response. On async fetch failure we leave the entries queued so
  // they can be retried by the next flush -- this matters when
  // `visibilitychange:hidden` fires but the page is restored from
  // bfcache rather than truly unloading.
  private flushSync(): void {
    if (this.pending.size === 0 && !this.pageViewPending) return;

    const { sent, body, pageView, counted } = this.takeBatch();
    const payload = JSON.stringify(body);

    if (typeof navigator !== "undefined" && typeof navigator.sendBeacon === "function") {
      const blob = new Blob([payload], {
        type: "text/plain;charset=UTF-8", // FTR: CORS-safelisted content type, so the request is not preflighted.
      });
      let queued = false;
      try {
        queued = navigator.sendBeacon(this.reportUrl.toString(), blob);
      } catch {
        queued = false;
      }
      if (queued) {
        this.releaseSent(sent);
        this.commitDiscovery(pageView, counted);
        return;
      }
    }

    // FTR: Fall back to keepalive fetch only when no async flush owns the
    // mutex — sendBeacon above is the primary unload-safe path.
    if (this.flushing) return;

    if (typeof fetch === "function") {
      this.flushing = true;
      try {
        void fetch(this.reportUrl.toString(), {
          method: "POST",
          mode: "cors",
          credentials: "omit",
          keepalive: true,
          headers: {
            "Content-Type": "application/json",
            Accept: "application/json",
            "X-SDK-Version": __SDK_VERSION__,
          },
          body: payload,
        })
          .then((res) => {
            if (res.ok) {
              this.releaseSent(sent);
              this.commitDiscovery(pageView, counted);
            }
          })
          .catch(() => {
            // FTR: Leave entries in `pending`; if the page is restored
            // from bfcache the next flush retries them, and on a
            // true unload the queue itself is discarded with the
            // page.
          })
          .finally(() => {
            this.flushing = false;
            if (!this.stopped && (this.pending.size > 0 || this.pageViewPending)) {
              this.scheduleFlush();
            }
          });
      } catch {
        this.flushing = false;
      }
    }
  }
}
