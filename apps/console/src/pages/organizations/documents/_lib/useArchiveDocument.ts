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

import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { useArchiveDocumentMutation } from "#/__generated__/core/useArchiveDocumentMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

// FTR: An archived document is read-only, so the refreshed fragments drop the page
// back to viewing.
const archiveDocumentMutation = graphql`
  mutation useArchiveDocumentMutation($input: ArchiveDocumentInput!) {
    archiveDocument(input: $input) {
      document {
        id
        ...DocumentDetails_document
      }
    }
  }
`;

export function useArchiveDocument() {
  const { t } = useTranslation("organizations/documents");
  return useMutation<useArchiveDocumentMutation>(archiveDocumentMutation, {
    errorToast: t("details.actions.errors.archive"),
    successMessage: t("details.actions.messages.archived"),
  });
}
