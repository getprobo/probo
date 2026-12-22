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

import { ComboboxPaged } from "@probo/ui/src/v2/Combobox/ComboboxPaged";
import { useTranslation } from "react-i18next";
import { graphql } from "react-relay";

import type { DiagramRiskComboboxQuery } from "#/__generated__/core/DiagramRiskComboboxQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useComboboxPage } from "#/pages/organizations/tasks/_lib/useComboboxPage";

import type { DiagramLinkOption } from "./DiagramLinkField";

const pageSize = 20;

const risksQuery = graphql`
  query DiagramRiskComboboxQuery(
    $organizationId: ID!
    $first: Int!
    $after: CursorKey
    $query: String
  ) {
    node(id: $organizationId) {
      __typename
      ... on Organization {
        risks(
          first: $first
          after: $after
          orderBy: { field: NAME, direction: ASC }
          filter: { query: $query }
        ) @required(action: THROW) {
          edges {
            node {
              id
              name
            }
          }
          pageInfo {
            hasNextPage
            endCursor
          }
        }
      }
    }
  }
`;

interface DiagramRiskComboboxProps {
  // Injected by Field to tie the input to its label.
  id?: string;
  excludedIds: ReadonlySet<string>;
  onSelect: (risk: DiagramLinkOption) => void;
}

export function DiagramRiskCombobox({ id, excludedIds, onSelect }: DiagramRiskComboboxProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const page = useComboboxPage<DiagramRiskComboboxQuery, DiagramLinkOption>({
    query: risksQuery,
    variables: (after, query) => ({
      organizationId,
      first: pageSize,
      after,
      query: query.trim() || null,
    }),
    readPage: (data) => {
      const risks = data.node?.__typename === "Organization" ? data.node.risks : null;
      return {
        items: risks?.edges.map(edge => ({ id: edge.node.id, name: edge.node.name })) ?? [],
        hasNextPage: risks?.pageInfo.hasNextPage ?? false,
        endCursor: risks?.pageInfo.endCursor ?? null,
      };
    },
    reloadKey: organizationId,
  });
  const placeholder = t("diagramScenarioFormDialog.placeholders.risk");

  return (
    <ComboboxPaged
      id={id}
      items={page.items.filter(risk => !excludedIds.has(risk.id))}
      loading={page.loading}
      failed={page.failed}
      query={page.query}
      onQueryChange={page.onQueryChange}
      hasNext={page.hasNext}
      onLoadMore={page.onLoadMore}
      selectedId={null}
      selectedLabel={placeholder}
      ariaLabel={t("diagramScenarioFormDialog.fields.risks")}
      placeholder={placeholder}
      emptyLabel={t("diagramScenarioFormDialog.risks.empty")}
      errorLabel={t("diagramScenarioFormDialog.risks.error")}
      loadMoreLabel={t("common.actions.loadMore")}
      onSelect={onSelect}
      itemId={risk => risk.id}
      itemLabel={risk => risk.name}
    />
  );
}
