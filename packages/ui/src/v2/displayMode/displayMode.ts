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

export type DisplayMode = "light" | "dark";

type Listener = () => void;

// Override of the OS preference. Null means follow the OS preference. Kept
// for the tab only, unless initDisplayMode was given a storageKey.
let override: DisplayMode | null = null;
let storageKey: string | null = null;
const listeners = new Set<Listener>();
let initialized = false;

function isDisplayMode(value: unknown): value is DisplayMode {
  return value === "light" || value === "dark";
}

// Reading window.localStorage throws when the browser blocks storage.
function getLocalStorage(): Storage | null {
  try {
    return window.localStorage;
  } catch {
    return null;
  }
}

function readStoredDisplayMode(key: string): DisplayMode | null {
  try {
    const value = getLocalStorage()?.getItem(key) ?? null;
    return isDisplayMode(value) ? value : null;
  } catch {
    return null;
  }
}

function writeStoredDisplayMode(key: string, mode: DisplayMode): void {
  try {
    getLocalStorage()?.setItem(key, mode);
  } catch {
    // Storage may be unavailable (private mode, quota); keep the tab override.
  }
}

function getSystemDisplayMode(): DisplayMode {
  if (typeof window === "undefined" || !window.matchMedia) {
    return "light";
  }
  return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

export function getDisplayMode(): DisplayMode {
  return override ?? getSystemDisplayMode();
}

function applyDisplayMode(mode: DisplayMode): void {
  if (typeof document === "undefined") {
    return;
  }
  document.documentElement.classList.toggle("dark", mode === "dark");
}

function notify(): void {
  for (const listener of listeners) {
    listener();
  }
}

export function setDisplayMode(mode: DisplayMode): void {
  override = mode;
  if (storageKey != null) {
    writeStoredDisplayMode(storageKey, mode);
  }
  applyDisplayMode(mode);
  notify();
}

export function toggleDisplayMode(): void {
  setDisplayMode(getDisplayMode() === "dark" ? "light" : "dark");
}

export function subscribeDisplayMode(listener: Listener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export type InitDisplayModeOptions = {
  // localStorage key to remember the chosen mode across reloads. Without it
  // the override lasts for the tab only.
  storageKey?: string;
};

export function initDisplayMode(options: InitDisplayModeOptions = {}): void {
  if (typeof window === "undefined" || !window.matchMedia) {
    return;
  }

  if (options.storageKey != null) {
    storageKey = options.storageKey;
    override = readStoredDisplayMode(storageKey) ?? override;
  }

  applyDisplayMode(getDisplayMode());

  if (initialized) {
    return;
  }
  initialized = true;

  const mediaQuery = window.matchMedia("(prefers-color-scheme: dark)");
  window.addEventListener("storage", (event) => {
    if (storageKey == null) {
      return;
    }
    const localStorage = getLocalStorage();
    // A null key means the whole storage area was cleared.
    if (
      localStorage == null
      || event.storageArea !== localStorage
      || (event.key !== null && event.key !== storageKey)
    ) {
      return;
    }
    override = isDisplayMode(event.newValue) ? event.newValue : null;
    applyDisplayMode(getDisplayMode());
    notify();
  });

  mediaQuery.addEventListener("change", () => {
    if (override != null) {
      return;
    }
    applyDisplayMode(getDisplayMode());
    notify();
  });
}
