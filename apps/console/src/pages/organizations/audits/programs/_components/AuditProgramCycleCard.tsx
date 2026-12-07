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

import { getAuditStateVariant } from "@probo/helpers";
import { Badge, Button, Card } from "@probo/ui";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { ConnectionHandler, graphql, useFragment } from "react-relay";
import { useNavigate } from "react-router";

import type { AuditProgramCycleCard_auditProgram$key } from "#/__generated__/core/AuditProgramCycleCard_auditProgram.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { formatCalendarDate } from "../../_lib/formatAuditPeriod";

import { AuditProgramStatusBadge } from "./AuditProgramStatusBadge";
import { PlanNextAuditDialog } from "./PlanNextAuditDialog";

const DAY_MS = 24 * 60 * 60 * 1000;

const auditProgramCycleCardFragment = graphql`
  fragment AuditProgramCycleCard_auditProgram on AuditProgram {
    id
    validity {
      end
    }
    cycle @required(action: THROW) {
      status
      nextAuditDueAt
      slots {
        dueAt
        done
        audit {
          id
          name
          state
          auditProgramRole
        }
      }
    }
    canPlanNextAudit: permission(action: "core:audit:create")
  }
`;

interface AuditProgramCycleCardProps {
  auditProgramKey: AuditProgramCycleCard_auditProgram$key;
}

export function AuditProgramCycleCard({ auditProgramKey }: AuditProgramCycleCardProps) {
  const { i18n, t } = useTranslation("organizations/audits/programs");
  const organizationId = useOrganizationId();
  const navigate = useNavigate();
  const auditProgram = useFragment(auditProgramCycleCardFragment, auditProgramKey);
  const { cycle } = auditProgram;

  const [now] = useState(() => Date.now());
  const formatDate = (date: string) => formatCalendarDate(i18n.language, date);
  const auditPath = (auditId: string) => `/organizations/${organizationId}/governance/audits/${auditId}`;

  const hasOpenAudit = cycle.slots.some(slot => slot.audit && !slot.done);
  const expiresInDays = auditProgram.validity?.end
    ? Math.ceil((new Date(auditProgram.validity.end).getTime() - now) / DAY_MS)
    : null;

  return (
    <Card padded className="space-y-4">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-2">
          <h3 className="flex items-center gap-2 text-lg font-medium">
            {t("auditPrograms.cycle.title")}
            <AuditProgramStatusBadge status={cycle.status} />
          </h3>
          <div className="space-y-1 text-sm text-txt-secondary">
            {expiresInDays !== null && (
              <p>
                {expiresInDays > 0
                  ? t("auditPrograms.cycle.expiresIn", { count: expiresInDays })
                  : t("auditPrograms.cycle.expiredAgo", { count: -expiresInDays })}
              </p>
            )}
            {cycle.nextAuditDueAt && (
              <p>
                {t("auditPrograms.cycle.nextAuditDue", {
                  date: formatDate(cycle.nextAuditDueAt),
                })}
              </p>
            )}
          </div>
        </div>
        {auditProgram.canPlanNextAudit && (
          <div className="flex flex-col items-end gap-1">
            <PlanNextAuditDialog
              auditProgramId={auditProgram.id}
              connectionId={ConnectionHandler.getConnectionID(auditProgram.id, "AuditProgramDetailsPage_audits")}
              onPlanned={auditId => void navigate(auditPath(auditId))}
            >
              <Button type="button" disabled={hasOpenAudit}>
                {t("auditPrograms.cycle.actions.plan")}
              </Button>
            </PlanNextAuditDialog>
            {hasOpenAudit && (
              <span className="text-xs text-txt-tertiary">
                {t("auditPrograms.cycle.openAuditHint")}
              </span>
            )}
          </div>
        )}
      </div>

      {cycle.slots.length === 0
        ? (
            <p className="text-txt-secondary">{t("auditPrograms.cycle.noWindow")}</p>
          )
        : (
            <ol className="space-y-3 border-l border-border-low pl-4">
              {cycle.slots.map((slot, index) => {
                const isOverdue = !slot.done && new Date(slot.dueAt).getTime() < now;

                return (
                  <li key={slot.dueAt} className="relative">
                    <span
                      className={[
                        "absolute -left-[21px] top-1.5 size-2.5 rounded-full",
                        slot.done ? "bg-txt-success" : isOverdue ? "bg-txt-danger" : "bg-border-mid",
                      ].join(" ")}
                    />
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-medium">
                        {t("auditPrograms.cycle.year", { count: index + 1 })}
                      </span>
                      <span className="text-sm text-txt-secondary">
                        {t("auditPrograms.cycle.dueBy", { date: formatDate(slot.dueAt) })}
                      </span>
                      {slot.done && (
                        <Badge variant="success">{t("auditPrograms.cycle.done")}</Badge>
                      )}
                      {!slot.done && slot.audit && (
                        <Badge variant={getAuditStateVariant(slot.audit.state)}>
                          {t("auditPrograms.cycle.planned")}
                        </Badge>
                      )}
                      {!slot.audit && isOverdue && (
                        <Badge variant="danger">{t("auditPrograms.cycle.overdue")}</Badge>
                      )}
                      {!slot.audit && !isOverdue && (
                        <Badge variant="neutral">{t("auditPrograms.cycle.notPlanned")}</Badge>
                      )}
                    </div>
                    <div className="text-sm text-txt-secondary">
                      {slot.audit
                        ? (
                            <Link to={auditPath(slot.audit.id)} size={2}>
                              {[slot.audit.auditProgramRole, slot.audit.name || t("auditPrograms.untitled")]
                                .filter(Boolean)
                                .join(" · ")}
                            </Link>
                          )
                        : null}
                    </div>
                  </li>
                );
              })}
            </ol>
          )}
    </Card>
  );
}
