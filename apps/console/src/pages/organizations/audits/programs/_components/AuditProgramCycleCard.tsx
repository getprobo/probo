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

import { CalendarBlankIcon, CheckIcon, ClockIcon, WarningIcon } from "@phosphor-icons/react";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Timeline } from "@probo/ui/src/v2/Timeline/Timeline";
import { TimelineContent } from "@probo/ui/src/v2/Timeline/TimelineContent";
import { TimelineItem } from "@probo/ui/src/v2/Timeline/TimelineItem";
import { TimelineMarker } from "@probo/ui/src/v2/Timeline/TimelineMarker";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { ConnectionHandler, graphql, useFragment } from "react-relay";
import { useNavigate } from "react-router";

import type { AuditProgramCycleCard_auditProgram$key } from "#/__generated__/core/AuditProgramCycleCard_auditProgram.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { getAuditStateBadgeColor } from "../../_lib/auditStateBadgeColor";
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
  const [planOpen, setPlanOpen] = useState(false);
  const formatDate = (date: string) => formatCalendarDate(i18n.language, date);
  const auditPath = (auditId: string) => `/organizations/${organizationId}/governance/audits/${auditId}`;

  const hasOpenAudit = cycle.slots.some(slot => slot.audit && !slot.done);
  const expiresInDays = auditProgram.validity?.end
    ? Math.ceil((new Date(auditProgram.validity.end).getTime() - now) / DAY_MS)
    : null;

  return (
    <Card size={2} className="space-y-4">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-1.5">
          <div className="flex items-center gap-2">
            <Heading level={3} size={4} weight="medium" highContrast>
              {t("auditPrograms.cycle.title")}
            </Heading>
            <AuditProgramStatusBadge status={cycle.status} />
          </div>
          <div className="flex flex-col gap-0.5">
            {expiresInDays !== null && (
              <Text size={2} color="neutral">
                {expiresInDays > 0
                  ? t("auditPrograms.cycle.expiresIn", { count: expiresInDays })
                  : t("auditPrograms.cycle.expiredAgo", { count: -expiresInDays })}
              </Text>
            )}
            {cycle.nextAuditDueAt && (
              <Text size={2} color="neutral">
                {t("auditPrograms.cycle.nextAuditDue", {
                  date: formatDate(cycle.nextAuditDueAt),
                })}
              </Text>
            )}
          </div>
        </div>
        {auditProgram.canPlanNextAudit && (
          <div className="flex flex-col items-end gap-1">
            <Button
              type="button"
              disabled={hasOpenAudit}
              onClick={() => setPlanOpen(true)}
            >
              {t("auditPrograms.cycle.actions.plan")}
            </Button>
            {hasOpenAudit && (
              <Text size={1} color="neutral">
                {t("auditPrograms.cycle.openAuditHint")}
              </Text>
            )}
            <PlanNextAuditDialog
              open={planOpen}
              onOpenChange={setPlanOpen}
              auditProgramId={auditProgram.id}
              connectionId={ConnectionHandler.getConnectionID(auditProgram.id, "AuditProgramDetailsPage_audits")}
              onPlanned={auditId => void navigate(auditPath(auditId))}
            />
          </div>
        )}
      </div>

      {cycle.slots.length === 0
        ? (
            <Text size={2} color="neutral">
              {t("auditPrograms.cycle.noWindow")}
            </Text>
          )
        : (
            <Timeline>
              {cycle.slots.map((slot, index) => {
                const isOverdue = !slot.done && new Date(slot.dueAt).getTime() < now;
                const markerColor = slot.done ? "green" : isOverdue ? "red" : "neutral";

                return (
                  <TimelineItem key={slot.dueAt}>
                    <TimelineMarker color={markerColor}>
                      {slot.done
                        ? <CheckIcon size={12} />
                        : isOverdue
                          ? <WarningIcon size={12} />
                          : slot.audit
                            ? <ClockIcon size={12} />
                            : <CalendarBlankIcon size={12} />}
                    </TimelineMarker>
                    <TimelineContent>
                      <div className="flex min-w-0 flex-col gap-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <Text size={2} weight="medium">
                            {t("auditPrograms.cycle.year", { count: index + 1 })}
                          </Text>
                          <Text size={2} color="neutral">
                            {t("auditPrograms.cycle.dueBy", { date: formatDate(slot.dueAt) })}
                          </Text>
                          {slot.done && (
                            <Badge color="green">{t("auditPrograms.cycle.done")}</Badge>
                          )}
                          {!slot.done && slot.audit && (
                            <Badge color={getAuditStateBadgeColor(slot.audit.state)}>
                              {t("auditPrograms.cycle.planned")}
                            </Badge>
                          )}
                          {!slot.audit && isOverdue && (
                            <Badge color="red">{t("auditPrograms.cycle.overdue")}</Badge>
                          )}
                          {!slot.audit && !isOverdue && (
                            <Badge color="neutral">{t("auditPrograms.cycle.notPlanned")}</Badge>
                          )}
                        </div>
                        {slot.audit && (
                          <div>
                            <Link to={auditPath(slot.audit.id)} size={2}>
                              {[slot.audit.auditProgramRole, slot.audit.name || t("auditPrograms.untitled")]
                                .filter(Boolean)
                                .join(" · ")}
                            </Link>
                          </div>
                        )}
                      </div>
                    </TimelineContent>
                  </TimelineItem>
                );
              })}
            </Timeline>
          )}
    </Card>
  );
}
