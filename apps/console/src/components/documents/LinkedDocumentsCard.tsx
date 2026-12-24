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

import { FileTextIcon, LinkIcon } from "@phosphor-icons/react";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableLink } from "@probo/ui/src/v2/Table/TableLink";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { LinkedDocumentsCardFragment$key } from "#/__generated__/core/LinkedDocumentsCardFragment.graphql";
import { LinkedItemsSection } from "#/components/linked-items/LinkedItemsSection";
import { UnlinkButton } from "#/components/linked-items/UnlinkButton";
import { type LinkedItemsPagination, type LinkMutation, useLinkedItems } from "#/components/linked-items/useLinkedItems";
import { linkedItem } from "#/components/linked-items/variants";
import { TableEmptyRow } from "#/components/table/TableEmptyRow";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { LinkedDocumentsDialog } from "./LinkedDocumentsDialog";

const documentFragment = graphql`
  fragment LinkedDocumentsCardFragment on Document {
    id
    title
    documentType
    currentPublishedMajor
    pendingApprovalVersion {
      id
    }
  }
`;

type LinkedDocumentsCardItem = LinkedDocumentsCardFragment$key & { id: string };

interface LinkedDocumentsCardProps<Params> {
  documents: LinkedDocumentsCardItem[];
  pagination: LinkedItemsPagination;
  // Sent with the documentId in the attach and detach input.
  params: Params;
  connectionId: string;
  canLink: boolean;
  canUnlink: boolean;
  // Shows only the first items, with a button for the rest.
  previewCount?: number;
  onAttach: LinkMutation<{ documentId: string } & Params>;
  onDetach: LinkMutation<{ documentId: string } & Params>;
}

export function LinkedDocumentsCard<Params>(props: LinkedDocumentsCardProps<Params>) {
  const {
    documents, pagination, params, connectionId, canLink, canUnlink, previewCount, onAttach, onDetach,
  } = props;
  const { t } = useTranslation();
  const {
    sectionRef, totalCount, pages, isEmpty, visibleItems, hiddenCount, showAll,
    dialogOpen, setDialogOpen, pendingIds, link, unlink,
  } = useLinkedItems({
    items: documents,
    pagination,
    previewCount,
    connectionId,
    toInput: documentId => ({ documentId, ...params }),
    onAttach,
    onDetach,
  });

  return (
    <LinkedItemsSection
      ref={sectionRef}
      title={t("linkedDocumentsCard.title")}
      count={totalCount}
      hiddenCount={hiddenCount}
      pages={pages}
      linkLabel={t("linkedDocumentsCard.actions.link")}
      onLink={canLink && !isEmpty ? () => setDialogOpen(true) : undefined}
      onShowMore={showAll}
    >
      <Table size={2} variant="surface">
        <TableHeader>
          <TableRow align="center">
            <TableColumnHeaderCell>{t("linkedDocumentsCard.columns.name")}</TableColumnHeaderCell>
            <TableColumnHeaderCell>{t("linkedDocumentsCard.columns.type")}</TableColumnHeaderCell>
            <TableColumnHeaderCell>{t("linkedDocumentsCard.columns.state")}</TableColumnHeaderCell>
            {canUnlink && <TableColumnHeaderCell aria-label={t("linkedItems.columns.actions")} />}
          </TableRow>
        </TableHeader>
        <TableBody>
          {isEmpty && (
            <TableEmptyRow
              colSpan={canUnlink ? 4 : 3}
              icon={<FileTextIcon weight="duotone" />}
              title={t("linkedDocumentsCard.empty")}
              description={canLink ? t("linkedDocumentsCard.emptyDescription") : undefined}
            >
              {canLink && (
                <Button variant="solid" iconStart={<LinkIcon />} onClick={() => setDialogOpen(true)}>
                  {t("linkedDocumentsCard.actions.link")}
                </Button>
              )}
            </TableEmptyRow>
          )}
          {visibleItems.map(document => (
            <LinkedDocumentsCardRow
              key={document.id}
              documentKey={document}
              canUnlink={canUnlink}
              pending={pendingIds.has(document.id)}
              onUnlink={name => unlink(document.id, name)}
            />
          ))}
        </TableBody>
      </Table>
      {canLink && (
        <LinkedDocumentsDialog
          open={dialogOpen}
          linkedDocuments={documents}
          pendingIds={pendingIds}
          canUnlink={canUnlink}
          onOpenChange={setDialogOpen}
          onLink={link}
          onUnlink={id => unlink(id)}
        />
      )}
    </LinkedItemsSection>
  );
}

interface LinkedDocumentsCardRowProps {
  documentKey: LinkedDocumentsCardItem;
  canUnlink: boolean;
  pending: boolean;
  onUnlink: (name: string) => void;
}

function LinkedDocumentsCardRow({ documentKey, canUnlink, pending, onUnlink }: LinkedDocumentsCardRowProps) {
  const { t } = useTranslation();
  const document = useFragment(documentFragment, documentKey);
  const organizationId = useOrganizationId();
  const { nameCell, name } = linkedItem();
  const state = document.pendingApprovalVersion
    ? { color: "amber", labelKey: "ui.documentVersionBadge.pendingApproval" } as const
    : document.currentPublishedMajor != null
      ? { color: "green", labelKey: "ui.documentVersionBadge.published" } as const
      : { color: "neutral", labelKey: "ui.documentVersionBadge.draft" } as const;

  return (
    <TableRow align="center" interactive>
      <TableRowHeaderCell className={nameCell()}>
        <TableLink to={`/organizations/${organizationId}/governance/documents/${document.id}`} className={name()}>
          {document.title}
        </TableLink>
      </TableRowHeaderCell>
      <TableCell>
        <Badge>{t(`ui.documentType.${document.documentType.toLowerCase()}`)}</Badge>
      </TableCell>
      <TableCell>
        <Badge color={state.color}>{t(state.labelKey)}</Badge>
      </TableCell>
      {canUnlink && (
        <TableCell interactive justify="end">
          <UnlinkButton name={document.title} loading={pending} onClick={() => onUnlink(document.title)} />
        </TableCell>
      )}
    </TableRow>
  );
}
