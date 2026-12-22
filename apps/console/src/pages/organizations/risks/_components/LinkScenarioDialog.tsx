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

import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { useLazyLoadQuery, usePaginationFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { LinkScenarioDialogFragment$key } from "#/__generated__/core/LinkScenarioDialogFragment.graphql";
import type { LinkScenarioDialogQuery } from "#/__generated__/core/LinkScenarioDialogQuery.graphql";
import type { LinkScenarioDialogQuery_fragment } from "#/__generated__/core/LinkScenarioDialogQuery_fragment.graphql";
import { LinkDialog } from "#/components/linked-items/LinkDialog";
import { LinkDialogList } from "#/components/linked-items/LinkDialogList";
import { LinkDialogListItem } from "#/components/linked-items/LinkDialogListItem";
import { matchesSearch } from "#/components/linked-items/matchesSearch";
import { useLinkPages } from "#/components/linked-items/useLinkPages";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { riskDialog } from "../variants";

const scenariosQuery = graphql`
  query LinkScenarioDialogQuery($organizationId: ID!) {
    organization: node(id: $organizationId) {
      id
      ... on Organization {
        ...LinkScenarioDialogFragment
      }
    }
  }
`;

const scenariosFragment = graphql`
  fragment LinkScenarioDialogFragment on Organization
  @refetchable(queryName: "LinkScenarioDialogQuery_fragment")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    after: { type: "CursorKey", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
  ) {
    riskAnalysisScenarios(first: $first, after: $after, last: $last, before: $before)
      @connection(key: "LinkScenarioDialogQuery_riskAnalysisScenarios") {
      edges {
        node {
          id
          name
          description
        }
      }
    }
  }
`;

interface LinkScenarioDialogResultsProps {
  linkedIds: ReadonlyArray<string>;
  // Scenarios with a link or unlink request in flight.
  pendingIds: ReadonlySet<string>;
  canUnlink: boolean;
  onLink: (id: string) => void;
  onUnlink: (id: string) => void;
}

interface LinkScenarioDialogProps extends LinkScenarioDialogResultsProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function LinkScenarioDialog({ open, onOpenChange, ...results }: LinkScenarioDialogProps) {
  const { t } = useTranslation();

  return (
    <LinkDialog
      open={open}
      title={t("linkScenarioDialog.title")}
      searchPlaceholder={t("linkScenarioDialog.searchPlaceholder")}
      linkedCount={results.linkedIds.length}
      onOpenChange={onOpenChange}
    >
      {(search, fetchKey) => (
        <LinkScenarioDialogResults search={search} fetchKey={fetchKey} {...results} />
      )}
    </LinkDialog>
  );
}

function LinkScenarioDialogResults(
  props: LinkScenarioDialogResultsProps & { search: string; fetchKey: number },
) {
  const { search, fetchKey, linkedIds, pendingIds, canUnlink, onLink, onUnlink } = props;
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const query = useLazyLoadQuery<LinkScenarioDialogQuery>(
    scenariosQuery,
    { organizationId },
    { fetchPolicy: "network-only", fetchKey },
  );
  const { data, loadNext, hasNext, isLoadingNext } = usePaginationFragment<
    LinkScenarioDialogQuery_fragment,
    LinkScenarioDialogFragment$key
  >(scenariosFragment, query.organization as LinkScenarioDialogFragment$key);
  const { clamp } = riskDialog();
  const filtered = search.trim() !== "";
  const pages = useLinkPages({ filtered, hasNext, isLoadingNext, loadNext });
  const linkedIdSet = new Set(linkedIds);
  const matches = (data.riskAnalysisScenarios?.edges ?? [])
    .map(edge => edge.node)
    .filter(scenario => matchesSearch(search, scenario.name, scenario.description));

  return (
    <LinkDialogList filtered={filtered} pages={pages}>
      {matches.map(scenario => (
        <LinkDialogListItem
          key={scenario.id}
          name={scenario.name}
          meta={(
            <Text size={1} className={clamp()}>
              {scenario.description || t("linkScenarioDialog.noDescription")}
            </Text>
          )}
          linked={linkedIdSet.has(scenario.id)}
          pending={pendingIds.has(scenario.id)}
          canUnlink={canUnlink}
          onLink={() => onLink(scenario.id)}
          onUnlink={() => onUnlink(scenario.id)}
        />
      ))}
    </LinkDialogList>
  );
}
