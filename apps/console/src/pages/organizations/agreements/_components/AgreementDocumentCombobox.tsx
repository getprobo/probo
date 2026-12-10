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

import type { AgreementDocumentComboboxQuery } from "#/__generated__/core/AgreementDocumentComboboxQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useComboboxPage } from "#/pages/organizations/tasks/_lib/useComboboxPage";

const pageSize = 20;

export interface AgreementDocumentOption {
  id: string;
  title: string;
}

const agreementDocumentPageQuery = graphql`
  query AgreementDocumentComboboxQuery(
    $organizationId: ID!
    $first: Int!
    $after: CursorKey
    $query: String
  ) {
    node(id: $organizationId) {
      __typename
      ... on Organization {
        documents(
          first: $first
          after: $after
          orderBy: { field: TITLE, direction: ASC }
          filter: { query: $query, published: true }
        ) @required(action: THROW) {
          edges {
            node {
              id
              title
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

interface AgreementDocumentComboboxProps {
  selected: AgreementDocumentOption | null;
  disabled?: boolean;
  onSelect: (document: AgreementDocumentOption | null) => void;
}

export function AgreementDocumentCombobox({
  selected,
  disabled,
  onSelect,
}: AgreementDocumentComboboxProps) {
  const { t } = useTranslation("organizations/agreements");
  const organizationId = useOrganizationId();
  const page = useComboboxPage<AgreementDocumentComboboxQuery, AgreementDocumentOption>({
    query: agreementDocumentPageQuery,
    variables: (after, query) => ({
      organizationId,
      first: pageSize,
      after,
      query: query.trim() || null,
    }),
    readPage: (data) => {
      const organization = data.node?.__typename === "Organization" ? data.node : null;
      const documents = organization?.documents;
      return {
        items: documents?.edges.map(edge => ({
          id: edge.node.id,
          title: edge.node.title,
        })) ?? [],
        hasNextPage: documents?.pageInfo.hasNextPage ?? false,
        endCursor: documents?.pageInfo.endCursor ?? null,
      };
    },
    reloadKey: organizationId,
  });
  const placeholder = t("create.placeholders.document");
  const items = selected == null || page.items.some(item => item.id === selected.id)
    ? page.items
    : [selected, ...page.items];

  return (
    <ComboboxPaged
      items={items}
      loading={page.loading}
      failed={page.failed}
      query={page.query}
      onQueryChange={page.onQueryChange}
      hasNext={page.hasNext}
      onLoadMore={page.onLoadMore}
      selectedId={selected?.id ?? null}
      selectedLabel={selected?.title ?? placeholder}
      ariaLabel={placeholder}
      placeholder={placeholder}
      emptyLabel={t("create.document.empty")}
      errorLabel={t("create.document.loadError")}
      loadMoreLabel={t("create.document.loadMore")}
      disabled={disabled}
      onSelect={onSelect}
      itemId={item => item.id}
      itemLabel={item => item.title}
    />
  );
}
