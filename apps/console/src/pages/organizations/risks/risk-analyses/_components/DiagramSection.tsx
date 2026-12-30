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

import { PlusIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { TableEmptyRow } from "#/components/table/TableEmptyRow";

import { diagramColumnWidth, diagramSection } from "../diagrams/variants";

interface DiagramSectionProps {
  title: string;
  hint: string;
  columns: readonly string[];
  hasActions: boolean;
  empty: { icon: ReactNode; title: string; description?: string } | null;
  addLabel: string;
  // Omit it when the viewer cannot add, or when something must exist first.
  onAdd?: () => void;
  children: ReactNode;
}

export function DiagramSection(props: DiagramSectionProps) {
  const { title, hint, columns, hasActions, empty, addLabel, onAdd, children } = props;
  const { t } = useTranslation();
  const { root, header, intro } = diagramSection();

  const addButton = onAdd && (
    <Button variant="soft" color="neutral" iconStart={<PlusIcon />} onClick={onAdd}>
      {addLabel}
    </Button>
  );

  return (
    <section className={root()}>
      <div className={header()}>
        <div className={intro()}>
          <Heading level={4} size={2} weight="medium" highContrast>{title}</Heading>
          <Text size={2}>{hint}</Text>
        </div>
        {empty == null && addButton}
      </div>
      <Table size={2} variant="surface">
        <TableHeader>
          <TableRow align="center">
            {columns.map((column, index) => (
              <TableColumnHeaderCell
                key={column}
                minWidth={index === 0 ? diagramColumnWidth.name : diagramColumnWidth.detail}
              >
                {column}
              </TableColumnHeaderCell>
            ))}
            {hasActions && (
              <TableColumnHeaderCell
                width={diagramColumnWidth.actions}
                aria-label={t("common.actions.moreActions")}
              />
            )}
          </TableRow>
        </TableHeader>
        <TableBody>
          {empty == null
            ? children
            : (
                <TableEmptyRow
                  colSpan={columns.length + (hasActions ? 1 : 0)}
                  icon={empty.icon}
                  title={empty.title}
                  description={empty.description}
                >
                  {addButton}
                </TableEmptyRow>
              )}
        </TableBody>
      </Table>
    </section>
  );
}
