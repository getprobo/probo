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
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableLink } from "@probo/ui/src/v2/Table/TableLink";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { RiskAnalysisListItem_riskAnalysis$key } from "#/__generated__/core/RiskAnalysisListItem_riskAnalysis.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { richEditorContentPlainText } from "#/pages/organizations/_lib/richEditorContent";

import { riskDialog, risksPage } from "../../variants";
import { riskAnalysisPeriod } from "../variants";

import { formatMatrixSize } from "./matrixSize";
import { RiskAnalysisActions } from "./RiskAnalysisActions";

const riskAnalysisListItemFragment = graphql`
  fragment RiskAnalysisListItem_riskAnalysis on RiskAnalysis {
    id
    name
    description
    period {
      start
      end
    }
    matrixSize {
      rows
      cols
    }
    createdAt
    ...RiskAnalysisActions_riskAnalysis
  }
`;

interface RiskAnalysisListItemProps {
  riskAnalysisKey: RiskAnalysisListItem_riskAnalysis$key;
  connectionId: string;
}

export function RiskAnalysisListItem({ riskAnalysisKey, connectionId }: RiskAnalysisListItemProps) {
  const { i18n } = useTranslation();
  const organizationId = useOrganizationId();
  const riskAnalysis = useFragment(riskAnalysisListItemFragment, riskAnalysisKey);
  const { period, matrixSize, createdAt } = riskAnalysis;
  const formatDay = (date: string | null | undefined) => date ? dateFormat(i18n.language, date) : "—";
  const { nameCell, name } = risksPage();
  const { clamp } = riskDialog();

  return (
    <TableRow align="center" interactive>
      <TableRowHeaderCell className={nameCell()}>
        <TableLink
          to={`/organizations/${organizationId}/risk-management/risk-analyses/${riskAnalysis.id}/mitigations`}
          className={name()}
        >
          {riskAnalysis.name}
        </TableLink>
      </TableRowHeaderCell>
      <TableCell>
        {(() => {
          const plain = richEditorContentPlainText(riskAnalysis.description ?? "");
          return (
            <Text size={2} className={clamp()} title={plain || undefined}>
              {plain || "—"}
            </Text>
          );
        })()}
      </TableCell>
      <TableCell>
        {period && (period.start || period.end)
          ? (
              <div className={riskAnalysisPeriod()}>
                <Text size={2}>{`${formatDay(period.start)} –`}</Text>
                <Text size={2}>{formatDay(period.end)}</Text>
              </div>
            )
          : <Text size={2}>—</Text>}
      </TableCell>
      <TableCell>
        <Text size={2}>{formatMatrixSize(matrixSize.rows, matrixSize.cols)}</Text>
      </TableCell>
      <TableCell>
        <Text size={2}>{formatDay(createdAt)}</Text>
      </TableCell>
      <TableCell interactive justify="end">
        <RiskAnalysisActions riskAnalysisKey={riskAnalysis} connectionId={connectionId} />
      </TableCell>
    </TableRow>
  );
}
