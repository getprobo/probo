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

import type { RiskMatrixSize, RiskScoreLevelMapping } from "@probo/helpers";
import { Avatar } from "@probo/ui/src/v2/Avatar/Avatar";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Text } from "@probo/ui/src/v2/typography/Text";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";

import type { RiskOverviewPageQuery } from "#/__generated__/core/RiskOverviewPageQuery.graphql";
import { RiskMatrix } from "#/components/risks/RiskMatrix";
import { RiskScoreBadge } from "#/components/risks/RiskScoreBadge";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { riskProperties } from "../variants";

export const riskOverviewPageQuery = graphql`
  query RiskOverviewPageQuery($riskId: ID!) {
    node(id: $riskId) {
      __typename
      ... on Risk {
        treatment
        note
        inherentLikelihood
        inherentImpact
        residualLikelihood
        residualImpact
        owner {
          fullName
          emailAddress
          avatar {
            downloadUrl
          }
        }
        latestMitigation: mitigations(
          first: 1
          orderBy: { field: CREATED_AT, direction: DESC }
        ) @required(action: THROW) {
          edges {
            node {
              treatment
              inherentLikelihood
              inherentImpact
              residualLikelihood
              residualImpact
              owner {
                fullName
                emailAddress
                avatar {
                  downloadUrl
                }
              }
              riskAnalysis {
                id
                name
                matrixSize {
                  rows
                  cols
                }
                scoreLevels {
                  level
                  minScore
                }
              }
            }
          }
        }
      }
    }
  }
`;

const DEFAULT_MATRIX_SIZE: RiskMatrixSize = { rows: 5, cols: 5 };

interface RiskPropertyProps {
  label: string;
  // Shows a dash when empty.
  children?: ReactNode;
}

function RiskProperty({ label, children }: RiskPropertyProps) {
  const { item, value } = riskProperties();

  return (
    <div className={item()}>
      <dt><Text size={1} weight="medium">{label}</Text></dt>
      <dd className={value()}>{children || <Text size={2}>—</Text>}</dd>
    </div>
  );
}

interface RiskScorePanelProps {
  title: string;
  likelihood: number;
  impact: number;
  matrixSize: RiskMatrixSize;
  scoreLevels?: ReadonlyArray<RiskScoreLevelMapping>;
}

function RiskScorePanel(props: RiskScorePanelProps) {
  const { title, likelihood, impact, matrixSize, scoreLevels } = props;

  return (
    <Card size={3} variant="soft">
      <RiskMatrix
        title={title}
        matrixSize={matrixSize}
        scoreLevels={scoreLevels}
        cells={[{ likelihood, impact, count: 1 }]}
      />
    </Card>
  );
}

interface RiskOverviewPageProps {
  queryRef: PreloadedQuery<RiskOverviewPageQuery>;
}

export function RiskOverviewPage({ queryRef }: RiskOverviewPageProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const data = usePreloadedQuery<RiskOverviewPageQuery>(riskOverviewPageQuery, queryRef);
  if (data.node?.__typename !== "Risk") {
    throw new Error("Risk not found");
  }
  const risk = data.node;
  const mitigation = risk.latestMitigation.edges[0]?.node;
  // Mitigations carry the current assessment. The values on the risk itself
  // only remain on risks scored before mitigations existed.
  const assessment = mitigation ?? risk;
  const analysis = mitigation?.riskAnalysis;
  const matrixSize = analysis?.matrixSize ?? DEFAULT_MATRIX_SIZE;
  const scoreLevels = analysis?.scoreLevels;
  const { owner, treatment, inherentLikelihood, inherentImpact, residualLikelihood, residualImpact } = assessment;
  const hasInherent = inherentLikelihood != null && inherentImpact != null;
  const hasResidual = residualLikelihood != null && residualImpact != null;
  const note = risk.note?.trim();
  const { root, grid, matrices, note: noteText } = riskProperties();

  return (
    <div className={root()}>
      <Card size={3} variant="soft">
        <dl className={grid()}>
          <RiskProperty label={t("riskOverviewPage.fields.residualRisk")}>
            {hasResidual && (
              <RiskScoreBadge
                likelihood={residualLikelihood}
                impact={residualImpact}
                matrixSize={matrixSize}
                scoreLevels={scoreLevels}
              />
            )}
          </RiskProperty>
          <RiskProperty label={t("riskOverviewPage.fields.inherentRisk")}>
            {hasInherent && (
              <RiskScoreBadge
                likelihood={inherentLikelihood}
                impact={inherentImpact}
                matrixSize={matrixSize}
                scoreLevels={scoreLevels}
              />
            )}
          </RiskProperty>
          <RiskProperty label={t("riskOverviewPage.fields.treatment")}>
            {treatment && (
              <Badge variant="soft" color="neutral">
                {t(`riskOverviewPage.treatments.${treatment.toLowerCase()}`)}
              </Badge>
            )}
          </RiskProperty>
          <RiskProperty label={t("riskOverviewPage.fields.owner")}>
            {owner && (
              <>
                <Avatar
                  name={owner.fullName}
                  email={owner.emailAddress}
                  src={owner.avatar?.downloadUrl}
                  size={1}
                  radius="full"
                />
                <Text size={2} highContrast>{owner.fullName}</Text>
              </>
            )}
          </RiskProperty>
          {analysis && (
            <RiskProperty label={t("riskOverviewPage.fields.source")}>
              <Link
                size={2}
                to={`/organizations/${organizationId}/risk-management/risk-analyses/${analysis.id}/mitigations`}
              >
                {analysis.name}
              </Link>
            </RiskProperty>
          )}
          {note && (
            <RiskProperty label={t("riskOverviewPage.fields.note")}>
              <Text size={2} className={noteText()}>{note}</Text>
            </RiskProperty>
          )}
        </dl>
      </Card>
      {hasInherent && hasResidual
        ? (
            <div className={matrices()}>
              <RiskScorePanel
                title={t("riskOverviewPage.fields.inherentRisk")}
                likelihood={inherentLikelihood}
                impact={inherentImpact}
                matrixSize={matrixSize}
                scoreLevels={scoreLevels}
              />
              <RiskScorePanel
                title={t("riskOverviewPage.fields.residualRisk")}
                likelihood={residualLikelihood}
                impact={residualImpact}
                matrixSize={matrixSize}
                scoreLevels={scoreLevels}
              />
            </div>
          )
        : <Text size={2}>{t("riskOverviewPage.emptyScores")}</Text>}
    </div>
  );
}
