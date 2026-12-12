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

import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";

import type { HomePageQuery } from "#/__generated__/core/HomePageQuery.graphql";
import { NotFoundError } from "#/lib/relay/errors";
import { DeviceCard } from "#/pages/_components/DeviceCard";
import { DocumentsDashboardCard } from "#/pages/_components/DocumentsDashboardCard";
import { GetStartedCard } from "#/pages/_components/GetStartedCard";
import { SlackCard } from "#/pages/_components/SlackCard";
import { TasksDashboardCard } from "#/pages/_components/TasksDashboardCard";
import { useEmployeePortalRoute } from "#/pages/iam/_lib/EmployeePortalRouteContext";
import { useViewerFirstName } from "#/pages/iam/_lib/ViewerIdentityContext";

export const homePageQuery = graphql`
  query HomePageQuery($organizationId: ID!) @throwOnFieldError {
    viewer @required(action: THROW) {
      pendingSignatures: signableDocuments(
        organizationId: $organizationId
        filter: { signed: false }
      ) @required(action: THROW) {
        totalCount @required(action: THROW)
      }
      completedSignatures: signableDocuments(
        organizationId: $organizationId
        filter: { signed: true }
      ) @required(action: THROW) {
        totalCount @required(action: THROW)
      }
      pendingApprovals: approvableDocuments(
        organizationId: $organizationId
        filter: { approvalStates: [PENDING] }
      ) @required(action: THROW) {
        totalCount @required(action: THROW)
      }
      approvedDocuments: approvableDocuments(
        organizationId: $organizationId
        filter: { approvalStates: [APPROVED] }
      ) @required(action: THROW) {
        totalCount @required(action: THROW)
      }
      inProgressTasks: assignedTasks(
        organizationId: $organizationId
        filter: { state: IN_PROGRESS }
      ) @required(action: THROW) {
        totalCount @required(action: THROW)
      }
      todoTasks: assignedTasks(
        organizationId: $organizationId
        filter: { state: TODO }
      ) @required(action: THROW) {
        totalCount @required(action: THROW)
      }
      backlogTasks: assignedTasks(
        organizationId: $organizationId
        filter: { state: BACKLOG }
      ) @required(action: THROW) {
        totalCount @required(action: THROW)
      }
      ...GetStartedCard_viewer @arguments(organizationId: $organizationId)
      ...DocumentsDashboardCard_viewer @arguments(organizationId: $organizationId)
      ...TasksDashboardCard_viewer @arguments(organizationId: $organizationId)
      ...DeviceCard_viewer @arguments(organizationId: $organizationId)
      ...SlackCard_viewer
    }
    organization: node(id: $organizationId) {
      __typename
      ... on Organization {
        slackbotInstallation {
          active
        }
        ...DeviceCard_organization
        ...SlackCard_organization
      }
    }
  }
`;

interface HomePageProps {
  queryRef: PreloadedQuery<HomePageQuery>;
}

export function HomePage({ queryRef }: HomePageProps) {
  const { t } = useTranslation();
  const firstName = useViewerFirstName();
  const { deviceAgent } = useEmployeePortalRoute();
  const { viewer, organization } = usePreloadedQuery<HomePageQuery>(
    homePageQuery,
    queryRef,
  );

  if (organization == null || organization.__typename !== "Organization") {
    throw new NotFoundError("invalid type for organization node");
  }

  const showGetStarted
    = (viewer.pendingSignatures.totalCount > 0 || viewer.pendingApprovals.totalCount > 0)
      && viewer.completedSignatures.totalCount === 0
      && viewer.approvedDocuments.totalCount === 0;
  const pendingTaskCount
    = viewer.inProgressTasks.totalCount
      + viewer.todoTasks.totalCount
      + viewer.backlogTasks.totalCount;

  const welcome = firstName === ""
    ? t("homePage.welcomeFallback")
    : t("homePage.welcome", { name: firstName });

  return (
    <main className="mx-auto flex w-full max-w-5xl flex-col gap-10 px-8 pt-8">
      <div className="flex flex-col gap-4">
        <Text size={2} weight="medium" color="neutral">
          {t("homePage.breadcrumb")}
        </Text>
        <Heading level={1} size={7} weight="medium" highContrast>
          {welcome}
        </Heading>
      </div>
      <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
        {showGetStarted && (
          <div className="md:row-span-2">
            <GetStartedCard viewerKey={viewer} />
          </div>
        )}
        <DocumentsDashboardCard
          viewerKey={viewer}
          wash={
            !showGetStarted
            && (viewer.pendingSignatures.totalCount > 0
              || viewer.pendingApprovals.totalCount > 0)
          }
        />
        <TasksDashboardCard
          viewerKey={viewer}
          wash={!showGetStarted && pendingTaskCount > 0}
        />
        {deviceAgent && (
          <DeviceCard
            viewerKey={viewer}
            organizationKey={organization}
          />
        )}
        {organization.slackbotInstallation?.active === true && (
          <SlackCard
            viewerKey={viewer}
            organizationKey={organization}
          />
        )}
      </div>
    </main>
  );
}
