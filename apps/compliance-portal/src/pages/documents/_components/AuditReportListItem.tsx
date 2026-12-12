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

import { graphql, useFragment } from "react-relay";

import { useLocalizedPath } from "#/lib/i18n/useLocale";

import { useDocumentSelection } from "../_lib/DocumentSelectionContext";
import { useRequestReportAccess } from "../_lib/useAccessRequest";

import type { AuditReportListItem_audit$key } from "./__generated__/AuditReportListItem_audit.graphql";
import { DocumentEntry } from "./DocumentEntry";

const auditReportListItemFragment = graphql`
  fragment AuditReportListItem_audit on Audit @throwOnFieldError {
    frameworks {
      name
    }
    reportFiles {
      id
      alias
      fileName
      isUserAuthorized
      access {
        status
      }
    }
  }
`;

interface AuditReportListItemProps {
  auditKey: AuditReportListItem_audit$key;
}

interface AuditReportEntryProps {
  frameworkTitle: string;
  report: {
    readonly id: string;
    readonly alias: string | null | undefined;
    readonly fileName: string;
    readonly isUserAuthorized: boolean;
    readonly access: { readonly status: string } | null | undefined;
  };
}

function AuditReportEntry({ frameworkTitle, report }: AuditReportEntryProps) {
  const localizedPath = useLocalizedPath();
  const { requestAccess, isRequesting } = useRequestReportAccess(report.id);
  const { isSelected, toggle } = useDocumentSelection();

  return (
    <DocumentEntry
      title={frameworkTitle || report.fileName}
      meta={report.fileName}
      selectionLabel={frameworkTitle ? `${frameworkTitle} - ${report.fileName}` : report.fileName}
      isAuthorized={report.isUserAuthorized}
      requested={report.access?.status === "REQUESTED"}
      viewHref={localizedPath(`/documents/${encodeURIComponent(report.alias ?? report.id)}`)}
      onGetAccess={requestAccess}
      isRequesting={isRequesting}
      selected={isSelected(report.id)}
      onSelectedChange={() => toggle(report.id)}
    />
  );
}

// Renders one entry per report file on the audit. Renders nothing when the
// audit has no report files.
export function AuditReportListItem({ auditKey }: AuditReportListItemProps) {
  const audit = useFragment(auditReportListItemFragment, auditKey);

  if (audit.reportFiles.length === 0) {
    return null;
  }

  const frameworkTitle = audit.frameworks.map(framework => framework.name).join(", ");

  return (
    <>
      {audit.reportFiles.map(report => (
        <AuditReportEntry
          key={report.id}
          frameworkTitle={frameworkTitle}
          report={report}
        />
      ))}
    </>
  );
}
