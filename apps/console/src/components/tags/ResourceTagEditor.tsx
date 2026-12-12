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

import { TextFieldSkeleton } from "@probo/ui/src/v2/form/TextFieldSkeleton";
import {
  TagEditor,
  type TagEditorLabels,
  type TagEditorTag,
} from "@probo/ui/src/v2/TagEditor/TagEditor";
import { creatableTagName } from "@probo/ui/src/v2/TagEditor/tagEditorItems";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { type Ref, Suspense, useEffect, useImperativeHandle, useMemo, useRef, useState } from "react";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { ResourceTagEditor_taggable$key } from "#/__generated__/core/ResourceTagEditor_taggable.graphql";
import type { ResourceTagEditorAttachMutation } from "#/__generated__/core/ResourceTagEditorAttachMutation.graphql";
import type { ResourceTagEditorCreateMutation } from "#/__generated__/core/ResourceTagEditorCreateMutation.graphql";
import type { ResourceTagEditorDetachMutation } from "#/__generated__/core/ResourceTagEditorDetachMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { ResourceTagEditorCatalog } from "./ResourceTagEditorCatalog";
import {
  insertCreatedTag,
  insertTagOnResource,
  removeTagFromResource,
} from "./tagAssignmentStore";
import {
  isPendingTag,
  nextTagDraft,
  pendingTag,
  tagDraftDirty,
  tagDraftEdits,
} from "./tagDraft";

const resourceTagEditorFragment = graphql`
  fragment ResourceTagEditor_taggable on Taggable {
    id
    tags(first: 100, orderBy: { direction: ASC, field: NAME })
      @connection(key: "TagListFragment_tags", filters: []) {
      edges {
        # eslint-disable-next-line relay/unused-fields -- required by @connection
        cursor
        node {
          id
          name
          color
        }
      }
    }
  }
`;

const attachTagMutation = graphql`
  mutation ResourceTagEditorAttachMutation($input: AttachTagInput!) {
    attachTag(input: $input) {
      tag {
        id
        name
        color
      }
    }
  }
`;

const detachTagMutation = graphql`
  mutation ResourceTagEditorDetachMutation($input: DetachTagInput!) {
    detachTag(input: $input) {
      detached
      tag {
        id
      }
    }
  }
`;

const createTagMutation = graphql`
  mutation ResourceTagEditorCreateMutation($input: CreateTagInput!) {
    createTag(input: $input) {
      tagEdge {
        node {
          id
          name
          color
        }
      }
    }
  }
`;

export interface ResourceTagEditorLabels extends TagEditorLabels {
  saveError: string;
}

export interface ResourceTagEditorHandle {
  save: () => Promise<void>;
}

interface ResourceTagEditorProps {
  taggableKey: ResourceTagEditor_taggable$key;
  organizationId: string;
  canAttach: boolean;
  canDetach: boolean;
  canCreate: boolean;
  canList: boolean;
  labels: ResourceTagEditorLabels;
  id?: string;
  disabled?: boolean;
  onDirtyChange?: (dirty: boolean) => void;
  ref?: Ref<ResourceTagEditorHandle>;
}

export function ResourceTagEditor(props: ResourceTagEditorProps) {
  const {
    taggableKey,
    organizationId,
    canAttach,
    canDetach,
    canCreate,
    canList,
    labels,
    id,
    disabled = false,
    onDirtyChange,
    ref,
  } = props;
  const taggable = useFragment(resourceTagEditorFragment, taggableKey);
  const serverTags = useMemo(() => taggable.tags?.edges?.flatMap((edge) => {
    const node = edge?.node;
    if (node == null) {
      return [];
    }
    return [{
      id: node.id,
      name: node.name,
      color: node.color ?? null,
    }];
  }) ?? [], [taggable.tags]);
  // Picks and new names stay here until save(). Leaving remounts the card
  // and drops this state, so Cancel never reaches the server.
  const [draft, setDraft] = useState<readonly TagEditorTag[] | null>(null);
  const [persisting, setPersisting] = useState(false);
  const persistingRef = useRef(false);
  const toast = useToast();
  const [attach, attaching] = useMutation<ResourceTagEditorAttachMutation>(
    attachTagMutation,
    { errorToast: labels.saveError },
  );
  const [detach, detaching] = useMutation<ResourceTagEditorDetachMutation>(
    detachTagMutation,
    { errorToast: labels.saveError },
  );
  const [createTag, creating] = useMutation<ResourceTagEditorCreateMutation>(
    createTagMutation,
    { errorToast: labels.saveError },
  );
  const value = draft ?? serverTags;
  const draftDirty = draft != null && tagDraftDirty(serverTags, draft);
  const busy = attaching || detaching || creating || persisting;
  const resourceId = taggable.id;

  useEffect(() => {
    onDirtyChange?.(draftDirty);
  }, [draftDirty, onDirtyChange]);

  useImperativeHandle(ref, () => ({
    async save() {
      if (persistingRef.current) {
        return;
      }

      const target = draft ?? serverTags;
      const edits = tagDraftEdits(serverTags, target);
      const createNames = edits.createNames.map(name => creatableTagName(name));
      if (
        edits.detachIds.length === 0
        && edits.attachIds.length === 0
        && edits.createNames.length === 0
      ) {
        return;
      }

      const invalidName = createNames.some(name => name == null);
      const blocked = invalidName
        || (edits.detachIds.length > 0 && !canDetach)
        || (edits.attachIds.length > 0 && !canAttach)
        || (edits.createNames.length > 0 && (!canCreate || !canAttach));
      if (blocked) {
        toast.add({ title: labels.saveError, type: "error" });
        throw new Error(labels.saveError);
      }

      persistingRef.current = true;
      setPersisting(true);
      try {
        for (const tagId of edits.detachIds) {
          await detach({
            variables: { input: { resourceId, tagId } },
            updater: store => removeTagFromResource(store, resourceId, tagId),
          });
        }

        for (const tagId of edits.attachIds) {
          await attach({
            variables: { input: { resourceId, tagId } },
            updater: store => insertTagOnResource(store, resourceId, tagId),
          });
        }

        let nextDraft = target;
        for (const name of createNames) {
          if (name == null) {
            continue;
          }
          const created = await createTag({
            variables: {
              input: {
                organizationId,
                name,
              },
            },
            updater: store => insertCreatedTag(store, organizationId),
          });
          const node = created.createTag?.tagEdge?.node;
          if (node == null) {
            toast.add({ title: labels.saveError, type: "error" });
            throw new Error(labels.saveError);
          }
          // A failed attach must retry as an attach. The name already exists.
          nextDraft = nextDraft.map(tag => (
            isPendingTag(tag) && tag.name === name
              ? { id: node.id, name: node.name, color: node.color ?? null }
              : tag
          ));
          setDraft(nextDraft);
          await attach({
            variables: { input: { resourceId, tagId: node.id } },
            updater: store => insertTagOnResource(store, resourceId, node.id),
          });
        }

        setDraft(null);
      } finally {
        persistingRef.current = false;
        setPersisting(false);
      }
    },
  }), [
    attach,
    canAttach,
    canCreate,
    canDetach,
    createTag,
    detach,
    draft,
    labels.saveError,
    organizationId,
    resourceId,
    serverTags,
    toast,
  ]);

  function onValueChange(next: readonly TagEditorTag[]) {
    if (persistingRef.current) {
      return;
    }
    setDraft(nextTagDraft(serverTags, next, { canAttach, canDetach }));
  }

  function onCreate(name: string) {
    if (persistingRef.current || !canCreate || !canAttach) {
      return;
    }
    const valid = creatableTagName(name);
    if (valid == null) {
      return;
    }
    setDraft((current) => {
      const base = current ?? serverTags;
      if (base.some(tag => tag.name === valid)) {
        return current;
      }
      return [...base, pendingTag(valid)];
    });
  }

  function editor(tags: readonly TagEditorTag[], catalogReady: boolean) {
    return (
      <TagEditor
        id={id}
        tags={tags}
        value={value}
        labels={labels}
        busy={busy}
        disabled={disabled || busy}
        onValueChange={onValueChange}
        onCreate={
          canCreate && canAttach && catalogReady
            ? onCreate
            : undefined
        }
      />
    );
  }

  if (!canList) {
    return editor([], true);
  }

  return (
    <Suspense fallback={<TextFieldSkeleton className="w-full" />}>
      <ResourceTagEditorCatalog organizationId={organizationId}>
        {editor}
      </ResourceTagEditorCatalog>
    </Suspense>
  );
}
