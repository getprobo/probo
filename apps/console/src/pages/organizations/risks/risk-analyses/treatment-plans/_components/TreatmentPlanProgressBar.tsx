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

import { ProgressBar } from "@probo/ui/src/v2/ProgressBar/ProgressBar";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";

import { treatmentPlanProgress } from "../variants";

interface TreatmentPlanProgressBarProps {
  done: number;
  inProgress: number;
  notImplemented: number;
  total: number;
}

export function TreatmentPlanProgressBar({
  done,
  inProgress,
  notImplemented,
  total,
}: TreatmentPlanProgressBarProps) {
  const { t } = useTranslation();
  const { root, breakdown, empty } = treatmentPlanProgress();

  if (total === 0) {
    return <Text size={2} className={empty()}>{t("mitigationListItem.progressEmpty")}</Text>;
  }

  const label = [
    { key: "done", count: done },
    { key: "inProgress", count: inProgress },
    { key: "notImplemented", count: notImplemented },
  ]
    .filter(({ count }) => count > 0)
    .map(({ key, count }) => t(`mitigationListItem.progress.${key}`, { count }))
    .join(" · ");

  return (
    <div className={root()}>
      <ProgressBar
        aria-hidden
        aria-label={label}
        total={total}
        segments={[
          { value: done, color: "green" },
          { value: inProgress, color: "amber" },
          { value: notImplemented, color: "red" },
        ]}
      />
      <Text size={1} className={breakdown()}>{label}</Text>
    </div>
  );
}
