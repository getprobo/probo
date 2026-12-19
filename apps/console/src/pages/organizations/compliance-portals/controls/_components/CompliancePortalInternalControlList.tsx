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
import { type ComponentProps, useEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import { useFragment, usePaginationFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { CompliancePortalInternalControlList_compliancePortal$key } from "#/__generated__/core/CompliancePortalInternalControlList_compliancePortal.graphql";
import type { CompliancePortalInternalControlList_organization$key } from "#/__generated__/core/CompliancePortalInternalControlList_organization.graphql";
import type {
  CompliancePortalInternalControlListPaginationQuery,
  InternalControlOrderField,
} from "#/__generated__/core/CompliancePortalInternalControlListPaginationQuery.graphql";
import { SortableTable, SortableTh } from "#/components/SortableTable";

import { CompliancePortalInternalControlListItem } from "./CompliancePortalInternalControlListItem";

const compliancePortalFragment = graphql`
  fragment CompliancePortalInternalControlList_compliancePortal on CompliancePortal {
    id
    ...CompliancePortalInternalControlListItem_compliancePortal
  }
`;

const organizationFragment = graphql`
  fragment CompliancePortalInternalControlList_organization on Organization
  @refetchable(queryName: "CompliancePortalInternalControlListPaginationQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    order: {
      type: "InternalControlOrder"
      defaultValue: { field: NAME, direction: ASC }
    }
    compliancePortalId: { type: "ID!" }
  ) {
    internalControls(
      first: $first
      after: $after
      before: $before
      last: $last
      orderBy: $order
    )
      @connection(
        key: "CompliancePortalInternalControlList_internalControls"
        filters: ["orderBy"]
      ) @required(action: THROW) {
      edges {
        node {
          id
          ...CompliancePortalInternalControlListItem_internalControl
            @arguments(compliancePortalId: $compliancePortalId)
        }
      }
    }
  }
`;

export function CompliancePortalInternalControlList(props: {
  organizationKey: CompliancePortalInternalControlList_organization$key;
  compliancePortalKey: CompliancePortalInternalControlList_compliancePortal$key;
  refreshCount?: number;
}) {
  const { t } = useTranslation("organizations/compliance-portals");
  const compliancePortal = useFragment(
    compliancePortalFragment,
    props.compliancePortalKey,
  );
  const pagination = usePaginationFragment<
    CompliancePortalInternalControlListPaginationQuery,
    CompliancePortalInternalControlList_organization$key
  >(organizationFragment, props.organizationKey);

  const { refetch: refetchList } = pagination;
  const refreshCount = props.refreshCount ?? 0;
  const currentOrderRef = useRef<{
    direction: "ASC" | "DESC";
    field: InternalControlOrderField;
  }>({ direction: "ASC", field: "NAME" });

  useEffect(() => {
    if (refreshCount === 0) {
      return;
    }
    refetchList(
      {
        compliancePortalId: compliancePortal.id,
        order: currentOrderRef.current,
      },
      { fetchPolicy: "network-only" },
    );
  }, [compliancePortal.id, refetchList, refreshCount]);

  const internalControls = pagination.data.internalControls.edges.map(({ node }) => node);
  const refetch: ComponentProps<typeof SortableTable>["refetch"] = ({ order }) => {
    const nextOrder = {
      direction: order.direction,
      field: order.field as InternalControlOrderField,
    };
    currentOrderRef.current = nextOrder;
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
        initialOrder={{ field: "NAME", direction: "ASC" }}
      >
        <Thead>
          <Tr>
            <Th className="w-24">{t("internalControlList.columns.displayed")}</Th>
            <SortableTh field="NAME">
              {t("internalControlList.columns.name")}
            </SortableTh>
            <SortableTh field="CATEGORY">
              {t("internalControlList.columns.category")}
            </SortableTh>
            <SortableTh field="IMPLEMENTATION_STATUS">
              {t("internalControlList.columns.status")}
            </SortableTh>
          </Tr>
        </Thead>
        <Tbody>
          {internalControls.length === 0 && (
            <Tr>
              <Td colSpan={4} className="text-center text-txt-secondary">
                {t("internalControlList.empty")}
              </Td>
            </Tr>
          )}
          {internalControls.map(internalControl => (
            <CompliancePortalInternalControlListItem
              key={internalControl.id}
              internalControlKey={internalControl}
              compliancePortalKey={compliancePortal}
            />
          ))}
        </Tbody>
      </SortableTable>
    </div>
  );
}
