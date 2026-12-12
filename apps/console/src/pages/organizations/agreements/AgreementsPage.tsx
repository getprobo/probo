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

import { KeyIcon, PlusIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { ButtonLink } from "@probo/ui/src/v2/Button/ButtonLink";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { useLocation } from "react-router";
import { graphql } from "relay-runtime";

import type { AgreementsPageQuery } from "#/__generated__/core/AgreementsPageQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";

import { AGREEMENT_PAGE_SIZE, AgreementList } from "./_components/AgreementList";
import { agreementsPage } from "./_components/variants";
import {
  agreementNewPath,
  agreementSigningSecretPath,
} from "./_lib/agreementPath";

export const agreementsPageQuery = graphql`
  query AgreementsPageQuery(
    $organizationId: ID!
    $first: Int
    $after: CursorKey
    $last: Int
    $before: CursorKey
  ) {
    organization: node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        canCreateDocumentSigningConfig: permission(
          action: "core:document-signing-config:create"
        )
        canGetOrganizationSigningSecret: permission(
          action: "core:organization-signing-secret:get"
        )
        documentSigningConfigs(
          first: $first
          after: $after
          last: $last
          before: $before
          orderBy: { field: CREATED_AT, direction: DESC }
        ) {
          totalCount
        }
        ...AgreementList_organization
          @arguments(first: $first, after: $after, last: $last, before: $before)
      }
    }
  }
`;

interface AgreementsPageProps {
  queryRef: PreloadedQuery<AgreementsPageQuery>;
}

export function AgreementsPage({ queryRef }: AgreementsPageProps) {
  const { t } = useTranslation("organizations/agreements");
  const organizationId = useOrganizationId();
  const location = useLocation();
  const { organization } = usePreloadedQuery<AgreementsPageQuery>(
    agreementsPageQuery,
    queryRef,
  );

  usePageTitle(t("list.title"));

  if (organization.__typename !== "Organization") {
    throw new NotFoundError("invalid type for organization node");
  }

  const totalCount = organization.documentSigningConfigs?.totalCount;
  const canCreate = organization.canCreateDocumentSigningConfig ?? false;
  const canGetSecret = organization.canGetOrganizationSigningSecret ?? false;
  const { root, header, intro, title, actions, results } = agreementsPage();

  const create = canCreate
    ? (
        <ButtonLink
          to={{ pathname: agreementNewPath(organizationId), search: location.search }}
          variant="solid"
          iconStart={<PlusIcon />}
        >
          {t("list.actions.new")}
        </ButtonLink>
      )
    : null;

  return (
    <div className={root()}>
      <div className={header()}>
        <div className={intro()}>
          <div className={title()}>
            <Heading level={1} size={6} weight="medium" highContrast>
              {t("list.title")}
            </Heading>
            {totalCount != null && (
              <Text size={2} color="faint">{totalCount}</Text>
            )}
          </div>
          <Text size={2} color="faint">{t("list.description")}</Text>
        </div>
        <div className={actions()}>
          {canGetSecret && (
            <ButtonLink
              to={{
                pathname: agreementSigningSecretPath(organizationId),
                search: location.search,
              }}
              variant="soft"
              color="neutral"
              iconStart={<KeyIcon />}
            >
              {t("list.actions.signingSecret")}
            </ButtonLink>
          )}
          {create}
        </div>
      </div>
      <div className={results()}>
        <AgreementList organizationKey={organization} create={create} />
      </div>
    </div>
  );
}

export { AGREEMENT_PAGE_SIZE };
