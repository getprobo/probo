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

import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useLazyLoadQuery, usePaginationFragment } from "react-relay";

import type { LinkedRisksDialogFragment$key } from "#/__generated__/core/LinkedRisksDialogFragment.graphql";
import type { LinkedRisksDialogQuery } from "#/__generated__/core/LinkedRisksDialogQuery.graphql";
import type { LinkedRisksDialogQuery_fragment } from "#/__generated__/core/LinkedRisksDialogQuery_fragment.graphql";
import { LinkDialog } from "#/components/linked-items/LinkDialog";
import { LinkDialogCategoryFilter } from "#/components/linked-items/LinkDialogCategoryFilter";
import { LinkDialogList } from "#/components/linked-items/LinkDialogList";
import { LinkDialogListItem } from "#/components/linked-items/LinkDialogListItem";
import { matchesSearch } from "#/components/linked-items/matchesSearch";
import { useLinkPages } from "#/components/linked-items/useLinkPages";
import { linkedItem } from "#/components/linked-items/variants";
import { useOrganizationId } from "#/hooks/useOrganizationId";

const risksQuery = graphql`
  query LinkedRisksDialogQuery($organizationId: ID!) {
    organization: node(id: $organizationId) {
      id
      ... on Organization {
        ...LinkedRisksDialogFragment
      }
    }
  }
`;

const risksFragment = graphql`
  fragment LinkedRisksDialogFragment on Organization
  @refetchable(queryName: "LinkedRisksDialogQuery_fragment")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    order: { type: "RiskOrder", defaultValue: null }
    after: { type: "CursorKey", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
  ) {
    risks(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: $order
    ) @connection(key: "LinkedRisksDialogQuery_risks") @required(action: THROW) {
      edges {
        node {
          id
          referenceId
          name
          category
          description
        }
      }
    }
  }
`;

interface LinkedRisksDialogResultsProps {
  linkedRisks: readonly { id: string }[];
  // Items with a link or unlink request in flight.
  pendingIds?: ReadonlySet<string>;
  canUnlink?: boolean;
  onLink: (id: string) => void;
  onUnlink: (id: string) => void;
}

interface LinkedRisksDialogProps extends LinkedRisksDialogResultsProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function LinkedRisksDialog({ open, onOpenChange, ...results }: LinkedRisksDialogProps) {
  const { t } = useTranslation();

  return (
    <LinkDialog
      open={open}
      title={t("linkedRisksDialog.title")}
      searchPlaceholder={t("linkedRisksDialog.searchPlaceholder")}
      linkedCount={results.linkedRisks.length}
      onOpenChange={onOpenChange}
    >
      {(search, fetchKey) => (
        <LinkedRisksDialogResults search={search} fetchKey={fetchKey} {...results} />
      )}
    </LinkDialog>
  );
}

function LinkedRisksDialogResults(
  props: LinkedRisksDialogResultsProps & { search: string; fetchKey: number },
) {
  const { search, fetchKey, linkedRisks, pendingIds, canUnlink = true, onLink, onUnlink } = props;
  const organizationId = useOrganizationId();
  const [category, setCategory] = useState<string | null>(null);
  const query = useLazyLoadQuery<LinkedRisksDialogQuery>(
    risksQuery,
    { organizationId },
    { fetchPolicy: "network-only", fetchKey },
  );
  const { data, loadNext, hasNext, isLoadingNext } = usePaginationFragment<
    LinkedRisksDialogQuery_fragment,
    LinkedRisksDialogFragment$key
  >(risksFragment, query.organization as LinkedRisksDialogFragment$key);
  const filtered = search.trim() !== "" || category != null;
  const pages = useLinkPages({ filtered, hasNext, isLoadingNext, loadNext });
  const linkedIds = new Set(linkedRisks.map(risk => risk.id));
  const risks = data.risks.edges.map(edge => edge.node);
  const categories = Array.from(new Set(risks.map(risk => risk.category)));
  const matches = risks.filter(risk =>
    (category == null || risk.category === category)
    && matchesSearch(search, risk.referenceId, risk.name, risk.description),
  );
  const { reference } = linkedItem();

  return (
    <LinkDialogList
      filtered={filtered}
      filters={<LinkDialogCategoryFilter categories={categories} value={category} onValueChange={setCategory} />}
      pages={pages}
    >
      {matches.map(risk => (
        <LinkDialogListItem
          key={risk.id}
          name={risk.name}
          meta={(
            <>
              <Text size={1} className={reference()}>{risk.referenceId}</Text>
              <Badge>{risk.category}</Badge>
            </>
          )}
          linked={linkedIds.has(risk.id)}
          pending={pendingIds?.has(risk.id) ?? false}
          canUnlink={canUnlink}
          onLink={() => onLink(risk.id)}
          onUnlink={() => onUnlink(risk.id)}
        />
      ))}
    </LinkDialogList>
  );
}
