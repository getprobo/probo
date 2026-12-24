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

import { LinkIcon, ScalesIcon } from "@phosphor-icons/react";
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
import { graphql, useFragment } from "react-relay";

import type { LinkedObligationsCardFragment$key } from "#/__generated__/core/LinkedObligationsCardFragment.graphql";
import { LinkedItemsSection } from "#/components/linked-items/LinkedItemsSection";
import { UnlinkButton } from "#/components/linked-items/UnlinkButton";
import { type LinkedItemsPagination, type LinkMutation, useLinkedItems } from "#/components/linked-items/useLinkedItems";
import { linkedItem } from "#/components/linked-items/variants";
import { TableEmptyRow } from "#/components/table/TableEmptyRow";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { LinkedObligationsDialog } from "./LinkedObligationsDialog";
import { ObligationStatusBadge } from "./ObligationStatusBadge";

const obligationFragment = graphql`
  fragment LinkedObligationsCardFragment on Obligation {
    id
    area
    source
    status
    owner @required(action: THROW) {
      fullName
    }
  }
`;

type LinkedObligationsCardItem = LinkedObligationsCardFragment$key & { id: string };

interface LinkedObligationsCardProps<Params> {
  obligations: LinkedObligationsCardItem[];
  pagination: LinkedItemsPagination;
  // Sent with the obligationId in the attach and detach input.
  params: Params;
  connectionId: string;
  canLink: boolean;
  canUnlink: boolean;
  // Shows only the first items, with a button for the rest.
  previewCount?: number;
  onAttach: LinkMutation<{ obligationId: string } & Params>;
  onDetach: LinkMutation<{ obligationId: string } & Params>;
}

export function LinkedObligationsCard<Params>(props: LinkedObligationsCardProps<Params>) {
  const {
    obligations, pagination, params, connectionId, canLink, canUnlink, previewCount, onAttach, onDetach,
  } = props;
  const { t } = useTranslation();
  const {
    sectionRef, totalCount, pages, isEmpty, visibleItems, hiddenCount, showAll,
    dialogOpen, setDialogOpen, pendingIds, link, unlink,
  } = useLinkedItems({
    items: obligations,
    pagination,
    previewCount,
    connectionId,
    toInput: obligationId => ({ obligationId, ...params }),
    onAttach,
    onDetach,
  });

  return (
    <LinkedItemsSection
      ref={sectionRef}
      title={t("linkedObligationsCard.title")}
      count={totalCount}
      hiddenCount={hiddenCount}
      pages={pages}
      linkLabel={t("linkedObligationsCard.actions.link")}
      onLink={canLink && !isEmpty ? () => setDialogOpen(true) : undefined}
      onShowMore={showAll}
    >
      <Table size={2} variant="surface">
        <TableHeader>
          <TableRow align="center">
            <TableColumnHeaderCell>{t("linkedObligationsCard.columns.area")}</TableColumnHeaderCell>
            <TableColumnHeaderCell>{t("linkedObligationsCard.columns.source")}</TableColumnHeaderCell>
            <TableColumnHeaderCell>{t("linkedObligationsCard.columns.status")}</TableColumnHeaderCell>
            <TableColumnHeaderCell>{t("linkedObligationsCard.columns.owner")}</TableColumnHeaderCell>
            {canUnlink && <TableColumnHeaderCell aria-label={t("linkedItems.columns.actions")} />}
          </TableRow>
        </TableHeader>
        <TableBody>
          {isEmpty && (
            <TableEmptyRow
              colSpan={canUnlink ? 5 : 4}
              icon={<ScalesIcon weight="duotone" />}
              title={t("linkedObligationsCard.empty")}
              description={canLink ? t("linkedObligationsCard.emptyDescription") : undefined}
            >
              {canLink && (
                <Button variant="solid" iconStart={<LinkIcon />} onClick={() => setDialogOpen(true)}>
                  {t("linkedObligationsCard.actions.link")}
                </Button>
              )}
            </TableEmptyRow>
          )}
          {visibleItems.map(obligation => (
            <LinkedObligationsCardRow
              key={obligation.id}
              obligationKey={obligation}
              canUnlink={canUnlink}
              pending={pendingIds.has(obligation.id)}
              onUnlink={name => unlink(obligation.id, name)}
            />
          ))}
        </TableBody>
      </Table>
      {canLink && (
        <LinkedObligationsDialog
          open={dialogOpen}
          linkedObligations={obligations}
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

interface LinkedObligationsCardRowProps {
  obligationKey: LinkedObligationsCardItem;
  canUnlink: boolean;
  pending: boolean;
  onUnlink: (name: string) => void;
}

function LinkedObligationsCardRow({ obligationKey, canUnlink, pending, onUnlink }: LinkedObligationsCardRowProps) {
  const { t } = useTranslation();
  const obligation = useFragment(obligationFragment, obligationKey);
  const organizationId = useOrganizationId();
  const { nameCell, name } = linkedItem();
  const area = obligation.area || t("linkedObligationsCard.noArea");

  return (
    <TableRow align="center" interactive>
      <TableRowHeaderCell className={nameCell()}>
        <TableLink to={`/organizations/${organizationId}/registries/obligations/${obligation.id}`} className={name()}>
          {area}
        </TableLink>
      </TableRowHeaderCell>
      <TableCell>
        <Text size={2}>{obligation.source || t("linkedObligationsCard.noSource")}</Text>
      </TableCell>
      <TableCell>
        <ObligationStatusBadge status={obligation.status} />
      </TableCell>
      <TableCell>
        <Text size={2}>{obligation.owner?.fullName || t("linkedObligationsCard.unassigned")}</Text>
      </TableCell>
      {canUnlink && (
        <TableCell interactive justify="end">
          <UnlinkButton name={area} loading={pending} onClick={() => onUnlink(area)} />
        </TableCell>
      )}
    </TableRow>
  );
}
