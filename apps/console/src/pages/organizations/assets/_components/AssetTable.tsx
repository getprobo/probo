// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import { Checkbox } from "@probo/ui/src/v2/Checkbox/Checkbox";
import { Pagination } from "@probo/ui/src/v2/Pagination/Pagination";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Text } from "@probo/ui/src/v2/typography/Text";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import type { CursorPageInfo } from "#/lib/relay/useCursorPagination";

import {
  inventoryAssetListHeaderSort,
  useInventoryAssetListFilters,
} from "../_lib/useInventoryAssetListFilters";

import { assetColumnWidth, assetListRow, inventoryAssetsPage } from "./variants";

const assetTableColumnCount = 6;

export interface AssetTableSelection {
  allSelected: boolean;
  indeterminate: boolean;
  disabled: boolean;
  onCheckedChange: (checked: boolean) => void;
}

interface AssetTableProps {
  pending: boolean;
  pageInfo: CursorPageInfo;
  emptyLabel: string;
  isEmpty: boolean;
  selection?: AssetTableSelection;
  showDiscovered?: boolean;
  onPrevious: () => void;
  onNext: () => void;
  children: ReactNode;
}

export function AssetTable(props: AssetTableProps) {
  const {
    pending,
    pageInfo,
    emptyLabel,
    isEmpty,
    selection,
    showDiscovered = false,
    onPrevious,
    onNext,
    children,
  } = props;
  const { t } = useTranslation("organizations/assets");
  const { order, setOrder } = useInventoryAssetListFilters();
  const { list } = inventoryAssetsPage({ pending });
  const { nameColumn, tagsColumn, contentColumn } = assetListRow();

  return (
    <div
      aria-busy={pending}
      className={list()}
    >
      <Table size={2} variant="surface" layout="auto">
        <TableHeader>
          <TableRow align="center">
            {selection != null && (
              <TableColumnHeaderCell width={assetColumnWidth.select}>
                <Checkbox
                  checked={selection.allSelected}
                  indeterminate={selection.indeterminate}
                  disabled={selection.disabled}
                  onCheckedChange={(checked) => {
                    if (checked === true || checked === false) {
                      selection.onCheckedChange(checked);
                    }
                  }}
                  aria-label={t("list.actions.selectPage")}
                />
              </TableColumnHeaderCell>
            )}
            <TableColumnHeaderCell className={nameColumn()} width={assetColumnWidth.name}>
              {t("list.columns.name")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell
              className={tagsColumn()}
              minWidth={assetColumnWidth.tags}
              width={assetColumnWidth.tags}
            >
              {t("list.columns.tags")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell className={contentColumn()} width={assetColumnWidth.content}>
              {t("list.columns.kind")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell className={contentColumn()} width={assetColumnWidth.content}>
              {t("list.columns.account")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell className={contentColumn()} width={assetColumnWidth.content}>
              {t("list.columns.owner")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell
              className={contentColumn()}
              width={assetColumnWidth.content}
              sort={showDiscovered ? undefined : inventoryAssetListHeaderSort(order)}
              onSort={showDiscovered ? undefined : setOrder}
            >
              {t(showDiscovered ? "list.columns.discovered" : "list.columns.lastSeen")}
            </TableColumnHeaderCell>
          </TableRow>
        </TableHeader>
        <TableBody>
          {isEmpty
            ? (
                <TableRow>
                  <TableCell
                    colSpan={selection == null ? assetTableColumnCount : assetTableColumnCount + 1}
                    justify="center"
                  >
                    <Text size={2} color="faint">
                      {emptyLabel}
                    </Text>
                  </TableCell>
                </TableRow>
              )
            : children}
        </TableBody>
      </Table>
      <Pagination
        hasPrevious={pageInfo.hasPreviousPage}
        hasNext={pageInfo.hasNextPage}
        previousLabel={t("list.actions.previous")}
        nextLabel={t("list.actions.next")}
        showLabels
        disabled={pending}
        onPrevious={onPrevious}
        onNext={onNext}
      />
    </div>
  );
}
