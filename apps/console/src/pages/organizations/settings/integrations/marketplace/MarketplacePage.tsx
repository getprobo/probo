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

import { CaretLeftIcon, SparkleIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useCallback, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { useSearchParams } from "react-router";

import type { MarketplacePageQuery } from "#/__generated__/core/MarketplacePageQuery.graphql";
import { SearchField } from "#/components/SearchField/SearchField";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";

import { connectorProviderMatchesSearch } from "../_lib/connectorProviderLabel";
import { integrationListPath } from "../_lib/integrationPath";
import { integrationsList, integrationsPage } from "../variants";

import { ConnectorProviderListItem } from "./_components/ConnectorProviderListItem";
import { MarketplaceThirdPartyMatches } from "./_components/MarketplaceThirdPartyMatches";
import { MarketplaceThirdPartyNotice } from "./_components/MarketplaceThirdPartyNotice";
import {
  connectableThirdPartyProviders,
  credentialCountByProvider,
  isConnectableThirdParty,
} from "./_lib/thirdPartyConnectorMatch";

export const marketplacePageQuery = graphql`
  query MarketplacePageQuery($organizationId: ID!) {
    ...MarketplaceThirdPartyMatches_query
    connectorProviders @required(action: THROW) {
      provider
      displayName
      ...ConnectorProviderListItem_provider
    }
    organization: node(id: $organizationId) {
      __typename
      ... on Organization {
        canCreateConnector: permission(action: "core:connector:create")
        canListThirdParties: permission(action: "core:thirdParty:list")
        connectors @required(action: THROW) {
          id
          provider
        }
      }
    }
  }
`;

interface MarketplacePageProps {
  queryRef: PreloadedQuery<MarketplacePageQuery>;
}

export function MarketplacePage({ queryRef }: MarketplacePageProps) {
  const { t } = useTranslation("organizations/settings/integrations");
  const [searchParams, setSearchParams] = useSearchParams();
  const [searchQuery, setSearchQuery] = useState("");
  const [matchesSettled, setMatchesSettled] = useState(false);
  const [matchedProviders, setMatchedProviders] = useState<ReadonlySet<string>>(() => new Set());
  const handleMatchedProviders = useCallback((next: ReadonlySet<string>) => {
    setMatchesSettled(true);
    setMatchedProviders((current) => {
      if (current.size === next.size && [...next].every(provider => current.has(provider))) {
        return current;
      }

      return next;
    });
  }, []);
  const setSuggested = useCallback((value: boolean) => {
    setSearchParams((previous) => {
      if ((previous.get("suggested") === "1") === value) {
        return previous;
      }

      const next = new URLSearchParams(previous);
      if (value) {
        next.set("suggested", "1");
      } else {
        next.delete("suggested");
      }
      return next;
    }, { replace: true });
  }, [setSearchParams]);
  const organizationId = useOrganizationId();
  const data = usePreloadedQuery<MarketplacePageQuery>(marketplacePageQuery, queryRef);
  const { organization, connectorProviders } = data;

  usePageTitle(t("marketplacePage.title"));

  if (organization.__typename !== "Organization") {
    throw new NotFoundError(t("listPage.notFound"));
  }

  const credentialCounts = credentialCountByProvider(organization.connectors);
  const canCreateConnector = organization.canCreateConnector;
  const canListThirdParties = organization.canListThirdParties;
  const suggested = searchParams.get("suggested") === "1";
  const matchingActive = canCreateConnector && canListThirdParties;
  const waitingForMatches = suggested && matchingActive && !matchesSettled;
  const normalizedSearch = searchQuery.trim().toLowerCase();
  const isSearching = normalizedSearch !== "";
  const isConnectable = (provider: string) =>
    isConnectableThirdParty(provider, matchedProviders, credentialCounts);
  const providers = canCreateConnector
    ? connectorProviders
        .filter((provider) => {
          if (suggested && !isConnectable(provider.provider)) {
            return false;
          }

          if (!isSearching) {
            return true;
          }

          return connectorProviderMatchesSearch(
            provider.provider,
            provider.displayName,
            normalizedSearch,
          );
        })
        .sort((a, b) => a.displayName.localeCompare(b.displayName)
          || a.provider.localeCompare(b.provider))
    : [];
  const connectableThirdParties = connectableThirdPartyProviders(
    connectorProviders,
    matchedProviders,
    credentialCounts,
  );
  const { root, header, intro } = integrationsPage();
  const { root: list, tools, search, filters, filter, marketplaceGrid, empty } = integrationsList();

  return (
    <div className={root()}>
      {canCreateConnector && canListThirdParties && (
        <MarketplaceThirdPartyMatches
          queryKey={data}
          onMatched={handleMatchedProviders}
        />
      )}
      {connectableThirdParties.length > 0 && (
        <MarketplaceThirdPartyNotice
          providers={connectableThirdParties}
          control={(
            <Button
              size={2}
              variant="solid"
              color="neutral"
              highContrast
              iconStart={<SparkleIcon />}
              onClick={() => setSuggested(true)}
            >
              {t("marketplacePage.thirdParties.filterAction")}
            </Button>
          )}
        />
      )}
      <div className={header()}>
        <div className={intro()}>
          <Link
            to={integrationListPath(organizationId)}
            size={2}
            color="neutral"
            underline={false}
            iconStart={<CaretLeftIcon />}
            className="self-start"
          >
            {t("listPage.title")}
          </Link>
          <div className="flex items-baseline gap-2">
            <Heading level={1} size={6} weight="medium" highContrast>
              {t("marketplacePage.title")}
            </Heading>
            {canCreateConnector && (
              <Text size={2} color="faint">
                {connectorProviders.length}
              </Text>
            )}
          </div>
          <Text size={2} color="faint">
            {t("marketplacePage.description")}
          </Text>
        </div>
      </div>
      <div className={list()}>
        {canCreateConnector && (
          <div className={tools()}>
            <div className={search()}>
              <SearchField
                value={searchQuery}
                onValueChange={setSearchQuery}
                placeholder={t("listPage.searchPlaceholder")}
                aria-label={t("listPage.searchPlaceholder")}
                autoFocus
              />
            </div>
            {connectableThirdParties.length > 0 && (
              <div className={filters()}>
                <div className={filter()}>
                  <Select
                    value={suggested ? "connectable" : null}
                    onValueChange={(value: string | null) => {
                      setSuggested(value === "connectable");
                    }}
                  >
                    <SelectTrigger
                      size={2}
                      placeholder={t("marketplacePage.thirdParties.all")}
                      aria-label={t("marketplacePage.thirdParties.filter")}
                    >
                      {(value: string | null) => (
                        value === "connectable"
                          ? t("marketplacePage.thirdParties.filter")
                          : t("marketplacePage.thirdParties.all")
                      )}
                    </SelectTrigger>
                    <SelectPopup align="end">
                      <SelectItem value={null}>
                        {t("marketplacePage.thirdParties.all")}
                      </SelectItem>
                      <SelectItem value="connectable">
                        {t("marketplacePage.thirdParties.filter")}
                      </SelectItem>
                    </SelectPopup>
                  </Select>
                </div>
              </div>
            )}
          </div>
        )}
        {!canCreateConnector
          ? (
              <Card variant="soft" size={2}>
                <div className={empty()}>
                  <Text size={2} color="faint">
                    {t("marketplacePage.permissionDenied")}
                  </Text>
                </div>
              </Card>
            )
          : waitingForMatches
            ? null
            : providers.length === 0
              ? (
                  <Card variant="soft" size={2}>
                    <div className={empty()}>
                      <Text size={2} color="faint">
                        {isSearching
                          ? t("listPage.emptyAvailableSearch")
                          : t("listPage.emptyAvailable")}
                      </Text>
                    </div>
                  </Card>
                )
              : (
                  <div className={marketplaceGrid()}>
                    {providers.map(provider => (
                      <ConnectorProviderListItem
                        key={provider.provider}
                        providerKey={provider}
                        credentialCount={credentialCounts.get(provider.provider) ?? 0}
                        matchesThirdParty={isConnectable(provider.provider)}
                      />
                    ))}
                  </div>
                )}
      </div>
    </div>
  );
}
