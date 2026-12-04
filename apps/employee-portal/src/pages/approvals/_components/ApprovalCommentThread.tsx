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

import { Button } from "@probo/ui/src/v2/Button/Button";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, usePaginationFragment } from "react-relay";

import type { ApprovalCommentThread_thread$key } from "#/__generated__/core/ApprovalCommentThread_thread.graphql";
import type { ApprovalCommentThreadCommentsPaginationQuery } from "#/__generated__/core/ApprovalCommentThreadCommentsPaginationQuery.graphql";

import { useCreateDocumentComment } from "../_lib/useCreateDocumentComment";
import { useResolveDocumentCommentThread } from "../_lib/useResolveDocumentCommentThread";
import { approvalCommentThread } from "../variants";

import { ApprovalComment } from "./ApprovalComment";
import { ApprovalCommentForm } from "./ApprovalCommentForm";

const commentsPageSize = 20;

const approvalCommentThreadFragment = graphql`
  fragment ApprovalCommentThread_thread on DocumentCommentThread
  @refetchable(queryName: "ApprovalCommentThreadCommentsPaginationQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    after: { type: "CursorKey" }
  ) {
    id
    anchorQuote
    suggestionId
    canComment: permission(action: "core:document:comment")
    canResolve: permission(action: "core:document:comment-resolve")
    comments(first: $first, after: $after)
    @connection(key: "ApprovalCommentThread_comments", filters: []) {
      __id
      edges {
        node {
          id
          ...ApprovalComment_comment
        }
      }
    }
  }
`;

interface ApprovalCommentThreadProps {
  threadKey: ApprovalCommentThread_thread$key;
  // The section's open-threads connection, which a resolved thread leaves.
  threadsConnectionId: string;
}

export function ApprovalCommentThread({ threadKey, threadsConnectionId }: ApprovalCommentThreadProps) {
  const { data: thread, loadNext, hasNext, isLoadingNext } = usePaginationFragment<
    ApprovalCommentThreadCommentsPaginationQuery,
    ApprovalCommentThread_thread$key
  >(approvalCommentThreadFragment, threadKey);
  const { t } = useTranslation("approvals");
  const [replying, setReplying] = useState(false);
  const [createDocumentComment] = useCreateDocumentComment();
  const [resolveDocumentCommentThread, isResolving] = useResolveDocumentCommentThread();
  const { root, quote, comments, actions } = approvalCommentThread();
  // A suggestion's thread is closed by deciding the suggestion in the console.
  const canResolve = thread.canResolve && thread.suggestionId == null;

  return (
    <div className={root()}>
      {thread.anchorQuote !== "" && (
        <Text size={1} className={quote()}>
          {thread.anchorQuote}
        </Text>
      )}
      <div className={comments()}>
        {thread.comments.edges.map(({ node }) => (
          <ApprovalComment key={node.id} commentKey={node} />
        ))}
        {hasNext && (
          <Button
            size={1}
            variant="ghost"
            color="neutral"
            className="self-start"
            loading={isLoadingNext}
            onClick={() => loadNext(commentsPageSize)}
          >
            {t("comments.loadMoreReplies")}
          </Button>
        )}
      </div>
      {replying
        ? (
            <ApprovalCommentForm
              autoFocus
              label={t("comments.reply")}
              placeholder={t("comments.replyPlaceholder")}
              submitLabel={t("comments.send")}
              onCancel={() => setReplying(false)}
              onSubmit={async (content) => {
                // While older replies are not loaded, the reply goes to the
                // last page instead of showing before them.
                await createDocumentComment(thread.id, content, hasNext ? null : thread.comments.__id);
                setReplying(false);
              }}
            />
          )
        : (thread.canComment || canResolve) && (
            <div className={actions()}>
              {thread.canComment && (
                <Button size={1} variant="ghost" color="neutral" onClick={() => setReplying(true)}>
                  {t("comments.reply")}
                </Button>
              )}
              {canResolve && (
                <Button
                  size={1}
                  variant="ghost"
                  color="neutral"
                  loading={isResolving}
                  onClick={() => {
                    void resolveDocumentCommentThread(thread.id, threadsConnectionId).catch(() => {
                      // The mutation already shows an error toast.
                    });
                  }}
                >
                  {t("comments.resolve")}
                </Button>
              )}
            </div>
          )}
    </div>
  );
}
