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
import { Suspense, useState } from "react";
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

interface ResourceTagEditorProps {
  taggableKey: ResourceTagEditor_taggable$key;
  organizationId: string;
  canAttach: boolean;
  canDetach: boolean;
  canCreate: boolean;
  canList: boolean;
  labels: ResourceTagEditorLabels;
  id?: string;
}

export function ResourceTagEditor(props: ResourceTagEditorProps) {
  const taggable = useFragment(resourceTagEditorFragment, props.taggableKey);
  const serverTags = taggable.tags?.edges?.flatMap((edge) => {
    const node = edge?.node;
    if (node == null) {
      return [];
    }
    return [{
      id: node.id,
      name: node.name,
      color: node.color ?? null,
    }];
  }) ?? [];
  const [pendingNames, setPendingNames] = useState<readonly string[]>([]);
  const [attach, attaching] = useMutation<ResourceTagEditorAttachMutation>(
    attachTagMutation,
    { errorToast: props.labels.saveError },
  );
  const [detach, detaching] = useMutation<ResourceTagEditorDetachMutation>(
    detachTagMutation,
    { errorToast: props.labels.saveError },
  );
  const [createTag, creating] = useMutation<ResourceTagEditorCreateMutation>(
    createTagMutation,
    { errorToast: props.labels.saveError },
  );
  const pendingTags = pendingNames
    .filter(name => !serverTags.some(tag => tag.name === name))
    .map(name => ({ id: `pending:${name}`, name, color: null }));
  const value = [...serverTags, ...pendingTags];
  const busy = attaching || detaching || creating;
  const resourceId = taggable.id;

  async function onValueChange(next: readonly TagEditorTag[]) {
    const nextIds = new Set(next.map(tag => tag.id));
    const removed = serverTags.filter(tag => !nextIds.has(tag.id));
    const added = next.filter(tag => (
      !tag.id.startsWith("pending:")
      && !serverTags.some(current => current.id === tag.id)
    ));
    setPendingNames(names => names.filter(name => next.some(tag => tag.name === name)));

    try {
      if (props.canDetach) {
        for (const tag of removed) {
          await detach({
            variables: { input: { resourceId, tagId: tag.id } },
            optimisticUpdater: store => removeTagFromResource(store, resourceId, tag.id),
            updater: store => removeTagFromResource(store, resourceId, tag.id),
          });
        }
      }

      if (props.canAttach) {
        for (const tag of added) {
          await attach({
            variables: { input: { resourceId, tagId: tag.id } },
            optimisticUpdater: store => insertTagOnResource(store, resourceId, tag.id),
            updater: store => insertTagOnResource(store, resourceId, tag.id),
          });
        }
      }
    } catch {
      // useMutation already reported the failure.
    }
  }

  async function onCreate(name: string) {
    if (!props.canCreate || !props.canAttach) {
      return;
    }

    setPendingNames(names => names.includes(name) ? names : [...names, name]);
    try {
      const created = await createTag({
        variables: {
          input: {
            organizationId: props.organizationId,
            name,
          },
        },
        updater: store => insertCreatedTag(store, props.organizationId),
      });
      const tagId = created.createTag?.tagEdge?.node?.id;
      if (tagId == null) {
        setPendingNames(names => names.filter(item => item !== name));
        return;
      }
      await attach({
        variables: { input: { resourceId, tagId } },
        optimisticUpdater: store => insertTagOnResource(store, resourceId, tagId),
        updater: store => insertTagOnResource(store, resourceId, tagId),
      });
    } catch {
      setPendingNames(names => names.filter(item => item !== name));
    }
  }

  function editor(tags: readonly TagEditorTag[], catalogReady: boolean) {
    return (
      <TagEditor
        id={props.id}
        tags={tags}
        value={value}
        labels={props.labels}
        busy={busy}
        disabled={busy}
        onValueChange={next => void onValueChange(next)}
        onCreate={
          props.canCreate && props.canAttach && catalogReady
            ? name => void onCreate(name)
            : undefined
        }
      />
    );
  }

  if (!props.canList) {
    return editor([], true);
  }

  return (
    <Suspense fallback={<TextFieldSkeleton className="w-full" />}>
      <ResourceTagEditorCatalog organizationId={props.organizationId}>
        {editor}
      </ResourceTagEditorCatalog>
    </Suspense>
  );
}
