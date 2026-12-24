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

import { CaretLeftIcon, CheckIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { graphql } from "relay-runtime";

import type { DiscoveredAssetsPageAcknowledgeAllMutation } from "#/__generated__/core/DiscoveredAssetsPageAcknowledgeAllMutation.graphql";
import type { DiscoveredAssetsPageQuery } from "#/__generated__/core/DiscoveredAssetsPageQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";
import { useMutation } from "#/lib/relay/useMutation";

import { DiscoveredAssetList } from "./_components/DiscoveredAssetList/DiscoveredAssetList";
import { inventoryAssetsPage } from "./_components/variants";
import { assetsPath } from "./_lib/assetPath";

export const discoveredAssetsPageQuery = graphql`
  query DiscoveredAssetsPageQuery(
    $organizationId: ID!
    $first: Int
    $after: CursorKey
    $last: Int
    $before: CursorKey
  ) {
    node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        assetInventoryEnabled
        canUpdateAsset: permission(action: "core:asset:update")
        unacknowledgedDiscoveredAssets: inventoryAssets(
          first: 0
          filter: { unacknowledged: true }
        ) @required(action: THROW) {
          totalCount @required(action: THROW)
        }
        ...DiscoveredAssetList_organization
          @arguments(first: $first, after: $after, last: $last, before: $before)
      }
    }
  }
`;

const acknowledgeAllMutation = graphql`
  mutation DiscoveredAssetsPageAcknowledgeAllMutation(
    $input: AcknowledgeDiscoveredAssetsInput!
  ) {
    acknowledgeDiscoveredAssets(input: $input) {
      acknowledgedCount
    }
  }
`;

interface DiscoveredAssetsPageProps {
  queryRef: PreloadedQuery<DiscoveredAssetsPageQuery>;
  onReload: () => void;
}

export function DiscoveredAssetsPage(props: DiscoveredAssetsPageProps) {
  const { queryRef, onReload } = props;
  const { t } = useTranslation("organizations/assets");
  const organizationId = useOrganizationId();
  const data = usePreloadedQuery<DiscoveredAssetsPageQuery>(
    discoveredAssetsPageQuery,
    queryRef,
  );
  const headingRef = useRef<HTMLHeadingElement>(null);
  const [acknowledgeAll, isAcknowledgingAll] = useMutation<DiscoveredAssetsPageAcknowledgeAllMutation>(
    acknowledgeAllMutation,
    {
      successMessage: t("discovered.messages.acknowledgedAll"),
      errorToast: t("discovered.errors.acknowledgeAll"),
    },
  );
  usePageTitle(t("discovered.title"));

  useEffect(() => {
    headingRef.current?.focus();
  }, []);

  if (data.node.__typename !== "Organization") {
    throw new NotFoundError("invalid type for organization node");
  }

  const organization = data.node;
  if (!organization.assetInventoryEnabled) {
    throw new NotFoundError("asset inventory is disabled");
  }

  const waiting = organization.unacknowledgedDiscoveredAssets.totalCount;
  const canUpdate = organization.canUpdateAsset ?? false;
  const { root, header, intro, heading, back, results, actions } = inventoryAssetsPage();

  return (
    <div className={root()}>
      <Link
        to={assetsPath(organizationId)}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className={back()}
      >
        {t("discovered.back")}
      </Link>
      <div className={header()}>
        <div className={intro()}>
          <Heading
            ref={headingRef}
            tabIndex={-1}
            level={1}
            size={6}
            weight="medium"
            highContrast
            className={heading()}
          >
            {t("discovered.title")}
          </Heading>
          <Text size={2}>{t("discovered.summary")}</Text>
        </div>
        {canUpdate && waiting > 0 && (
          <div className={actions()}>
            <Button
              variant="solid"
              color="indigo"
              iconStart={<CheckIcon />}
              disabled={isAcknowledgingAll}
              onClick={() => {
                void acknowledgeAll({
                  variables: { input: { organizationId } },
                }).then(() => {
                  onReload();
                });
              }}
            >
              {t("discovered.acknowledgeAll")}
            </Button>
          </div>
        )}
      </div>
      <div className={results()}>
        <DiscoveredAssetList
          organizationKey={organization}
          onChanged={onReload}
        />
      </div>
    </div>
  );
}
