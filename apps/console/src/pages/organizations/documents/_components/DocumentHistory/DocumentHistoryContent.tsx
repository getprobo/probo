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

import { ErrorBoundary } from "@probo/ui/src/v2/ErrorBoundary/ErrorBoundary";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { Suspense, useEffect, useLayoutEffect } from "react";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, useLazyLoadQuery, usePreloadedQuery } from "react-relay";

import type { DocumentHistoryContentQuery } from "#/__generated__/core/DocumentHistoryContentQuery.graphql";
import type { DocumentHistoryContentSnapshotQuery } from "#/__generated__/core/DocumentHistoryContentSnapshotQuery.graphql";
import { isNotFoundError } from "#/lib/relay/errors";

import { DocumentReadOnlyContent } from "../DocumentEditor/DocumentReadOnlyContent";

export const documentHistoryContentQuery = graphql`
  query DocumentHistoryContentQuery($documentId: ID!, $revisionId: ID!) {
    node(id: $documentId) {
      __typename
      ... on Document {
        id
        orientation
        revision(id: $revisionId) {
          id
          versions @required(action: THROW) {
            id
            orientation
            content {
              prosemirror @required(action: THROW)
            }
            # The sidebar's properties, more details, approvers, and signatories read this query too.
            # eslint-disable-next-line relay/must-colocate-fragment-spreads
            ...DocumentPropertiesSection_version
            # eslint-disable-next-line relay/must-colocate-fragment-spreads
            ...DocumentMoreDetailsSection_version
            # eslint-disable-next-line relay/must-colocate-fragment-spreads
            ...DocumentPeopleSections_version
          }
          # The toolbar label reads this query too, to share its request.
          # eslint-disable-next-line relay/must-colocate-fragment-spreads
          ...DocumentHistoryLabel_revision
        }
      }
    }
  }
`;

// Replaying the document at a revision is costly, so it is read only for a
// revision no version tags: a tagged revision shows the version content.
const documentHistoryContentSnapshotQuery = graphql`
  query DocumentHistoryContentSnapshotQuery($documentId: ID!, $revisionId: ID!) {
    node(id: $documentId) {
      __typename
      ... on Document {
        revision(id: $revisionId) {
          snapshot @required(action: THROW) {
            content {
              prosemirror @required(action: THROW)
            }
          }
        }
      }
    }
  }
`;

interface DocumentHistoryContentProps {
  queryRef: PreloadedQuery<DocumentHistoryContentQuery>;
  documentId: string;
  // Must be stable: a new callback rebuilds the editor.
  onPages: (pages: number) => void;
  // Reports the orientation of the revision on screen for every revision: the
  // version that tags it, or the live document when no version does.
  onOrientation: (orientation: string) => void;
  // A revision of another document, or an id the server reports as not
  // found, falls back to the live document.
  onMissing: () => void;
}

// A previous revision, read only, laid out on pages like the live document.
export function DocumentHistoryContent(props: DocumentHistoryContentProps) {
  const { t } = useTranslation("organizations/documents");

  return (
    <ErrorBoundary
      fallback={error => isNotFoundError(error)
        ? <DocumentHistoryMissing onMissing={props.onMissing} />
        : <Text size={2} color="faint">{t("details.history.openError")}</Text>}
    >
      <Suspense fallback={<Text size={2} color="faint">{t("details.editor.loading")}</Text>}>
        <DocumentHistoryContentLoaded {...props} />
      </Suspense>
    </ErrorBoundary>
  );
}

function DocumentHistoryContentLoaded({
  queryRef,
  documentId,
  onPages,
  onOrientation,
  onMissing,
}: DocumentHistoryContentProps) {
  const data = usePreloadedQuery<DocumentHistoryContentQuery>(documentHistoryContentQuery, queryRef);
  const document = data.node.__typename === "Document" && data.node.id === documentId
    ? data.node
    : null;
  const revision = document?.revision ?? null;
  const version = revision?.versions.at(-1) ?? null;
  const orientation = version?.orientation ?? document?.orientation ?? null;

  useLayoutEffect(() => {
    if (orientation != null) {
      onOrientation(orientation);
    }
  }, [onOrientation, orientation]);

  if (revision == null) {
    return <DocumentHistoryMissing onMissing={onMissing} />;
  }

  if (version == null) {
    return (
      <DocumentHistorySnapshot
        documentId={documentId}
        revisionId={revision.id}
        orientation={orientation ?? ""}
        onPages={onPages}
        onMissing={onMissing}
      />
    );
  }

  return (
    <DocumentReadOnlyContent
      key={revision.id}
      content={version.content.prosemirror}
      orientation={version.orientation}
      onPages={onPages}
    />
  );
}

function DocumentHistorySnapshot({
  documentId,
  revisionId,
  orientation,
  onPages,
  onMissing,
}: {
  documentId: string;
  revisionId: string;
  orientation: string;
  onPages: (pages: number) => void;
  onMissing: () => void;
}) {
  const data = useLazyLoadQuery<DocumentHistoryContentSnapshotQuery>(
    documentHistoryContentSnapshotQuery,
    { documentId, revisionId },
  );
  const revision = data.node.__typename === "Document" ? data.node.revision : null;

  if (revision == null) {
    return <DocumentHistoryMissing onMissing={onMissing} />;
  }

  return (
    <DocumentReadOnlyContent
      key={revisionId}
      content={revision.snapshot.content.prosemirror}
      orientation={orientation}
      onPages={onPages}
    />
  );
}

function DocumentHistoryMissing({ onMissing }: { onMissing: () => void }) {
  useEffect(() => {
    onMissing();
  }, [onMissing]);

  return null;
}
