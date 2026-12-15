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

import type { DocumentMode } from "./useDocumentModes";

// The document page shows a previous revision while this param holds its id,
// and the live document otherwise.
export const documentRevisionParam = "revision";
// Links made before versions became tags of the history carry the version id
// here. The page resolves it to the revision the version tags.
export const legacyDocumentVersionParam = "version";
export const documentModeParam = "mode";
export const documentColumnParam = "view";

// The column beside the document: the open comments, the comment history, or
// the document history.
export type DocumentColumn = "open" | "all" | "history";

function isDocumentColumn(value: string): value is DocumentColumn {
  return value === "open" || value === "all" || value === "history";
}

export function readDocumentRevision(params: URLSearchParams): string | null {
  return params.get(documentRevisionParam);
}

// Past revisions are read only, so a revision takes precedence over the mode.
export function readDocumentMode(params: URLSearchParams): DocumentMode {
  if (params.has(documentRevisionParam)) {
    return "viewing";
  }
  const mode = params.get(documentModeParam);
  return mode === "editing" || mode === "suggesting" ? mode : "viewing";
}

// A link to a revision opens the history beside it unless it names a column.
function defaultDocumentColumn(params: URLSearchParams): DocumentColumn {
  return params.has(documentRevisionParam) ? "history" : "open";
}

export function readDocumentColumn(params: URLSearchParams): DocumentColumn {
  const column = params.get(documentColumnParam);
  return column != null && isDocumentColumn(column) ? column : defaultDocumentColumn(params);
}

function writeDocumentMode(params: URLSearchParams, mode: DocumentMode) {
  if (mode === "viewing") {
    params.delete(documentModeParam);
  } else {
    params.set(documentModeParam, mode);
  }
}

function writeDocumentColumn(params: URLSearchParams, column: DocumentColumn) {
  if (column === defaultDocumentColumn(params)) {
    params.delete(documentColumnParam);
  } else {
    params.set(documentColumnParam, column);
  }
}

// Edits apply to the live document, so editing or suggesting leaves the
// revision and its list.
export function withDocumentMode(params: URLSearchParams, mode: DocumentMode): URLSearchParams {
  const next = new URLSearchParams(params);
  const column = readDocumentColumn(params);
  writeDocumentMode(next, mode);
  if (mode !== "viewing") {
    next.delete(documentRevisionParam);
    writeDocumentColumn(next, column === "history" ? "open" : column);
  }
  return next;
}

export function withDocumentRevision(params: URLSearchParams, revisionId: string | null): URLSearchParams {
  const next = new URLSearchParams(params);
  const column = readDocumentColumn(params);
  next.delete(legacyDocumentVersionParam);
  if (revisionId == null) {
    next.delete(documentRevisionParam);
  } else {
    next.set(documentRevisionParam, revisionId);
    next.delete(documentModeParam);
  }
  writeDocumentColumn(next, column);
  return next;
}

export function withDocumentColumn(params: URLSearchParams, column: DocumentColumn): URLSearchParams {
  const next = new URLSearchParams(params);
  writeDocumentColumn(next, column);
  return next;
}

// Drops what the page does not show: a mode the viewer may not use, a mode
// beside a revision, and values that restate a default.
export function normalizeDocumentSearch(
  params: URLSearchParams,
  modes: readonly DocumentMode[],
): URLSearchParams {
  const next = new URLSearchParams(params);
  const mode = readDocumentMode(params);
  writeDocumentMode(next, modes.includes(mode) ? mode : "viewing");
  writeDocumentColumn(next, readDocumentColumn(params));
  return next;
}

// The document list keeps its filters in the search the details page was
// opened with. The revision, mode, and column belong to the details page only.
export function documentListSearch(search: string): string {
  const params = new URLSearchParams(search);
  params.delete(documentRevisionParam);
  params.delete(legacyDocumentVersionParam);
  params.delete(documentModeParam);
  params.delete(documentColumnParam);
  const next = params.toString();
  return next === "" ? "" : `?${next}`;
}
