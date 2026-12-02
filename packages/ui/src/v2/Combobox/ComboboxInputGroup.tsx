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
import type { ComponentProps } from "react";

import { comboboxInputGroup } from "./variants";

export type ComboboxInputGroupProps
  = & Omit<ComponentProps<typeof BaseCombobox.InputGroup>, "className">
    & {
      className?: string;
      appearance?: "default" | "plain";
    };

// FTR: Bordered wrapping surface for chips and the search input. Height grows
// with chips; do not pin it to a single TextField row. `plain` drops the
// border for command-palette chrome. The caret is the focus indicator.
export function ComboboxInputGroup(props: ComboboxInputGroupProps) {
  const { className, appearance = "default", ...rest } = props;

  return (
    <BaseCombobox.InputGroup
      className={comboboxInputGroup({ appearance, className })}
      {...rest}
    />
  );
}
