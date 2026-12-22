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

import type { TableColumnHeaderSort } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { useState, useTransition } from "react";

export interface TableSortOrder<Field extends string> {
  direction: "ASC" | "DESC";
  field: Field;
}

// Order state for sortable v2 column headers. `onChange` runs in a transition,
// so the current rows stay on screen while the next order loads.
export function useTableSort<Field extends string>(
  initialOrder: TableSortOrder<Field> | null,
  onChange: (order: TableSortOrder<Field>) => void,
) {
  const [order, setOrder] = useState(initialOrder);
  const [isPending, startTransition] = useTransition();

  function sortProps(field: Field): { sort: TableColumnHeaderSort; onSort: () => void } {
    const active = order?.field === field;

    return {
      sort: !active ? "none" : order.direction === "ASC" ? "ascending" : "descending",
      onSort: () => {
        const next: TableSortOrder<Field> = {
          field,
          direction: active && order.direction === "ASC" ? "DESC" : "ASC",
        };
        startTransition(() => {
          setOrder(next);
          onChange(next);
        });
      },
    };
  }

  return { sortProps, isPending };
}
