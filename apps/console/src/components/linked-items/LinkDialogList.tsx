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

import { Button } from "@probo/ui/src/v2/Button/Button";
import { List } from "@probo/ui/src/v2/List/List";
import { Spinner } from "@probo/ui/src/v2/Spinner/Spinner";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { Children, type ReactNode } from "react";
import { useTranslation } from "react-i18next";

import type { useLinkPages } from "./useLinkPages";
import { linkDialog } from "./variants";

interface LinkDialogListProps {
  // True while a search or a filter is active.
  filtered: boolean;
  // Controls above the list, such as a category select.
  filters?: ReactNode;
  pages: ReturnType<typeof useLinkPages>;
  children: ReactNode;
}

export function LinkDialogList({ filtered, filters, pages, children }: LinkDialogListProps) {
  const { t } = useTranslation();
  const slots = linkDialog();
  const empty = Children.count(children) === 0;

  return (
    <div className={slots.results()}>
      {filters}
      <div className={slots.scroller()}>
        {!empty && <List className={slots.list()}>{children}</List>}
        {empty && pages.isLoading && (
          <div className={slots.placeholder()}>
            <Spinner aria-label={t("linkedItems.loading")} />
          </div>
        )}
        {empty && !pages.isLoading && !pages.failed && (
          <div className={slots.placeholder()}>
            <Text size={2} weight="medium" highContrast>
              {filtered ? t("linkedItems.noResults.title") : t("linkedItems.nothingToLink")}
            </Text>
            {filtered && <Text size={2}>{t("linkedItems.noResults.description")}</Text>}
          </div>
        )}
        {pages.failed && (
          <Text size={2} align="center" role="alert">{t("linkedItems.loadError")}</Text>
        )}
        {pages.hasNext && (!empty || pages.failed) && (
          <Button
            variant="ghost"
            color="neutral"
            className={slots.loadMore()}
            loading={pages.isLoading}
            onClick={pages.loadMore}
          >
            {pages.failed ? t("common.actions.tryAgain") : t("common.actions.loadMore")}
          </Button>
        )}
      </div>
    </div>
  );
}
