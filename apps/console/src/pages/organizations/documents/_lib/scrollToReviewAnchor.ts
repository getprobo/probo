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

import type { RepoCollaborationHandle } from "@probo/collaboration";
import { commentAnchorRange } from "@probo/ui/src/RichEditor/commentAnchors";
import type { Editor } from "@tiptap/core";

import type { ThreadAnchorSource } from "./reviewAnchors";

// FTR: Brings a thread's text into the middle of the document frame. A collapsed
// anchor, left where a decided suggestion kept no text, scrolls to that
// point. Nothing happens when the text no longer exists.
export function scrollToReviewAnchor(
  editor: Editor,
  handle: RepoCollaborationHandle,
  anchor: Pick<ThreadAnchorSource, "anchorStart" | "anchorEnd">,
) {
  if (editor.isDestroyed) return;
  const range = commentAnchorRange(handle, editor.state.doc, anchor, { allowCollapsed: true });
  if (range == null) return;
  scrollToReviewPosition(editor, range.from);
}

// Brings a document position into the middle of the document frame.
export function scrollToReviewPosition(editor: Editor, pos: number) {
  if (editor.isDestroyed) return;
  try {
    const { node } = editor.view.domAtPos(pos);
    const element = node instanceof Element ? node : node.parentElement;
    element?.scrollIntoView({ block: "center", behavior: "smooth" });
  } catch {
    // FTR: The position may no longer map to the view.
  }
}
