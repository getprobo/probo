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

import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Code } from "@probo/ui/src/v2/typography/Code";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { graphql } from "relay-runtime";

import type { AuditLogEntryChangesQuery } from "#/__generated__/iam/AuditLogEntryChangesQuery.graphql";

import { auditLogChangeColor } from "../../_lib/auditLogEntry";
import { auditLogEntryChanges } from "../variants";

export const auditLogEntryChangesQuery = graphql`
  query AuditLogEntryChangesQuery($entryId: ID!) {
    entry: node(id: $entryId) @required(action: THROW) {
      __typename
      ... on AuditLogEntry {
        changes @required(action: THROW) {
          changeType
          resourceType
          resourceId
          before
          after
        }
      }
    }
  }
`;

const AUDIT_LOG_NS = "iam/organizations/audit-log";

interface AuditLogEntryChangesProps {
  queryRef: PreloadedQuery<AuditLogEntryChangesQuery>;
}

export function AuditLogEntryChanges({ queryRef }: AuditLogEntryChangesProps) {
  const { t } = useTranslation(AUDIT_LOG_NS);
  const { entry } = usePreloadedQuery<AuditLogEntryChangesQuery>(auditLogEntryChangesQuery, queryRef);
  const { root, change, target, value, json } = auditLogEntryChanges();

  if (entry.__typename !== "AuditLogEntry" || entry.changes.length === 0) {
    return null;
  }

  return (
    <section className={root()}>
      <Heading level={3} size={2} weight="medium" highContrast>
        {t("auditLogPage.entry.changes")}
      </Heading>
      {entry.changes.map((item, index) => (
        <div key={index} className={change()}>
          <div className={target()}>
            <Badge variant="soft" size={1} color={auditLogChangeColor(item.changeType)}>
              {t(`auditLogPage.changeTypes.${item.changeType}`)}
            </Badge>
            <Text size={2} highContrast>{item.resourceType}</Text>
            <Code size={1} variant="ghost">{item.resourceId}</Code>
          </div>
          {item.before != null && (
            <div className={value()}>
              <Text size={1} color="faint">{t("auditLogPage.entry.before")}</Text>
              <pre className={json()}>{JSON.stringify(item.before, null, 2)}</pre>
            </div>
          )}
          {item.after != null && (
            <div className={value()}>
              <Text size={1} color="faint">{t("auditLogPage.entry.after")}</Text>
              <pre className={json()}>{JSON.stringify(item.after, null, 2)}</pre>
            </div>
          )}
        </div>
      ))}
    </section>
  );
}
