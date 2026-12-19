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

export const TOP_BAR_NAV_ITEMS = [
  { to: "/documents", labelKey: "topBar.nav.documents" },
  { to: "/controls", labelKey: "topBar.nav.controls" },
  { to: "/subprocessors", labelKey: "topBar.nav.subprocessors" },
  { to: "/updates", labelKey: "topBar.nav.updates" },
  { to: "/requests", labelKey: "topBar.nav.requests" },
] as const;

export function getVisibleTopBarNavItems(options: {
  rightsRequests: boolean;
  controls: boolean;
  controlsCount: number;
}) {
  return TOP_BAR_NAV_ITEMS.filter((item) => {
    if (item.to === "/requests") {
      return options.rightsRequests;
    }
    if (item.to === "/controls") {
      return options.controls && options.controlsCount > 0;
    }
    return true;
  });
}
