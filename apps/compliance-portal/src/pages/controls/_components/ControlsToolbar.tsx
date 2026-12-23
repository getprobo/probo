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

import { TextField } from "@probo/ui/src/v2/form/TextField";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import { useControlFilters } from "../_lib/useControlFilters";
import { useControlSearch } from "../_lib/useControlSearch";

import type { ControlsToolbar_query$key } from "./__generated__/ControlsToolbar_query.graphql";

const controlsToolbarFragment = graphql`
  fragment ControlsToolbar_query on Query {
    currentCompliancePortal @required(action: THROW) {
      controlCategories
    }
  }
`;

interface ControlsToolbarProps {
  queryKey: ControlsToolbar_query$key;
}

export function ControlsToolbar({ queryKey }: ControlsToolbarProps) {
  const { t } = useTranslation("controls");
  const data = useFragment(controlsToolbarFragment, queryKey);
  const { category, setCategory } = useControlFilters();
  const [queryInput, setQueryInput] = useControlSearch();

  const { controlCategories } = data.currentCompliancePortal;

  const categoryOptions = useMemo(() => {
    return [...controlCategories].sort((a, b) => a.localeCompare(b));
  }, [controlCategories]);

  return (
    <div className="flex min-h-16 flex-wrap items-center gap-3 max-sm:pb-8">
      <div className="w-56 max-sm:w-full">
        <Select value={category || null} onValueChange={value => setCategory(value ?? "")}>
          <SelectTrigger placeholder={t("filters.allCategories")}>
            {(value: string | null) => value || t("filters.allCategories")}
          </SelectTrigger>
          <SelectPopup>
            <SelectItem value={null}>{t("filters.allCategories")}</SelectItem>
            {categoryOptions.map(option => (
              <SelectItem key={option} value={option}>{option}</SelectItem>
            ))}
          </SelectPopup>
        </Select>
      </div>
      <div className="min-w-60 flex-1 max-sm:w-full max-sm:min-w-0">
        <TextField
          value={queryInput}
          onValueChange={setQueryInput}
          placeholder={t("filters.searchPlaceholder")}
          aria-label={t("filters.searchPlaceholder")}
        />
      </div>
    </div>
  );
}
