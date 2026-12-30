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

import type { RiskScoreLevel } from "@probo/helpers";
import { Badge, type BadgeProps } from "@probo/ui/src/v2/Badge/Badge";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { riskLevelKey } from "./riskLevels";

// Without highContrast, the small label on a soft badge misses the 4.5:1 AA ratio.
const levelLook = {
  LOW: { color: "green", variant: "soft", highContrast: true },
  MEDIUM: { color: "amber", variant: "soft", highContrast: true },
  HIGH: { color: "red", variant: "soft", highContrast: true },
  CRITICAL: { color: "red", variant: "solid", highContrast: true },
} as const satisfies Record<RiskScoreLevel, Pick<BadgeProps, "color" | "variant" | "highContrast">>;

export type RiskLevelBadgeProps = Omit<BadgeProps, "children" | "color" | "variant" | "highContrast"> & {
  level: RiskScoreLevel;
  // Detail that follows the level name, such as the score. The name always
  // shows, so color is never the only signal.
  detail?: ReactNode;
};

export function RiskLevelBadge(props: RiskLevelBadgeProps) {
  const { level, detail, ...rest } = props;
  const { t } = useTranslation();

  return (
    <Badge {...levelLook[level]} {...rest}>
      {t(riskLevelKey(level))}
      {detail != null && (
        <>
          {" "}
          <span className="tabular-nums">{detail}</span>
        </>
      )}
    </Badge>
  );
}
