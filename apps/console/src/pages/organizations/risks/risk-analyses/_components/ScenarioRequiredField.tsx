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

import { Checkbox } from "@probo/ui";
import { useTranslation } from "react-i18next";

interface ScenarioRequiredFieldProps {
  checked: boolean;
  disabled?: boolean;
  onChange: (checked: boolean) => void;
}

export function ScenarioRequiredField({
  checked,
  disabled,
  onChange,
}: ScenarioRequiredFieldProps) {
  const { t } = useTranslation();

  return (
    <label className="flex items-start gap-2">
      <span className="pt-0.5">
        <Checkbox checked={checked} disabled={disabled} onChange={onChange} />
      </span>
      <span className="space-y-1">
        <span className="block text-sm font-medium text-txt-primary">
          {t("scenarioRequiredField.label")}
        </span>
        <span className="block text-xs text-txt-secondary">
          {t("scenarioRequiredField.help")}
        </span>
      </span>
    </label>
  );
}
