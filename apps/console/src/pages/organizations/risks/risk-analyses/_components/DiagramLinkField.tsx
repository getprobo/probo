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

import { XIcon } from "@phosphor-icons/react";
import { Field } from "@probo/ui/src/v2/form/Field";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Text } from "@probo/ui/src/v2/typography/Text";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { diagramForm } from "../diagrams/variants";

export interface DiagramLinkOption {
  id: string;
  name: string;
}

interface DiagramLinkFieldProps {
  label: string;
  selected: readonly DiagramLinkOption[];
  canRemove: (option: DiagramLinkOption) => boolean;
  onRemove: (option: DiagramLinkOption) => void;
  // The combobox that adds a link. Omit it when the viewer cannot link.
  children?: ReactNode;
}

export function DiagramLinkField({ label, selected, canRemove, onRemove, children }: DiagramLinkFieldProps) {
  const { t } = useTranslation();
  const { links, chips, chip, chipName } = diagramForm();

  return (
    <div className={links()}>
      {children
        ? <Field label={label}>{children}</Field>
        : <Text size={2} weight="medium" highContrast>{label}</Text>}
      {selected.length > 0 && (
        <ul className={chips()} aria-label={label}>
          {selected.map(option => (
            <li key={option.id} className={chip()}>
              <Text size={2} highContrast className={chipName()} title={option.name}>{option.name}</Text>
              {canRemove(option) && (
                <IconButton
                  type="button"
                  size={1}
                  variant="ghost"
                  color="neutral"
                  aria-label={t("diagramScenarioFormDialog.actions.removeLink", { name: option.name })}
                  onClick={() => onRemove(option)}
                >
                  <XIcon />
                </IconButton>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
