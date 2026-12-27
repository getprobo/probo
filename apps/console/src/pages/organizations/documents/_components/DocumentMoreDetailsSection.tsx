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

import { dateFormat } from "@probo/i18n";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { CardSkeleton } from "@probo/ui/src/v2/Card/CardSkeleton";
import { ErrorBoundary } from "@probo/ui/src/v2/ErrorBoundary/ErrorBoundary";
import { DateField } from "@probo/ui/src/v2/form/DateField";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { Suspense } from "react";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, useFragment, usePreloadedQuery } from "react-relay";

import type { DocumentHistoryContentQuery } from "#/__generated__/core/DocumentHistoryContentQuery.graphql";
import type { DocumentMoreDetailsSection_document$key } from "#/__generated__/core/DocumentMoreDetailsSection_document.graphql";
import type { DocumentMoreDetailsSection_version$key } from "#/__generated__/core/DocumentMoreDetailsSection_version.graphql";

import { useUpdateDocument } from "../_lib/useUpdateDocument";
import { documentProperties } from "../variants";

import { documentHistoryContentQuery } from "./DocumentHistory/DocumentHistoryContent";

const documentMoreDetailsSectionFragment = graphql`
  fragment DocumentMoreDetailsSection_document on Document {
    id
    effectiveDate
    status
    writeMode
    canUpdate: permission(action: "core:document:update")
    pendingApprovalVersion {
      id
    }
  }
`;

const documentMoreDetailsSectionVersionFragment = graphql`
  fragment DocumentMoreDetailsSection_version on DocumentVersion {
    document @required(action: THROW) {
      id
    }
    effectiveDate
  }
`;

interface DocumentMoreDetailsSectionProps {
  documentKey: DocumentMoreDetailsSection_document$key;
  viewingRevision: boolean;
  revisionQueryRef: PreloadedQuery<DocumentHistoryContentQuery> | null;
}

export function DocumentMoreDetailsSection({
  documentKey,
  viewingRevision,
  revisionQueryRef,
}: DocumentMoreDetailsSectionProps) {
  if (!viewingRevision) {
    return <DocumentMoreDetailsSectionCard documentKey={documentKey} versionKey={null} />;
  }

  if (revisionQueryRef == null) {
    return <CardSkeleton size={4} />;
  }

  return (
    <ErrorBoundary fallback={null}>
      <Suspense fallback={<CardSkeleton size={4} />}>
        <DocumentMoreDetailsSectionLoaded documentKey={documentKey} queryRef={revisionQueryRef} />
      </Suspense>
    </ErrorBoundary>
  );
}

function DocumentMoreDetailsSectionLoaded({
  documentKey,
  queryRef,
}: {
  documentKey: DocumentMoreDetailsSection_document$key;
  queryRef: PreloadedQuery<DocumentHistoryContentQuery>;
}) {
  const data = usePreloadedQuery<DocumentHistoryContentQuery>(documentHistoryContentQuery, queryRef);
  const version = data.node.__typename === "Document" ? data.node.revision?.versions.at(-1) ?? null : null;

  return (
    <DocumentMoreDetailsSectionCard
      documentKey={documentKey}
      versionKey={version}
    />
  );
}

function DocumentMoreDetailsSectionCard({
  documentKey,
  versionKey,
}: {
  documentKey: DocumentMoreDetailsSection_document$key;
  versionKey: DocumentMoreDetailsSection_version$key | null;
}) {
  const document = useFragment(documentMoreDetailsSectionFragment, documentKey);
  const version = useFragment(documentMoreDetailsSectionVersionFragment, versionKey);
  const shownVersion = version != null && version.document.id === document.id ? version : null;
  const { t, i18n } = useTranslation("organizations/documents");
  const [updateDocument, isUpdating] = useUpdateDocument();
  const { root, field, value } = documentProperties();
  const pending = document.pendingApprovalVersion != null;
  const locked = !document.canUpdate || document.status === "ARCHIVED" || pending || shownVersion != null;
  const canEditFields = !locked && document.writeMode !== "GENERATED";
  const effectiveDate = shownVersion != null ? shownVersion.effectiveDate : document.effectiveDate;

  if (!canEditFields && effectiveDate == null) {
    return null;
  }

  function saveEffectiveDate(next: string) {
    if (next === toInputDate(document.effectiveDate)) {
      return;
    }

    void updateDocument({
      variables: {
        input: {
          id: document.id,
          effectiveDate: next ? `${next}T00:00:00Z` : null,
        },
      },
    }).catch(() => {
      // Error toast is already shown by useMutation.
    });
  }

  return (
    <Card variant="soft" size={2}>
      <div className={root()}>
        <Heading level={2} size={2} weight="medium">
          {t("details.moreDetails.title")}
        </Heading>
        <div className={field()}>
          <Text size={1} weight="medium">
            {t("details.moreDetails.effectiveDate")}
          </Text>
          {canEditFields
            ? (
                <DateField
                  size={1}
                  aria-label={t("details.moreDetails.effectiveDate")}
                  value={toInputDate(document.effectiveDate)}
                  locale={i18n.language}
                  disabled={isUpdating}
                  nullable
                  onValueChange={saveEffectiveDate}
                />
              )
            : (
                <Text size={1} highContrast className={value()}>
                  {dateFormat(i18n.language, toInputDate(effectiveDate))}
                </Text>
              )}
        </div>
      </div>
    </Card>
  );
}

function toInputDate(value: string | null | undefined) {
  if (value == null || value === "") {
    return "";
  }
  return value.split("T")[0] ?? "";
}
