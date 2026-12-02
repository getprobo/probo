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

import type { DocumentsPageQuery$variables } from "../__generated__/DocumentsPageQuery.graphql";

import type { DocumentTab } from "./useDocumentTab";

// FTR: Maps the active tab to the typed GraphQL visibility variable. "All" omits the
// filter (both public and restricted); the other tabs pin a single visibility so
// the server returns just that slice.
export function toQueryVariables(tab: DocumentTab): DocumentsPageQuery$variables {
  switch (tab) {
    case "public":
      return { visibility: "PUBLIC" };
    case "restricted":
      return { visibility: "RESTRICTED" };
    default:
      return { visibility: null };
  }
}
