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

// Same bound as pkg/tag nameMaxLength. Go's MaxLen counts UTF-8 bytes.
export const TAG_NAME_MAX_LENGTH = 100;

// pkg/validator NoHTML. Bare angle brackets ("5 < 10") are allowed.
const htmlTag = /<\/?[a-zA-Z][^>]*>|<![^>]*>/;

export interface TagEditorTag {
  id: string;
  name: string;
  color: string | null;
}

export type TagEditorItem
  = | { kind: "tag"; tag: TagEditorTag }
    | { kind: "create"; name: string };

// Trimmed name createTag will accept, or null when it should not be offered.
// SafeText allows newlines; a tag name is one line, so those are still refused.
export function creatableTagName(raw: string): string | null {
  const name = raw.trim();
  if (name.length === 0 || utf8Length(name) > TAG_NAME_MAX_LENGTH) {
    return null;
  }

  if (htmlTag.test(name) || hasDisallowedTagChar(name)) {
    return null;
  }

  return name;
}

function utf8Length(value: string): number {
  return new TextEncoder().encode(value).length;
}

// PrintableText, plus newline and carriage return.
function hasDisallowedTagChar(value: string): boolean {
  for (const char of value) {
    const code = char.codePointAt(0) ?? 0;
    if (code === 0x0a || code === 0x0d) {
      return true;
    }
    if (code < 0x20 || (code >= 0x7f && code < 0xa0)) {
      return true;
    }
    if (
      (code >= 0x200e && code <= 0x200f)
      || (code >= 0x202a && code <= 0x202e)
      || (code >= 0x2066 && code <= 0x2069)
    ) {
      return true;
    }
    if (code === 0x200b || code === 0x200c || code === 0x200d || code === 0xfeff) {
      return true;
    }
    if (code === 0x00ad || code === 0x2060 || code === 0x180e) {
      return true;
    }
    if (
      (code >= 0xe000 && code <= 0xf8ff)
      || (code >= 0xf0000 && code <= 0xffffd)
      || (code >= 0x100000 && code <= 0x10fffd)
    ) {
      return true;
    }
    if (code === 0xfffd) {
      return true;
    }
  }

  return false;
}

export function tagEditorItems(input: {
  options: readonly TagEditorTag[];
  value: readonly TagEditorTag[];
  query: string;
  canCreate: boolean;
}): TagEditorItem[] {
  const seen = new Set<string>();
  const tags: TagEditorTag[] = [];

  for (const tag of [...input.options, ...input.value]) {
    if (seen.has(tag.id)) {
      continue;
    }
    seen.add(tag.id);
    tags.push(tag);
  }

  const items: TagEditorItem[] = tags.map(tag => ({ kind: "tag", tag }));
  const name = creatableTagName(input.query);
  if (input.canCreate && name != null && !tags.some(tag => tag.name === name)) {
    items.push({ kind: "create", name });
  }

  return items;
}

export function filterTagEditorItem(item: TagEditorItem, query: string): boolean {
  if (item.kind === "create") {
    return true;
  }

  const needle = query.trim().toLocaleLowerCase();
  if (needle === "") {
    return true;
  }

  return item.tag.name.toLocaleLowerCase().includes(needle);
}

export function selectedTagItems(value: readonly TagEditorTag[]): TagEditorItem[] {
  return value.map(tag => ({ kind: "tag", tag }));
}

export function tagsFromEditorItems(items: readonly TagEditorItem[]): {
  tags: TagEditorTag[];
  createName: string | null;
} {
  const tags: TagEditorTag[] = [];
  let createName: string | null = null;

  for (const item of items) {
    if (item.kind === "create") {
      createName = item.name;
      continue;
    }
    tags.push(item.tag);
  }

  return { tags, createName };
}

export function sameTagItem(item: TagEditorItem, selected: TagEditorItem): boolean {
  return item.kind === "tag"
    && selected.kind === "tag"
    && item.tag.id === selected.tag.id;
}

export function tagEditorItemLabel(item: TagEditorItem): string {
  return item.kind === "create" ? item.name : item.tag.name;
}

export function tagEditorItemValue(item: TagEditorItem): string {
  return item.kind === "create" ? `create:${item.name}` : item.tag.id;
}
