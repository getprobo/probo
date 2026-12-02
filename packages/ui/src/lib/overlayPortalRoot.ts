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

import { createContext } from "react";

// FTR: Dialog popups provide a host here so floating menus can leave the
// transformed, overflow-clipped popup without becoming inert outside the modal.
export const OverlayPortalRootContext = createContext<HTMLElement | null>(null);

// FTR: Base UI waits while container is null. undefined portals to document.body,
// which menus need when no dialog host is mounted yet.
export function overlayPortalContainer<Container>(
  container: Container | null | undefined,
  overlayRoot: HTMLElement | null,
): Container | HTMLElement | undefined {
  if (container != null) {
    return container;
  }

  if (overlayRoot) {
    return overlayRoot;
  }

  return undefined;
}
