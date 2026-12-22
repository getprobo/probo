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

import { ShieldCheckIcon } from "@phosphor-icons/react";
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
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import {
  graphql,
  type PreloadedQuery,
  usePaginationFragment,
  usePreloadedQuery,
} from "react-relay";

import type { RiskControlsPage_risk$key } from "#/__generated__/core/RiskControlsPage_risk.graphql";
import type { RiskControlsPageQuery } from "#/__generated__/core/RiskControlsPageQuery.graphql";
import type { RiskControlsPageRefetchQuery } from "#/__generated__/core/RiskControlsPageRefetchQuery.graphql";
import { LinkedItemsSection } from "#/components/linked-items/LinkedItemsSection";
import { linkedItem } from "#/components/linked-items/variants";
import { TableEmptyRow } from "#/components/table/TableEmptyRow";
import { useTableSort } from "#/components/table/useTableSort";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { risksPage } from "../variants";

export const riskControlsPageQuery = graphql`
  query RiskControlsPageQuery($riskId: ID!) {
    node(id: $riskId) {
      __typename
      ... on Risk {
        ...RiskControlsPage_risk
      }
    }
  }
`;

const controlsFragment = graphql`
  fragment RiskControlsPage_risk on Risk
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    after: { type: "CursorKey" }
    last: { type: "Int", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    order: { type: "ControlOrder", defaultValue: null }
    filter: { type: "ControlFilter", defaultValue: null }
  )
  @refetchable(queryName: "RiskControlsPageRefetchQuery") {
    id
    controls(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: $order
      filter: $filter
    ) @connection(key: "RiskControlsPage_controls") @required(action: THROW) {
      totalCount
      edges {
        node {
          id
          sectionTitle
          name
          framework @required(action: THROW) {
            id
            name
          }
        }
      }
    }
  }
`;

const PAGE_SIZE = 20;

interface RiskControlsPageProps {
  queryRef: PreloadedQuery<RiskControlsPageQuery>;
}

export default function RiskControlsPage(props: RiskControlsPageProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const data = usePreloadedQuery<RiskControlsPageQuery>(riskControlsPageQuery, props.queryRef);
  if (data.node?.__typename !== "Risk") {
    throw new Error("Risk not found");
  }
  const { data: risk, hasNext, isLoadingNext, loadNext, refetch } = usePaginationFragment<
    RiskControlsPageRefetchQuery,
    RiskControlsPage_risk$key
  >(controlsFragment, data.node);
  const { sortProps, isPending } = useTableSort<"SECTION_TITLE">(null, (order) => {
    refetch({ order }, { fetchPolicy: "network-only" });
  });
  const controls = risk.controls.edges.map(edge => edge.node);
  const { list, loadMore } = risksPage({ pending: isPending });
  const { nameCell, name } = linkedItem();

  return (
    <LinkedItemsSection
      title={t("riskControlsPage.title")}
      count={risk.controls.totalCount ?? undefined}
    >
      <div className={list()} aria-busy={isPending}>
        <Table size={2} variant="surface">
          <TableHeader>
            <TableRow align="center">
              <TableColumnHeaderCell {...sortProps("SECTION_TITLE")}>
                {t("riskControlsPage.columns.reference")}
              </TableColumnHeaderCell>
              <TableColumnHeaderCell>{t("riskControlsPage.columns.name")}</TableColumnHeaderCell>
              <TableColumnHeaderCell>{t("riskControlsPage.columns.framework")}</TableColumnHeaderCell>
            </TableRow>
          </TableHeader>
          <TableBody>
            {controls.length === 0 && (
              <TableEmptyRow
                colSpan={3}
                icon={<ShieldCheckIcon weight="duotone" />}
                title={t("riskControlsPage.empty")}
                description={t("riskControlsPage.emptyDescription")}
              />
            )}
            {controls.map(control => (
              <TableRow key={control.id} align="center" interactive>
                <TableCell>
                  <Badge>{control.sectionTitle}</Badge>
                </TableCell>
                <TableRowHeaderCell className={nameCell()}>
                  <TableLink
                    to={`/organizations/${organizationId}/governance/frameworks/${control.framework.id}/controls/${control.id}`}
                    className={name()}
                  >
                    {control.name}
                  </TableLink>
                </TableRowHeaderCell>
                <TableCell>
                  <Text size={2}>{control.framework.name}</Text>
                </TableCell>
              </TableRow>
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
    </LinkedItemsSection>
  );
}
