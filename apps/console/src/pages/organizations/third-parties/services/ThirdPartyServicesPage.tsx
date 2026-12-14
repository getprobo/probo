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

import { usePageTitle } from "@probo/hooks";
import {
  Button,
  IconPlusLarge,
  PageHeader,
  Tbody,
  Th,
  Thead,
  Tr,
} from "@probo/ui";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePaginationFragment, usePreloadedQuery } from "react-relay";

import type { ThirdPartyServicesPageFragment$key } from "#/__generated__/core/ThirdPartyServicesPageFragment.graphql";
import type { ThirdPartyServicesPageQuery } from "#/__generated__/core/ThirdPartyServicesPageQuery.graphql";
import type { ThirdPartyServicesPageRefetchQuery } from "#/__generated__/core/ThirdPartyServicesPageRefetchQuery.graphql";
import { SortableTable, SortableTh } from "#/components/SortableTable";

import { CreateServiceDialog } from "../_components/CreateServiceDialog";
import { EditServiceDialog } from "../_components/EditServiceDialog";

import { ThirdPartyServiceRow } from "./_components/ThirdPartyServiceRow";

const thirdPartyServicesFragment = graphql`
  fragment ThirdPartyServicesPageFragment on ThirdParty
  @refetchable(queryName: "ThirdPartyServicesPageRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    order: { type: "ThirdPartyServiceOrder", defaultValue: null }
    after: { type: "CursorKey", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
  ) {
    id
    name
    canCreateService: permission(action: "core:thirdParty-service:create")
    services(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: $order
    ) @connection(key: "ThirdPartyServicesPage_services") @required(action: THROW) {
      __id
      edges {
        node {
          id
          canUpdate: permission(action: "core:thirdParty-service:update")
          canDelete: permission(action: "core:thirdParty-service:delete")
          ...ThirdPartyServiceRow_service
          ...EditServiceDialog_service
        }
      }
    }
  }
`;

export const thirdPartyServicesPageQuery = graphql`
  query ThirdPartyServicesPageQuery($thirdPartyId: ID!) {
    node(id: $thirdPartyId) {
      __typename
      ... on ThirdParty {
        ...ThirdPartyServicesPageFragment
      }
    }
  }
`;

interface ThirdPartyServicesPageProps {
  queryRef: PreloadedQuery<ThirdPartyServicesPageQuery>;
}

export default function ThirdPartyServicesPage(props: ThirdPartyServicesPageProps) {
  const { t } = useTranslation();
  const queryData = usePreloadedQuery<ThirdPartyServicesPageQuery>(thirdPartyServicesPageQuery, props.queryRef);
  if (queryData.node?.__typename !== "ThirdParty") {
    throw new Error("Third party not found");
  }

  const { data, ...pagination } = usePaginationFragment<
    ThirdPartyServicesPageRefetchQuery,
    ThirdPartyServicesPageFragment$key
  >(thirdPartyServicesFragment, queryData.node);

  const refetch = ({
    order,
  }: {
    order: { direction: string; field: string };
  }) => {
    pagination.refetch(
      {
        order: {
          direction: order.direction as "ASC" | "DESC",
          field: order.field as "NAME" | "CREATED_AT",
        },
      },
      { fetchPolicy: "network-only" },
    );
  };

  const connectionId = data.services.__id;
  const services = data.services.edges.map(edge => edge.node);
  const [editingService, setEditingService]
    = useState<(typeof services)[number] | null>(null);
  const hasAnyAction = services.some(
    service => service.canUpdate || service.canDelete,
  );

  usePageTitle(t("thirdPartyServicesPage.pageTitle", { name: data.name }));

  return (
    <div className="space-y-6">
      <PageHeader
        title={t("thirdPartyServicesPage.title")}
        description={t("thirdPartyServicesPage.description")}
      >
        {data.canCreateService && (
          <CreateServiceDialog thirdPartyId={data.id} connectionId={connectionId}>
            <Button icon={IconPlusLarge}>{t("thirdPartyServicesPage.actions.add")}</Button>
          </CreateServiceDialog>
        )}
      </PageHeader>

      <SortableTable {...pagination} refetch={refetch}>
        <Thead>
          <Tr>
            <SortableTh field="NAME">{t("thirdPartyServicesPage.columns.name")}</SortableTh>
            <Th>{t("thirdPartyServicesPage.columns.description")}</Th>
            {hasAnyAction && <Th>{t("thirdPartyServicesPage.columns.actions")}</Th>}
          </Tr>
        </Thead>
        <Tbody>
          {services.map(service => (
            <ThirdPartyServiceRow
              key={service.id}
              serviceKey={service}
              connectionId={connectionId}
              onEdit={() => setEditingService(service)}
            />
          ))}
        </Tbody>
      </SortableTable>

      {editingService && editingService.canUpdate && (
        <EditServiceDialog
          serviceKey={editingService}
          onClose={() => setEditingService(null)}
        />
      )}
    </div>
  );
}
