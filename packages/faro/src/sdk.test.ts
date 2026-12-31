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

import type { DataRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";

import { scrubTransportItem } from "./scrub";
import { initFaro } from "./sdk";

const { initializeFaro } = vi.hoisted(() => ({ initializeFaro: vi.fn() }));

vi.mock("@grafana/faro-web-sdk", () => ({
  getWebInstrumentations: () => [],
  initializeFaro,
}));
vi.mock("@grafana/faro-web-tracing", () => ({
  TracingInstrumentation: class {},
}));
vi.mock("@grafana/faro-react", () => ({
  createReactRouterV7DataOptions: vi.fn(),
  ReactIntegration: class {},
  withFaroRouterInstrumentation: vi.fn(),
}));

describe("initFaro", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("scrubs URLs from every item before it is sent", () => {
    vi.stubGlobal("window", { location: { origin: "https://probo.example" } });

    initFaro({
      appName: "console",
      collectorURL: "https://collector.example/collect",
      apiKey: "secret",
      router: { routes: [] } as unknown as DataRouter,
    });

    expect(initializeFaro).toHaveBeenCalledWith(
      expect.objectContaining({ beforeSend: scrubTransportItem }),
    );
  });
});
