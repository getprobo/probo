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

import { CaretLeftIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { useLocation, useNavigate, useSearchParams } from "react-router";
import { graphql } from "relay-runtime";

import type { AssetRegionsPageQuery } from "#/__generated__/core/AssetRegionsPageQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";

import { AssetRegionList } from "./_components/AssetRegionList/AssetRegionList";
import { inventoryAssetsPage } from "./_components/variants";
import { assetRegionsSearch, assetsPath } from "./_lib/assetPath";

export const assetRegionsPageQuery = graphql`
  query AssetRegionsPageQuery($organizationId: ID!) {
    node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        assetInventoryEnabled
        ...AssetRegionList_organization
      }
    }
  }
`;

interface AssetRegionsPageProps {
  queryRef: PreloadedQuery<AssetRegionsPageQuery>;
  onReload: () => void;
}

export function AssetRegionsPage(props: AssetRegionsPageProps) {
  const { queryRef, onReload } = props;
  const { t } = useTranslation("organizations/assets");
  const organizationId = useOrganizationId();
  const data = usePreloadedQuery<AssetRegionsPageQuery>(assetRegionsPageQuery, queryRef);
  const location = useLocation();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const headingRef = useRef<HTMLHeadingElement>(null);
  usePageTitle(t("regions.title"));

  useEffect(() => {
    headingRef.current?.focus();
  }, []);

  useEffect(() => {
    if (!searchParams.has("view")) {
      return;
    }

    const assetsSearch = assetsSearchFromState(location.state);
    void navigate(
      {
        pathname: location.pathname,
        search: assetRegionsSearch(searchParams),
      },
      {
        replace: true,
        state: assetsSearch == null ? null : { assetsSearch },
      },
    );
  }, [location.pathname, location.state, navigate, searchParams]);

  if (data.node.__typename !== "Organization") {
    throw new NotFoundError("invalid type for organization node");
  }

  const organization = data.node;
  if (!organization.assetInventoryEnabled) {
    throw new NotFoundError("asset inventory is disabled");
  }

  const ignoresFilters = ["q", "provider", "kind", "owner"].some(name =>
    searchParams.getAll(name).some(value => value.trim() !== ""),
  );
  const backSearch = assetsSearchFromState(location.state)
    ?? assetRegionsSearch(searchParams);
  const { root, header, intro, heading, back, results } = inventoryAssetsPage();

  return (
    <div className={root()}>
      <Link
        to={{ pathname: assetsPath(organizationId), search: backSearch }}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className={back()}
      >
        {t("regions.back")}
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
            {t("regions.title")}
          </Heading>
          <Text size={2}>{t("regions.summary")}</Text>
          {ignoresFilters && (
            <Text size={2}>{t("regions.ignoresFilters")}</Text>
          )}
        </div>
      </div>
      <div className={results()}>
        <AssetRegionList organizationKey={organization} onChanged={onReload} />
      </div>
    </div>
  );
}

function assetsSearchFromState(state: unknown) {
  if (state == null || typeof state !== "object" || !("assetsSearch" in state)) {
    return null;
  }

  return typeof state.assetsSearch === "string" ? state.assetsSearch : null;
}
