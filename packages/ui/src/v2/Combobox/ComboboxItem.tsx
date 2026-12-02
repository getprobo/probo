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
import { CheckIcon } from "@phosphor-icons/react";
import type { ComponentProps } from "react";

import { comboboxItem } from "./variants";

export type ComboboxItemProps
  = & Omit<ComponentProps<typeof BaseCombobox.Item>, "className">
    & {
      className?: string;
      // FTR: When false, the trailing selected check is omitted (command palettes).
      indicator?: boolean;
    };

// A single option. Shows a trailing check when selected unless `indicator` is
// false.
export function ComboboxItem(props: ComboboxItemProps) {
  const { className, children, indicator: showIndicator = true, ...rest } = props;
  const { item, label, indicator } = comboboxItem();

  return (
    <BaseCombobox.Item className={item({ className })} {...rest}>
      <span className={label()}>{children}</span>
      {showIndicator
        ? (
            <BaseCombobox.ItemIndicator className={indicator()}>
              <CheckIcon />
            </BaseCombobox.ItemIndicator>
          )
        : null}
    </BaseCombobox.Item>
  );
}
