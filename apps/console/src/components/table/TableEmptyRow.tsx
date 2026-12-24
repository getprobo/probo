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

import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import type { ReactNode } from "react";

import { tableEmptyRow } from "./variants";

export interface TableEmptyRowProps {
  colSpan: number;
  icon: ReactNode;
  title: ReactNode;
  description?: ReactNode;
  // The primary call to action, already gated by permission.
  children?: ReactNode;
}

export function TableEmptyRow({ colSpan, icon, title, description, children }: TableEmptyRowProps) {
  const { root, icon: iconSlot, copy } = tableEmptyRow();

  return (
    <TableRow>
      <TableCell colSpan={colSpan}>
        <div className={root()}>
          <span aria-hidden className={iconSlot()}>{icon}</span>
          <div className={copy()}>
            <Heading level={3} size={3} weight="medium" highContrast>{title}</Heading>
            {description != null && <Text size={2}>{description}</Text>}
          </div>
          {children}
        </div>
      </TableCell>
    </TableRow>
  );
}
