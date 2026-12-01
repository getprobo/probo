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

export type PageLayout = {
  pageHeight: number;
  marginTop: number;
  marginBottom: number;
  gap: number;
};

// A block in document order. `top` is measured from the top of the first
// page's content area as if there were no page breaks. A forced block follows
// a page break node and always starts a page.
export type PageBlock = {
  pos: number;
  top: number;
  height: number;
  forced?: boolean;
};

// A break pushes the block at `pos` down by `spacer` pixels so it starts at
// the top of the next page's content area.
export type PageBreak = {
  pos: number;
  spacer: number;
};

export function computePageBreaks(
  blocks: ReadonlyArray<PageBlock>,
  layout: PageLayout,
): { breaks: PageBreak[]; pages: number };

export function pageBlockElements(root: Element): Array<{ element: HTMLElement; forced: boolean }>;

export function paginateDocument(
  root: Element,
  contentTop: number,
  layout: PageLayout,
): { breaks: number[]; pages: number };
