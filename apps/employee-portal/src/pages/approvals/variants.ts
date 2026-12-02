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

import { tv } from "tailwind-variants/lite";

export const approvalDocumentPage = tv({
  slots: {
    request: "flex flex-col gap-10",
  },
});

export const approvalComments = tv({
  slots: {
    root: "flex w-full flex-col gap-4",
    header: "flex flex-col gap-1",
    threads: "flex flex-col gap-3",
    quote: "line-clamp-3 border-l-2 border-sand-a6 pl-2 italic text-sand-a11",
  },
});

export const approvalCommentThread = tv({
  slots: {
    root: "flex flex-col gap-3 rounded-3 border border-sand-a3 bg-sand-1 p-3",
    quote: "line-clamp-3 border-l-2 border-sand-a6 pl-2 italic text-sand-a11",
    comments: "flex flex-col gap-3",
    actions: "flex items-center gap-1",
  },
});

export const approvalComment = tv({
  slots: {
    root: "flex min-w-0 flex-col gap-1",
    header: "flex min-w-0 items-baseline gap-2",
    content: [
      "[&_.tiptap_p]:text-1!",
      "[&_.tiptap>p:first-child]:mt-0 [&_.tiptap>p:last-child]:mb-0",
    ],
  },
});

export const approvalCommentForm = tv({
  slots: {
    root: "flex cursor-text flex-col gap-2 rounded-3 border border-sand-a3 bg-sand-1 p-2",
    editor: [
      "min-h-8 [&_.tiptap_p]:text-1! [&_[data-rich-editor-toolbar]]:mt-0",
      "[&_.tiptap>p:first-child]:mt-0 [&_.tiptap>p:last-child]:mb-0",
    ],
    actions: "ml-auto flex items-center gap-1",
  },
});
