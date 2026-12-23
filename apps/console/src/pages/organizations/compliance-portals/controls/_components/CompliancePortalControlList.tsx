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

import { Tbody, Td, Th, Thead, Tr } from "@probo/ui";
import type { ComponentProps } from "react";
import { useTranslation } from "react-i18next";
import { useFragment, usePaginationFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { CompliancePortalControlList_compliancePortal$key } from "#/__generated__/core/CompliancePortalControlList_compliancePortal.graphql";
import type { CompliancePortalControlList_organization$key } from "#/__generated__/core/CompliancePortalControlList_organization.graphql";
import type {
  CompliancePortalControlListPaginationQuery,
  ControlOrderField,
} from "#/__generated__/core/CompliancePortalControlListPaginationQuery.graphql";
import { SortableTable, SortableTh } from "#/components/SortableTable";

import { CompliancePortalControlListItem } from "./CompliancePortalControlListItem";

const compliancePortalFragment = graphql`
  fragment CompliancePortalControlList_compliancePortal on CompliancePortal {
    id
    ...CompliancePortalControlListItem_compliancePortal
  }
`;

const organizationFragment = graphql`
  fragment CompliancePortalControlList_organization on Organization
  @refetchable(queryName: "CompliancePortalControlListPaginationQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    order: {
      type: "ControlOrder"
      defaultValue: { field: SECTION_TITLE, direction: ASC }
    }
    compliancePortalId: { type: "ID!" }
  ) {
    controls(
      first: $first
      after: $after
      before: $before
      last: $last
      orderBy: $order
    )
      @connection(
        key: "CompliancePortalControlList_controls"
        filters: ["orderBy"]
      ) @required(action: THROW) {
      edges {
        node {
          id
          ...CompliancePortalControlListItem_control
            @arguments(compliancePortalId: $compliancePortalId)
        }
      }
    }
  }
`;

export function CompliancePortalControlList(props: {
  organizationKey: CompliancePortalControlList_organization$key;
  compliancePortalKey: CompliancePortalControlList_compliancePortal$key;
}) {
  const { t } = useTranslation("organizations/compliance-portals");
  const compliancePortal = useFragment(
    compliancePortalFragment,
    props.compliancePortalKey,
  );
  const pagination = usePaginationFragment<
    CompliancePortalControlListPaginationQuery,
    CompliancePortalControlList_organization$key
  >(organizationFragment, props.organizationKey);

  const controls = pagination.data.controls.edges.map(({ node }) => node);
  const refetch: ComponentProps<typeof SortableTable>["refetch"] = ({ order }) => {
    const nextOrder = {
      direction: order.direction,
      field: order.field as ControlOrderField,
    };
    pagination.refetch({
      compliancePortalId: compliancePortal.id,
      order: nextOrder,
    });
  };

  return (
    <div className="space-y-2.5">
      <SortableTable
        {...pagination}
        refetch={refetch}
        initialOrder={{ field: "SECTION_TITLE", direction: "ASC" }}
      >
        <Thead>
          <Tr>
            <Th className="w-24">{t("controlList.columns.displayed")}</Th>
            <SortableTh field="SECTION_TITLE">
              {t("controlList.columns.reference")}
            </SortableTh>
            <Th>{t("controlList.columns.framework")}</Th>
            <Th>{t("controlList.columns.name")}</Th>
            <Th>{t("controlList.columns.publicDescription")}</Th>
          </Tr>
        </Thead>
        <Tbody>
          {controls.length === 0 && (
            <Tr>
              <Td colSpan={5} className="text-center text-txt-secondary">
                {t("controlList.empty")}
              </Td>
            </Tr>
          )}
          {controls.map(control => (
            <CompliancePortalControlListItem
              key={control.id}
              controlKey={control}
              compliancePortalKey={compliancePortal}
            />
          ))}
        </Tbody>
      </SortableTable>
    </div>
  );
}
