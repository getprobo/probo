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

import { usePageTitle } from "@probo/hooks";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";

import type { CompliancePortalControlsPageQuery } from "#/__generated__/core/CompliancePortalControlsPageQuery.graphql";
import { NotFoundError } from "#/lib/relay/errors";

import { CompliancePortalPageHeader } from "../_components/CompliancePortalPageHeader";

import { CompliancePortalInternalControlList } from "./_components/CompliancePortalInternalControlList";

export const compliancePortalControlsPageQuery = graphql`
  query CompliancePortalControlsPageQuery(
    $organizationId: ID!
    $compliancePortalId: ID!
  ) {
    organization: node(id: $organizationId) {
      __typename
      ... on Organization {
        ...CompliancePortalInternalControlList_organization
          @arguments(compliancePortalId: $compliancePortalId)
      }
    }
    compliancePortal: node(id: $compliancePortalId) {
      __typename
      ... on CompliancePortal {
        ...CompliancePortalInternalControlList_compliancePortal
      }
    }
  }
`;

export function CompliancePortalControlsPage(props: {
  queryRef: PreloadedQuery<CompliancePortalControlsPageQuery>;
}) {
  const { t } = useTranslation("organizations/compliance-portals");
  const title = t("controlsPage.title");
  usePageTitle(title);

  const data = usePreloadedQuery<CompliancePortalControlsPageQuery>(
    compliancePortalControlsPageQuery,
    props.queryRef,
  );
  if (data.organization?.__typename !== "Organization") {
    throw new NotFoundError("Organization not found");
  }
  if (data.compliancePortal?.__typename !== "CompliancePortal") {
    throw new NotFoundError("Compliance portal not found");
  }

  return (
    <div className="space-y-4">
      <CompliancePortalPageHeader
        title={title}
        description={t("controlsPage.description")}
      />

      <CompliancePortalInternalControlList
        organizationKey={data.organization}
        compliancePortalKey={data.compliancePortal}
      />
    </div>
  );
}
