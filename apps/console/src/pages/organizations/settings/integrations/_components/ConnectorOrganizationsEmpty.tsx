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

import { ArrowSquareOutIcon, WarningCircleIcon } from "@phosphor-icons/react";
import { Callout } from "@probo/ui/src/v2/Callout/Callout";
import { Anchor } from "@probo/ui/src/v2/Link/Anchor";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { ConnectorOrganizationsEmpty_connector$key } from "#/__generated__/core/ConnectorOrganizationsEmpty_connector.graphql";

import { connectorCard } from "../variants";

const connectorOrganizationsEmptyFragment = graphql`
  fragment ConnectorOrganizationsEmpty_connector on Connector {
    displayName @required(action: THROW)
    providerOrganizations @required(action: THROW) {
      remediationUrl
    }
  }
`;

interface ConnectorOrganizationsEmptyProps {
  connectorKey: ConnectorOrganizationsEmpty_connector$key;
}

export function ConnectorOrganizationsEmpty({
  connectorKey,
}: ConnectorOrganizationsEmptyProps) {
  const { t } = useTranslation("organizations/settings/integrations");
  const connector = useFragment(connectorOrganizationsEmptyFragment, connectorKey);
  const remediationUrl = connector.providerOrganizations.remediationUrl;
  const { organizationsEmpty, organizationsEmptyCopy } = connectorCard();

  return (
    <Callout
      size={1}
      variant="soft"
      color="amber"
      className={organizationsEmpty()}
      icon={<WarningCircleIcon weight="fill" />}
    >
      <div className={organizationsEmptyCopy()}>
        <Heading level={3} size={2} weight="medium" color="current">
          {t("listPage.organizationsEmpty.title", {
            provider: connector.displayName,
          })}
        </Heading>
        <Text size={1} color="current">
          {t("listPage.organizationsEmpty.description")}
        </Text>
        {remediationUrl && (
          <Anchor
            href={remediationUrl}
            target="_blank"
            rel="noopener noreferrer"
            size={1}
            color="amber"
            highContrast
            iconEnd={<ArrowSquareOutIcon />}
          >
            {t("listPage.organizationsEmpty.remediation")}
          </Anchor>
        )}
      </div>
    </Callout>
  );
}
