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
import { Suspense } from "react";
import { useTranslation } from "react-i18next";

import { useOrganizationAuditProgramOptions } from "#/components/audits/useOrganizationAuditProgramOptions";

interface AuditProgramFilterSelectProps {
  organizationId: string;
  value: string | null;
  onChange: (value: string | null) => void;
}

export function AuditProgramFilterSelect(props: AuditProgramFilterSelectProps) {
  const { t } = useTranslation();
  const fallbackLabel = props.value
    ? t("auditsPage.filters.loadingPrograms")
    : t("auditsPage.filters.allPrograms");

  return (
    <Suspense
      fallback={(
        <Select value={null} disabled>
          <SelectTrigger
            size={2}
            placeholder={fallbackLabel}
            aria-label={t("auditsPage.filters.filterByProgram")}
          />
        </Select>
      )}
    >
      <AuditProgramFilterSelectOptions {...props} />
    </Suspense>
  );
}

function AuditProgramFilterSelectOptions({
  organizationId,
  value,
  onChange,
}: AuditProgramFilterSelectProps) {
  const { t } = useTranslation();
  const { auditPrograms, failed, retry } = useOrganizationAuditProgramOptions(organizationId);

  return (
    <Select<string | null> value={value} onValueChange={onChange}>
      <SelectTrigger
        size={2}
        placeholder={t("auditsPage.filters.allPrograms")}
        aria-label={t("auditsPage.filters.filterByProgram")}
      >
        {(selected: string | null) => {
          if (selected == null) {
            return t("auditsPage.filters.allPrograms");
          }
          const program = auditPrograms.find(item => item.id === selected);
          return program
            ? `${program.name} · ${program.frameworkName}`
            : t("auditsPage.filters.unknownProgram");
        }}
      </SelectTrigger>
      <SelectPopup align="end">
        <SelectList>
          <SelectItem value={null}>{t("auditsPage.filters.allPrograms")}</SelectItem>
          {auditPrograms.map(program => (
            <SelectItem key={program.id} value={program.id}>
              {`${program.name} · ${program.frameworkName}`}
            </SelectItem>
          ))}
        </SelectList>
        {failed && (
          <Button
            type="button"
            variant="ghost"
            color="neutral"
            size={1}
            className="w-full"
            onClick={retry}
          >
            {t("auditProgramSelect.retry")}
          </Button>
        )}
      </SelectPopup>
    </Select>
  );
}
