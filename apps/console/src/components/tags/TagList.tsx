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

import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";
import { tv } from "tailwind-variants/lite";

import type { TagList_taggable$key } from "#/__generated__/core/TagList_taggable.graphql";

const tagList = tv({
  slots: {
    root: "flex w-full min-w-0 flex-wrap items-center gap-1",
    // Keep each name at its own width so the row wraps. A name wider than
    // the container is the only one that truncates.
    name: "max-w-full min-w-0 shrink-0 justify-start overflow-hidden",
    label: "block min-w-0 truncate",
    extra: "shrink-0",
  },
});

const tagListFragment = graphql`
  fragment TagList_taggable on Taggable
  @argumentDefinitions(first: { type: "Int", defaultValue: 100 }) {
    tags(first: $first, orderBy: { direction: ASC, field: NAME }) {
      totalCount
      edges {
        node {
          id
          name
        }
      }
    }
  }
`;

interface TagListProps {
  taggableKey: TagList_taggable$key;
  emptyLabel: string;
}

export function TagList(props: TagListProps) {
  const { taggableKey, emptyLabel } = props;
  const data = useFragment(tagListFragment, taggableKey);
  const { root, name, label, extra } = tagList();
  const tags = data.tags?.edges.flatMap(edge => (
    edge.node == null ? [] : [edge.node]
  )) ?? [];
  const totalCount = data.tags?.totalCount ?? 0;

  if (totalCount === 0) {
    return <Text size={2}>{emptyLabel}</Text>;
  }

  const remaining = totalCount - tags.length;

  return (
    <span className={root()}>
      {tags.map(tag => (
        <Badge
          key={tag.id}
          className={name()}
          variant="soft"
          color="neutral"
        >
          <Text size={1} color="current" title={tag.name} className={label()}>
            {tag.name}
          </Text>
        </Badge>
      ))}
      {remaining > 0 && (
        <Badge className={extra()} variant="soft" color="neutral">
          {`+${remaining}`}
        </Badge>
      )}
    </span>
  );
}
