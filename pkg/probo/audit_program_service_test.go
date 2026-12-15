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
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func TestPlannedAuditName(t *testing.T) {
	t.Parallel()

	t.Run("short program name", func(t *testing.T) {
		t.Parallel()

		assert.Equal(
			t,
			"ISO 27001 certification - Surveillance 1 2027",
			plannedAuditName("ISO 27001 certification", new("Surveillance 1"), 2027),
		)
	})

	t.Run("without role", func(t *testing.T) {
		t.Parallel()

		assert.Equal(
			t,
			"ISO 27001 certification 2027",
			plannedAuditName("ISO 27001 certification", nil, 2027),
		)
	})

	t.Run("long program name is shortened to the limit", func(t *testing.T) {
		t.Parallel()

		name := plannedAuditName(strings.Repeat("é", TitleMaxLength), new("Surveillance 1"), 2027)

		assert.LessOrEqual(t, len(name), TitleMaxLength)
		assert.True(t, utf8.ValidString(name))
		assert.True(t, strings.HasSuffix(name, " - Surveillance 1 2027"))
	})

	t.Run("long role keeps the year and the limit", func(t *testing.T) {
		t.Parallel()

		name := plannedAuditName(
			strings.Repeat("p", TitleMaxLength),
			new(strings.Repeat("é", TitleMaxLength)),
			2027,
		)

		assert.LessOrEqual(t, len(name), TitleMaxLength)
		assert.True(t, utf8.ValidString(name))
		assert.True(t, strings.HasPrefix(name, "ppp"))
		assert.True(t, strings.HasSuffix(name, "é 2027"))
	})
}

func nextAuditAtDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func nextAuditAtAudit(state coredata.AuditState, startDate, endDate *time.Time) *coredata.Audit {
	return &coredata.Audit{
		ID:             gid.New(gid.NewTenantID(), coredata.AuditEntityType),
		State:          state,
		AuditStartDate: startDate,
		AuditEndDate:   endDate,
		CreatedAt:      nextAuditAtDate(2020, time.January, 1),
		UpdatedAt:      nextAuditAtDate(2020, time.January, 1),
	}
}

func TestNextAuditAt(t *testing.T) {
	t.Parallel()

	now := nextAuditAtDate(2026, time.June, 15)

	t.Run("no audits", func(t *testing.T) {
		t.Parallel()

		assert.Nil(t, nextAuditAt(nil, now))
	})

	t.Run("upcoming audit returns its start date", func(t *testing.T) {
		t.Parallel()

		start := nextAuditAtDate(2026, time.September, 1)
		end := nextAuditAtDate(2026, time.September, 10)
		audits := coredata.Audits{
			nextAuditAtAudit(coredata.AuditStateAuditBooked, &start, &end),
		}

		next := nextAuditAt(audits, now)

		require.NotNil(t, next)
		assert.Equal(t, start, *next)
	})

	t.Run("ongoing audit stays until its end date passes", func(t *testing.T) {
		t.Parallel()

		start := nextAuditAtDate(2026, time.June, 10)
		end := nextAuditAtDate(2026, time.June, 20)
		audits := coredata.Audits{
			nextAuditAtAudit(coredata.AuditStateInProgress, &start, &end),
		}

		next := nextAuditAt(audits, now)

		require.NotNil(t, next)
		assert.Equal(t, start, *next)
	})

	t.Run("ended audit is ignored", func(t *testing.T) {
		t.Parallel()

		start := nextAuditAtDate(2026, time.June, 1)
		end := nextAuditAtDate(2026, time.June, 10)
		audits := coredata.Audits{
			nextAuditAtAudit(coredata.AuditStateInProgress, &start, &end),
		}

		assert.Nil(t, nextAuditAt(audits, now))
	})

	t.Run("picks earliest start date among active audits", func(t *testing.T) {
		t.Parallel()

		laterStart := nextAuditAtDate(2026, time.November, 1)
		earlierStart := nextAuditAtDate(2026, time.August, 1)
		audits := coredata.Audits{
			nextAuditAtAudit(coredata.AuditStateToBook, &laterStart, nil),
			nextAuditAtAudit(coredata.AuditStateAuditBooked, &earlierStart, nil),
		}

		next := nextAuditAt(audits, now)

		require.NotNil(t, next)
		assert.Equal(t, earlierStart, *next)
	})

	t.Run("ignores completed, rejected, outdated, and dateless audits", func(t *testing.T) {
		t.Parallel()

		start := nextAuditAtDate(2026, time.September, 1)
		end := nextAuditAtDate(2026, time.September, 10)
		audits := coredata.Audits{
			nextAuditAtAudit(coredata.AuditStateCompleted, &start, &end),
			nextAuditAtAudit(coredata.AuditStateRejected, &start, &end),
			nextAuditAtAudit(coredata.AuditStateOutdated, &start, &end),
			nextAuditAtAudit(coredata.AuditStateToBook, nil, &end),
		}

		assert.Nil(t, nextAuditAt(audits, now))
	})
}
