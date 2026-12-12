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

import type { TagListProps } from "@probo/ui/src/v2/TagList/TagList";
import type { TFunction } from "i18next";

import { joinPhrases } from "./joinPhrases";

// Names the kit list and its overflow. The page owns the copy; the kit
// only receives the strings its API asks for.
export function assetTagListLabels(
  t: TFunction<"organizations/assets">,
): TagListProps["labels"] {
  return {
    list: t("list.columns.tags"),
    overflowHeader: count => t("list.tagOverflow", { count }),
    overflowTrigger: (count, names) => t("list.tagOverflowWithNames", {
      count,
      names: joinPhrases(
        (key, values) => t(key, values),
        names,
      ),
    }),
  };
}
