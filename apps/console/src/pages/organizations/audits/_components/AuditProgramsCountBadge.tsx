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

import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { graphql, useLazyLoadQuery } from "react-relay";

import type { AuditProgramsCountBadgeQuery } from "#/__generated__/core/AuditProgramsCountBadgeQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

const auditProgramsCountBadgeQuery = graphql`
  query AuditProgramsCountBadgeQuery($organizationId: ID!) {
    node(id: $organizationId) {
      ... on Organization {
        auditPrograms(first: 0) {
          totalCount
        }
      }
    }
  }
`;

// Mounted only when the caller holds core:audit-program:list, since the
// auditPrograms field rejects callers without that permission.
export function AuditProgramsCountBadge() {
  const organizationId = useOrganizationId();
  const data = useLazyLoadQuery<AuditProgramsCountBadgeQuery>(
    auditProgramsCountBadgeQuery,
    { organizationId },
    { fetchPolicy: "store-or-network" },
  );

  return <Badge color="neutral">{data.node?.auditPrograms?.totalCount ?? 0}</Badge>;
}
