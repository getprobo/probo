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

import { CardSkeleton } from "@probo/ui/src/v2/Card/CardSkeleton";
import { ErrorBoundary } from "@probo/ui/src/v2/ErrorBoundary/ErrorBoundary";
import { Suspense } from "react";
import { graphql, type PreloadedQuery, useFragment, usePreloadedQuery } from "react-relay";

import type { DocumentHistoryContentQuery } from "#/__generated__/core/DocumentHistoryContentQuery.graphql";
import type { DocumentPeopleSections_document$key } from "#/__generated__/core/DocumentPeopleSections_document.graphql";
import type { DocumentPeopleSections_version$key } from "#/__generated__/core/DocumentPeopleSections_version.graphql";

import { DocumentApprovalsSection } from "./DocumentApprovalsSection";
import { documentHistoryContentQuery } from "./DocumentHistory/DocumentHistoryContent";
import { DocumentSignatoriesSection } from "./DocumentSignatoriesSection";

const documentPeopleSectionsFragment = graphql`
  fragment DocumentPeopleSections_document on Document {
    id
    ...DocumentApprovalsSection_document
    ...DocumentSignatoriesSection_document
  }
`;

const documentPeopleSectionsVersionFragment = graphql`
  fragment DocumentPeopleSections_version on DocumentVersion {
    document @required(action: THROW) {
      id
    }
    ...DocumentApprovalsSectionVersion_version
    ...DocumentSignatoriesSectionList_version @arguments(filter: {}, baseFilter: {})
  }
`;

interface DocumentPeopleSectionsProps {
  documentKey: DocumentPeopleSections_document$key;
  // Whether a previous revision is on screen. Its query may still be loading.
  viewingRevision: boolean;
  revisionQueryRef: PreloadedQuery<DocumentHistoryContentQuery> | null;
}

// The approvers and signatories of the version on screen: the live
// document's, or those of the version tagging the previous revision shown in
// its place. A revision no version tags shows the live document's.
export function DocumentPeopleSections({
  documentKey,
  viewingRevision,
  revisionQueryRef,
}: DocumentPeopleSectionsProps) {
  const document = useFragment(documentPeopleSectionsFragment, documentKey);

  if (!viewingRevision) {
    return (
      <>
        <DocumentApprovalsSection documentKey={document} />
        <DocumentSignatoriesSection documentKey={document} />
      </>
    );
  }

  if (revisionQueryRef == null) {
    return <DocumentPeopleSectionsSkeleton />;
  }

  return (
    <ErrorBoundary fallback={null}>
      <Suspense fallback={<DocumentPeopleSectionsSkeleton />}>
        <DocumentPeopleSectionsLoaded documentKey={documentKey} queryRef={revisionQueryRef} />
      </Suspense>
    </ErrorBoundary>
  );
}

function DocumentPeopleSectionsLoaded({
  documentKey,
  queryRef,
}: {
  documentKey: DocumentPeopleSections_document$key;
  queryRef: PreloadedQuery<DocumentHistoryContentQuery>;
}) {
  const data = usePreloadedQuery<DocumentHistoryContentQuery>(documentHistoryContentQuery, queryRef);
  const version = data.node.__typename === "Document" ? data.node.revision?.versions.at(-1) ?? null : null;

  return (
    <DocumentPeopleSectionsVersion
      documentKey={documentKey}
      versionKey={version}
    />
  );
}

function DocumentPeopleSectionsVersion({
  documentKey,
  versionKey,
}: {
  documentKey: DocumentPeopleSections_document$key;
  versionKey: DocumentPeopleSections_version$key | null;
}) {
  const document = useFragment(documentPeopleSectionsFragment, documentKey);
  const version = useFragment(documentPeopleSectionsVersionFragment, versionKey);

  // The editor falls back to the live document for a revision of another
  // document, and so do the cards.
  const shown = version != null && version.document.id === document.id ? version : null;

  return (
    <>
      <DocumentApprovalsSection documentKey={document} versionKey={shown} />
      <DocumentSignatoriesSection documentKey={document} versionKey={shown} />
    </>
  );
}

function DocumentPeopleSectionsSkeleton() {
  return (
    <>
      <CardSkeleton size={4} />
      <CardSkeleton size={4} />
    </>
  );
}
