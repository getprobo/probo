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

import { describe, expect, it } from "vitest";

import {
  isPendingTag,
  nextTagDraft,
  pendingTag,
  tagDraftDirty,
  tagDraftEdits,
} from "./tagDraft";

const finance = { id: "tag-finance", name: "Finance", color: "blue" };
const hr = { id: "tag-hr", name: "HR", color: "red" };
const saved = [finance, hr];
const allowed = { canAttach: true, canDetach: true };

describe("nextTagDraft", () => {
  it("drops the draft when the selection matches the saved tags", () => {
    expect(nextTagDraft(saved, [hr, finance], allowed)).toBeNull();
  });

  it("allows a removal when only attach is granted", () => {
    expect(nextTagDraft(saved, [finance], { canAttach: true, canDetach: false })).toEqual([finance]);
  });

  it("allows an addition when only detach is granted", () => {
    const legal = { id: "tag-legal", name: "Legal", color: null };
    expect(nextTagDraft(saved, [...saved, legal], { canAttach: false, canDetach: true })).toEqual([
      ...saved,
      legal,
    ]);
  });

  it("drops an add and a removal when neither assignment is granted", () => {
    const legal = { id: "tag-legal", name: "Legal", color: null };
    expect(nextTagDraft(saved, [finance, legal], { canAttach: false, canDetach: false })).toBeNull();
  });

  it("records a removal, an existing tag, and a new name", () => {
    const legal = { id: "tag-legal", name: "Legal", color: null };
    const draft = [finance, legal, pendingTag("Q1 review")];

    expect(nextTagDraft(saved, draft, allowed)).toEqual(draft);
    expect(tagDraftEdits(saved, draft)).toEqual({
      detachIds: [hr.id],
      attachIds: [legal.id],
      createNames: ["Q1 review"],
    });
    expect(isPendingTag(pendingTag("Q1 review"))).toBe(true);
    expect(tagDraftDirty(saved, draft)).toBe(true);
  });
});
