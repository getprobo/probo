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

import { LinkIcon, ShieldCheckIcon } from "@phosphor-icons/react";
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

import type { LinkedInternalControlsCardFragment$key } from "#/__generated__/core/LinkedInternalControlsCardFragment.graphql";
import { LinkedItemsSection } from "#/components/linked-items/LinkedItemsSection";
import { UnlinkButton } from "#/components/linked-items/UnlinkButton";
import { type LinkedItemsPagination, type LinkMutation, useLinkedItems } from "#/components/linked-items/useLinkedItems";
import { linkedItem } from "#/components/linked-items/variants";
import { TableEmptyRow } from "#/components/table/TableEmptyRow";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { InternalControlStatusBadge } from "./InternalControlStatusBadge";
import { LinkedInternalControlsDialog } from "./LinkedInternalControlsDialog";

const internalControlFragment = graphql`
  fragment LinkedInternalControlsCardFragment on InternalControl {
    id
    name
    implementationStatus
  }
`;

type LinkedInternalControlsCardItem = LinkedInternalControlsCardFragment$key & { id: string };

interface LinkedInternalControlsCardProps<Params> {
  internalControls: LinkedInternalControlsCardItem[];
  pagination: LinkedItemsPagination;
  // Sent with the internalControlId in the attach and detach input.
  params: Params;
  connectionId: string;
  canLink: boolean;
  canUnlink: boolean;
  // Shows only the first items, with a button for the rest.
  previewCount?: number;
  onAttach: LinkMutation<{ internalControlId: string } & Params>;
  onDetach: LinkMutation<{ internalControlId: string } & Params>;
}

export function LinkedInternalControlsCard<Params>(props: LinkedInternalControlsCardProps<Params>) {
  const {
    internalControls, pagination, params, connectionId, canLink, canUnlink, previewCount, onAttach, onDetach,
  } = props;
  const { t } = useTranslation();
  const {
    sectionRef, totalCount, pages, isEmpty, visibleItems, hiddenCount, showAll,
    dialogOpen, setDialogOpen, pendingIds, link, unlink,
  } = useLinkedItems({
    items: internalControls,
    pagination,
    previewCount,
    connectionId,
    toInput: internalControlId => ({ internalControlId, ...params }),
    onAttach,
    onDetach,
  });

  return (
    <LinkedItemsSection
      ref={sectionRef}
      title={t("linkedInternalControlsCard.title")}
      count={totalCount}
      hiddenCount={hiddenCount}
      pages={pages}
      linkLabel={t("linkedInternalControlsCard.actions.link")}
      onLink={canLink && !isEmpty ? () => setDialogOpen(true) : undefined}
      onShowMore={showAll}
    >
      <Table size={2} variant="surface">
        <TableHeader>
          <TableRow align="center">
            <TableColumnHeaderCell>{t("linkedInternalControlsCard.columns.name")}</TableColumnHeaderCell>
            <TableColumnHeaderCell>{t("linkedInternalControlsCard.columns.state")}</TableColumnHeaderCell>
            {canUnlink && <TableColumnHeaderCell aria-label={t("linkedItems.columns.actions")} />}
          </TableRow>
        </TableHeader>
        <TableBody>
          {isEmpty && (
            <TableEmptyRow
              colSpan={canUnlink ? 3 : 2}
              icon={<ShieldCheckIcon weight="duotone" />}
              title={t("linkedInternalControlsCard.empty")}
              description={canLink ? t("linkedInternalControlsCard.emptyDescription") : undefined}
            >
              {canLink && (
                <Button variant="solid" iconStart={<LinkIcon />} onClick={() => setDialogOpen(true)}>
                  {t("linkedInternalControlsCard.actions.link")}
                </Button>
              )}
            </TableEmptyRow>
          )}
          {visibleItems.map(internalControl => (
            <LinkedInternalControlsCardRow
              key={internalControl.id}
              internalControlKey={internalControl}
              canUnlink={canUnlink}
              pending={pendingIds.has(internalControl.id)}
              onUnlink={name => unlink(internalControl.id, name)}
            />
          ))}
        </TableBody>
      </Table>
      {canLink && (
        <LinkedInternalControlsDialog
          open={dialogOpen}
          linkedInternalControls={internalControls}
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

interface LinkedInternalControlsCardRowProps {
  internalControlKey: LinkedInternalControlsCardItem;
  canUnlink: boolean;
  pending: boolean;
  onUnlink: (name: string) => void;
}

function LinkedInternalControlsCardRow(props: LinkedInternalControlsCardRowProps) {
  const { internalControlKey, canUnlink, pending, onUnlink } = props;
  const internalControl = useFragment(internalControlFragment, internalControlKey);
  const organizationId = useOrganizationId();
  const { nameCell, name } = linkedItem();

  return (
    <TableRow align="center" interactive>
      <TableRowHeaderCell className={nameCell()}>
        <TableLink to={`/organizations/${organizationId}/governance/internal-controls/${internalControl.id}`} className={name()}>
          {internalControl.name}
        </TableLink>
      </TableRowHeaderCell>
      <TableCell>
        <InternalControlStatusBadge status={internalControl.implementationStatus} />
      </TableCell>
      {canUnlink && (
        <TableCell interactive justify="end">
          <UnlinkButton name={internalControl.name} loading={pending} onClick={() => onUnlink(internalControl.name)} />
        </TableCell>
      )}
    </TableRow>
  );
}
