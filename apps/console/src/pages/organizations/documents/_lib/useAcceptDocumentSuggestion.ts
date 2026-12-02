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
import { graphql } from "react-relay";

import type { useAcceptDocumentSuggestionMutation } from "#/__generated__/core/useAcceptDocumentSuggestionMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import type { DocumentThreadConnections } from "./documentThreadConnections";

const acceptDocumentSuggestionMutation = graphql`
  mutation useAcceptDocumentSuggestionMutation(
    $input: AcceptDocumentSuggestionInput!
    $connections: [ID!]!
  ) {
    acceptDocumentSuggestion(input: $input) {
      documentSuggestion {
        id
        status
        anchorStart
        anchorEnd
        ...DocumentSuggestionChangeList_suggestion
        thread {
          id @deleteEdge(connections: $connections)
          resolvedAt
          resolvedBy {
            id
            fullName
          }
        }
      }
    }
  }
`;

export function useAcceptDocumentSuggestion() {
  const { t } = useTranslation("organizations/documents");
  const [commit, isAccepting] = useMutation<useAcceptDocumentSuggestionMutation>(
    acceptDocumentSuggestionMutation,
    { errorToast: t("details.review.errors.accept") },
  );

  // FTR: The decision resolves the suggestion's thread: it leaves the open threads
  // and stays in the history.
  async function acceptDocumentSuggestion(suggestionId: string, threadConnections: DocumentThreadConnections) {
    await commit({
      variables: {
        input: { suggestionId },
        connections: [threadConnections.open],
      },
    });
  }

  return [acceptDocumentSuggestion, isAccepting] as const;
}
