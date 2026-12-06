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

import type { useResolveDocumentCommentThreadMutation } from "#/__generated__/core/useResolveDocumentCommentThreadMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

const resolveDocumentCommentThreadMutation = graphql`
  mutation useResolveDocumentCommentThreadMutation(
    $input: ResolveDocumentCommentThreadInput!
    $connections: [ID!]!
  ) {
    resolveDocumentCommentThread(input: $input) {
      documentCommentThread {
        id @deleteEdge(connections: $connections)
      }
    }
  }
`;

// Resolves a thread the approver started. The section lists open threads
// only, so the thread leaves the list.
export function useResolveDocumentCommentThread() {
  const { t } = useTranslation("approvals");
  const [commit, isResolving] = useMutation<useResolveDocumentCommentThreadMutation>(
    resolveDocumentCommentThreadMutation,
    { errorToast: t("comments.errors.resolve") },
  );

  async function resolveDocumentCommentThread(threadId: string, connectionId: string) {
    await commit({
      variables: {
        input: { threadId },
        connections: [connectionId],
      },
    });
  }

  return [resolveDocumentCommentThread, isResolving] as const;
}
