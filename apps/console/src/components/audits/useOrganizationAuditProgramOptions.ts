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

import { graphql, useLazyLoadQuery, usePaginationFragment } from "react-relay";

import type { useOrganizationAuditProgramOptions_organization$key } from "#/__generated__/core/useOrganizationAuditProgramOptions_organization.graphql";
import type { useOrganizationAuditProgramOptionsPaginationQuery } from "#/__generated__/core/useOrganizationAuditProgramOptionsPaginationQuery.graphql";
import type { useOrganizationAuditProgramOptionsQuery } from "#/__generated__/core/useOrganizationAuditProgramOptionsQuery.graphql";
import { useLoadAllPages } from "#/lib/relay/useLoadAllPages";

const PAGE_SIZE = 100;

const organizationAuditProgramOptionsQuery = graphql`
  query useOrganizationAuditProgramOptionsQuery($organizationId: ID!) {
    organization: node(id: $organizationId) {
      ... on Organization {
        ...useOrganizationAuditProgramOptions_organization
      }
    }
  }
`;

const organizationAuditProgramOptionsFragment = graphql`
  fragment useOrganizationAuditProgramOptions_organization on Organization
  @refetchable(queryName: "useOrganizationAuditProgramOptionsPaginationQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 100 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    auditPrograms(
      first: $first
      after: $after
      orderBy: { field: NAME, direction: ASC }
    ) @connection(key: "useOrganizationAuditProgramOptions_auditPrograms") @required(action: THROW) {
      edges {
        node {
          id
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

export type OrganizationAuditProgramOption = {
  id: string;
  name: string;
  frameworkId: string;
  frameworkName: string;
};

export function useOrganizationAuditProgramOptions(
  organizationId: string,
): {
  auditPrograms: OrganizationAuditProgramOption[];
  failed: boolean;
  retry: () => void;
} {
  const queryData = useLazyLoadQuery<useOrganizationAuditProgramOptionsQuery>(
    organizationAuditProgramOptionsQuery,
    { organizationId },
    { fetchPolicy: "store-and-network" },
  );
  const { data, hasNext, isLoadingNext, loadNext } = usePaginationFragment<
    useOrganizationAuditProgramOptionsPaginationQuery,
    useOrganizationAuditProgramOptions_organization$key
  >(
    organizationAuditProgramOptionsFragment,
    queryData.organization as useOrganizationAuditProgramOptions_organization$key,
  );
  const { failed, retry } = useLoadAllPages({
    hasNext,
    isLoadingNext,
    loadNext,
    pageSize: PAGE_SIZE,
  });

  const auditPrograms = data.auditPrograms.edges.map(({ node }) => ({
    id: node.id,
    name: node.name,
    frameworkId: node.framework.id,
    frameworkName: node.framework.name,
  }));

  return { auditPrograms, failed, retry };
}
