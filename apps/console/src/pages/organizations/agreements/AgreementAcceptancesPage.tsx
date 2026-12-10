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

import type { AgreementAcceptancesPageQuery } from "#/__generated__/core/AgreementAcceptancesPageQuery.graphql";
import { NotFoundError } from "#/lib/relay/errors";

import {
  ACCEPTANCE_PAGE_SIZE,
  AcceptancesList,
} from "./_components/AcceptancesList";

export const agreementAcceptancesPageQuery = graphql`
  query AgreementAcceptancesPageQuery(
    $agreementId: ID!
    $first: Int
    $after: String
    $last: Int
    $before: String
  ) {
    node(id: $agreementId) @required(action: THROW) {
      __typename
      ... on DocumentSigningConfig {
        id
        name
        ...AcceptancesList_documentSigningConfig
          @arguments(first: $first, after: $after, last: $last, before: $before)
      }
    }
  }
`;

interface AgreementAcceptancesPageProps {
  queryRef: PreloadedQuery<AgreementAcceptancesPageQuery>;
}

export function AgreementAcceptancesPage({ queryRef }: AgreementAcceptancesPageProps) {
  const { t } = useTranslation("organizations/agreements");
  const data = usePreloadedQuery<AgreementAcceptancesPageQuery>(
    agreementAcceptancesPageQuery,
    queryRef,
  );

  if (data.node.__typename !== "DocumentSigningConfig") {
    throw new NotFoundError("invalid type for agreement node");
  }

  usePageTitle(`${data.node.name} · ${t("acceptances.title")}`);

  return <AcceptancesList agreementKey={data.node} />;
}

export { ACCEPTANCE_PAGE_SIZE };
