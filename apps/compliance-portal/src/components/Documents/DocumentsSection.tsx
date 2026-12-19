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

import { CaretRightIcon, FileTextIcon, LockSimpleIcon } from "@phosphor-icons/react";
import { ButtonLink } from "@probo/ui/src/v2/Button/ButtonLink";
import { ErrorBoundary } from "@probo/ui/src/v2/ErrorBoundary/ErrorBoundary";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";
import { Link as RouterLink } from "react-router";

import { InlineErrorCard } from "#/components/errors/InlineErrorCard";
import { HomeSection } from "#/components/HomeSection/HomeSection";
import { useLocalizedPath } from "#/lib/i18n/useLocale";

import type { DocumentsSection_compliancePortal$key } from "./__generated__/DocumentsSection_compliancePortal.graphql";

const PREVIEW_DOCUMENT_LIMIT = 6;

const documentsSectionFragment = graphql`
  fragment DocumentsSection_compliancePortal on CompliancePortal @throwOnFieldError {
    documents(first: 6) {
      edges {
        node {
          id
          title
          isUserAuthorized
        }
      }
    }
    audits(first: 6) {
      edges {
        node {
          id
          name
          frameworks {
            name
          }
          reportFiles {
            id
            fileName
            isUserAuthorized
          }
        }
      }
    }
    compliancePortalFiles(first: 6) {
      edges {
        node {
          id
          name
          isUserAuthorized
        }
      }
    }
  }
`;

interface DocumentsSectionProps {
  compliancePortalKey: DocumentsSection_compliancePortal$key;
}

interface PreviewDocumentItem {
  id: string;
  title: string;
  isAuthorized: boolean;
}

export function DocumentsSection({ compliancePortalKey }: DocumentsSectionProps) {
  const { t } = useTranslation();

  return (
    <ErrorBoundary
      fallback={(
        <HomeSection title={t("home.sections.documents")}>
          <InlineErrorCard onRetry={() => window.location.reload()} />
        </HomeSection>
      )}
    >
      <DocumentsSectionContent compliancePortalKey={compliancePortalKey} />
    </ErrorBoundary>
  );
}

function DocumentsSectionContent({ compliancePortalKey }: DocumentsSectionProps) {
  const { t } = useTranslation();
  const localizedPath = useLocalizedPath();
  const data = useFragment(documentsSectionFragment, compliancePortalKey);

  const items: PreviewDocumentItem[] = [];

  for (const edge of data.audits.edges) {
    const audit = edge.node;
    const label = audit.name || audit.frameworks.map(fw => fw.name).join(", ");
    for (const report of audit.reportFiles) {
      items.push({
        id: `report:${report.id}`,
        title: label ? `${label} — ${report.fileName}` : report.fileName,
        isAuthorized: report.isUserAuthorized,
      });
    }
  }

  for (const edge of data.documents.edges) {
    items.push({
      id: `doc:${edge.node.id}`,
      title: edge.node.title,
      isAuthorized: edge.node.isUserAuthorized,
    });
  }

  for (const edge of data.compliancePortalFiles.edges) {
    items.push({
      id: `file:${edge.node.id}`,
      title: edge.node.name,
      isAuthorized: edge.node.isUserAuthorized,
    });
  }

  const previewItems = items.slice(0, PREVIEW_DOCUMENT_LIMIT);
  const documentsPath = localizedPath("/documents");

  if (previewItems.length === 0) {
    return (
      <div className="flex justify-center pb-8">
        <ButtonLink
          to={documentsPath}
          variant="soft"
          color="neutral"
          highContrast
          size={2}
        >
          {t("home.compliance.viewDocuments")}
        </ButtonLink>
      </div>
    );
  }

  return (
    <HomeSection
      title={t("home.sections.documents")}
      action={(
        <ButtonLink to={documentsPath} variant="ghost" color="neutral" size={2}>
          {t("home.documents.viewAll")}
        </ButtonLink>
      )}
    >
      <div className="divide-y divide-sand-4 overflow-hidden rounded-5 border border-sand-6 bg-sand-1">
        {previewItems.map(item => (
          <RouterLink
            key={item.id}
            to={documentsPath}
            className="flex items-center justify-between gap-3 px-5 py-3.5 transition-colors hover:bg-sand-2"
          >
            <span className="flex min-w-0 items-center gap-2.5">
              <FileTextIcon className="size-4 shrink-0 text-sand-11" aria-hidden />
              <Text size={2} weight="medium" color="neutral" highContrast className="truncate">
                {item.title}
              </Text>
            </span>
            <span className="flex shrink-0 items-center gap-2 text-sand-11">
              {!item.isAuthorized && <LockSimpleIcon className="size-3.5" aria-hidden />}
              <CaretRightIcon className="size-4" aria-hidden />
            </span>
          </RouterLink>
        ))}
      </div>
      <div className="flex justify-center pt-2">
        <ButtonLink
          to={documentsPath}
          variant="soft"
          color="neutral"
          highContrast
          size={2}
        >
          {t("home.compliance.viewDocuments")}
        </ButtonLink>
      </div>
    </HomeSection>
  );
}
