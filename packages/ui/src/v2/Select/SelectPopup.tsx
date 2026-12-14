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

import { Select as BaseSelect } from "@base-ui/react/select";
import { type ComponentProps, useContext } from "react";

import { overlayPortalContainer, OverlayPortalRootContext } from "../../lib/overlayPortalRoot";

import { selectPopup } from "./variants";

export type SelectPopupProps
  = & Omit<ComponentProps<typeof BaseSelect.Popup>, "className">
    & {
      className?: string;
      // Mount inside a modal/drawer stacking context (body portal uses z-3,
      // below drawers at z-5). Use a non-transformed ancestor — a CSS
      // transform on the container re-roots `position: fixed` and breaks
      // Base UI's modal inert cutout over the trigger.
      container?: ComponentProps<typeof BaseSelect.Portal>["container"];
      // Positioner placement passthrough.
      side?: ComponentProps<typeof BaseSelect.Positioner>["side"];
      align?: ComponentProps<typeof BaseSelect.Positioner>["align"];
      sideOffset?: ComponentProps<typeof BaseSelect.Positioner>["sideOffset"];
      // Default lines the selected item up with the trigger and stretches the
      // popup to the viewport. Turn it off when the popup also holds a search
      // field or a load-more control: that stretch leaves empty space, and the
      // popup jumps when the item list grows.
      alignItemWithTrigger?: ComponentProps<typeof BaseSelect.Positioner>["alignItemWithTrigger"];
    };

// Portal + positioner + styled popup holding the select items.
export function SelectPopup(props: SelectPopupProps) {
  const {
    className, children, container,
    side = "bottom", align = "start", sideOffset = 4,
    alignItemWithTrigger,
    ...popupProps
  } = props;
  const overlayRoot = useContext(OverlayPortalRootContext);

  return (
    <BaseSelect.Portal container={overlayPortalContainer(container, overlayRoot)}>
      {/* z-3 on the Positioner so the portaled root wins over in-page z-1. */}
      <BaseSelect.Positioner
        className="z-3"
        side={side}
        align={align}
        sideOffset={sideOffset}
        alignItemWithTrigger={alignItemWithTrigger}
      >
        <BaseSelect.Popup className={selectPopup({ className })} {...popupProps}>
          {children}
        </BaseSelect.Popup>
      </BaseSelect.Positioner>
    </BaseSelect.Portal>
  );
}
