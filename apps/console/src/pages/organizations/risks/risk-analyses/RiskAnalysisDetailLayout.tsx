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

import { CaretLeftIcon, FileTextIcon, UploadSimpleIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { dateFormat } from "@probo/i18n";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { ButtonLink } from "@probo/ui/src/v2/Button/ButtonLink";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { TabsNav } from "@probo/ui/src/v2/Tabs/TabsNav";
import { TabsNavLink } from "@probo/ui/src/v2/Tabs/TabsNavLink";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import {
  ConnectionHandler,
  graphql,
  type PreloadedQuery,
  usePreloadedQuery,
} from "react-relay";
import { Outlet, useNavigate } from "react-router";

import type { RiskAnalysisDetailLayoutQuery } from "#/__generated__/core/RiskAnalysisDetailLayoutQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";

import { risksPage } from "../variants";

import { formatMatrixSize } from "./_components/matrixSize";
import { PublishRiskAnalysisDialog } from "./_components/PublishRiskAnalysisDialog";
import { RiskAnalysisActions } from "./_components/RiskAnalysisActions";
import { RiskAnalysisDescriptionSection } from "./_components/RiskAnalysisDescriptionSection";
import { riskAnalysisDetailSummary } from "./variants";

export const riskAnalysisDetailLayoutQuery = graphql`
  query RiskAnalysisDetailLayoutQuery($riskAnalysisId: ID!) {
    node(id: $riskAnalysisId) {
      __typename
      ... on RiskAnalysis {
        id
        name
        period {
          start
          end
        }
        matrixSize {
          rows
          cols
        }
        createdAt
        document {
          id
          defaultApprovers @required(action: THROW) {
            ...PublishListDialog_approver
          }
        }
        canPublish: permission(action: "risk-management:risk-analysis:publish")
        ...RiskAnalysisActions_riskAnalysis
        ...RiskAnalysisDescriptionSection_riskAnalysis
      }
    }
  }
`;

const RiskAnalysesConnectionKey = "RiskAnalysesPage_riskAnalyses";

interface RiskAnalysisDetailLayoutProps {
  queryRef: PreloadedQuery<RiskAnalysisDetailLayoutQuery>;
}

export function RiskAnalysisDetailLayout({ queryRef }: RiskAnalysisDetailLayoutProps) {
  const { i18n, t } = useTranslation();
  const organizationId = useOrganizationId();
  const navigate = useNavigate();
  const data = usePreloadedQuery<RiskAnalysisDetailLayoutQuery>(riskAnalysisDetailLayoutQuery, queryRef);
  const riskAnalysis = data.node;

  usePageTitle(
    riskAnalysis?.__typename === "RiskAnalysis"
      ? riskAnalysis.name
      : t("riskAnalysisDetailPage.title"),
  );

  if (riskAnalysis?.__typename !== "RiskAnalysis") {
    throw new NotFoundError("Risk analysis not found");
  }

  const { period, matrixSize, document } = riskAnalysis;
  const listUrl = `/organizations/${organizationId}/risk-management/risk-analyses`;
  const documentUrl = (documentId: string) =>
    `/organizations/${organizationId}/governance/documents/${documentId}`;
  const formatDay = (date: string | null | undefined) => date ? dateFormat(i18n.language, date) : "—";
  const properties = [
    {
      label: t("riskAnalysisDetailPage.fields.period"),
      value: period && (period.start || period.end) ? `${formatDay(period.start)} – ${formatDay(period.end)}` : "—",
    },
    {
      label: t("riskAnalysisDetailPage.fields.matrixSize"),
      value: formatMatrixSize(matrixSize.rows, matrixSize.cols),
    },
    { label: t("riskAnalysisDetailPage.fields.createdAt"), value: formatDay(riskAnalysis.createdAt) },
  ];
  const { root, back, header, intro, title, actions } = risksPage();
  const { body, meta, item } = riskAnalysisDetailSummary();

  return (
    <div className={root()}>
      <Link
        to={listUrl}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className={back()}
      >
        {t("riskAnalysesPage.title")}
      </Link>

      <div className={header()}>
        <div className={intro()}>
          <Heading level={1} size={6} weight="medium" highContrast className={title()}>
            {riskAnalysis.name}
          </Heading>
        </div>
        <div className={actions()}>
          {document?.id && (
            <ButtonLink
              to={documentUrl(document.id)}
              variant="soft"
              color="neutral"
              iconStart={<FileTextIcon />}
            >
              {t("riskAnalysisDetailPage.actions.document")}
            </ButtonLink>
          )}
          {riskAnalysis.canPublish && (
            <PublishRiskAnalysisDialog
              riskAnalysisId={riskAnalysis.id}
              defaultApprovers={document?.defaultApprovers ?? []}
              onPublished={documentId => void navigate(documentUrl(documentId))}
            >
              <Button variant="soft" color="neutral" iconStart={<UploadSimpleIcon />}>
                {t("riskAnalysisDetailPage.actions.publish")}
              </Button>
            </PublishRiskAnalysisDialog>
          )}
          <RiskAnalysisActions
            riskAnalysisKey={riskAnalysis}
            connectionId={ConnectionHandler.getConnectionID(organizationId, RiskAnalysesConnectionKey)}
            variant="soft"
            onDeleted={() => void navigate(listUrl)}
          />
        </div>
      </div>

      <Card size={3} variant="soft">
        <div className={body()}>
          <RiskAnalysisDescriptionSection riskAnalysisKey={riskAnalysis} />
          <dl className={meta()}>
            {properties.map(({ label, value }) => (
              <div key={label} className={item()}>
                <dt><Text size={1} weight="medium">{label}</Text></dt>
                <dd><Text size={2} highContrast>{value}</Text></dd>
              </div>
            ))}
          </dl>
        </div>
      </Card>

      <TabsNav aria-label={t("riskAnalysisDetailPage.tabs.label")}>
        <TabsNavLink to={`${listUrl}/${riskAnalysis.id}/mitigations`}>
          {t("riskAnalysisDetailPage.tabs.mitigations")}
        </TabsNavLink>
        <TabsNavLink to={`${listUrl}/${riskAnalysis.id}/diagrams`}>
          {t("riskAnalysisDetailPage.tabs.diagrams")}
        </TabsNavLink>
      </TabsNav>

      <Outlet />
    </div>
  );
}
