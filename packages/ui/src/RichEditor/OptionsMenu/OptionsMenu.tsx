// Copyright (c) 2026 Probo Inc <hello@probo.com>.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import {
  autoUpdate,
  flip,
  offset,
  shift,
  useClick,
  useDismiss,
  useFloating,
  useFloatingRootContext,
  useInteractions,
} from "@floating-ui/react";
import { type Editor } from "@tiptap/react";
import { useState } from "react";

import { useHoveredBlock } from "../_lib/useHoveredBlock";

import { OptionsMenuContent } from "./OptionsMenuContent";
import { OptionsMenuTrigger } from "./OptionsMenuTrigger";

export type OptionsMenuFloating = {
  setTriggerEl: React.Dispatch<React.SetStateAction<Element | null>>;
  setDropdownEl: React.Dispatch<React.SetStateAction<HTMLElement | null>>;
  menuRefs: ReturnType<typeof useFloating>["refs"];
  menuStyles: ReturnType<typeof useFloating>["floatingStyles"];
  getReferenceProps: ReturnType<typeof useInteractions>["getReferenceProps"];
  getFloatingProps: ReturnType<typeof useInteractions>["getFloatingProps"];
};

type OptionsMenuProps = {
  editor: Editor;
  compact?: boolean;
  // FTR: When false, the handle only drags blocks. A fixed toolbar owns turn-into.
  menu?: boolean;
};

export function OptionsMenu({ editor, compact = false, menu = true }: OptionsMenuProps) {
  const [menuOpen, setMenuOpen] = useState(false);
  const [triggerEl, setTriggerEl] = useState<Element | null>(null);
  const [dropdownEl, setDropdownEl] = useState<HTMLElement | null>(null);

  const { hoveredBlock, setHoveredBlock } = useHoveredBlock(editor, menuOpen);

  const menuRootContext = useFloatingRootContext({
    open: menuOpen,
    onOpenChange: setMenuOpen,
    elements: { reference: triggerEl, floating: dropdownEl },
  });

  const { refs: menuRefs, floatingStyles: menuStyles } = useFloating({
    rootContext: menuRootContext,
    strategy: "fixed",
    placement: "bottom-start",
    middleware: [offset(4), flip(), shift()],
    whileElementsMounted: autoUpdate,
  });

  const click = useClick(menuRootContext, { enabled: menu });
  const dismiss = useDismiss(menuRootContext);
  const { getReferenceProps, getFloatingProps } = useInteractions([click, dismiss]);

  const shouldShow = hoveredBlock != null || menuOpen;

  if (!shouldShow) return null;

  return (
    <>
      <OptionsMenuTrigger
        editor={editor}
        compact={compact}
        hoveredBlock={hoveredBlock}
        setHoveredBlock={setHoveredBlock}
        setTriggerEl={setTriggerEl}
        menuRefs={menuRefs}
        getReferenceProps={getReferenceProps}
      />
      {menu && menuOpen && (
        <OptionsMenuContent
          editor={editor}
          hoveredBlock={hoveredBlock}
          setMenuOpen={setMenuOpen}
          setDropdownEl={setDropdownEl}
          menuRefs={menuRefs}
          menuStyles={menuStyles}
          getFloatingProps={getFloatingProps}
        />
      )}
    </>
  );
}
