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

import { useTranslation } from "react-i18next";
import type { PreloadedQuery } from "react-relay";
import { graphql, usePreloadedQuery } from "react-relay";

import { ComplianceFrameworksSection } from "#/components/ComplianceFrameworks/ComplianceFrameworksSection";
import { ControlsSection } from "#/components/Controls/ControlsSection";
import { DocumentsSection } from "#/components/Documents/DocumentsSection";
import { CompliancePortalHeroMeta } from "#/components/Hero/CompliancePortalHeroMeta";
import { Hero } from "#/components/Hero/Hero";
import { RecentUpdatesSection } from "#/components/RecentUpdates/RecentUpdatesSection";
import { SecurityCommitmentsSection } from "#/components/SecurityCommitments/SecurityCommitmentsSection";
import { TrustedBySection } from "#/components/TrustedBy/TrustedBySection";

import type { HomePageQuery } from "./__generated__/HomePageQuery.graphql";

export const homePageQuery = graphql`
  query HomePageQuery @throwOnFieldError {
    currentCompliancePortal @required(action: THROW) {
      entityName
      capabilities {
        controls
      }
      complianceFrameworks(first: 8) {
        edges {
          __typename
        }
      }
      controls(first: 250) {
        totalCount
      }
      ...CompliancePortalHeroMeta_compliancePortal
      ...ComplianceFrameworksSection_compliancePortal
      ...ControlsSection_compliancePortal
      ...DocumentsSection_compliancePortal
      ...SecurityCommitmentsSection_compliancePortal
      ...TrustedBySection_compliancePortal
      ...RecentUpdatesSection_compliancePortal
    }
  }
`;

interface HomePageProps {
  queryRef: PreloadedQuery<HomePageQuery>;
}

export function HomePage({ queryRef }: HomePageProps) {
  const { t } = useTranslation();
  const data = usePreloadedQuery<HomePageQuery>(homePageQuery, queryRef);
  const { currentCompliancePortal } = data;
  const { entityName } = currentCompliancePortal;
  const hasFrameworks = currentCompliancePortal.complianceFrameworks.edges.length > 0;
  const hasControls
    = currentCompliancePortal.capabilities.controls
      && currentCompliancePortal.controls.totalCount > 0;

  return (
    <>
      <Hero
        title={t("home.heroTitle", { name: entityName })}
        description={t("home.heroDescription")}
      >
        <CompliancePortalHeroMeta compliancePortalKey={currentCompliancePortal} />
      </Hero>
      <div className="flex w-full flex-col items-center px-8 max-md:px-4">
        <div className="flex w-full max-w-5xl flex-col">
          {hasFrameworks && hasControls
            ? (
                <div className="grid grid-cols-[minmax(0,2fr)_minmax(0,3fr)] items-start gap-8 max-lg:grid-cols-1 max-lg:gap-0">
                  <ComplianceFrameworksSection compliancePortalKey={currentCompliancePortal} compact />
                  <ControlsSection compliancePortalKey={currentCompliancePortal} compact />
                </div>
              )
            : (
                <>
                  <ComplianceFrameworksSection compliancePortalKey={currentCompliancePortal} />
                  {hasControls && <ControlsSection compliancePortalKey={currentCompliancePortal} />}
                </>
              )}
          <DocumentsSection compliancePortalKey={currentCompliancePortal} />
          <SecurityCommitmentsSection compliancePortalKey={currentCompliancePortal} />
          <TrustedBySection compliancePortalKey={currentCompliancePortal} />
          <RecentUpdatesSection compliancePortalKey={currentCompliancePortal} />
        </div>
      </div>
    </>
  );
}
