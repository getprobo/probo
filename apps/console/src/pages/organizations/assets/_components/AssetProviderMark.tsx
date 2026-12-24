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

import { hasThirdPartyLogo, ThirdPartyLogo } from "@probo/ui";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Tooltip } from "@probo/ui/src/v2/Tooltip/Tooltip";
import { TooltipPopup } from "@probo/ui/src/v2/Tooltip/TooltipPopup";
import { TooltipTrigger } from "@probo/ui/src/v2/Tooltip/TooltipTrigger";

import { type AssetType, AssetTypeBadge } from "./AssetTypeBadge";
import { assetListRow } from "./variants";

interface AssetProviderMarkProps {
  assetType?: AssetType;
  provider: string | null;
  providerLabel: string | null;
}

// A discovered asset is one a connector owns. Its mark is that provider's
// logo in a grey badge. A manual asset has no connector and keeps the type
// badge. A region row has a provider and no asset type, so a missing logo
// leaves the mark empty.
export function AssetProviderMark(props: AssetProviderMarkProps) {
  const { assetType, provider, providerLabel } = props;
  const { badgeTrigger } = assetListRow();
  if (provider != null && providerLabel != null && hasThirdPartyLogo(provider)) {
    return (
      <Tooltip>
        <TooltipTrigger
          render={(
            <span tabIndex={0} aria-label={providerLabel} className={badgeTrigger()}>
              <Badge size={2} variant="soft" color="neutral">
                <ThirdPartyLogo thirdParty={provider} aria-hidden />
              </Badge>
            </span>
          )}
        />
        <TooltipPopup>{providerLabel}</TooltipPopup>
      </Tooltip>
    );
  }

  if (assetType == null) {
    return null;
  }

  return <AssetTypeBadge assetType={assetType} />;
}
