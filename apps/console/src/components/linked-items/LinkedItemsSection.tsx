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

import { LinkIcon } from "@phosphor-icons/react";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import type { ReactNode, Ref } from "react";
import { useTranslation } from "react-i18next";

import type { useLinkPages } from "./useLinkPages";
import { linkedItemsSection } from "./variants";

interface LinkedItemsSectionProps {
  // Receives focus when an unlink leaves no button to focus.
  ref?: Ref<HTMLElement>;
  title: string;
  // Omit when the total is unknown.
  count?: number;
  // Items past the preview, revealed by onShowMore.
  hiddenCount?: number;
  linkLabel?: string;
  children: ReactNode;
  // Pages of linked items that are not loaded yet.
  pages?: ReturnType<typeof useLinkPages>;
  // Omit when the viewer cannot link, or when the empty row holds the button.
  onLink?: () => void;
  onShowMore?: () => void;
}

export function LinkedItemsSection(props: LinkedItemsSectionProps) {
  const { ref, title, count, hiddenCount = 0, linkLabel, children, pages, onLink, onShowMore } = props;
  const { t } = useTranslation();
  const slots = linkedItemsSection();

  return (
    <section ref={ref} tabIndex={-1} aria-label={title} className={slots.root()}>
      <div className={slots.header()}>
        <div className={slots.title()}>
          <Heading level={2} size={4} weight="medium" highContrast>{title}</Heading>
          {count != null && <Badge className={slots.count()}>{count}</Badge>}
        </div>
        {onLink && (
          <Button variant="soft" color="neutral" iconStart={<LinkIcon />} onClick={onLink}>
            {linkLabel}
          </Button>
        )}
      </div>
      {children}
      {hiddenCount > 0 && (
        <Button variant="ghost" color="neutral" className={slots.showMore()} onClick={onShowMore}>
          {t("linkedItems.actions.showMore", { count: hiddenCount })}
        </Button>
      )}
      {hiddenCount === 0 && pages?.failed && (
        <Text size={2} align="center" role="alert">{t("linkedItems.loadError")}</Text>
      )}
      {hiddenCount === 0 && pages?.hasNext && (
        <Button
          variant="ghost"
          color="neutral"
          className={slots.showMore()}
          loading={pages.isLoading}
          onClick={pages.loadMore}
        >
          {pages.failed ? t("common.actions.tryAgain") : t("common.actions.loadMore")}
        </Button>
      )}
    </section>
  );
}
