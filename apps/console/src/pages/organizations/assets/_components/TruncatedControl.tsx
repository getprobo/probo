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

import { Tooltip } from "@probo/ui/src/v2/Tooltip/Tooltip";
import { TooltipPopup } from "@probo/ui/src/v2/Tooltip/TooltipPopup";
import { TooltipTrigger } from "@probo/ui/src/v2/Tooltip/TooltipTrigger";
import { type ReactNode, useEffect, useState } from "react";

import { assetInlineSelect } from "./variants";

interface TruncatedControlProps {
  // Remeasure when the displayed value changes identity.
  watch: string;
  // Placeholder text that should not grow a tooltip.
  empty: string;
  children: ReactNode;
}

// Wraps an inline select and tooltips its closed value once that value
// ellipsizes. The tooltip text is the value span's full text.
export function TruncatedControl(props: TruncatedControlProps) {
  const { watch, empty, children } = props;
  const [node, setNode] = useState<HTMLDivElement | null>(null);
  const [text, setText] = useState("");
  const [truncated, setTruncated] = useState(false);
  const { root } = assetInlineSelect();

  useEffect(() => {
    if (node == null) {
      return;
    }
    const measure = () => {
      const value = node.querySelector("button > span");
      if (value == null) {
        setText("");
        setTruncated(false);
        return;
      }
      setText(value.textContent?.trim() ?? "");
      setTruncated(value.scrollWidth > value.clientWidth);
    };
    measure();
    const resize = new ResizeObserver(measure);
    const mutations = new MutationObserver(measure);
    resize.observe(node);
    mutations.observe(node, { subtree: true, childList: true, characterData: true });
    return () => {
      resize.disconnect();
      mutations.disconnect();
    };
  }, [node, watch]);

  const showTooltip = truncated && text !== "" && text !== empty;

  return (
    <Tooltip disabled={!showTooltip}>
      <TooltipTrigger render={<div ref={setNode} className={root()} />}>
        {children}
      </TooltipTrigger>
      <TooltipPopup>{text}</TooltipPopup>
    </Tooltip>
  );
}
