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

import { CaretLeftIcon, PencilSimpleIcon, TrashIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { TabsNav } from "@probo/ui/src/v2/Tabs/TabsNav";
import { TabsNavLink } from "@probo/ui/src/v2/Tabs/TabsNavLink";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { Outlet, useNavigate, useParams } from "react-router";
import { ConnectionHandler } from "relay-runtime";

import type { RiskDetailLayoutQuery } from "#/__generated__/core/RiskDetailLayoutQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { FormRiskDialog } from "./_components/FormRiskDialog";
import { RiskDeleteDialog } from "./_components/RiskDeleteDialog";
import { RisksConnectionKey } from "./RisksPage";
import { risksPage } from "./variants";

export const riskDetailLayoutQuery = graphql`
  query RiskDetailLayoutQuery($riskId: ID!) {
    node(id: $riskId) {
      __typename
      ... on Risk {
        referenceId
        name
        description
        internalControlsInfo: internalControls(first: 0) @required(action: THROW) {
          totalCount @required(action: THROW)
        }
        documentsInfo: documents(first: 0) @required(action: THROW) {
          totalCount @required(action: THROW)
        }
        controlsInfo: controls(first: 0) @required(action: THROW) {
          totalCount @required(action: THROW)
        }
        obligationsInfo: obligations(first: 0) @required(action: THROW) {
          totalCount @required(action: THROW)
        }
        scenariosInfo: scenarios(first: 0) @required(action: THROW) {
          totalCount
        }
        mitigationsInfo: mitigations(first: 0) @required(action: THROW) {
          totalCount @required(action: THROW)
        }
        canUpdate: permission(action: "risk-management:risk:update")
        canDelete: permission(action: "risk-management:risk:delete")
        ...FormRiskDialog_risk
        ...RiskDeleteDialog_risk
      }
    }
  }
`;

interface RiskDetailLayoutProps {
  queryRef: PreloadedQuery<RiskDetailLayoutQuery>;
}

export function RiskDetailLayout({ queryRef }: RiskDetailLayoutProps) {
  const { t } = useTranslation();
  const { riskId } = useParams<{ riskId: string }>();
  const organizationId = useOrganizationId();
  const navigate = useNavigate();
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);

  if (!riskId) {
    throw new Error("Cannot load risk detail page without riskId parameter");
  }

  const data = usePreloadedQuery<RiskDetailLayoutQuery>(riskDetailLayoutQuery, queryRef);
  if (data.node?.__typename !== "Risk") {
    throw new Error("Risk not found");
  }
  const risk = data.node;

  usePageTitle(`${risk.referenceId} ${risk.name}`);

  const listUrl = `/organizations/${organizationId}/risk-management/risks`;
  const tabs = [
    { path: "mitigations", label: t("riskDetailLayout.tabs.mitigations"), count: risk.mitigationsInfo.totalCount },
    { path: "overview", label: t("riskDetailLayout.tabs.overview") },
    { path: "internal-controls", label: t("riskDetailLayout.tabs.internalControls"), count: risk.internalControlsInfo.totalCount },
    { path: "documents", label: t("riskDetailLayout.tabs.documents"), count: risk.documentsInfo.totalCount },
    { path: "controls", label: t("riskDetailLayout.tabs.controls"), count: risk.controlsInfo.totalCount },
    { path: "obligations", label: t("riskDetailLayout.tabs.obligations"), count: risk.obligationsInfo.totalCount },
    { path: "scenarios", label: t("riskDetailLayout.tabs.scenarios"), count: risk.scenariosInfo.totalCount ?? 0 },
  ];
  const { root, back, header, intro, title, reference, description, actions, count } = risksPage();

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
        {t("nav.risks")}
      </Link>

      <div className={header()}>
        <div className={intro()}>
          <Heading level={1} size={6} weight="medium" highContrast className={title()}>
            <Text size={4} className={reference()}>{risk.referenceId}</Text>
            {risk.name}
          </Heading>
          {risk.description && (
            <Text size={2} className={description()}>{risk.description}</Text>
          )}
        </div>
        <div className={actions()}>
          {risk.canUpdate && (
            <Button
              variant="soft"
              color="neutral"
              iconStart={<PencilSimpleIcon />}
              onClick={() => setEditOpen(true)}
            >
              {t("riskDetailLayout.actions.edit")}
            </Button>
          )}
          {risk.canDelete && (
            <Button variant="soft" color="red" iconStart={<TrashIcon />} onClick={() => setDeleteOpen(true)}>
              {t("riskDetailLayout.actions.delete")}
            </Button>
          )}
        </div>
      </div>

      <TabsNav aria-label={t("riskDetailLayout.tabs.label")}>
        {tabs.map(tab => (
          <TabsNavLink key={tab.path} to={`${listUrl}/${riskId}/${tab.path}`}>
            {tab.label}
            {tab.count != null && (
              <Badge variant="soft" color="neutral" className={count()}>{tab.count}</Badge>
            )}
          </TabsNavLink>
        ))}
      </TabsNav>

      <Outlet />

      {risk.canUpdate && (
        <FormRiskDialog open={editOpen} onOpenChange={setEditOpen} risk={risk} />
      )}
      {risk.canDelete && (
        <RiskDeleteDialog
          open={deleteOpen}
          onOpenChange={setDeleteOpen}
          riskKey={risk}
          connectionId={ConnectionHandler.getConnectionID(organizationId, RisksConnectionKey)}
          onDeleted={() => void navigate(listUrl)}
        />
      )}
    </div>
  );
}
