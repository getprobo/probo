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

import {
  TagList as TagListView,
  type TagListProps as TagListViewProps,
} from "@probo/ui/src/v2/TagList/TagList";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { TagListFragment_taggable$key } from "#/__generated__/core/TagListFragment_taggable.graphql";

const tagListFragment = graphql`
  fragment TagListFragment_taggable on Taggable
  @argumentDefinitions(first: { type: "Int", defaultValue: 100 }) {
    tags(first: $first, orderBy: { direction: ASC, field: NAME })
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

interface TagListProps {
  taggableKey: TagListFragment_taggable$key;
  labels: TagListViewProps["labels"];
  overflow?: TagListViewProps["overflow"];
}

export function TagList(props: TagListProps) {
  const { taggableKey, labels, overflow } = props;
  const data = useFragment(tagListFragment, taggableKey);
  const tags = data.tags?.edges.flatMap((edge) => {
    if (edge.node == null) {
      return [];
    }

    return [{
      id: edge.node.id,
      name: edge.node.name,
      color: edge.node.color ?? null,
    }];
  }) ?? [];

  return <TagListView tags={tags} labels={labels} overflow={overflow} />;
}
