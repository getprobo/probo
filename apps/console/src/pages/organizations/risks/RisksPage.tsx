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

import { FileTextIcon, PlusIcon, UploadSimpleIcon, WarningIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { ButtonLink } from "@probo/ui/src/v2/Button/ButtonLink";
import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import {
  graphql,
  type PreloadedQuery,
  usePaginationFragment,
  usePreloadedQuery,
} from "react-relay";
import { useNavigate } from "react-router";

import type { RisksPageFragment$key } from "#/__generated__/core/RisksPageFragment.graphql";
import type { RisksPageQuery } from "#/__generated__/core/RisksPageQuery.graphql";
import type { RisksPageRefetchQuery } from "#/__generated__/core/RisksPageRefetchQuery.graphql";
import { TableEmptyRow } from "#/components/table/TableEmptyRow";
import { useTableSort } from "#/components/table/useTableSort";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { FormRiskDialog } from "./_components/FormRiskDialog";
import { PublishRiskListDialog } from "./_components/PublishRiskListDialog";
import { RiskListItem } from "./_components/RiskListItem";
import { riskColumnWidth, risksPage } from "./variants";

export const risksPageQuery = graphql`
  query RisksPageQuery($organizationId: ID!) {
    organization: node(id: $organizationId) {
      id
      ...RisksPageFragment
    }
  }
`;

const risksFragment = graphql`
  fragment RisksPageFragment on Organization
  @refetchable(queryName: "RisksPageRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    order: {
      type: "RiskOrder"
      defaultValue: { direction: DESC, field: CREATED_AT }
    }
    after: { type: "CursorKey", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
  ) {
    canCreateRisk: permission(action: "risk-management:risk:create")
    canPublishRisk: permission(action: "risk-management:risk:publish")
    risksDocument {
      id
      defaultApprovers @required(action: THROW) {
        ...PublishListDialog_approver
      }
    }
    risks(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: $order
    ) @connection(key: "RisksPage_risks", filters: []) @required(action: THROW) {
      __id
      edges {
        node {
          id
          ...RiskListItem_risk
        }
      }
    }
  }
`;

export const RisksConnectionKey = "RisksPage_risks";

const PAGE_SIZE = 50;

interface RisksPageProps {
  queryRef: PreloadedQuery<RisksPageQuery>;
}

export function RisksPage({ queryRef }: RisksPageProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const navigate = useNavigate();
  const [createOpen, setCreateOpen] = useState(false);

  const queryData = usePreloadedQuery<RisksPageQuery>(risksPageQuery, queryRef);
  const { data: organization, hasNext, isLoadingNext, loadNext, refetch } = usePaginationFragment<
    RisksPageRefetchQuery,
    RisksPageFragment$key
  >(risksFragment, queryData.organization);
  const { sortProps, isPending } = useTableSort<"REFERENCE_ID" | "NAME" | "CATEGORY">(null, (order) => {
    refetch({ order }, { fetchPolicy: "network-only" });
  });

  usePageTitle(t("nav.risks"));

  const { canCreateRisk, canPublishRisk, risksDocument } = organization;
  const risks = organization.risks.edges.map(edge => edge.node);
  const connectionId = organization.risks.__id;
  const documentUrl = (documentId: string) =>
    `/organizations/${organizationId}/governance/documents/${documentId}`;
  const { root, header, intro, description, actions, list, nameCell, loadMore } = risksPage({ pending: isPending });

  const createButton = canCreateRisk && (
    <Button variant="solid" iconStart={<PlusIcon />} onClick={() => setCreateOpen(true)}>
      {t("risksPage.actions.newRisk")}
    </Button>
  );

  return (
    <div className={root()}>
      <div className={header()}>
        <div className={intro()}>
          <Heading level={1} size={6} weight="medium" highContrast>{t("nav.risks")}</Heading>
          <Text size={2} className={description()}>{t("risksPage.description")}</Text>
        </div>
        <div className={actions()}>
          {risksDocument && (
            <ButtonLink
              to={documentUrl(risksDocument.id)}
              variant="soft"
              color="neutral"
              iconStart={<FileTextIcon />}
            >
              {t("risksPage.actions.document")}
            </ButtonLink>
          )}
          {canPublishRisk && (
            <PublishRiskListDialog
              organizationId={organizationId}
              defaultApprovers={risksDocument?.defaultApprovers ?? []}
              onPublished={documentId => void navigate(documentUrl(documentId))}
            >
              <Button variant="soft" color="neutral" iconStart={<UploadSimpleIcon />}>
                {t("risksPage.actions.publish")}
              </Button>
            </PublishRiskListDialog>
          )}
          {risks.length > 0 && createButton}
        </div>
      </div>

      <div className={list()} aria-busy={isPending}>
        <Table size={2} variant="surface" layout="fixed">
          <TableHeader>
            <TableRow align="center">
              <TableColumnHeaderCell width={riskColumnWidth.reference} {...sortProps("REFERENCE_ID")}>
                {t("risksPage.columns.referenceId")}
              </TableColumnHeaderCell>
              <TableColumnHeaderCell
                className={nameCell()}
                minWidth={riskColumnWidth.name}
                {...sortProps("NAME")}
              >
                {t("risksPage.columns.name")}
              </TableColumnHeaderCell>
              <TableColumnHeaderCell width={riskColumnWidth.category} {...sortProps("CATEGORY")}>
                {t("risksPage.columns.category")}
              </TableColumnHeaderCell>
              <TableColumnHeaderCell width={riskColumnWidth.actions} aria-label={t("common.actions.moreActions")} />
            </TableRow>
          </TableHeader>
          <TableBody>
            {risks.length === 0
              ? (
                  <TableEmptyRow
                    colSpan={4}
                    icon={<WarningIcon weight="duotone" />}
                    title={t("risksPage.empty.title")}
                    description={t("risksPage.empty.description")}
                  >
                    {createButton}
                  </TableEmptyRow>
                )
              : risks.map(risk => (
                  <RiskListItem key={risk.id} riskKey={risk} connectionId={connectionId} />
                ))}
          </TableBody>
        </Table>
        {hasNext && (
          <Button
            variant="ghost"
            color="neutral"
            className={loadMore()}
            loading={isLoadingNext}
            onClick={() => loadNext(PAGE_SIZE)}
          >
            {t("common.actions.loadMore")}
          </Button>
        )}
      </div>

      {canCreateRisk && (
        <FormRiskDialog open={createOpen} onOpenChange={setCreateOpen} connectionId={connectionId} />
      )}
    </div>
  );
}
