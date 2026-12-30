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
import { useTranslation } from "react-i18next";
import { graphql, useLazyLoadQuery, usePaginationFragment } from "react-relay";

import type { LinkedDocumentsDialogFragment$key } from "#/__generated__/core/LinkedDocumentsDialogFragment.graphql";
import type { LinkedDocumentsDialogQuery } from "#/__generated__/core/LinkedDocumentsDialogQuery.graphql";
import type { LinkedDocumentsDialogQuery_fragment } from "#/__generated__/core/LinkedDocumentsDialogQuery_fragment.graphql";
import { LinkDialog } from "#/components/linked-items/LinkDialog";
import { LinkDialogList } from "#/components/linked-items/LinkDialogList";
import { LinkDialogListItem } from "#/components/linked-items/LinkDialogListItem";
import { matchesSearch } from "#/components/linked-items/matchesSearch";
import { useLinkPages } from "#/components/linked-items/useLinkPages";
import { useOrganizationId } from "#/hooks/useOrganizationId";

const documentsQuery = graphql`
  query LinkedDocumentsDialogQuery($organizationId: ID!) {
    organization: node(id: $organizationId) {
      id
      ... on Organization {
        ...LinkedDocumentsDialogFragment
      }
    }
  }
`;

const documentsFragment = graphql`
  fragment LinkedDocumentsDialogFragment on Organization
  @refetchable(queryName: "LinkedDocumentsDialogQuery_fragment")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    order: { type: "DocumentOrder", defaultValue: null }
    after: { type: "CursorKey", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
  ) {
    documents(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: $order
      filter: { status: [ACTIVE] }
    ) @connection(key: "LinkedDocumentsDialogQuery_documents") @required(action: THROW) {
      edges {
        node {
          id
          title
          documentType
        }
      }
    }
  }
`;

interface LinkedDocumentsDialogResultsProps {
  linkedDocuments: readonly { id: string }[];
  // Items with a link or unlink request in flight.
  pendingIds?: ReadonlySet<string>;
  canUnlink?: boolean;
  onLink: (id: string) => void;
  onUnlink: (id: string) => void;
}

interface LinkedDocumentsDialogProps extends LinkedDocumentsDialogResultsProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function LinkedDocumentsDialog({ open, onOpenChange, ...results }: LinkedDocumentsDialogProps) {
  const { t } = useTranslation();

  return (
    <LinkDialog
      open={open}
      title={t("linkedDocumentsDialog.title")}
      searchPlaceholder={t("linkedDocumentsDialog.searchPlaceholder")}
      linkedCount={results.linkedDocuments.length}
      onOpenChange={onOpenChange}
    >
      {(search, fetchKey) => (
        <LinkedDocumentsDialogResults search={search} fetchKey={fetchKey} {...results} />
      )}
    </LinkDialog>
  );
}

function LinkedDocumentsDialogResults(
  props: LinkedDocumentsDialogResultsProps & { search: string; fetchKey: number },
) {
  const { search, fetchKey, linkedDocuments, pendingIds, canUnlink = true, onLink, onUnlink } = props;
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const query = useLazyLoadQuery<LinkedDocumentsDialogQuery>(
    documentsQuery,
    { organizationId },
    { fetchPolicy: "network-only", fetchKey },
  );
  const { data, loadNext, hasNext, isLoadingNext } = usePaginationFragment<
    LinkedDocumentsDialogQuery_fragment,
    LinkedDocumentsDialogFragment$key
  >(documentsFragment, query.organization as LinkedDocumentsDialogFragment$key);
  const filtered = search.trim() !== "";
  const pages = useLinkPages({ filtered, hasNext, isLoadingNext, loadNext });
  const linkedIds = new Set(linkedDocuments.map(document => document.id));
  const documents = data.documents.edges.map(edge => edge.node);
  const matches = documents.filter(document =>
    matchesSearch(search, document.title),
  );

  return (
    <LinkDialogList
      filtered={filtered}
      pages={pages}
    >
      {matches.map(document => (
        <LinkDialogListItem
          key={document.id}
          name={document.title}
          meta={<Badge>{t(`ui.documentType.${document.documentType.toLowerCase()}`)}</Badge>}
          linked={linkedIds.has(document.id)}
          pending={pendingIds?.has(document.id) ?? false}
          canUnlink={canUnlink}
          onLink={() => onLink(document.id)}
          onUnlink={() => onUnlink(document.id)}
        />
      ))}
    </LinkDialogList>
  );
}
