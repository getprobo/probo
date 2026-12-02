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
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, usePaginationFragment } from "react-relay";

import type { ApprovalCommentsSection_document$key } from "#/__generated__/core/ApprovalCommentsSection_document.graphql";
import type { ApprovalCommentsSectionPaginationQuery } from "#/__generated__/core/ApprovalCommentsSectionPaginationQuery.graphql";

import { useCreateDocumentCommentThread } from "../_lib/useCreateDocumentCommentThread";
import { usePdfSelectionQuote } from "../_lib/usePdfSelectionQuote";
import { approvalComments } from "../variants";

import { ApprovalCommentForm } from "./ApprovalCommentForm";
import { ApprovalCommentThread } from "./ApprovalCommentThread";

const threadsPageSize = 20;

// Open threads only: a resolved thread is history, and the console keeps it.
const approvalCommentsSectionFragment = graphql`
  fragment ApprovalCommentsSection_document on Document
  @refetchable(queryName: "ApprovalCommentsSectionPaginationQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    after: { type: "CursorKey" }
  ) {
    id
    writeMode
    canComment: permission(action: "core:document:comment")
    commentThreads(
      first: $first
      after: $after
      filter: { resolved: false }
    ) @connection(key: "ApprovalCommentsSection_commentThreads", filters: []) {
      __id
      edges {
        node {
          id
          ...ApprovalCommentThread_thread
        }
      }
    }
  }
`;

interface ApprovalCommentsSectionProps {
  documentKey: ApprovalCommentsSection_document$key;
  // Threads are anchored in the current text, so text selected in an older
  // version cannot start one.
  isCurrentVersion: boolean;
}

// Comment threads on a document the viewer must decide on. The server grants
// these rights only while the decision is pending.
export function ApprovalCommentsSection({ documentKey, isCurrentVersion }: ApprovalCommentsSectionProps) {
  const { data: document, loadNext, hasNext, isLoadingNext } = usePaginationFragment<
    ApprovalCommentsSectionPaginationQuery,
    ApprovalCommentsSection_document$key
  >(approvalCommentsSectionFragment, documentKey);
  const { t } = useTranslation("approvals");
  const [quote, clearQuote] = usePdfSelectionQuote();
  const [createDocumentCommentThread] = useCreateDocumentCommentThread();
  const { root, header, threads, quote: quoteSlot } = approvalComments();
  // Generated documents are rebuilt from their records, so they take no
  // comments.
  const canComment = document.canComment && document.writeMode !== "GENERATED";
  const canStartThread = canComment && isCurrentVersion;
  const connectionId = document.commentThreads.__id;

  return (
    <section className={root()} aria-label={t("comments.title")}>
      <div className={header()}>
        <Heading level={2} size={2} weight="medium">
          {t("comments.title")}
        </Heading>
        {canStartThread && quote == null && (
          <Text size={1} color="faint">
            {t("comments.selectText")}
          </Text>
        )}
        {canComment && !isCurrentVersion && (
          <Text size={1} color="faint">
            {t("comments.openCurrentVersion")}
          </Text>
        )}
      </div>
      {canStartThread && quote != null && (
        <>
          <Text size={1} className={quoteSlot()}>
            {quote}
          </Text>
          <ApprovalCommentForm
            autoFocus
            label={t("comments.new")}
            placeholder={t("comments.newPlaceholder")}
            submitLabel={t("comments.comment")}
            onCancel={clearQuote}
            onSubmit={async (content) => {
              await createDocumentCommentThread(document.id, quote, content, connectionId);
              clearQuote();
            }}
          />
        </>
      )}
      <div className={threads()}>
        {document.commentThreads.edges.length === 0
          ? (
              <Text size={1} color="faint">
                {t("comments.empty")}
              </Text>
            )
          : document.commentThreads.edges.map(({ node }) => (
              <ApprovalCommentThread
                key={node.id}
                threadKey={node}
                threadsConnectionId={connectionId}
              />
            ))}
        {hasNext && (
          <Button
            size={1}
            variant="ghost"
            color="neutral"
            className="self-start"
            loading={isLoadingNext}
            onClick={() => loadNext(threadsPageSize)}
          >
            {t("comments.loadMore")}
          </Button>
        )}
      </div>
    </section>
  );
}
