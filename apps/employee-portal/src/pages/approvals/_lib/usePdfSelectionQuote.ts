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

import { useEffect, useState } from "react";

// Matches the server's document quote limit, in UTF-8 bytes.
export const documentQuoteMaxBytes = 2000;

const utf8 = new TextEncoder();

// Cuts text to at most maxBytes of UTF-8 without splitting a character.
export function truncateUtf8(text: string, maxBytes: number): string {
  if (utf8.encode(text).length <= maxBytes) {
    return text;
  }

  let bytes = 0;
  let end = 0;
  for (const character of text) {
    bytes += utf8.encode(character).length;
    if (bytes > maxBytes) {
      break;
    }
    end += character.length;
  }

  return text.slice(0, end);
}

const pdfTextLayerSelector = ".react-pdf__Page__textContent";

function inPdfTextLayer(node: Node | null): boolean {
  const element = node instanceof Element ? node : node?.parentElement;

  return element?.closest(pdfTextLayerSelector) != null;
}

// Keeps the last text the reader selected in the PDF preview, so it survives
// the selection collapsing when focus moves to the comment editor. The PDF
// breaks lines where the document does not, so whitespace is collapsed; the
// server matches a space in the quote to a line or paragraph break.
export function usePdfSelectionQuote() {
  const [quote, setQuote] = useState<string | null>(null);

  useEffect(() => {
    function onSelectionChange() {
      const selection = window.getSelection();
      if (selection == null || selection.isCollapsed) {
        return;
      }
      if (!inPdfTextLayer(selection.anchorNode) || !inPdfTextLayer(selection.focusNode)) {
        return;
      }

      const text = selection.toString().replace(/\s+/g, " ").trim();
      if (text !== "") {
        setQuote(truncateUtf8(text, documentQuoteMaxBytes));
      }
    }

    document.addEventListener("selectionchange", onSelectionChange);

    return () => {
      document.removeEventListener("selectionchange", onSelectionChange);
    };
  }, []);

  return [quote, () => setQuote(null)] as const;
}
