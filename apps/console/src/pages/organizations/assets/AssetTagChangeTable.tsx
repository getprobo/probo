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

import { useTranslation } from "react-i18next";

import { assetTagChangeTable } from "./_components/variants";

export interface AssetTagChangeTableProps {
  added: readonly string[];
  removed: readonly string[];
}

export function AssetTagChangeTable({ added, removed }: AssetTagChangeTableProps) {
  const { t } = useTranslation("organizations/assets");
  const { root, header, cell } = assetTagChangeTable();
  const columns = [
    added.length > 0
      ? {
          key: "added",
          title: t("details.history.headings.added"),
          names: added,
        }
      : null,
    removed.length > 0
      ? {
          key: "removed",
          title: t("details.history.headings.removed"),
          names: removed,
        }
      : null,
  ].filter(column => column != null);
  const rowCount = Math.max(added.length, removed.length);

  return (
    <table className={root()}>
      <thead>
        <tr>
          {columns.map(column => (
            <th key={column.key} scope="col" className={header()}>
              {column.title}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {Array.from({ length: rowCount }, (_, index) => (
          <tr key={index}>
            {columns.map(column => (
              <td key={column.key} className={cell()}>
                {column.names[index] ?? ""}
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}
