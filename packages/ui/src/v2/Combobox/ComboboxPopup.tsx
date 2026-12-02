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

import { Combobox as BaseCombobox } from "@base-ui/react/combobox";
import { type ComponentProps, useContext } from "react";

import { overlayPortalContainer, OverlayPortalRootContext } from "../../lib/overlayPortalRoot";

import { useComboboxInputNode, useComboboxJoined } from "./context";
import { comboboxJoined, comboboxPopup } from "./variants";

export type ComboboxPopupProps
  = & Omit<ComponentProps<typeof BaseCombobox.Popup>, "className">
    & {
      className?: string;
      // FTR: Mount inside a modal/drawer stacking context (body portal uses z-3,
      // below drawers at z-5).
      container?: ComponentProps<typeof BaseCombobox.Portal>["container"];
      // Positioner placement passthrough.
      side?: ComponentProps<typeof BaseCombobox.Positioner>["side"];
      align?: ComponentProps<typeof BaseCombobox.Positioner>["align"];
      sideOffset?: ComponentProps<typeof BaseCombobox.Positioner>["sideOffset"];
      // FTR: Override the default input anchor. Used when the list should stick to
      // the whole field, not the text caret.
      anchor?: ComponentProps<typeof BaseCombobox.Positioner>["anchor"];
      // FTR: Joined chrome for the Linear pickers. Leaves the default popup unchanged.
      joined?: boolean;
    };

// Portal + positioner + styled popup holding the filtered items.
export function ComboboxPopup(props: ComboboxPopupProps) {
  const {
    className, children, container, anchor, joined = false,
    side = "bottom", align = "start", sideOffset = 4,
    ...popupProps
  } = props;
  const input = useComboboxInputNode();
  const joinedFrame = useComboboxJoined();
  const overlayRoot = useContext(OverlayPortalRootContext);
  const popupClass = joined
    ? comboboxJoined().popup({ className })
    : comboboxPopup({ className });
  const joinedAnchor = joined ? joinedFrame.anchor : undefined;
  const joinedWidth = joined ? joinedFrame.width : 0;

  return (
    <BaseCombobox.Portal container={overlayPortalContainer(container, overlayRoot)}>
      {/* FTR: z-3 on the Positioner so the portaled root wins over in-page z-1.
          Anchor the input (caret), not the chip group; flip start/end when
          the preferred side runs out of horizontal room. */}
      <BaseCombobox.Positioner
        className="z-3"
        anchor={joinedAnchor ?? anchor ?? input?.inputNode ?? undefined}
        side={side}
        align={joined ? "start" : align}
        sideOffset={joined ? -1 : sideOffset}
        collisionAvoidance={{ align: "flip", fallbackAxisSide: "none" }}
      >
        <BaseCombobox.Popup
          className={popupClass}
          {...popupProps}
          style={joined && joinedWidth > 0
            ? { ...popupProps.style, width: joinedWidth }
            : popupProps.style}
        >
          {children}
        </BaseCombobox.Popup>
      </BaseCombobox.Positioner>
    </BaseCombobox.Portal>
  );
}
