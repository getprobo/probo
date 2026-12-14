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

import { describe, expect, it } from "vitest";

import {
  noteSyncPoll,
  queueSyncWatch,
  watchFromInitial,
} from "./inventoryAssetSyncWatch";

const previous = { status: "SUCCEEDED" as const, at: "2026-12-11T16:00:00Z" };
const running = { status: "RUNNING" as const, at: "2026-12-11T17:00:00Z" };
const finished = { status: "SUCCEEDED" as const, at: "2026-12-11T17:08:00Z" };

describe("inventory asset sync watch", () => {
  it("keeps the queued tag while polls still see the previous success", () => {
    let watch = queueSyncWatch(watchFromInitial(previous));

    const first = noteSyncPoll(watch, previous);
    watch = first.watch;
    const second = noteSyncPoll(watch, previous);

    expect(first.stop).toBe(false);
    expect(first.refreshList).toBe(false);
    expect(second.stop).toBe(false);
    expect(second.watch.visible).toEqual({ status: "QUEUED", at: null });
  });

  it("shows Running and keeps it until the status changes", () => {
    let watch = queueSyncWatch(watchFromInitial(previous));
    watch = noteSyncPoll(watch, previous).watch;

    const started = noteSyncPoll(watch, running);
    watch = started.watch;
    const stale = noteSyncPoll(watch, previous);
    const done = noteSyncPoll(stale.watch, finished);

    expect(started.stop).toBe(false);
    expect(started.watch.visible).toEqual(running);
    expect(stale.stop).toBe(false);
    expect(stale.watch.visible).toEqual(running);
    expect(done.stop).toBe(true);
    expect(done.refreshList).toBe(true);
    expect(done.watch.visible).toEqual(finished);
  });

  it("keeps a running sync that was already going when the page opened", () => {
    const watch = watchFromInitial(running);
    const again = noteSyncPoll(watch, running);
    const done = noteSyncPoll(again.watch, finished);

    expect(watch.sawOpen).toBe(true);
    expect(again.stop).toBe(false);
    expect(again.watch.visible).toEqual(running);
    expect(done.watch.visible).toEqual(finished);
  });
});
