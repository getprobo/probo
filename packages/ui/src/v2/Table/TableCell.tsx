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

import type { ComponentProps } from "react";
import type { VariantProps } from "tailwind-variants/lite";

import { cellStyle } from "./cellStyle";
import { useTableContext } from "./context";
import { table } from "./variants";

export type TableCellProps
  = Omit<ComponentProps<"td">, "width">
    & Pick<VariantProps<typeof table>, "justify" | "interactive" | "overflow">
    & {
      width?: string;
      minWidth?: string;
      maxWidth?: string;
    };

// FTR: Basic data cell (Radix "Table.Cell"). Renders a <td>. Padding follows the
// parent Table's size. `justify` replaces HTML `align` for horizontal space.
// Set `interactive` to lift a Button / ButtonLink above a TableLink overlay.
// `overflow` is the fluid column under `layout="fixed"` (truncate or break).
export function TableCell(props: TableCellProps) {
  const { justify, width, minWidth, maxWidth, interactive, overflow, className, style, ...rest } = props;
  const size = useTableContext();
  const { cell } = table({ size, justify, interactive, overflow });

  return (
    <td
      className={cell({ className })}
      style={cellStyle(width, minWidth, maxWidth, style)}
      {...rest}
    />
  );
}
