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

import { LinkIcon, TreeStructureIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableLink } from "@probo/ui/src/v2/Table/TableLink";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePaginationFragment, usePreloadedQuery } from "react-relay";

import type { RiskScenariosPage_risk$key } from "#/__generated__/core/RiskScenariosPage_risk.graphql";
import type { RiskScenariosPageLinkMutation } from "#/__generated__/core/RiskScenariosPageLinkMutation.graphql";
import type { RiskScenariosPageQuery } from "#/__generated__/core/RiskScenariosPageQuery.graphql";
import type { RiskScenariosPageRefetchQuery } from "#/__generated__/core/RiskScenariosPageRefetchQuery.graphql";
import type { RiskScenariosPageUnlinkMutation } from "#/__generated__/core/RiskScenariosPageUnlinkMutation.graphql";
import { LinkedItemsSection } from "#/components/linked-items/LinkedItemsSection";
import { UnlinkButton } from "#/components/linked-items/UnlinkButton";
import { useLinkedItems } from "#/components/linked-items/useLinkedItems";
import { linkedItem } from "#/components/linked-items/variants";
import { TableEmptyRow } from "#/components/table/TableEmptyRow";
import { useMutationWithIncrement } from "#/hooks/useMutationWithIncrement";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { LinkScenarioDialog } from "../_components/LinkScenarioDialog";
import { riskDialog } from "../variants";

export const riskScenariosPageQuery = graphql`
  query RiskScenariosPageQuery($riskId: ID!) {
    node(id: $riskId) {
      __typename
      ... on Risk {
        ...RiskScenariosPage_risk
      }
    }
  }
`;

const riskFragment = graphql`
  fragment RiskScenariosPage_risk on Risk
  @refetchable(queryName: "RiskScenariosPageRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    id
    canLink: permission(action: "risk-management:scenario-risk:create")
    canUnlink: permission(action: "risk-management:scenario-risk:delete")
    scenarios(first: $first, after: $after)
      @connection(key: "RiskScenariosPage_scenarios", filters: []) @required(action: THROW) {
      __id
      totalCount
      edges {
        node {
          id
          name
          description
          diagram { riskAnalysisId }
        }
      }
    }
  }
`;

const linkMutation = graphql`
  mutation RiskScenariosPageLinkMutation(
    $input: LinkRiskAnalysisScenarioRiskInput!
    $connections: [ID!]!
  ) {
    linkRiskAnalysisScenarioRisk(input: $input) {
      riskAnalysisScenarioEdge @appendEdge(connections: $connections) {
        node {
          id
          name
          description
          diagram { riskAnalysisId }
        }
      }
    }
  }
`;

const unlinkMutation = graphql`
  mutation RiskScenariosPageUnlinkMutation(
    $input: UnlinkRiskAnalysisScenarioRiskInput!
    $connections: [ID!]!
  ) {
    unlinkRiskAnalysisScenarioRisk(input: $input) {
      deletedRiskAnalysisScenarioId @deleteEdge(connections: $connections)
    }
  }
`;

interface RiskScenariosPageProps {
  queryRef: PreloadedQuery<RiskScenariosPageQuery>;
}

export function RiskScenariosPage({ queryRef }: RiskScenariosPageProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const data = usePreloadedQuery<RiskScenariosPageQuery>(riskScenariosPageQuery, queryRef);
  if (data.node?.__typename !== "Risk") {
    throw new Error("Risk not found");
  }
  const { data: risk, hasNext, isLoadingNext, loadNext } = usePaginationFragment<
    RiskScenariosPageRefetchQuery,
    RiskScenariosPage_risk$key
  >(riskFragment, data.node);
  const { id: riskId, canLink, canUnlink, scenarios: connection } = risk;
  const scenarios = connection.edges.map(edge => edge.node);
  const { nameCell, name } = linkedItem();
  const { clamp } = riskDialog();

  const [linkScenario] = useMutationWithIncrement<RiskScenariosPageLinkMutation>(linkMutation, {
    id: riskId,
    node: "scenarios(first:0)",
    value: 1,
    errorMessage: t("riskScenariosPage.errors.link"),
  });
  const [unlinkScenario] = useMutationWithIncrement<RiskScenariosPageUnlinkMutation>(unlinkMutation, {
    id: riskId,
    node: "scenarios(first:0)",
    value: -1,
    errorMessage: t("riskScenariosPage.errors.unlink"),
  });

  const {
    sectionRef, totalCount, pages, isEmpty, visibleItems,
    dialogOpen, setDialogOpen, pendingIds, link, unlink,
  } = useLinkedItems({
    items: scenarios,
    pagination: { totalCount: connection.totalCount, hasNext, isLoadingNext, loadNext },
    connectionId: connection.__id,
    toInput: riskAnalysisScenarioId => ({ riskAnalysisScenarioId, riskId }),
    onAttach: linkScenario,
    onDetach: unlinkScenario,
  });

  return (
    <LinkedItemsSection
      ref={sectionRef}
      title={t("riskScenariosPage.title")}
      count={totalCount}
      pages={pages}
      linkLabel={t("riskScenariosPage.actions.linkScenario")}
      onLink={canLink && !isEmpty ? () => setDialogOpen(true) : undefined}
    >
      <Table size={2} variant="surface" layout="fixed">
        <TableHeader>
          <TableRow align="center">
            <TableColumnHeaderCell minWidth="14rem">{t("riskScenariosPage.columns.scenario")}</TableColumnHeaderCell>
            <TableColumnHeaderCell minWidth="16rem">{t("riskScenariosPage.columns.description")}</TableColumnHeaderCell>
            {canUnlink && (
              <TableColumnHeaderCell width="8rem" aria-label={t("linkedItems.columns.actions")} />
            )}
          </TableRow>
        </TableHeader>
        <TableBody>
          {isEmpty
            ? (
                <TableEmptyRow
                  colSpan={canUnlink ? 3 : 2}
                  icon={<TreeStructureIcon weight="duotone" />}
                  title={t("riskScenariosPage.empty.title")}
                  description={canLink ? t("riskScenariosPage.empty.description") : undefined}
                >
                  {canLink && (
                    <Button variant="solid" iconStart={<LinkIcon />} onClick={() => setDialogOpen(true)}>
                      {t("riskScenariosPage.actions.linkScenario")}
                    </Button>
                  )}
                </TableEmptyRow>
              )
            : visibleItems.map(scenario => (
                <TableRow key={scenario.id} align="center" interactive={scenario.diagram != null}>
                  <TableRowHeaderCell className={nameCell()}>
                    {scenario.diagram
                      ? (
                          <TableLink
                            to={`/organizations/${organizationId}/risk-management/risk-analyses/${scenario.diagram.riskAnalysisId}/diagrams`}
                            className={name()}
                          >
                            {scenario.name}
                          </TableLink>
                        )
                      : <Text size={2} highContrast className={name()}>{scenario.name}</Text>}
                  </TableRowHeaderCell>
                  <TableCell>
                    <Text size={2} className={clamp()}>{scenario.description || "—"}</Text>
                  </TableCell>
                  {canUnlink && (
                    <TableCell interactive justify="end">
                      <UnlinkButton
                        name={scenario.name}
                        loading={pendingIds.has(scenario.id)}
                        onClick={() => unlink(scenario.id, scenario.name)}
                      />
                    </TableCell>
                  )}
                </TableRow>
              ))}
        </TableBody>
      </Table>
      {canLink && (
        <LinkScenarioDialog
          open={dialogOpen}
          onOpenChange={setDialogOpen}
          linkedIds={scenarios.map(scenario => scenario.id)}
          pendingIds={pendingIds}
          canUnlink={canUnlink}
          onLink={link}
          onUnlink={id => unlink(id)}
        />
      )}
    </LinkedItemsSection>
  );
}
