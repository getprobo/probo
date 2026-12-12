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

import { Card } from "@probo/ui/src/v2/Card/Card";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { graphql } from "relay-runtime";

import type { AgreementOverviewPageQuery } from "#/__generated__/core/AgreementOverviewPageQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";

import { CopyField } from "./_components/CopyField";
import { agreementsPage } from "./_components/variants";
import { agreementOptionKey } from "./_lib/agreementOptions";
import { agreementDocumentPath } from "./_lib/agreementPath";

export const agreementOverviewPageQuery = graphql`
  query AgreementOverviewPageQuery($agreementId: ID!) {
    node(id: $agreementId) @required(action: THROW) {
      __typename
      ... on DocumentSigningConfig {
        kind
        reacceptancePolicy
        publishableKey
        document {
          id
          title
          currentPublishedMajor
          currentPublishedMinor
        }
      }
    }
  }
`;

interface AgreementOverviewPageProps {
  queryRef: PreloadedQuery<AgreementOverviewPageQuery>;
}

export function AgreementOverviewPage({ queryRef }: AgreementOverviewPageProps) {
  const { t } = useTranslation("organizations/agreements");
  const organizationId = useOrganizationId();
  const data = usePreloadedQuery<AgreementOverviewPageQuery>(
    agreementOverviewPageQuery,
    queryRef,
  );
  const { section, fieldRow } = agreementsPage();

  if (data.node.__typename !== "DocumentSigningConfig") {
    throw new NotFoundError("invalid type for agreement node");
  }

  const agreement = data.node;
  const document = agreement.document;
  const major = document?.currentPublishedMajor;
  const minor = document?.currentPublishedMinor;
  const versionLabel = major != null && minor != null
    ? `${major}.${minor}`
    : t("details.values.noVersion");

  return (
    <Card variant="soft" size={2}>
      <div className={section()}>
        <div className={fieldRow()}>
          <Text size={2} weight="medium">
            {t("details.fields.document")}
          </Text>
          {document != null
            ? (
                <Link
                  to={agreementDocumentPath(organizationId, document.id)}
                  size={2}
                >
                  {document.title}
                </Link>
              )
            : <Text size={2}>{t("details.values.noVersion")}</Text>}
        </div>
        <div className={fieldRow()}>
          <Text size={2} weight="medium">
            {t("details.fields.version")}
          </Text>
          <Text size={2}>{versionLabel}</Text>
        </div>
        <CopyField
          label={t("details.fields.publishableKey")}
          value={agreement.publishableKey}
        />
        <div className={fieldRow()}>
          <Text size={2} weight="medium">
            {t("details.fields.reacceptance")}
          </Text>
          <Text size={2}>
            {t(`list.reacceptance.${agreementOptionKey(agreement.reacceptancePolicy)}`)}
          </Text>
        </div>
        <div className={fieldRow()}>
          <Text size={2} weight="medium">
            {t("details.fields.kind")}
          </Text>
          <Text size={2}>
            {t(`list.kinds.${agreementOptionKey(agreement.kind)}`)}
          </Text>
        </div>
      </div>
    </Card>
  );
}
