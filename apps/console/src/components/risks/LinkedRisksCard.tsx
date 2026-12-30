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

import { LinkIcon, WarningIcon } from "@phosphor-icons/react";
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

import type { LinkedRisksCardFragment$key } from "#/__generated__/core/LinkedRisksCardFragment.graphql";
import { LinkedItemsSection } from "#/components/linked-items/LinkedItemsSection";
import { UnlinkButton } from "#/components/linked-items/UnlinkButton";
import { type LinkedItemsPagination, type LinkMutation, useLinkedItems } from "#/components/linked-items/useLinkedItems";
import { linkedItem } from "#/components/linked-items/variants";
import { TableEmptyRow } from "#/components/table/TableEmptyRow";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { LinkedRisksDialog } from "./LinkedRisksDialog";

const riskFragment = graphql`
  fragment LinkedRisksCardFragment on Risk {
    id
    referenceId
    name
  }
`;

type LinkedRisksCardItem = LinkedRisksCardFragment$key & { id: string };

interface LinkedRisksCardProps<Params> {
  risks: LinkedRisksCardItem[];
  pagination: LinkedItemsPagination;
  // Sent with the riskId in the attach and detach input.
  params: Params;
  connectionId: string;
  canLink: boolean;
  canUnlink: boolean;
  // Shows only the first items, with a button for the rest.
  previewCount?: number;
  onAttach: LinkMutation<{ riskId: string } & Params>;
  onDetach: LinkMutation<{ riskId: string } & Params>;
}

export function LinkedRisksCard<Params>(props: LinkedRisksCardProps<Params>) {
  const {
    risks, pagination, params, connectionId, canLink, canUnlink, previewCount, onAttach, onDetach,
  } = props;
  const { t } = useTranslation();
  const {
    sectionRef, totalCount, pages, isEmpty, visibleItems, hiddenCount, showAll,
    dialogOpen, setDialogOpen, pendingIds, link, unlink,
  } = useLinkedItems({
    items: risks,
    pagination,
    previewCount,
    connectionId,
    toInput: riskId => ({ riskId, ...params }),
    onAttach,
    onDetach,
  });

  return (
    <LinkedItemsSection
      ref={sectionRef}
      title={t("linkedRisksCard.title")}
      count={totalCount}
      hiddenCount={hiddenCount}
      pages={pages}
      linkLabel={t("linkedRisksCard.actions.link")}
      onLink={canLink && !isEmpty ? () => setDialogOpen(true) : undefined}
      onShowMore={showAll}
    >
      <Table size={2} variant="surface">
        <TableHeader>
          <TableRow align="center">
            <TableColumnHeaderCell>{t("linkedRisksCard.columns.referenceId")}</TableColumnHeaderCell>
            <TableColumnHeaderCell>{t("linkedRisksCard.columns.name")}</TableColumnHeaderCell>
            {canUnlink && <TableColumnHeaderCell aria-label={t("linkedItems.columns.actions")} />}
          </TableRow>
        </TableHeader>
        <TableBody>
          {isEmpty && (
            <TableEmptyRow
              colSpan={canUnlink ? 3 : 2}
              icon={<WarningIcon weight="duotone" />}
              title={t("linkedRisksCard.empty")}
              description={canLink ? t("linkedRisksCard.emptyDescription") : undefined}
            >
              {canLink && (
                <Button variant="solid" iconStart={<LinkIcon />} onClick={() => setDialogOpen(true)}>
                  {t("linkedRisksCard.actions.link")}
                </Button>
              )}
            </TableEmptyRow>
          )}
          {visibleItems.map(risk => (
            <LinkedRisksCardRow
              key={risk.id}
              riskKey={risk}
              canUnlink={canUnlink}
              pending={pendingIds.has(risk.id)}
              onUnlink={name => unlink(risk.id, name)}
            />
          ))}
        </TableBody>
      </Table>
      {canLink && (
        <LinkedRisksDialog
          open={dialogOpen}
          linkedRisks={risks}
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

interface LinkedRisksCardRowProps {
  riskKey: LinkedRisksCardItem;
  canUnlink: boolean;
  pending: boolean;
  onUnlink: (name: string) => void;
}

function LinkedRisksCardRow({ riskKey, canUnlink, pending, onUnlink }: LinkedRisksCardRowProps) {
  const risk = useFragment(riskFragment, riskKey);
  const organizationId = useOrganizationId();
  const { nameCell, name, reference } = linkedItem();

  return (
    <TableRow align="center" interactive>
      <TableCell>
        <Text size={2} className={reference()}>{risk.referenceId}</Text>
      </TableCell>
      <TableRowHeaderCell className={nameCell()}>
        <TableLink to={`/organizations/${organizationId}/risk-management/risks/${risk.id}`} className={name()}>
          {risk.name}
        </TableLink>
      </TableRowHeaderCell>
      {canUnlink && (
        <TableCell interactive justify="end">
          <UnlinkButton name={risk.name} loading={pending} onClick={() => onUnlink(risk.name)} />
        </TableCell>
      )}
    </TableRow>
  );
}
