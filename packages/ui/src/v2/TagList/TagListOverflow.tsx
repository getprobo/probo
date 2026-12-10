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

import type { MouseEvent } from "react";

import { Popover } from "../Popover/Popover";
import { PopoverPopup } from "../Popover/PopoverPopup";
import { PopoverTrigger } from "../Popover/PopoverTrigger";

import { resolveTagColor } from "./tagColor";
import { TagDot } from "./TagDot";
import type { TagListItem, TagListProps } from "./TagList";
import { tagList } from "./variants";

const OPEN_DELAY_MS = 100;
const CLOSE_DELAY_MS = 150;
const STACKED_DOTS = 4;

export interface TagListOverflowFaceProps {
  tags: readonly TagListItem[];
  start?: number;
  count?: number;
}

// Dots and +N shared by the real trigger and the measurement stand-ins.
// Measurement must not mount a Popover or the hidden copies would be interactive.
// start/count let a stand-in show the first four hidden tags without copying the suffix.
export function TagListOverflowFace({
  tags,
  start = 0,
  count,
}: TagListOverflowFaceProps) {
  const hidden = count ?? tags.length - start;
  const shown = tags.slice(start, start + Math.min(STACKED_DOTS, hidden));
  const { dots, count: countClass } = tagList();

  return (
    <>
      <span className={dots()} aria-hidden>
        {shown.map((tag, index) => (
          <TagDot
            key={tag.id}
            color={resolveTagColor(tag)}
            stacked
            overlap={index > 0}
          />
        ))}
      </span>
      <span className={countClass()} aria-hidden>{`+${hidden}`}</span>
    </>
  );
}

export interface TagListOverflowProps {
  tags: readonly TagListItem[];
  labels: TagListProps["labels"];
}

function stopRowNavigation(event: MouseEvent<HTMLButtonElement>) {
  event.stopPropagation();
}

export function TagListOverflow({ tags, labels }: TagListOverflowProps) {
  const names = tags.map(tag => tag.name);
  const { trigger, popup, header, menu, menuItem, name } = tagList();

  return (
    <Popover>
      <PopoverTrigger
        type="button"
        className={trigger()}
        openOnHover
        delay={OPEN_DELAY_MS}
        closeDelay={CLOSE_DELAY_MS}
        aria-label={labels.overflowTrigger(tags.length, names)}
        onClick={stopRowNavigation}
      >
        <TagListOverflowFace tags={tags} />
      </PopoverTrigger>
      <PopoverPopup side="bottom" align="start" className={popup()}>
        <span className={header()}>{labels.overflowHeader(tags.length)}</span>
        <ul className={menu()}>
          {tags.map(tag => (
            <li key={tag.id} className={menuItem()}>
              <TagDot color={resolveTagColor(tag)} />
              <span className={name()}>{tag.name}</span>
            </li>
          ))}
        </ul>
      </PopoverPopup>
    </Popover>
  );
}
