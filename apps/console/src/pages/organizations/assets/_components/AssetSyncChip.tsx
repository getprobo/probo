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

import { dateTimeFormat } from "@probo/i18n";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Tooltip } from "@probo/ui/src/v2/Tooltip/Tooltip";
import { TooltipPopup } from "@probo/ui/src/v2/Tooltip/TooltipPopup";
import { TooltipTrigger } from "@probo/ui/src/v2/Tooltip/TooltipTrigger";
import { useTranslation } from "react-i18next";

import type { AssetSyncStatus } from "#/__generated__/core/InventoryAssetsPageQuery.graphql";

import { assetListRow } from "./variants";

export function AssetSyncChip(props: {
  status: AssetSyncStatus | null;
  at: string | null;
}) {
  const { status, at } = props;
  const { t, i18n } = useTranslation("organizations/assets");
  const { badgeTrigger } = assetListRow();

  if (status == null) {
    return null;
  }

  const tone = syncTones[status];
  const formattedAt = at == null || at === ""
    ? ""
    : dateTimeFormat(i18n.language, at);
  const label = status === "SUCCEEDED" && formattedAt !== ""
    ? t("list.sync.lastOn", { at: formattedAt })
    : t(`list.sync.label.${status}`);
  const tooltip = formattedAt === ""
    ? t(`list.sync.tooltip.${status}`)
    : t(`list.sync.tooltipAt.${status}`, { at: formattedAt });

  return (
    <Tooltip>
      <TooltipTrigger
        render={(
          // The badge's caps sit about a pixel above the title.
          <span tabIndex={0} className={`${badgeTrigger()} translate-y-px`}>
            <Badge variant={tone.variant} color={tone.color}>
              {label}
            </Badge>
          </span>
        )}
      />
      <TooltipPopup className="max-w-64">
        {tooltip}
      </TooltipPopup>
    </Tooltip>
  );
}

const syncTones = {
  QUEUED: { variant: "outline", color: "neutral" },
  RUNNING: { variant: "soft", color: "sky" },
  SUCCEEDED: { variant: "soft", color: "green" },
  FAILED: { variant: "soft", color: "red" },
} as const satisfies Record<AssetSyncStatus, {
  variant: "outline" | "soft";
  color: "neutral" | "sky" | "green" | "red";
}>;
