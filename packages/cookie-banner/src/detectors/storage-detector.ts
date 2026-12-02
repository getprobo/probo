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

import type { Detector } from "./detector";
import { isExtensionContext } from "./extension-context";
import { getInitiatorURL } from "./initiator";
import type { ReportQueue } from "./report-queue";
import type { DetectedStorageEntry, StorageSource } from "./types";

const OWN_KEY_PREFIX = "probo_consent:";

// FTR: Web IDL DOMString: Symbol throws; everything else is ToString.
function toStorageDOMString(value: unknown): string {
  if (typeof value === "symbol") {
    throw new TypeError("Cannot convert a Symbol value to a string");
  }

  return String(value);
}

interface StorageWindowHook {
  name: "localStorage" | "sessionStorage";
  hadOwn: boolean;
  ownDescriptor: PropertyDescriptor | undefined;
}

export class StorageDetector implements Detector {
  private readonly queue: ReportQueue;
  private readonly apiOrigin: string;
  private originalSetItem: typeof Storage.prototype.setItem | null = null;
  private originalIDBOpen: typeof IDBFactory.prototype.open | null = null;
  private originalCachesOpen: typeof CacheStorage.prototype.open | null = null;
  private rawLocalStorage: Storage | null = null;
  private rawSessionStorage: Storage | null = null;
  private storageWindowHooks: StorageWindowHook[] = [];

  constructor(queue: ReportQueue, apiOrigin: string) {
    this.queue = queue;
    this.apiOrigin = apiOrigin;
  }

  start(): void {
    this.queue.onNotFound(() => this.stop());

    this.wrapStorage();
    this.wrapIndexedDB();
    this.wrapCacheStorage();

    if (isExtensionContext()) return;

    this.scanExisting();
    this.scanCacheStorage();
  }

  stop(): void {
    if (this.originalSetItem) {
      Storage.prototype.setItem = this.originalSetItem;
      this.originalSetItem = null;
    }
    if (this.originalIDBOpen) {
      IDBFactory.prototype.open = this.originalIDBOpen;
      this.originalIDBOpen = null;
    }
    if (this.originalCachesOpen && typeof caches !== "undefined") {
      caches.open = this.originalCachesOpen;
      this.originalCachesOpen = null;
    }

    for (const hook of this.storageWindowHooks) {
      try {
        if (hook.hadOwn && hook.ownDescriptor) {
          Object.defineProperty(window, hook.name, hook.ownDescriptor);
        } else {
          Reflect.deleteProperty(window, hook.name);
        }
      } catch {
        // FTR: The accessor may be non-configurable on this window.
      }
    }
    this.storageWindowHooks = [];
    this.rawLocalStorage = null;
    this.rawSessionStorage = null;
  }

  private wrapStorage(): void {
    if (typeof Storage === "undefined") return;

    this.rawLocalStorage = typeof localStorage === "undefined" ? null : localStorage;
    this.rawSessionStorage = typeof sessionStorage === "undefined" ? null : sessionStorage;

    const originalSetItem = Storage.prototype.setItem;
    const originalGetItem = Storage.prototype.getItem;
    this.originalSetItem = originalSetItem;

    const self = this;

    Storage.prototype.setItem = function (key: string, value: string) {
      // FTR: Convert the key once. A second ToString in getItem would
      // miss (or throw) when toString / toPrimitive is stateful.
      const storedKey = toStorageDOMString(key);
      originalSetItem.call(this, storedKey, value);

      // FTR: Native setItem converts the value to DOMString (and throws
      // on Symbol). Report the stored string so value_size is not
      // NaN / a throw for null, numbers, and other non-strings.
      const stored = originalGetItem.call(this, storedKey);
      if (stored == null) return;

      const storageType: "local_storage" | "session_storage" =
        self.isLocalStorage(this) ? "local_storage" : "session_storage";

      self.onStorageWrite(storedKey, stored, storageType);
    };

    // FTR: Named writes (`localStorage.foo = "bar"`) go through the Storage
    // IDL setter, not Storage.prototype.setItem — the same class of
    // miss as the instance document.cookie hook. Expose a proxy so
    // those assignments still hit the wrapped setItem.
    this.installStorageProxy("localStorage");
    this.installStorageProxy("sessionStorage");
  }

  private isLocalStorage(storage: Storage): boolean {
    return storage === this.rawLocalStorage || storage === localStorage;
  }

  private installStorageProxy(name: "localStorage" | "sessionStorage"): void {
    if (typeof window === "undefined") return;

    const raw = window[name];
    if (!raw) return;

    const hadOwn = Object.prototype.hasOwnProperty.call(window, name);
    const ownDescriptor = hadOwn ? Object.getOwnPropertyDescriptor(window, name) : undefined;

    const proxy = new Proxy(raw, {
      set(target, prop, value) {
        if (typeof prop !== "string") {
          return Reflect.set(target, prop, value);
        }

        target.setItem(prop, value);
        return true;
      },
      get(target, prop) {
        const value = Reflect.get(target, prop, target);
        if (typeof value === "function") {
          return value.bind(target);
        }

        return value;
      },
    });

    try {
      Object.defineProperty(window, name, {
        configurable: true,
        enumerable: true,
        get() {
          return proxy;
        },
      });
      this.storageWindowHooks.push({ name, hadOwn, ownDescriptor });
    } catch {
      // FTR: window.localStorage is not configurable in some embeddings.
    }
  }

  private wrapIndexedDB(): void {
    if (typeof indexedDB === "undefined") return;

    const originalOpen = IDBFactory.prototype.open;
    this.originalIDBOpen = originalOpen;

    const self = this;

    IDBFactory.prototype.open = function (name: string, version?: number) {
      const request = originalOpen.call(this, name, version);
      self.onIndexedDBOpen(name);
      return request;
    };
  }

  private wrapCacheStorage(): void {
    if (typeof caches === "undefined") return;

    const originalOpen = caches.open.bind(caches);
    this.originalCachesOpen = originalOpen;

    const self = this;

    caches.open = function (name: string): Promise<Cache> {
      const { fromExtension } = getInitiatorURL(self.apiOrigin);
      self.onCacheStorageOpen(name, fromExtension ? "extension" : "script");
      return originalOpen(name);
    };
  }

  private onStorageWrite(
    key: string,
    value: string,
    storageType: "local_storage" | "session_storage",
  ): void {
    if (key.startsWith(OWN_KEY_PREFIX)) return;

    const { url: initiatorUrl, fromExtension } = getInitiatorURL(this.apiOrigin);

    const entry: DetectedStorageEntry = {
      key,
      storage_type: storageType,
      value_size: value.length * 2,
      source: fromExtension ? "extension" : "script",
    };
    if (initiatorUrl) entry.initiator_url = initiatorUrl;
    this.queue.reportStorage(entry);
  }

  private onIndexedDBOpen(name: string): void {
    const { fromExtension } = getInitiatorURL(this.apiOrigin);

    this.queue.reportStorage({
      key: name,
      storage_type: "indexed_db",
      value_size: null,
      source: fromExtension ? "extension" : "script",
    });
  }

  private onCacheStorageOpen(name: string, source: StorageSource): void {
    this.queue.reportStorage({
      key: name,
      storage_type: "cache_storage",
      value_size: null,
      source,
    });
  }

  // FTR: scanCacheStorage enumerates pre-existing cache buckets created
  // before the SDK loaded. Service workers commonly create their
  // caches eagerly on `install`, so without this scan we would miss
  // any cache bucket whose creation predates the banner script.
  private scanCacheStorage(): void {
    if (typeof caches === "undefined") return;
    caches
      .keys()
      .then((names) => {
        for (const name of names) {
          this.onCacheStorageOpen(name, "pre-existing");
        }
      })
      .catch(() => {
        // FTR: Insecure context or storage partition errors -- ignore.
      });
  }

  private scanExisting(): void {
    this.scanStorage(localStorage, "local_storage");
    this.scanStorage(sessionStorage, "session_storage");
  }

  private scanStorage(
    storage: Storage,
    storageType: "local_storage" | "session_storage",
  ): void {
    for (let i = 0; i < storage.length; i++) {
      const key = storage.key(i);
      if (!key || key.startsWith(OWN_KEY_PREFIX)) continue;

      const value = storage.getItem(key);
      this.queue.reportStorage({
        key,
        storage_type: storageType,
        value_size: value ? value.length * 2 : null,
        source: "pre-existing",
      });
    }
  }
}
