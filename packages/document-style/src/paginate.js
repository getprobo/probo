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

// The page break algorithm shared by the document editor and the PDF
// renderer. The PDF template inlines this file in a module script, so it must
// stay dependency-free browser JavaScript.

// computePageBreaks lays blocks out on pages. A block that would cross the
// bottom of a page starts on the next one, unless it already starts at the
// top of a page: a block taller than a page keeps running past the end. A
// forced block starts the next page wherever it would fall.
export function computePageBreaks(blocks, layout) {
  const contentHeight = layout.pageHeight - layout.marginTop - layout.marginBottom;
  const stride = layout.pageHeight + layout.gap;
  const breaks = [];
  let offset = 0;
  let pageStart = 0;
  let pages = 1;
  let bottom = 0;

  for (const block of blocks) {
    // An empty block, like a page break marker, takes no room: it never opens
    // a page of its own. The block after a marker carries the forced break.
    if (block.height === 0) continue;

    let top = block.top + offset;
    while (top >= pageStart + contentHeight) {
      pageStart += stride;
      pages += 1;
    }
    if (top < pageStart) {
      // A tall block ended in the margin or gap before this page.
      const spacer = pageStart - top;
      breaks.push({ pos: block.pos, spacer });
      offset += spacer;
      top = pageStart;
    } else if (top > pageStart && (block.forced || top + block.height > pageStart + contentHeight)) {
      const spacer = pageStart + stride - top;
      breaks.push({ pos: block.pos, spacer });
      offset += spacer;
      pageStart += stride;
      pages += 1;
      top = pageStart;
    }
    bottom = Math.max(bottom, top + block.height);
  }

  while (bottom > pageStart + contentHeight) {
    pageStart += stride;
    pages += 1;
  }

  return { breaks, pages };
}

// pageBlockElements lists the elements a page may start with, in document
// order: top-level blocks, the items of a top-level list and the rows of a
// top-level table. It matches the units the editor measures.
export function pageBlockElements(root) {
  const blocks = [];
  let afterPageBreak = false;

  for (const child of root.children) {
    const forced = afterPageBreak;
    afterPageBreak = child.classList.contains("page-break");
    blockParts(child).forEach((element, index) => {
      blocks.push({ element, forced: forced && index === 0 });
    });
  }

  return blocks;
}

function blockParts(element) {
  if (element.tagName === "UL" || element.tagName === "OL") {
    return Array.from(element.children).filter(child => child.tagName === "LI");
  }

  if (element.classList.contains("tableWrapper")) {
    const table = element.querySelector(":scope > table");
    if (table && table.rows.length > 0) {
      return Array.from(table.rows);
    }
  }

  return [element];
}

// pageStartMargins lists the elements whose top margin would sit at the top
// of a page that starts with element: the element, the first children whose
// margins collapse through it, and the list or table it opens. Chrome keeps
// those margins after a forced break, while the editor's spacer absorbs
// them, so both sides drop them instead.
function pageStartMargins(root, element) {
  const elements = [element];

  let child = element.firstElementChild;
  for (let depth = 0; child && depth < 2; depth += 1) {
    elements.push(child);
    child = child.firstElementChild;
  }

  let current = element;
  while (current.parentElement && current.parentElement !== root && current.previousElementSibling === null) {
    current = current.parentElement;
    elements.push(current);
  }

  return elements;
}

// paginateDocument starts each printed page where the editor starts it. It
// measures the screen layout, which has the printed content width, from the
// top of the first page's content area. A page drops the top margins at its
// start on both sides, so the layout is measured again until the breaks stop
// moving.
export function paginateDocument(root, contentTop, layout) {
  const blocks = pageBlockElements(root);
  let breaks = [];
  let pages = 1;
  let trimmed = [];

  for (let attempt = 0; attempt < 8; attempt += 1) {
    const measured = blocks.map((block, index) => {
      const rect = block.element.getBoundingClientRect();
      return { pos: index, top: rect.top - contentTop, height: rect.height, forced: block.forced };
    });
    const next = computePageBreaks(measured, layout);
    const settled = next.breaks.length === breaks.length
      && next.breaks.every((item, index) => item.pos === breaks[index].pos);
    breaks = next.breaks;
    pages = next.pages;

    for (const element of trimmed) {
      element.style.marginTop = "";
    }
    trimmed = breaks.flatMap(item => pageStartMargins(root, blocks[item.pos].element));
    for (const element of trimmed) {
      element.style.marginTop = "0";
    }

    if (settled) break;
  }

  for (const item of breaks) {
    blocks[item.pos].element.style.breakBefore = "page";
  }

  return { breaks: breaks.map(item => item.pos), pages };
}
