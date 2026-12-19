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

import { CaretRightIcon, CheckCircleIcon } from "@phosphor-icons/react";
import { groupBy } from "@probo/helpers";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { ErrorBoundary } from "@probo/ui/src/v2/ErrorBoundary/ErrorBoundary";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import { InlineErrorCard } from "#/components/errors/InlineErrorCard";
import { HomeSection } from "#/components/HomeSection/HomeSection";
import { formatRelativeTime } from "#/lib/datetime/relativeTime";
import { useLocalizedPath } from "#/lib/i18n/useLocale";

import type { ControlsSection_compliancePortal$key } from "./__generated__/ControlsSection_compliancePortal.graphql";
import { ControlStatusIcon } from "./ControlStatusIcon";

const PREVIEW_CONTROL_LIMIT = 3;

// @throwOnFieldError surfaces a field error at the read below so the section
// ErrorBoundary contains it. See contrib/claude/error-handling.md.
const controlsSectionFragment = graphql`
  fragment ControlsSection_compliancePortal on CompliancePortal @throwOnFieldError {
    controlsUpdatedAt
    controls(first: 250) {
      pageInfo {
        hasNextPage
      }
      edges {
        node {
          id
          name
          category
          implementationStatus
        }
      }
    }
  }
`;

interface ControlsSectionProps {
  compliancePortalKey: ControlsSection_compliancePortal$key;
  compact?: boolean;
}

// "Controls" section: category cards previewing up to 3 published controls
// with status indicators and a link to the full controls view. Hides when no
// controls are published on the portal.
export function ControlsSection({ compliancePortalKey, compact = false }: ControlsSectionProps) {
  const { t } = useTranslation();

  return (
    <ErrorBoundary
      fallback={(
        <HomeSection title={t("home.sections.controls")}>
          <InlineErrorCard onRetry={() => window.location.reload()} />
        </HomeSection>
      )}
    >
      <ControlsSectionContent compliancePortalKey={compliancePortalKey} compact={compact} />
    </ErrorBoundary>
  );
}

function ControlsSectionContent({ compliancePortalKey, compact = false }: ControlsSectionProps) {
  const { t, i18n } = useTranslation();
  const localizedPath = useLocalizedPath();
  const data = useFragment(controlsSectionFragment, compliancePortalKey);
  const controls = data.controls.edges.map(edge => edge.node);

  if (controls.length === 0) {
    return null;
  }

  const groups = Object.entries(groupBy([...controls], control => control.category))
    .map(([category, items]) => ({ category, items }))
    .sort((a, b) => a.category.localeCompare(b.category));

  const relativeUpdated = data.controlsUpdatedAt
    ? formatRelativeTime(data.controlsUpdatedAt, i18n.language)
    : "";

  const isCapped = data.controls.pageInfo.hasNextPage;
  const controlsBasePath = localizedPath("/controls");

  return (
    <HomeSection
      title={(
        <span className="inline-flex flex-wrap items-center gap-2.5">
          <span>{t("home.sections.controls")}</span>
          {relativeUpdated && (
            <Badge
              variant="soft"
              color="green"
              size={2}
              className="rounded-full"
              iconStart={<CheckCircleIcon />}
            >
              {t("home.controls.updated", { time: relativeUpdated })}
            </Badge>
          )}
        </span>
      )}
      action={(
        <Link to={controlsBasePath} size={2} color="green" underline>
          {t("home.controls.viewAll")}
        </Link>
      )}
    >
      <div className="grid grid-cols-2 gap-4 max-md:grid-cols-1">
        {groups.map((group) => {
          const previewItems = group.items.slice(0, PREVIEW_CONTROL_LIMIT);
          const remainingCount = group.items.length - previewItems.length;
          const categorySearch = new URLSearchParams({ category: group.category }).toString();
          const categoryTo = { pathname: controlsBasePath, search: `?${categorySearch}` };

          return (
            <div
              key={group.category}
              className={`flex min-w-0 flex-col gap-4 rounded-5 border border-sand-6 bg-sand-1 transition-colors hover:border-sand-7 ${compact ? "p-5" : "p-6"}`}
            >
              <Link
                to={categoryTo}
                size={4}
                color="neutral"
                highContrast
                underline
                className="flex w-full items-center justify-between gap-2 font-medium"
              >
                <span className="truncate">{group.category}</span>
                <CaretRightIcon className="size-4 shrink-0 text-sand-11" aria-hidden />
              </Link>

              <ul className="flex flex-col gap-3">
                {previewItems.map(control => (
                  <li key={control.id} className="flex min-w-0 items-center gap-2.5">
                    <ControlStatusIcon
                      status={control.implementationStatus}
                      label={t(`home.controls.status.${control.implementationStatus}`, {
                        defaultValue: control.implementationStatus,
                      })}
                    />
                    <Text size={2} color="neutral" highContrast className="truncate">
                      {control.name}
                    </Text>
                  </li>
                ))}
              </ul>

              {(remainingCount > 0 || isCapped) && (
                <div className="mt-auto pt-1">
                  <Link to={categoryTo} size={2} color="green" underline>
                    {isCapped
                      ? t("home.controls.viewCategory", { category: group.category })
                      : t("home.controls.viewMore", {
                          count: remainingCount,
                          category: group.category,
                        })}
                  </Link>
                </div>
              )}
            </div>
          );
        })}
      </div>
    </HomeSection>
  );
}
