// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import { CaretRightIcon } from "@phosphor-icons/react";
import { dateFormat, relativeDateFormat } from "@probo/i18n";
import { Markdown } from "@probo/ui";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { TableButton } from "@probo/ui/src/v2/Table/TableButton";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { ThirdPartyRiskAssessmentListItem_assessment$key } from "#/__generated__/core/ThirdPartyRiskAssessmentListItem_assessment.graphql";
import { RiskLevelBadge } from "#/components/risks/RiskLevelBadge";
import { consoleMarkdownImageOrigins } from "#/lib/markdownImageOrigins";

import { riskAssessmentListItem } from "../variants";

const riskAssessmentFragment = graphql`
  fragment ThirdPartyRiskAssessmentListItem_assessment on ThirdPartyRiskAssessment {
    createdAt
    expiresAt
    dataSensitivity
    businessImpact
    notes
  }
`;

interface ThirdPartyRiskAssessmentListItemProps {
  assessmentKey: ThirdPartyRiskAssessmentListItem_assessment$key;
}

export function ThirdPartyRiskAssessmentListItem({ assessmentKey }: ThirdPartyRiskAssessmentListItemProps) {
  const { t, i18n } = useTranslation();
  const assessment = useFragment(riskAssessmentFragment, assessmentKey);
  const [expanded, setExpanded] = useState(false);
  const notesId = useId();
  const isExpired = new Date(assessment.expiresAt) < new Date();
  const { toggle, caret, expires, notesCell, notes } = riskAssessmentListItem({ expanded });

  return (
    <>
      <TableRow align="center" interactive>
        <TableRowHeaderCell>
          <TableButton
            className={toggle()}
            aria-expanded={expanded}
            aria-controls={expanded ? notesId : undefined}
            onClick={() => setExpanded(current => !current)}
          >
            <CaretRightIcon className={caret()} aria-hidden />
            {dateFormat(i18n.language, assessment.createdAt)}
          </TableButton>
        </TableRowHeaderCell>
        <TableCell>
          <div className={expires()}>
            <Text size={2}>{relativeDateFormat(i18n.language, assessment.expiresAt)}</Text>
            {isExpired && <Badge>{t("thirdPartyRiskAssessmentListItem.expired")}</Badge>}
          </div>
        </TableCell>
        <TableCell>
          {assessment.dataSensitivity === "NONE"
            ? <Badge>{t("ui.risk.severity.none")}</Badge>
            : <RiskLevelBadge level={assessment.dataSensitivity} />}
        </TableCell>
        <TableCell>
          <RiskLevelBadge level={assessment.businessImpact} />
        </TableCell>
      </TableRow>
      {expanded && (
        <TableRow id={notesId}>
          <TableCell colSpan={4} className={notesCell()}>
            <div className={notes()}>
              <Text size={2} weight="medium" highContrast>{t("thirdPartyRiskAssessmentListItem.notes")}</Text>
              {assessment.notes
                ? <Markdown content={assessment.notes} allowedImageOrigins={consoleMarkdownImageOrigins()} />
                : <Text size={2}>{t("thirdPartyRiskAssessmentListItem.noNotes")}</Text>}
            </div>
          </TableCell>
        </TableRow>
      )}
    </>
  );
}
