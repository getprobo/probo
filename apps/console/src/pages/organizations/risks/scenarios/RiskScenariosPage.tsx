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

import {
  Button,
  IconPlusLarge,
  IconTrashCan,
  Table,
  Tbody,
  Td,
  Th,
  Thead,
  Tr,
  TrButton,
} from "@probo/ui";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";

import type { RiskScenariosPageLinkMutation } from "#/__generated__/core/RiskScenariosPageLinkMutation.graphql";
import type { RiskScenariosPageQuery } from "#/__generated__/core/RiskScenariosPageQuery.graphql";
import type { RiskScenariosPageUnlinkMutation } from "#/__generated__/core/RiskScenariosPageUnlinkMutation.graphql";
import { useMutationWithIncrement } from "#/hooks/useMutationWithIncrement";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { LinkScenarioDialog } from "../_components/LinkScenarioDialog";

export const riskScenariosPageQuery = graphql`
  query RiskScenariosPageQuery($riskId: ID!) {
    node(id: $riskId) {
      __typename
      ... on Risk {
        id
        scenarios(first: 100)
          @connection(key: "RiskScenariosPage_scenarios", filters: []) @required(action: THROW) {
          __id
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

export default function RiskScenariosPage(props: RiskScenariosPageProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const data = usePreloadedQuery<RiskScenariosPageQuery>(riskScenariosPageQuery, props.queryRef);
  if (data.node?.__typename !== "Risk") {
    throw new Error("Risk not found");
  }
  const risk = data.node;
  const scenarios = risk.scenarios.edges.map(e => e.node);
  const connectionId = risk.scenarios.__id;
  const riskId = risk.id;

  const incrementOptions = {
    id: riskId,
    node: "scenarios(first:0)",
  };

  const [linkScenario, isLinking] = useMutationWithIncrement<RiskScenariosPageLinkMutation>(
    linkMutation,
    {
      ...incrementOptions,
      value: 1,
    },
  );

  const [unlinkScenario, isUnlinking] = useMutationWithIncrement<RiskScenariosPageUnlinkMutation>(
    unlinkMutation,
    {
      ...incrementOptions,
      value: -1,
    },
  );

  const isLoading = isLinking || isUnlinking;

  const onLink = (scenarioId: string) => {
    linkScenario({
      variables: {
        input: {
          riskAnalysisScenarioId: scenarioId,
          riskId,
        },
        connections: [connectionId],
      },
    });
  };

  const onUnlink = (scenarioId: string) => {
    unlinkScenario({
      variables: {
        input: {
          riskAnalysisScenarioId: scenarioId,
          riskId,
        },
        connections: [connectionId],
      },
    });
  };

  return (
    <Table>
      <Thead>
        <Tr>
          <Th>{t("riskScenariosPage.columns.scenario")}</Th>
          <Th>{t("riskScenariosPage.columns.description")}</Th>
          <Th className="w-12" />
        </Tr>
      </Thead>
      <Tbody>
        {scenarios.length === 0 && (
          <Tr>
            <Td colSpan={3} className="text-center text-txt-secondary">
              {t("riskScenariosPage.empty")}
            </Td>
          </Tr>
        )}
        {scenarios.map(scenario => (
          <Tr key={scenario.id} to={`/organizations/${organizationId}/risk-management/risk-analyses/${scenario.diagram?.riskAnalysisId}/treatment-plans`}>
            <Td className="font-medium">{scenario.name}</Td>
            <Td className="text-txt-secondary">
              {scenario.description || "—"}
            </Td>
            <Td noLink width={50} className="text-end">
              <Button
                variant="secondary"
                icon={IconTrashCan}
                onClick={() => onUnlink(scenario.id)}
                disabled={isLoading}
              >
                {t("riskScenariosPage.actions.unlink")}
              </Button>
            </Td>
          </Tr>
        ))}
        <LinkScenarioDialog
          connectionId={connectionId}
          disabled={isLoading}
          linkedScenarios={scenarios}
          onLink={onLink}
          onUnlink={onUnlink}
        >
          <TrButton colspan={3} icon={IconPlusLarge}>
            {t("riskScenariosPage.actions.linkScenario")}
          </TrButton>
        </LinkScenarioDialog>
      </Tbody>
    </Table>
  );
}
