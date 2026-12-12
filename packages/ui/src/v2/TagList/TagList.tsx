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

import { TagChip } from "./TagChip";
import { TagListOverflow, TagListOverflowFace } from "./TagListOverflow";
import { useTagListFit } from "./useTagListFit";
import { tagList } from "./variants";

const EMPTY_MARKER = "—";

export type TagListItem = {
  id: string;
  name: string;
  color: string | null;
};

export type TagListProps = {
  tags: readonly TagListItem[];
  labels: {
    list: string;
    overflowHeader: (count: number) => string;
    overflowTrigger: (count: number, names: string[]) => string;
  };
  // "static" keeps the chips and the +N count, and does not open a popover.
  overflow?: "popover" | "static";
};

export function TagList({ tags, labels, overflow = "popover" }: TagListProps) {
  const signature = JSON.stringify(tags.map(tag => [tag.id, tag.name, tag.color]));
  const { rootRef, measureRef, visibleCount } = useTagListFit(signature);
  const { frame, row, item, measure, measureItem, empty, trigger } = tagList({ overflow });

  if (tags.length === 0) {
    return <span className={empty()}>{EMPTY_MARKER}</span>;
  }

  const shown = Math.min(visibleCount, tags.length);
  const visible = tags.slice(0, shown);
  const hidden = tags.slice(shown);

  return (
    <div ref={rootRef} className={frame()}>
      <div ref={measureRef} className={measure()} aria-hidden inert>
        {tags.map(tag => (
          <span key={`chip-${tag.id}`} data-tag-chip="" className={measureItem()}>
            <TagChip tag={tag} />
          </span>
        ))}
        {tags.map((tag, index) => {
          const count = tags.length - index;
          return (
            <span
              key={`overflow-${tag.id}`}
              data-tag-overflow={count}
              className={trigger()}
            >
              <TagListOverflowFace tags={tags} start={index} count={count} />
            </span>
          );
        })}
      </div>
      <ul aria-label={labels.list} className={row()}>
        {visible.map(tag => (
          <li key={tag.id} className={item()}>
            <TagChip tag={tag} />
          </li>
        ))}
        {hidden.length > 0 && (
          <li className={item()}>
            {overflow === "popover"
              ? <TagListOverflow tags={hidden} labels={labels} />
              : (
                  <span
                    role="img"
                    className={trigger()}
                    aria-label={labels.overflowTrigger(
                      hidden.length,
                      hidden.map(tag => tag.name),
                    )}
                  >
                    <TagListOverflowFace tags={hidden} />
                  </span>
                )}
          </li>
        )}
      </ul>
    </div>
  );
}
