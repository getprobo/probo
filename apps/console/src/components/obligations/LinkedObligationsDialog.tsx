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

import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, useLazyLoadQuery, usePaginationFragment } from "react-relay";

import type { LinkedObligationsDialogFragment$key } from "#/__generated__/core/LinkedObligationsDialogFragment.graphql";
import type { LinkedObligationsDialogQuery } from "#/__generated__/core/LinkedObligationsDialogQuery.graphql";
import type { LinkedObligationsDialogQuery_fragment } from "#/__generated__/core/LinkedObligationsDialogQuery_fragment.graphql";
import { LinkDialog } from "#/components/linked-items/LinkDialog";
import { LinkDialogList } from "#/components/linked-items/LinkDialogList";
import { LinkDialogListItem } from "#/components/linked-items/LinkDialogListItem";
import { matchesSearch } from "#/components/linked-items/matchesSearch";
import { useLinkPages } from "#/components/linked-items/useLinkPages";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { ObligationStatusBadge } from "./ObligationStatusBadge";

const obligationsQuery = graphql`
  query LinkedObligationsDialogQuery($organizationId: ID!) {
    organization: node(id: $organizationId) {
      id
      ... on Organization {
        ...LinkedObligationsDialogFragment
      }
    }
  }
`;

const obligationsFragment = graphql`
  fragment LinkedObligationsDialogFragment on Organization
  @refetchable(queryName: "LinkedObligationsDialogQuery_fragment")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    order: { type: "ObligationOrder", defaultValue: null }
    after: { type: "CursorKey", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
  ) {
    obligations(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: $order
    ) @connection(key: "LinkedObligationsDialogQuery_obligations") @required(action: THROW) {
      edges {
        node {
          id
          area
          source
          status
          owner @required(action: THROW) {
            fullName
          }
        }
      }
    }
  }
`;

interface LinkedObligationsDialogResultsProps {
  linkedObligations: readonly { id: string }[];
  // Items with a link or unlink request in flight.
  pendingIds?: ReadonlySet<string>;
  canUnlink?: boolean;
  onLink: (id: string) => void;
  onUnlink: (id: string) => void;
}

interface LinkedObligationsDialogProps extends LinkedObligationsDialogResultsProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function LinkedObligationsDialog({ open, onOpenChange, ...results }: LinkedObligationsDialogProps) {
  const { t } = useTranslation();

  return (
    <LinkDialog
      open={open}
      title={t("linkedObligationsDialog.title")}
      searchPlaceholder={t("linkedObligationsDialog.searchPlaceholder")}
      linkedCount={results.linkedObligations.length}
      onOpenChange={onOpenChange}
    >
      {(search, fetchKey) => (
        <LinkedObligationsDialogResults search={search} fetchKey={fetchKey} {...results} />
      )}
    </LinkDialog>
  );
}

function LinkedObligationsDialogResults(
  props: LinkedObligationsDialogResultsProps & { search: string; fetchKey: number },
) {
  const { search, fetchKey, linkedObligations, pendingIds, canUnlink = true, onLink, onUnlink } = props;
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const query = useLazyLoadQuery<LinkedObligationsDialogQuery>(
    obligationsQuery,
    { organizationId },
    { fetchPolicy: "network-only", fetchKey },
  );
  const { data, loadNext, hasNext, isLoadingNext } = usePaginationFragment<
    LinkedObligationsDialogQuery_fragment,
    LinkedObligationsDialogFragment$key
  >(obligationsFragment, query.organization as LinkedObligationsDialogFragment$key);
  const filtered = search.trim() !== "";
  const pages = useLinkPages({ filtered, hasNext, isLoadingNext, loadNext });
  const linkedIds = new Set(linkedObligations.map(obligation => obligation.id));
  const obligations = data.obligations.edges.map(edge => edge.node);
  const matches = obligations.filter(obligation =>
    matchesSearch(search, obligation.area, obligation.source, obligation.owner?.fullName),
  );

  return (
    <LinkDialogList
      filtered={filtered}
      pages={pages}
    >
      {matches.map(obligation => (
        <LinkDialogListItem
          key={obligation.id}
          name={obligation.area || t("linkedObligationsDialog.noArea")}
          meta={(
            <>
              <Text size={1}>{obligation.source || t("linkedObligationsDialog.noSource")}</Text>
              <Text size={1}>{obligation.owner?.fullName || t("linkedObligationsDialog.unassigned")}</Text>
              <ObligationStatusBadge status={obligation.status} />
            </>
          )}
          linked={linkedIds.has(obligation.id)}
          pending={pendingIds?.has(obligation.id) ?? false}
          canUnlink={canUnlink}
          onLink={() => onLink(obligation.id)}
          onUnlink={() => onUnlink(obligation.id)}
        />
      ))}
    </LinkDialogList>
  );
}
