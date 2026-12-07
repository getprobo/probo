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

import { Button, Option, Select } from "@probo/ui";
import { useTranslation } from "react-i18next";

import { useOrganizationFrameworkOptions } from "#/components/audits/useOrganizationFrameworkOptions";

type FrameworkOption = { id: string; name: string };

interface AuditProgramFrameworkSelectProps {
  organizationId: string;
  value: string;
  onValueChange: (frameworkId: string) => void;
  // The framework the program already covers, which may not be on a loaded page.
  selectedFramework?: FrameworkOption | null;
  disabled?: boolean;
}

export function AuditProgramFrameworkSelect({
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

  return (
    <div className="space-y-2">
      <Select
        variant="editor"
        disabled={disabled}
        placeholder={t("auditPrograms.create.fields.frameworkPlaceholder")}
        value={value}
        onValueChange={onValueChange}
      >
        {options.map(framework => (
          <Option key={framework.id} value={framework.id}>
            {framework.name}
          </Option>
        ))}
      </Select>
      {failed && (
        <Button type="button" variant="tertiary" onClick={retry}>
          {t("auditPrograms.create.actions.retry")}
        </Button>
      )}
    </div>
  );
}
