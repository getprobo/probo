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

import type { TagEditorTag } from "@probo/ui/src/v2/TagEditor/TagEditor";

const pendingTagIdPrefix = "pending:";

export interface TagDraftEdits {
  detachIds: string[];
  attachIds: string[];
  createNames: string[];
}

export function pendingTag(name: string): TagEditorTag {
  return { id: `${pendingTagIdPrefix}${name}`, name, color: null };
}

export function isPendingTag(tag: { id: string }): boolean {
  return tag.id.startsWith(pendingTagIdPrefix);
}

export function canAssignTags(permissions: { canAttach: boolean; canDetach: boolean }): boolean {
  return permissions.canAttach || permissions.canDetach;
}

// Null means the selection matches the saved tags, so the editor can drop
// its draft and follow the server again. Either assignment right covers
// both adding and removing. A new name is not an assignment.
export function nextTagDraft(
  saved: readonly TagEditorTag[],
  next: readonly TagEditorTag[],
  permissions: { canAttach: boolean; canDetach: boolean },
): readonly TagEditorTag[] | null {
  const canAssign = canAssignTags(permissions);
  const savedIds = new Set(saved.map(tag => tag.id));
  const kept: TagEditorTag[] = [];
  const seen = new Set<string>();

  for (const tag of next) {
    if (seen.has(tag.id)) {
      continue;
    }
    const alreadySaved = savedIds.has(tag.id);
    if (!isPendingTag(tag) && !alreadySaved && !canAssign) {
      continue;
    }
    seen.add(tag.id);
    kept.push(tag);
  }

  if (!canAssign) {
    for (const tag of saved) {
      if (!seen.has(tag.id)) {
        seen.add(tag.id);
        kept.push(tag);
      }
    }
  }

  return tagDraftDirty(saved, kept) ? kept : null;
}

export function tagDraftEdits(
  saved: readonly TagEditorTag[],
  draft: readonly TagEditorTag[],
): TagDraftEdits {
  const savedIds = new Set(saved.map(tag => tag.id));
  const draftIds = new Set(draft.map(tag => tag.id));

  return {
    detachIds: saved.filter(tag => !draftIds.has(tag.id)).map(tag => tag.id),
    attachIds: draft
      .filter(tag => !isPendingTag(tag) && !savedIds.has(tag.id))
      .map(tag => tag.id),
    createNames: draft.filter(isPendingTag).map(tag => tag.name),
  };
}

export function tagDraftDirty(
  saved: readonly TagEditorTag[],
  draft: readonly TagEditorTag[],
): boolean {
  const edits = tagDraftEdits(saved, draft);
  return edits.detachIds.length > 0
    || edits.attachIds.length > 0
    || edits.createNames.length > 0;
}
