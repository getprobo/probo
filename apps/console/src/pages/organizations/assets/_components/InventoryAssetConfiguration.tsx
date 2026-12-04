// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import { BracketsCurlyIcon } from "@phosphor-icons/react";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { InventoryAssetConfiguration_asset$key } from "#/__generated__/core/InventoryAssetConfiguration_asset.graphql";
import { TonedCard } from "#/components/TonedCard/TonedCard";

import { inventoryAssetsPage } from "./variants";

const inventoryAssetConfigurationFragment = graphql`
  fragment InventoryAssetConfiguration_asset on Asset {
    configuration
  }
`;

function formatConfiguration(value: string) {
  try {
    return JSON.stringify(JSON.parse(value), null, 2);
  } catch {
    return value;
  }
}

interface InventoryAssetConfigurationProps {
  assetKey: InventoryAssetConfiguration_asset$key;
}

export function InventoryAssetConfiguration(props: InventoryAssetConfigurationProps) {
  const asset = useFragment(inventoryAssetConfigurationFragment, props.assetKey);
  const { t } = useTranslation("organizations/assets");
  const { configuration } = inventoryAssetsPage();

  if (asset.configuration == null || asset.configuration === "") {
    return null;
  }

  return (
    <TonedCard
      tone="sand"
      fill={false}
      icon={<BracketsCurlyIcon weight="duotone" />}
      lead={(
        <Heading level={2} size={4} weight="medium" highContrast>
          {t("details.configuration.title")}
        </Heading>
      )}
    >
      <pre className={configuration()}>{formatConfiguration(asset.configuration)}</pre>
    </TonedCard>
  );
}
