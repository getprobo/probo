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

import { Badge } from "@probo/ui";
import { useTranslation } from "react-i18next";

import type { AuditProgramCycleCard_auditProgram$data } from "#/__generated__/core/AuditProgramCycleCard_auditProgram.graphql";

type AuditProgramStatus = AuditProgramCycleCard_auditProgram$data["cycle"]["status"];

function getStatusVariant(status: AuditProgramStatus) {
  switch (status) {
    case "CERTIFIED":
      return "success";
    case "DUE_SOON":
    case "EXPIRING":
      return "warning";
    case "OVERDUE":
    case "EXPIRED":
      return "danger";
    default:
      return "neutral";
  }
}

export function AuditProgramStatusBadge({ status }: { status: AuditProgramStatus }) {
  const { t } = useTranslation("organizations/audits/programs");

  return (
    <Badge variant={getStatusVariant(status)}>
      {t(`auditPrograms.status.${status.toLowerCase()}`)}
    </Badge>
  );
}
