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

import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";

import { computeVisibleCount } from "./computeVisibleCount";

export function useTagListFit(signature: string) {
  const rootRef = useRef<HTMLDivElement>(null);
  const measureRef = useRef<HTMLDivElement>(null);
  const [visibleCount, setVisibleCount] = useState(0);

  const fit = useCallback(() => {
    const root = rootRef.current;
    const measure = measureRef.current;
    if (root == null || measure == null) {
      return;
    }

    const available = root.getBoundingClientRect().width;
    const chipNodes = measure.querySelectorAll<HTMLElement>("[data-tag-chip]");
    const chipWidths = Array.from(chipNodes, node => node.getBoundingClientRect().width);
    const parsedGap = Number.parseFloat(getComputedStyle(measure).columnGap);
    const gap = Number.isFinite(parsedGap) ? parsedGap : 0;
    const overflowWidth = (hidden: number) => {
      const node = measure.querySelector<HTMLElement>(`[data-tag-overflow="${hidden}"]`);
      if (node == null) {
        return 0;
      }
      return node.getBoundingClientRect().width;
    };
    const next = computeVisibleCount({ chipWidths, overflowWidth, gap, available });
    setVisibleCount(current => current === next ? current : next);
  }, []);

  useLayoutEffect(() => {
    fit();
  }, [fit, signature]);

  useLayoutEffect(() => {
    const root = rootRef.current;
    if (root == null) {
      return;
    }
    const observer = new ResizeObserver(() => {
      fit();
    });
    observer.observe(root);
    return () => {
      observer.disconnect();
    };
  }, [fit, signature]);

  useEffect(() => {
    let active = true;
    void document.fonts.ready.then(() => {
      if (active) {
        fit();
      }
    });
    return () => {
      active = false;
    };
  }, [fit, signature]);

  return { rootRef, measureRef, visibleCount };
}
