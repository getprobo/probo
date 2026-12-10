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
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Text } from "@probo/ui/src/v2/typography/Text";
import type { CSSProperties } from "react";
import { useFragment } from "react-relay";

import type { TagListFragment_taggable$key } from "#/__generated__/core/TagListFragment_taggable.graphql";

import { tagBadgeColor } from "./tagColor";
import { tagListFragment } from "./TagListFragment";
import { tagList } from "./variants";

interface TagListProps {
  taggableKey: TagListFragment_taggable$key;
  emptyLabel: string;
  // How many names to show before the remainder. The details row omits it
  // and shows every tag the fragment loaded.
  limit?: number;
  // Where the remainder opens the full list. The details row leaves this
  // unset, so the extra count stays a badge. label names that link.
  overflowTo?: {
    pathname: string;
    search: string;
    label: (remaining: number) => string;
  };
}

export function TagList(props: TagListProps) {
  const { taggableKey, emptyLabel, limit, overflowTo } = props;
  const data = useFragment(tagListFragment, taggableKey);
  const { root, name, label, extra } = tagList();
  const tags = data.tags?.edges.flatMap(edge => (
    edge.node == null ? [] : [edge.node]
  )) ?? [];
  const totalCount = data.tags?.totalCount ?? 0;

  if (totalCount === 0) {
    return <Text size={2}>{emptyLabel}</Text>;
  }

  const shown = limit == null ? tags : tags.slice(0, limit);
  const remaining = totalCount - shown.length;

  return (
    <span className={root()}>
      {shown.map(tag => (
        <Badge
          key={tag.id}
          className={name()}
          variant="soft"
          color={tagBadgeColor(tag.color) ?? "neutral"}
          style={tagTextColor(tag.color)}
        >
          <Text size={1} color="current" title={tag.name} className={label()}>
            {tag.name}
          </Text>
        </Badge>
      ))}
      {remaining > 0 && overflowTo != null && (
        <Link
          className={extra()}
          to={overflowTo}
          size={1}
          color="neutral"
          underline
          aria-label={overflowTo.label(remaining)}
        >
          {`+${remaining}`}
        </Link>
      )}
      {remaining > 0 && overflowTo == null && (
        <Badge className={extra()} variant="soft" color="neutral">
          {`+${remaining}`}
        </Badge>
      )}
    </span>
  );
}

function tagTextColor(color: string | null | undefined): CSSProperties | undefined {
  if (color == null || color.trim() === "" || tagBadgeColor(color) != null) {
    return undefined;
  }

  return { color };
}
