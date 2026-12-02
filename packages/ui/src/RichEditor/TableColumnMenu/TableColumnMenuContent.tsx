// Copyright (c) 2026 Probo Inc <hello@probo.com>.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import {
  BroomIcon,
  CopyIcon,
  CrownSimpleIcon,
  PlusIcon,
  TrashIcon,
} from "@phosphor-icons/react";
import { TextSelection } from "@tiptap/pm/state";
import { CellSelection, TableMap } from "@tiptap/pm/tables";
import { type Editor } from "@tiptap/react";

import { EditorFloatingPortal } from "../_lib/EditorFloatingPortal";
import type { DropdownMenu } from "../_lib/useTableDropdownMenu";
import { MenuButton } from "../MenuButton";
import { applySuggestingStructure, isSuggesting } from "../SuggestionExtension";
import { suggestDeleteColumn, suggestInsertColumn } from "../suggestionStructure";

import { type HoveredColumn } from "./TableColumnMenu";
import { tableColumnMenuVariants } from "./variants";

const { menu } = tableColumnMenuVariants();

type TableColumnMenuContentProps = {
  editor: Editor;
  hoveredCol: HoveredColumn;
  setMenuOpen: DropdownMenu["setMenuOpen"];
  setHoveredCol: React.Dispatch<React.SetStateAction<HoveredColumn | null>>;
  setDropdownEl: DropdownMenu["setDropdownEl"];
  menuRefs: DropdownMenu["menuRefs"];
  menuStyles: DropdownMenu["menuStyles"];
  getFloatingProps: DropdownMenu["getFloatingProps"];
};

export function TableColumnMenuContent({
  editor,
  hoveredCol,
  setMenuOpen,
  setHoveredCol,
  setDropdownEl,
  menuRefs,
  menuStyles,
  getFloatingProps,
}: TableColumnMenuContentProps) {
  const currentCol = hoveredCol;
  const isFirstColumn = currentCol.colIndex === 0;
  // FTR: Only insert and delete can be tracked as a suggestion.
  const suggesting = isSuggesting(editor);
  const columnTarget = {
    tableStart: currentCol.tableStart,
    columnIndex: currentCol.colIndex,
  };

  const isHeaderColumn = (): boolean => {
    if (currentCol.colIndex !== 0) return false;
    try {
      const table = editor.state.doc.nodeAt(currentCol.tableStart - 1);
      if (!table) return false;
      const map = TableMap.get(table);
      for (let row = 0; row < map.height; row++) {
        const cellPos = map.map[row * map.width] + currentCol.tableStart;
        const cellNode = editor.state.doc.nodeAt(cellPos);
        if (!cellNode || cellNode.type.name !== "tableHeader") return false;
      }
      return true;
    } catch {
      return false;
    }
  };

  const handleToggleHeaderColumn = () => {
    if (currentCol.colIndex !== 0) return;
    const { tableStart } = currentCol;

    try {
      const table = editor.state.doc.nodeAt(tableStart - 1);
      if (!table) return;

      const map = TableMap.get(table);
      const cellPos = map.positionAt(0, 0, table) + tableStart;

      editor
        .chain()
        .focus()
        .command(({ tr }) => {
          tr.setSelection(TextSelection.create(tr.doc, cellPos + 1));
          return true;
        })
        .toggleHeaderColumn()
        .run();
    } catch {
      // table may have changed
    }

    setMenuOpen(false);
  };

  const handleDeleteColumn = () => {
    const { colIndex, tableStart } = currentCol;
    if (applySuggestingStructure(editor, (state, id) =>
      suggestDeleteColumn(state, id, columnTarget),
    )) {
      setMenuOpen(false);
      setHoveredCol(null);
      return;
    }

    try {
      const table = editor.state.doc.nodeAt(tableStart - 1);
      if (!table) return;

      const map = TableMap.get(table);
      const cellPos = map.positionAt(0, colIndex, table) + tableStart;

      editor
        .chain()
        .focus()
        .command(({ tr }) => {
          tr.setSelection(TextSelection.create(tr.doc, cellPos + 1));
          return true;
        })
        .deleteColumn()
        .run();
    } catch {
      // table may have changed
    }

    setMenuOpen(false);
    setHoveredCol(null);
  };

  const handleDuplicateColumn = () => {
    const { colIndex, tableStart } = currentCol;

    try {
      const table = editor.state.doc.nodeAt(tableStart - 1);
      if (!table) return;

      const map = TableMap.get(table);

      editor
        .chain()
        .focus()
        .command(({ tr }) => {
          const seen = new Set<number>();
          for (let row = map.height - 1; row >= 0; row--) {
            const cellOffset = map.map[row * map.width + colIndex];
            if (seen.has(cellOffset)) continue;
            seen.add(cellOffset);

            const cell = table.nodeAt(cellOffset);
            if (!cell) continue;

            const insertPos = cellOffset + tableStart + cell.nodeSize;
            tr.insert(insertPos, cell);
          }
          return true;
        })
        .run();
    } catch {
      // table may have changed
    }

    setMenuOpen(false);
  };

  const handleInsertLeft = () => {
    const { colIndex, tableStart } = currentCol;
    if (applySuggestingStructure(editor, (state, id) =>
      suggestInsertColumn(state, id, columnTarget, true),
    )) {
      setMenuOpen(false);
      return;
    }

    try {
      const table = editor.state.doc.nodeAt(tableStart - 1);
      if (!table) return;

      const map = TableMap.get(table);
      const cellPos = map.positionAt(0, colIndex, table) + tableStart;

      editor
        .chain()
        .focus()
        .command(({ tr }) => {
          tr.setSelection(TextSelection.create(tr.doc, cellPos + 1));
          return true;
        })
        .addColumnBefore()
        .run();
    } catch {
      // table may have changed
    }

    setMenuOpen(false);
  };

  const handleInsertRight = () => {
    const { colIndex, tableStart } = currentCol;
    if (applySuggestingStructure(editor, (state, id) =>
      suggestInsertColumn(state, id, columnTarget, false),
    )) {
      setMenuOpen(false);
      return;
    }

    try {
      const table = editor.state.doc.nodeAt(tableStart - 1);
      if (!table) return;

      const map = TableMap.get(table);
      const cellPos = map.positionAt(0, colIndex, table) + tableStart;

      editor
        .chain()
        .focus()
        .command(({ tr }) => {
          tr.setSelection(TextSelection.create(tr.doc, cellPos + 1));
          return true;
        })
        .addColumnAfter()
        .run();
    } catch {
      // table may have changed
    }

    setMenuOpen(false);
  };

  const handleClearContents = () => {
    const { colIndex, tableStart } = currentCol;

    try {
      const table = editor.state.doc.nodeAt(tableStart - 1);
      if (!table) return;

      const map = TableMap.get(table);
      const firstCellPos = map.map[colIndex] + tableStart + 1;
      const lastCellPos
        = map.map[(map.height - 1) * map.width + colIndex] + tableStart + 1;

      editor
        .chain()
        .focus()
        .command(({ tr }) => {
          const $anchor = tr.doc.resolve(firstCellPos);
          const $head = tr.doc.resolve(lastCellPos);
          tr.setSelection(new CellSelection($anchor, $head));
          return true;
        })
        .deleteSelection()
        .run();
    } catch {
      // table may have changed
    }

    setMenuOpen(false);
  };

  return (
    <EditorFloatingPortal>
      <div
        ref={(node) => {
          setDropdownEl(node);
          menuRefs.setFloating(node);
        }}
        data-column-menu
        data-rich-editor-floating=""
        style={menuStyles}
        {...getFloatingProps()}
        onMouseDown={e => e.preventDefault()}
        className={menu()}
      >
        {isFirstColumn && !suggesting && (
          <MenuButton active={isHeaderColumn()} onClick={handleToggleHeaderColumn}>
            <CrownSimpleIcon size={16} weight="bold" />
            Header column
          </MenuButton>
        )}
        <MenuButton onClick={handleInsertLeft}>
          <PlusIcon size={16} weight="bold" />
          Insert column left
        </MenuButton>
        <MenuButton onClick={handleInsertRight}>
          <PlusIcon size={16} weight="bold" />
          Insert column right
        </MenuButton>
        {!suggesting && (
          <>
            <MenuButton onClick={handleDuplicateColumn}>
              <CopyIcon size={16} weight="bold" />
              Duplicate column
            </MenuButton>
            <MenuButton onClick={handleClearContents}>
              <BroomIcon size={16} weight="bold" />
              Clear contents
            </MenuButton>
          </>
        )}
        <MenuButton onClick={handleDeleteColumn}>
          <TrashIcon size={16} weight="bold" />
          Delete column
        </MenuButton>
      </div>
    </EditorFloatingPortal>
  );
}
