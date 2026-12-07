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

package probo

import (
	"slices"
	"time"

	"go.probo.inc/probo/pkg/coredata"
)

const (
	auditProgramDueSoonWindow  = 90 * 24 * time.Hour
	auditProgramExpiringWindow = 90 * 24 * time.Hour
	auditProgramMaxSlots       = 50
)

type (
	// AuditProgramCycle is the expected audit schedule of a program. A slot is
	// one year of the certificate window, and the last one ends at
	// valid_until. An audit completed inside a slot fulfils it.
	AuditProgramCycle struct {
		Status         coredata.AuditProgramStatus
		NextAuditDueAt *time.Time
		Slots          []*AuditProgramCycleSlot
	}

	AuditProgramCycleSlot struct {
		StartsAt *time.Time
		DueAt    time.Time
		// Audit is the completed audit that fulfils the slot, or for the next
		// slot only, the open audit planned for it.
		Audit *coredata.Audit
	}
)

func (s *AuditProgramCycleSlot) Done() bool {
	return s.Audit != nil && s.Audit.State == coredata.AuditStateCompleted
}

func isOpenAuditState(state coredata.AuditState) bool {
	switch state {
	case coredata.AuditStateToBook,
		coredata.AuditStateAuditBooked,
		coredata.AuditStateNotStarted,
		coredata.AuditStateInProgress:
		return true
	}

	return false
}

// auditCompletedAt is when a completed audit counts as done: its fieldwork
// end, or the last update when no end date is set.
func auditCompletedAt(audit *coredata.Audit) time.Time {
	if audit.AuditEndDate != nil {
		return *audit.AuditEndDate
	}

	return audit.UpdatedAt
}

func NewAuditProgramCycle(
	program *coredata.AuditProgram,
	audits coredata.Audits,
	now time.Time,
) *AuditProgramCycle {
	cycle := &AuditProgramCycle{
		Status: coredata.AuditProgramStatusNotCertified,
		Slots:  auditProgramSlots(program),
	}

	var (
		completed []*coredata.Audit
		open      []*coredata.Audit
	)

	for _, audit := range audits {
		switch {
		case audit.State == coredata.AuditStateCompleted:
			completed = append(completed, audit)
		case isOpenAuditState(audit.State):
			open = append(open, audit)
		}
	}

	for _, slot := range cycle.Slots {
		for _, audit := range completed {
			at := auditCompletedAt(audit)
			if slot.StartsAt != nil && !at.After(*slot.StartsAt) {
				continue
			}

			if at.After(slot.DueAt) {
				continue
			}

			if slot.Audit == nil || at.After(auditCompletedAt(slot.Audit)) {
				slot.Audit = audit
			}
		}
	}

	// A missed year stays the next audit due, so the program is overdue
	// until an audit fulfils it, even when a later year is done.
	next := slices.IndexFunc(cycle.Slots, func(slot *AuditProgramCycleSlot) bool { return slot.Audit == nil })
	if next == -1 {
		next = len(cycle.Slots)
	}

	if next < len(cycle.Slots) {
		slot := cycle.Slots[next]
		dueAt := slot.DueAt
		cycle.NextAuditDueAt = &dueAt

		if len(open) > 0 {
			slot.Audit = open[0]
		}
	}

	cycle.Status = auditProgramStatus(program, cycle.NextAuditDueAt, now)

	return cycle
}

func auditProgramSlots(program *coredata.AuditProgram) []*AuditProgramCycleSlot {
	if program.ValidUntil == nil {
		return nil
	}

	validUntil := *program.ValidUntil

	if program.ValidFrom == nil {
		return []*AuditProgramCycleSlot{{DueAt: validUntil}}
	}

	var (
		slots []*AuditProgramCycleSlot
		start = *program.ValidFrom
	)

	for year := 1; year < auditProgramMaxSlots; year++ {
		due := program.ValidFrom.AddDate(year, 0, 0)
		if !due.Before(validUntil) {
			break
		}

		startsAt := start
		slots = append(slots, &AuditProgramCycleSlot{StartsAt: &startsAt, DueAt: due})
		start = due
	}

	return append(slots, &AuditProgramCycleSlot{StartsAt: &start, DueAt: validUntil})
}

func auditProgramStatus(
	program *coredata.AuditProgram,
	nextAuditDueAt *time.Time,
	now time.Time,
) coredata.AuditProgramStatus {
	if program.ValidUntil == nil {
		return coredata.AuditProgramStatusNotCertified
	}

	if program.ValidFrom != nil && program.ValidFrom.After(now) {
		return coredata.AuditProgramStatusNotCertified
	}

	if now.After(*program.ValidUntil) {
		return coredata.AuditProgramStatusExpired
	}

	if nextAuditDueAt != nil && now.After(*nextAuditDueAt) {
		return coredata.AuditProgramStatusOverdue
	}

	if program.ValidUntil.Sub(now) <= auditProgramExpiringWindow {
		return coredata.AuditProgramStatusExpiring
	}

	if nextAuditDueAt != nil && nextAuditDueAt.Sub(now) <= auditProgramDueSoonWindow {
		return coredata.AuditProgramStatusDueSoon
	}

	return coredata.AuditProgramStatusCertified
}
