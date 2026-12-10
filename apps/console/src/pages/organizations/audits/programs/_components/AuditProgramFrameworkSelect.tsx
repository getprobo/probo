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
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectList } from "@probo/ui/src/v2/Select/SelectList";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { useTranslation } from "react-i18next";

import { useOrganizationFrameworkOptions } from "#/components/audits/useOrganizationFrameworkOptions";

type FrameworkOption = { id: string; name: string };

interface AuditProgramFrameworkSelectProps {
  "id"?: string;
  "required"?: boolean;
  "aria-invalid"?: boolean;
  "aria-describedby"?: string;
  "aria-required"?: boolean;
  "organizationId": string;
  "value": string;
  "onValueChange": (frameworkId: string) => void;
  // The framework the program already covers, which may not be on a loaded page.
  "selectedFramework"?: FrameworkOption | null;
  "disabled"?: boolean;
}

export function AuditProgramFrameworkSelect({
  id,
  required,
  "aria-invalid": ariaInvalid,
  "aria-describedby": ariaDescribedBy,
  "aria-required": ariaRequired,
  organizationId,
  value,
  onValueChange,
  selectedFramework,
  disabled,
}: AuditProgramFrameworkSelectProps) {
  const { t } = useTranslation("organizations/audits/programs");
  const { frameworks, failed, retry } = useOrganizationFrameworkOptions(organizationId, "network-only");

  const options = selectedFramework
    && !frameworks.some(framework => framework.id === selectedFramework.id)
    ? [selectedFramework, ...frameworks]
    : frameworks;
  const labelById = new Map(options.map(framework => [framework.id, framework.name]));

  return (
    <div className="space-y-2">
      <Select
        disabled={disabled}
        required={required}
        value={value || null}
        onValueChange={next => onValueChange(next ?? "")}
      >
        <SelectTrigger
          id={id}
          aria-invalid={ariaInvalid}
          aria-describedby={ariaDescribedBy}
          aria-required={ariaRequired}
          className="w-full"
          placeholder={t("auditPrograms.create.fields.frameworkPlaceholder")}
        >
          {selectedValue => (typeof selectedValue === "string" ? labelById.get(selectedValue) : undefined)}
        </SelectTrigger>
        <SelectPopup>
          <SelectList>
            {options.map(framework => (
              <SelectItem key={framework.id} value={framework.id}>
                {framework.name}
              </SelectItem>
            ))}
          </SelectList>
        </SelectPopup>
      </Select>
      {failed && (
        <Button type="button" variant="ghost" size={1} onClick={retry}>
          {t("auditPrograms.create.actions.retry")}
        </Button>
      )}
    </div>
  );
}
