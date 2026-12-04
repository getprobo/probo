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

import { relativeDateFormat } from "@probo/i18n";
import { CommentEditor } from "@probo/ui/src/RichEditor/CommentEditor";
import { ErrorBoundary } from "@probo/ui/src/v2/ErrorBoundary/ErrorBoundary";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { ApprovalComment_comment$key } from "#/__generated__/core/ApprovalComment_comment.graphql";

import { approvalComment } from "../variants";

const approvalCommentFragment = graphql`
  fragment ApprovalComment_comment on DocumentComment {
    content
    createdAt
    author {
      fullName
    }
  }
`;

interface ApprovalCommentProps {
  commentKey: ApprovalComment_comment$key;
}

export function ApprovalComment({ commentKey }: ApprovalCommentProps) {
  const comment = useFragment(approvalCommentFragment, commentKey);
  const { i18n, t } = useTranslation("approvals");
  const { root, header, content } = approvalComment();
  const time = relativeDateFormat(i18n.language, comment.createdAt) || t("comments.justNow");

  return (
    <div className={root()}>
      <div className={header()}>
        <Text size={1} weight="medium" className="truncate">
          {comment.author.fullName}
        </Text>
        <Text size={1} color="faint" className="shrink-0 whitespace-nowrap">
          {time}
        </Text>
      </div>
      <ErrorBoundary
        fallback={(
          <Text size={1} color="faint">
            {t("comments.contentError")}
          </Text>
        )}
      >
        <CommentEditor
          key={comment.content}
          className={content()}
          content={comment.content}
          controls={false}
          disabled
        />
      </ErrorBoundary>
    </div>
  );
}
