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
import { PlusIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { Combobox } from "../Combobox/Combobox";
import { ComboboxChipRemove } from "../Combobox/ComboboxChipRemove";
import { ComboboxEmpty } from "../Combobox/ComboboxEmpty";
import { ComboboxInput } from "../Combobox/ComboboxInput";
import { ComboboxInputGroup } from "../Combobox/ComboboxInputGroup";
import { ComboboxItem } from "../Combobox/ComboboxItem";
import { ComboboxList } from "../Combobox/ComboboxList";
import { ComboboxPopup } from "../Combobox/ComboboxPopup";
import { ComboboxValue } from "../Combobox/ComboboxValue";
import { tagChipClassName } from "../TagList/TagChip";
import { resolveTagColor } from "../TagList/tagColor";
import { TagDot } from "../TagList/TagDot";

import {
  filterTagEditorItem,
  sameTagItem,
  selectedTagItems,
  type TagEditorItem,
  tagEditorItemLabel,
  tagEditorItems,
  tagEditorItemValue,
  type TagEditorTag,
  tagsFromEditorItems,
} from "./tagEditorItems";
import { tagEditor } from "./variants";

export type { TagEditorTag } from "./tagEditorItems";

export interface TagEditorLabels {
  input: string;
  list: string;
  remove: (name: string) => string;
  create: (name: string) => string;
  empty: string;
}

export interface TagEditorProps {
  id?: string;
  tags: readonly TagEditorTag[];
  value: readonly TagEditorTag[];
  labels: TagEditorLabels;
  disabled?: boolean;
  busy?: boolean;
  // When set, a typed name that is not in `tags` or `value` can be created.
  onCreate?: (name: string) => void;
  onValueChange: (value: TagEditorTag[]) => void;
}

export function TagEditor(props: TagEditorProps) {
  const {
    id,
    tags,
    value,
    labels,
    disabled = false,
    busy = false,
    onCreate,
    onValueChange,
  } = props;
  const [query, setQuery] = useState("");
  const items = tagEditorItems({
    options: tags,
    value,
    query,
    canCreate: onCreate != null,
  });
  const {
    chips,
    chip,
    name,
    option,
    optionName,
    create,
    createIcon,
    createLabel,
  } = tagEditor();

  function handleValueChange(next: TagEditorItem[]) {
    const parsed = tagsFromEditorItems(next);
    onValueChange(parsed.tags);
    if (parsed.createName != null) {
      onCreate?.(parsed.createName);
    }
    setQuery("");
  }

  return (
    <Combobox<TagEditorItem, true>
      multiple
      autoHighlight
      items={items}
      value={selectedTagItems(value)}
      onValueChange={handleValueChange}
      inputValue={query}
      onInputValueChange={setQuery}
      itemToStringLabel={tagEditorItemLabel}
      itemToStringValue={tagEditorItemValue}
      isItemEqualToValue={sameTagItem}
      filter={filterTagEditorItem}
      disabled={disabled}
    >
      <ComboboxInputGroup aria-busy={busy || undefined}>
        <BaseCombobox.Chips className={chips()}>
          <ComboboxValue<TagEditorItem[]>>
            {(selected) => {
              const chips = selected ?? [];
              return (
                <>
                  {chips.map((item) => {
                    if (item.kind !== "tag") {
                      return null;
                    }
                    const tag = item.tag;
                    return (
                      <BaseCombobox.Chip
                        key={tag.id}
                        className={chip({ className: tagChipClassName() })}
                        aria-label={tag.name}
                      >
                        <TagDot color={resolveTagColor(tag)} />
                        <span className={name()}>{tag.name}</span>
                        <ComboboxChipRemove aria-label={labels.remove(tag.name)} />
                      </BaseCombobox.Chip>
                    );
                  })}
                  <ComboboxInput
                    id={id}
                    aria-label={labels.input}
                    placeholder={value.length === 0 ? labels.input : undefined}
                  />
                </>
              );
            }}
          </ComboboxValue>
        </BaseCombobox.Chips>
      </ComboboxInputGroup>
      <ComboboxPopup>
        <ComboboxEmpty>{labels.empty}</ComboboxEmpty>
        <ComboboxList<TagEditorItem> aria-label={labels.list}>
          {item => (
            item.kind === "create"
              ? (
                  <ComboboxItem key={`create:${item.name}`} value={item} indicator={false}>
                    <span className={create()}>
                      <PlusIcon className={createIcon()} />
                      <span className={createLabel()}>{labels.create(item.name)}</span>
                    </span>
                  </ComboboxItem>
                )
              : (
                  <ComboboxItem key={item.tag.id} value={item}>
                    <span className={option()}>
                      <TagDot color={resolveTagColor(item.tag)} />
                      <span className={optionName()}>{item.tag.name}</span>
                    </span>
                  </ComboboxItem>
                )
          )}
        </ComboboxList>
      </ComboboxPopup>
    </Combobox>
  );
}
