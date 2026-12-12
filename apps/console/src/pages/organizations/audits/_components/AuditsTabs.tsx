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

import { ArrowsClockwiseIcon, MedalIcon } from "@phosphor-icons/react";
import { Tabs } from "@probo/ui/src/v2/Tabs/Tabs";
import { TabsIndicator } from "@probo/ui/src/v2/Tabs/TabsIndicator";
import { TabsList } from "@probo/ui/src/v2/Tabs/TabsList";
import { TabsTab } from "@probo/ui/src/v2/Tabs/TabsTab";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";
import { Link as RouterLink, useLocation } from "react-router";

import type { AuditsTabs_organization$key } from "#/__generated__/core/AuditsTabs_organization.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

const auditsTabsFragment = graphql`
  fragment AuditsTabs_organization on Organization {
    canListAudits: permission(action: "core:audit:list")
    canListAuditPrograms: permission(action: "core:audit-program:list")
  }
`;

interface AuditsTabsProps {
  organizationKey: AuditsTabs_organization$key;
}

export function AuditsTabs({ organizationKey }: AuditsTabsProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const location = useLocation();
  const organization = useFragment(auditsTabsFragment, organizationKey);
  const auditsBase = `/organizations/${organizationId}/governance/audits`;
  const programsPath = `${auditsBase}/programs`;
  const activeTab = location.pathname.startsWith(programsPath) ? "programs" : "audits";

  return (
    <Tabs value={activeTab}>
      <TabsList>
        {organization.canListAudits && (
          <TabsTab
            value="audits"
            nativeButton={false}
            render={<RouterLink to={auditsBase} />}
          >
            <MedalIcon size={16} />
            {t("auditsPage.tabs.audits")}
          </TabsTab>
        )}
        {organization.canListAuditPrograms && (
          <TabsTab
            value="programs"
            nativeButton={false}
            render={<RouterLink to={programsPath} />}
          >
            <ArrowsClockwiseIcon size={16} />
            {t("auditsPage.tabs.programs")}
          </TabsTab>
        )}
        <TabsIndicator />
      </TabsList>
    </Tabs>
  );
}
