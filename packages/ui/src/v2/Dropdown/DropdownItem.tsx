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

import { Menu } from "@base-ui/react/menu";
import type { ComponentProps, ReactNode } from "react";

import { useDropdownContext } from "./context";
import { dropdownItem, dropdownItemLabel, dropdownItemShortcut } from "./variants";

export type DropdownItemProps
  = & Omit<ComponentProps<typeof Menu.Item>, "color" | "className">
    & {
      className?: string;
      color?: "accent" | "neutral" | "error" | "success" | "linear";
      iconStart?: ReactNode;
      // Trailing keyboard shortcut hint (e.g. "⌘ E").
      shortcut?: ReactNode;
    };

// FTR: A single actionable menu item. Inherits size/variant/highContrast from the
// popup; set `color="error"` for destructive actions, `color="success"` for
// affirmative status rows (e.g. subscribed), `color="neutral"` for a sand
// highlight, and `color="linear"` for Linear.
export function DropdownItem(props: DropdownItemProps) {
  const { className, color = "accent", iconStart, shortcut, children, ...rest } = props;
  const { size, variant, highContrast } = useDropdownContext();

  return (
    <Menu.Item
      className={dropdownItem({ size, variant, color, highContrast, className })}
      {...rest}
    >
      {iconStart}
      <span className={dropdownItemLabel()}>{children}</span>
      {shortcut != null && <span className={dropdownItemShortcut()}>{shortcut}</span>}
    </Menu.Item>
  );
}
