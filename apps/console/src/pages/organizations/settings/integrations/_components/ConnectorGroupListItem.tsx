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

import { TrashIcon } from "@phosphor-icons/react";
import { dateFormat } from "@probo/i18n";
import { ThirdPartyLogo } from "@probo/ui";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { ButtonAnchor } from "@probo/ui/src/v2/Button/ButtonAnchor";
import { CardLink } from "@probo/ui/src/v2/Card/CardLink";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { Suspense, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { ConnectorGroupListItem_connector$key } from "#/__generated__/core/ConnectorGroupListItem_connector.graphql";
import type { ConnectorGroupListItem_organization$key } from "#/__generated__/core/ConnectorGroupListItem_organization.graphql";
import type { ConnectorGroupListItem_provider$key } from "#/__generated__/core/ConnectorGroupListItem_provider.graphql";
import type { useConnectorStatuses_connector$key } from "#/__generated__/core/useConnectorStatuses_connector.graphql";
import { TonedCard } from "#/components/TonedCard/TonedCard";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { ConnectionStatusPending } from "#/pages/organizations/_components/ConnectionStatusPending";
import {
  aggregateConnectionTone,
  connectionIssueKeys,
  connectionSignalFrom,
  presentationTone,
  presentConnection,
} from "#/pages/organizations/_lib/connectorStatus";
import { useConnectorStatuses } from "#/pages/organizations/_lib/useConnectorStatuses";

import { buildConnectorInitiateURL } from "../_lib/connectorInitiate";
import { connectorProviderAccessibleName, connectorProviderVisibleName } from "../_lib/connectorProviderLabel";
import { connectorDetailsPath } from "../_lib/integrationPath";
import { connectorCard } from "../variants";

import { ConnectionIssueMark } from "./ConnectionIssueMark";
import { ConnectorAPIKeyDialog } from "./ConnectorAPIKeyDialog";
import { ConnectorConnectionBadge } from "./ConnectorConnectionBadge";
import { ConnectorConnectMore } from "./ConnectorConnectMore";
import { ConnectorDeleteDialog } from "./ConnectorDeleteDialog";
import { ConnectorProviderName } from "./ConnectorProviderName";

const connectorGroupListItemOrganizationFragment = graphql`
  fragment ConnectorGroupListItem_organization on Organization {
    ...ConnectorConnectMore_organization
  }
`;

const connectorGroupListItemProviderFragment = graphql`
  fragment ConnectorGroupListItem_provider on ConnectorProviderInfo {
    ...ConnectorConnectMore_provider
  }
`;

const connectorGroupListItemFragment = graphql`
  fragment ConnectorGroupListItem_connector on Connector @relay(plural: true) {
    id
    name
    provider
    displayName @required(action: THROW)
    canReconnect @required(action: THROW)
    protocol
    oauth2Scopes @required(action: THROW)
    accounts(first: 1) @required(action: THROW) {
      totalCount @required(action: THROW)
    }
    createdAt
    canGet: permission(action: "core:connector:get")
    canUpdate: permission(action: "core:connector:update")
    canReplaceAPIKey @required(action: THROW)
    canDelete: permission(action: "core:connector:delete")
    ...ConnectorAPIKeyDialog_connector
    ...ConnectorDeleteDialog_connector
  }
`;

interface ConnectorGroupListItemProps {
  connectorKeys: ConnectorGroupListItem_connector$key;
  // The same connectors, read through a fragment the list spreads with @defer.
  statusKeys: useConnectorStatuses_connector$key;
  organizationKey: ConnectorGroupListItem_organization$key;
  providerKey?: ConnectorGroupListItem_provider$key | null;
}

export function ConnectorGroupListItem(props: ConnectorGroupListItemProps) {
  // Owned here so an open delete dialog survives the statuses arriving.
  const [deleteOpen, setDeleteOpen] = useState(false);

  return (
    <Suspense
      fallback={(
        <ConnectorGroupListItemCard
          {...props}
          statusKeys={null}
          deleteOpen={deleteOpen}
          onDeleteOpenChange={setDeleteOpen}
        />
      )}
    >
      <ConnectorGroupListItemCard
        {...props}
        deleteOpen={deleteOpen}
        onDeleteOpenChange={setDeleteOpen}
      />
    </Suspense>
  );
}

interface ConnectorGroupListItemCardProps
  extends Omit<ConnectorGroupListItemProps, "statusKeys"> {
  // Null while the deferred statuses are pending.
  statusKeys: useConnectorStatuses_connector$key | null;
  deleteOpen: boolean;
  onDeleteOpenChange: (open: boolean) => void;
}

function ConnectorGroupListItemCard({
  connectorKeys,
  statusKeys,
  organizationKey,
  providerKey,
  deleteOpen,
  onDeleteOpenChange: setDeleteOpen,
}: ConnectorGroupListItemCardProps) {
  const { t, i18n } = useTranslation("organizations/settings/integrations");
  const organizationId = useOrganizationId();
  const statuses = useConnectorStatuses(statusKeys);
  const organization = useFragment(connectorGroupListItemOrganizationFragment, organizationKey);
  const connectors = useFragment(connectorGroupListItemFragment, connectorKeys);
  const provider = useFragment(connectorGroupListItemProviderFragment, providerKey ?? null);
  const { card, controls, identity, name, tags } = connectorCard();
  const [face] = connectors;
  if (face == null) {
    return null;
  }

  const single = connectors.length === 1 ? face : null;
  const presented = connectors.flatMap((connector, index) => {
    const status = statuses?.[index];
    const signal = connectionSignalFrom({
      connectionStatus: status?.connectionStatus,
      canReconnect: connector.canReconnect,
      providerOrganizations: status?.providerOrganizations,
    });
    return signal == null ? [] : [presentConnection(signal)];
  });
  const connectionIssues = connectionIssueKeys(presented);
  const solo = single == null ? null : presented[0] ?? null;
  const tone = single == null
    ? (presented.length === 0 ? "sand" : aggregateConnectionTone(presented))
    : (solo == null ? "sand" : presentationTone(solo));
  const connectedCount = presented.filter(item => item.status === "CONNECTED").length;
  const accountTotal = connectors.reduce(
    (sum, connector) => sum + connector.accounts.totalCount,
    0,
  );
  const showDelete = single != null && single.canDelete;
  const showAPIKey = single != null && single.canUpdate && single.canReplaceAPIKey;
  const menu = (showDelete || showAPIKey || provider != null)
    ? (
        <div className={controls({ className: "pointer-events-auto" })}>
          {provider != null && (
            <ConnectorConnectMore
              organizationKey={organization}
              providerKey={provider}
            />
          )}
          {showAPIKey && single != null && (
            <ConnectorAPIKeyDialog connectorKey={single} />
          )}
          {showDelete && (
            <IconButton
              variant="ghost"
              color="red"
              size={1}
              aria-label={t("detailsPage.actions.delete")}
              onClick={() => setDeleteOpen(true)}
            >
              <TrashIcon />
            </IconButton>
          )}
        </div>
      )
    : undefined;

  return (
    <div className={card()}>
      <TonedCard
        aria-busy={statuses == null || undefined}
        tone={tone}
        size={2}
        className={face.canGet ? "pointer-events-none h-full" : "h-full"}
        stretch={face.canGet
          ? (
              <CardLink
                to={connectorDetailsPath(organizationId, face.provider)}
                aria-label={connectorProviderAccessibleName(
                  face.provider,
                  connectorProviderVisibleName(face.provider, face.displayName),
                )}
              />
            )
          : undefined}
        icon={(
          <ThirdPartyLogo thirdParty={face.provider} />
        )}
        lead={(
          <div className={identity()}>
            <div className={name()}>
              <div className="flex min-w-0 flex-col">
                <Heading level={2} size={3} weight="medium" highContrast className="flex min-w-0 leading-tight">
                  <ConnectorProviderName provider={face.provider} name={face.displayName} />
                </Heading>
                {single != null && (
                  <Text size={1} color="faint" className="truncate">
                    {single.name}
                  </Text>
                )}
              </div>
            </div>
          </div>
        )}
        control={menu}
      >
        <div className={tags()}>
          {statuses == null
            ? <ConnectionStatusPending />
            : (
                <ConnectorConnectionBadge
                  aggregated={single == null}
                  aggregatedTotal={connectors.length}
                  connectedCount={connectedCount}
                  tone={tone}
                  solo={solo}
                />
              )}
          <Badge variant="soft" color="neutral" size={1}>
            {t("listPage.accountCount", { count: accountTotal })}
          </Badge>
        </div>
        {single != null && solo?.issue === "reconnect" && (
          <div className="pointer-events-auto relative z-1">
            <ButtonAnchor
              href={buildConnectorInitiateURL(
                organizationId,
                single.provider,
                single.protocol,
                {
                  connectorId: single.id,
                  oauth2Scopes: single.oauth2Scopes,
                },
              )}
              variant="solid"
              size={1}
            >
              {t("detailsPage.actions.reconnect")}
            </ButtonAnchor>
          </div>
        )}
        {single != null && (
          <Text size={1} color="faint">
            {t("listPage.created", {
              date: dateFormat(i18n.language, single.createdAt),
            })}
          </Text>
        )}
        {showDelete && (
          <ConnectorDeleteDialog
            connectorKey={face}
            open={deleteOpen}
            onOpenChange={setDeleteOpen}
          />
        )}
      </TonedCard>
      <ConnectionIssueMark issues={connectionIssues} />
    </div>
  );
}
