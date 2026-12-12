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
import { useEffect } from "react";
import { useTranslation } from "react-i18next";

import {
  type OrganizationAuditProgramOption,
  useOrganizationAuditProgramOptions,
} from "./useOrganizationAuditProgramOptions";

const NO_PROGRAM = "__none__";

interface AuditProgramSelectProps {
  "id"?: string;
  "required"?: boolean;
  "aria-invalid"?: boolean;
  "aria-describedby"?: string;
  "aria-required"?: boolean;
  "organizationId": string;
  "frameworkIds": string[];
  "value": string;
  "onValueChange": (auditProgramId: string) => void;
  // The program the audit is already linked to, which may not be on a loaded page.
  "linkedAuditProgram"?: OrganizationAuditProgramOption | null;
  "disabled"?: boolean;
}

export function AuditProgramSelect({
  id,
  required,
  "aria-invalid": ariaInvalid,
  "aria-describedby": ariaDescribedBy,
  "aria-required": ariaRequired,
  organizationId,
  frameworkIds,
  value,
  onValueChange,
  linkedAuditProgram,
  disabled,
}: AuditProgramSelectProps) {
  const { t } = useTranslation();
  const { auditPrograms, failed, retry } = useOrganizationAuditProgramOptions(organizationId);

  const programs = linkedAuditProgram
    && !auditPrograms.some(program => program.id === linkedAuditProgram.id)
    ? [linkedAuditProgram, ...auditPrograms]
    : auditPrograms;
  const frameworks = new Set(frameworkIds);
  const coversFramework = (program: OrganizationAuditProgramOption) =>
    frameworks.has(program.frameworkId);
  const options = programs.filter(coversFramework);
  const selected = programs.find(program => program.id === value);
  const selectedExcluded = selected != null && !coversFramework(selected);

  useEffect(() => {
    if (selectedExcluded) {
      onValueChange("");
    }
  }, [selectedExcluded, onValueChange]);

  const labelByValue = new Map<string, string>([
    [NO_PROGRAM, t("auditProgramSelect.none")],
    ...options.map(program => [program.id, `${program.name} (${program.frameworkName})`] as const),
  ]);

  return (
    <div className="space-y-2">
      <Select
        disabled={disabled}
        value={value || NO_PROGRAM}
        onValueChange={next => onValueChange(!next || next === NO_PROGRAM ? "" : next)}
      >
        <SelectTrigger
          id={id}
          aria-invalid={ariaInvalid}
          aria-describedby={ariaDescribedBy}
          aria-required={ariaRequired ?? required}
          className="w-full"
          placeholder={t("auditProgramSelect.placeholder")}
        >
          {selectedValue => (typeof selectedValue === "string" ? labelByValue.get(selectedValue) : undefined)}
        </SelectTrigger>
        <SelectPopup>
          <SelectList>
            <SelectItem value={NO_PROGRAM}>{t("auditProgramSelect.none")}</SelectItem>
            {options.map(program => (
              <SelectItem key={program.id} value={program.id}>
                {`${program.name} (${program.frameworkName})`}
              </SelectItem>
            ))}
          </SelectList>
        </SelectPopup>
      </Select>
      {failed && (
        <Button type="button" variant="ghost" size={1} onClick={retry}>
          {t("auditProgramSelect.retry")}
        </Button>
      )}
    </div>
  );
}
