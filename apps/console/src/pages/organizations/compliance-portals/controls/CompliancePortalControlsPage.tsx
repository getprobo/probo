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
import { Card, Toggle } from "@probo/ui";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";

import type { CompliancePortalControlsPageQuery } from "#/__generated__/core/CompliancePortalControlsPageQuery.graphql";
import { useUpdateCompliancePortalMutation } from "#/hooks/graph/CompliancePortalGraph";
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
        id
        capabilities {
          controls
        }
        canUpdate: permission(action: "compliance-portal:portal:update")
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
  const [updateCompliancePortal, isUpdating] = useUpdateCompliancePortalMutation();
  const [refreshCount, setRefreshCount] = useState(0);

  if (data.organization?.__typename !== "Organization") {
    throw new NotFoundError("Organization not found");
  }
  if (data.compliancePortal?.__typename !== "CompliancePortal") {
    throw new NotFoundError("Compliance portal not found");
  }

  const compliancePortal = data.compliancePortal;

  const handleToggleControls = async (controls: boolean) => {
    try {
      await updateCompliancePortal({
        variables: {
          input: {
            compliancePortalId: compliancePortal.id,
            capabilities: { controls },
          },
        },
      });
      if (controls) {
        setRefreshCount(count => count + 1);
      }
    } catch {
      // Error toast is already handled by useUpdateCompliancePortalMutation.
    }
  };

  return (
    <div className="space-y-6">
      <CompliancePortalPageHeader
        title={title}
        description={t("controlsPage.description")}
      />

      <Card padded>
        <div className="flex items-center justify-between gap-4">
          <div className="space-y-1">
            <h3 className="font-medium">{t("controlsPage.toggle.title")}</h3>
            <p className="text-sm text-txt-tertiary">
              {t("controlsPage.toggle.description")}
            </p>
          </div>
          <Toggle
            checked={compliancePortal.capabilities.controls}
            onChange={checked => void handleToggleControls(checked)}
            disabled={isUpdating || !compliancePortal.canUpdate}
            aria-label={t("controlsPage.toggle.title")}
          />
        </div>
      </Card>

      <CompliancePortalInternalControlList
        organizationKey={data.organization}
        compliancePortalKey={compliancePortal}
        refreshCount={refreshCount}
      />
    </div>
  );
}
