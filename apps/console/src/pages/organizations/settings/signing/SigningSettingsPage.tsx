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
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { graphql } from "relay-runtime";

import type { SigningSettingsPageQuery } from "#/__generated__/core/SigningSettingsPageQuery.graphql";

import { OrganizationSigningSecretSection } from "./_components/OrganizationSigningSecretSection";

export const signingSettingsPageQuery = graphql`
  query SigningSettingsPageQuery($organizationId: ID!) {
    organization: node(id: $organizationId) {
      __typename
      ... on Organization {
        id
        ...OrganizationSigningSecretSection_organization
      }
    }
  }
`;

export function SigningSettingsPage(props: {
  queryRef: PreloadedQuery<SigningSettingsPageQuery>;
  onRefetch: () => void;
}) {
  const { queryRef, onRefetch } = props;
  const { t } = useTranslation();
  usePageTitle(t("signingSettings.title"));

  const { organization } = usePreloadedQuery<SigningSettingsPageQuery>(
    signingSettingsPageQuery,
    queryRef,
  );

  if (organization.__typename !== "Organization") {
    throw new Error("invalid node type");
  }

  return (
    <div className="space-y-6 max-w-2xl">
      <div>
        <h1 className="text-5 font-medium text-txt-primary">
          {t("signingSettings.title")}
        </h1>
        <p className="text-sm text-txt-secondary mt-1">
          {t("signingSettings.description")}
        </p>
      </div>
      <OrganizationSigningSecretSection
        organizationKey={organization}
        onRefetch={onRefetch}
      />
    </div>
  );
}
