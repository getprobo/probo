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
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useEffect, useState } from "react";

import { useIsTruncated } from "../_lib/useIsTruncated";

import { assetInlineSelect } from "./variants";

interface TruncatedTextProps {
  value: string;
  // Full string for the tooltip. Null means this is a placeholder, so it
  // never gets one. Omit it to tooltip `value` itself.
  label?: string | null;
  className?: string;
  size?: 1 | 2;
  color?: "neutral" | "current";
  // False when this text sits inside a link. The link keeps the tab stop.
  focusable?: boolean;
}

// Single-line text that reveals its full value on hover only once the line
// is actually cut off. Inside a link, keyboard focus stays on that link, so
// the link carries the full value and opens the tooltip. The name itself
// stays the hover target: the row link's overlay would otherwise show the
// tooltip for every cell. The trigger lifts above that overlay.
export function TruncatedText(props: TruncatedTextProps) {
  const {
    value,
    className,
    size = 2,
    color = "neutral",
    focusable = true,
  } = props;
  const label = props.label === undefined ? value : props.label;
  const [node, setNode] = useState<HTMLSpanElement | null>(null);
  const [open, setOpen] = useState(false);
  const truncated = useIsTruncated(node, value);
  const showTooltip = truncated && label != null && label !== "";
  const { truncate } = assetInlineSelect({ lifted: showTooltip });
  const linkBacked = !focusable;
  if (!showTooltip && open) {
    setOpen(false);
  }

  useEffect(() => {
    if (!linkBacked || !showTooltip || node == null || label == null || label === "") {
      return;
    }

    const parent = node.closest("a");
    if (!(parent instanceof HTMLAnchorElement)) {
      return;
    }

    parent.setAttribute("aria-description", label);

    const onFocus = () => {
      if (parent.matches(":focus-visible")) {
        setOpen(true);
      }
    };
    const onBlur = () => {
      setOpen(false);
    };
    parent.addEventListener("focus", onFocus);
    parent.addEventListener("blur", onBlur);

    return () => {
      parent.removeEventListener("focus", onFocus);
      parent.removeEventListener("blur", onBlur);
      if (parent.getAttribute("aria-description") === label) {
        parent.removeAttribute("aria-description");
      }
    };
  }, [label, linkBacked, node, showTooltip]);

  return (
    <Tooltip
      disabled={!showTooltip}
      open={linkBacked ? open : undefined}
      onOpenChange={linkBacked ? setOpen : undefined}
    >
      <TooltipTrigger
        render={(
          <Text
            ref={setNode}
            tabIndex={showTooltip && focusable ? 0 : undefined}
            size={size}
            color={color}
            className={truncate({ className })}
          >
            {value}
          </Text>
        )}
      />
      <TooltipPopup>{label}</TooltipPopup>
    </Tooltip>
  );
}
