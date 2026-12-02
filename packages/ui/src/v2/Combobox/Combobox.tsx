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
import { useState } from "react";

import { ComboboxInputNodeProvider } from "./context";

// FTR: Root of the combobox (over Base UI). Controlled the same way as Base UI's
// Combobox: `value` / `onValueChange`, `multiple`, `items`. Generic over the
// option value type. `Item` is the leaf row the filter receives (defaults to
// `Value`); grouped lists still pass groups through `items`.
export type ComboboxProps<
  Value,
  Multiple extends boolean | undefined = false,
  Item = Value,
>
  = BaseCombobox.Root.Props<Value, Multiple, Item>;

export function Combobox<
  Value,
  Multiple extends boolean | undefined = false,
  Item = Value,
>(
  props: ComboboxProps<Value, Multiple, Item>,
) {
  const [inputNode, setInputNode] = useState<HTMLInputElement | null>(null);

  return (
    <ComboboxInputNodeProvider value={{ inputNode, setInputNode }}>
      <BaseCombobox.Root {...props} />
    </ComboboxInputNodeProvider>
  );
}
