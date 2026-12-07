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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func cycleDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func cycleProgram(from, until *time.Time) *coredata.AuditProgram {
	return &coredata.AuditProgram{
		ID:         gid.New(gid.NewTenantID(), coredata.AuditProgramEntityType),
		Name:       "ISO 27001",
		ValidFrom:  from,
		ValidUntil: until,
	}
}

func cycleAudit(state coredata.AuditState, endDate *time.Time) *coredata.Audit {
	return &coredata.Audit{
		ID:           gid.New(gid.NewTenantID(), coredata.AuditEntityType),
		State:        state,
		AuditEndDate: endDate,
		CreatedAt:    cycleDate(2020, time.January, 1),
		UpdatedAt:    cycleDate(2020, time.January, 1),
	}
}

func TestNewAuditProgramCycle(t *testing.T) {
	t.Parallel()

	from := cycleDate(2026, time.January, 1)
	until := cycleDate(2028, time.December, 31)

	t.Run("without certificate window", func(t *testing.T) {
		t.Parallel()

		cycle := NewAuditProgramCycle(cycleProgram(nil, nil), nil, cycleDate(2026, time.June, 1))

		assert.Equal(t, coredata.AuditProgramStatusNotCertified, cycle.Status)
		assert.Empty(t, cycle.Slots)
		assert.Nil(t, cycle.NextAuditDueAt)
	})

	t.Run("splits the window into yearly slots", func(t *testing.T) {
		t.Parallel()

		cycle := NewAuditProgramCycle(cycleProgram(&from, &until), nil, cycleDate(2026, time.March, 1))

		require.Len(t, cycle.Slots, 3)
		assert.Equal(t, cycleDate(2027, time.January, 1), cycle.Slots[0].DueAt)
		assert.Equal(t, cycleDate(2028, time.January, 1), cycle.Slots[1].DueAt)
		assert.Equal(t, until, cycle.Slots[2].DueAt)
		require.NotNil(t, cycle.NextAuditDueAt)
		assert.Equal(t, cycleDate(2027, time.January, 1), *cycle.NextAuditDueAt)
		assert.Equal(t, coredata.AuditProgramStatusCertified, cycle.Status)
	})

	t.Run("a completed audit fulfils its slot", func(t *testing.T) {
		t.Parallel()

		end := cycleDate(2026, time.November, 15)
		surveillance := cycleAudit(coredata.AuditStateCompleted, &end)
		cycle := NewAuditProgramCycle(cycleProgram(&from, &until), coredata.Audits{surveillance}, cycleDate(2027, time.February, 1))

		assert.Same(t, surveillance, cycle.Slots[0].Audit)
		assert.True(t, cycle.Slots[0].Done())
		require.NotNil(t, cycle.NextAuditDueAt)
		assert.Equal(t, cycleDate(2028, time.January, 1), *cycle.NextAuditDueAt)
		assert.Equal(t, coredata.AuditProgramStatusCertified, cycle.Status)
	})

	t.Run("a missed year stays due after a later year is done", func(t *testing.T) {
		t.Parallel()

		end := cycleDate(2027, time.November, 15)
		second := cycleAudit(coredata.AuditStateCompleted, &end)
		cycle := NewAuditProgramCycle(cycleProgram(&from, &until), coredata.Audits{second}, cycleDate(2027, time.December, 1))

		assert.Nil(t, cycle.Slots[0].Audit)
		assert.Same(t, second, cycle.Slots[1].Audit)
		require.NotNil(t, cycle.NextAuditDueAt)
		assert.Equal(t, cycleDate(2027, time.January, 1), *cycle.NextAuditDueAt)
		assert.Equal(t, coredata.AuditProgramStatusOverdue, cycle.Status)
	})

	t.Run("the certification audit before the window fulfils no slot", func(t *testing.T) {
		t.Parallel()

		end := cycleDate(2025, time.December, 1)
		certification := cycleAudit(coredata.AuditStateCompleted, &end)
		cycle := NewAuditProgramCycle(cycleProgram(&from, &until), coredata.Audits{certification}, cycleDate(2026, time.March, 1))

		assert.Nil(t, cycle.Slots[0].Audit)
	})

	t.Run("due soon", func(t *testing.T) {
		t.Parallel()

		cycle := NewAuditProgramCycle(cycleProgram(&from, &until), nil, cycleDate(2026, time.November, 1))

		assert.Equal(t, coredata.AuditProgramStatusDueSoon, cycle.Status)
	})

	t.Run("overdue even with an open audit planned", func(t *testing.T) {
		t.Parallel()

		planned := cycleAudit(coredata.AuditStateToBook, nil)
		cycle := NewAuditProgramCycle(cycleProgram(&from, &until), coredata.Audits{planned}, cycleDate(2027, time.February, 1))

		assert.Equal(t, coredata.AuditProgramStatusOverdue, cycle.Status)
		assert.Same(t, planned, cycle.Slots[0].Audit)
		assert.False(t, cycle.Slots[0].Done())
	})

	t.Run("expiring before the recertification", func(t *testing.T) {
		t.Parallel()

		first := cycleDate(2026, time.December, 1)
		second := cycleDate(2027, time.December, 1)
		audits := coredata.Audits{
			cycleAudit(coredata.AuditStateCompleted, &first),
			cycleAudit(coredata.AuditStateCompleted, &second),
		}
		cycle := NewAuditProgramCycle(cycleProgram(&from, &until), audits, cycleDate(2028, time.November, 1))

		assert.Equal(t, coredata.AuditProgramStatusExpiring, cycle.Status)
		require.NotNil(t, cycle.NextAuditDueAt)
		assert.Equal(t, until, *cycle.NextAuditDueAt)
	})

	t.Run("expired", func(t *testing.T) {
		t.Parallel()

		cycle := NewAuditProgramCycle(cycleProgram(&from, &until), nil, cycleDate(2029, time.January, 2))

		assert.Equal(t, coredata.AuditProgramStatusExpired, cycle.Status)
	})

	t.Run("window not started yet", func(t *testing.T) {
		t.Parallel()

		cycle := NewAuditProgramCycle(cycleProgram(&from, &until), nil, cycleDate(2025, time.June, 1))

		assert.Equal(t, coredata.AuditProgramStatusNotCertified, cycle.Status)
	})

	t.Run("rejected and outdated audits fulfil nothing", func(t *testing.T) {
		t.Parallel()

		end := cycleDate(2026, time.June, 1)
		audits := coredata.Audits{
			cycleAudit(coredata.AuditStateRejected, &end),
			cycleAudit(coredata.AuditStateOutdated, &end),
		}
		cycle := NewAuditProgramCycle(cycleProgram(&from, &until), audits, cycleDate(2026, time.July, 1))

		assert.Nil(t, cycle.Slots[0].Audit)
	})
}
