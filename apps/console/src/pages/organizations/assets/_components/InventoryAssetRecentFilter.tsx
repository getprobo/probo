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

import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { useTranslation } from "react-i18next";

import { useInventoryAssetListFilters } from "../_lib/useInventoryAssetListFilters";

import { inventoryAssetsPage } from "./variants";

export function InventoryAssetRecentFilter() {
  const { t } = useTranslation("organizations/assets");
  const { recentlyDiscovered, setRecentlyDiscovered } = useInventoryAssetListFilters();
  const { kindFilter } = inventoryAssetsPage();

  return (
    <div className={kindFilter()}>
      <Select
        value={recentlyDiscovered ? "recent" : "all"}
        onValueChange={(value) => {
          setRecentlyDiscovered(value === "recent");
        }}
      >
        <SelectTrigger
          size={2}
          aria-label={t("list.filters.recentlyDiscovered")}
        >
          {(value: string | null) => (
            value === "recent"
              ? t("list.filters.recentlyDiscovered")
              : t("list.filters.allAssets")
          )}
        </SelectTrigger>
        <SelectPopup align="end">
          <SelectItem value="all">{t("list.filters.allAssets")}</SelectItem>
          <SelectItem value="recent">{t("list.filters.recentlyDiscovered")}</SelectItem>
        </SelectPopup>
      </Select>
    </div>
  );
}
