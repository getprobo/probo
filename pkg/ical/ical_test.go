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

package ical_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/ical"
)

func TestCalendarMarshal(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	t.Run(
		"marshals all-day events with exclusive DTEND",
		func(t *testing.T) {
			t.Parallel()

			cal := &ical.Calendar{
				ProdID: "-//Probo//Audit Program//EN",
				Name:   "ISO 27001",
				Events: []ical.Event{
					{
						UID:         "evt-1@probo.com",
						Start:       time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC),
						End:         time.Date(2026, 5, 12, 0, 0, 0, 0, time.UTC),
						Summary:     "Initial audit",
						Description: "Line 1\nLine 2",
					},
				},
			}

			got := string(cal.Marshal(now))

			assert.True(t, strings.HasSuffix(got, "\r\n"))
			assert.Contains(t, got, "BEGIN:VCALENDAR\r\n")
			assert.Contains(t, got, "VERSION:2.0\r\n")
			assert.Contains(t, got, "PRODID:-//Probo//Audit Program//EN\r\n")
			assert.Contains(t, got, "X-WR-CALNAME:ISO 27001\r\n")
			assert.Contains(t, got, "DTSTAMP:20261210T120000Z\r\n")
			assert.Contains(t, got, "UID:evt-1@probo.com\r\n")
			assert.Contains(t, got, "DTSTART;VALUE=DATE:20260510\r\n")
			assert.Contains(t, got, "DTEND;VALUE=DATE:20260513\r\n")
			assert.Contains(t, got, "SUMMARY:Initial audit\r\n")
			assert.Contains(t, got, "DESCRIPTION:Line 1\\nLine 2\r\n")
			assert.Contains(t, got, "END:VCALENDAR\r\n")
		},
	)

	t.Run(
		"defaults zero or earlier end date to start date",
		func(t *testing.T) {
			t.Parallel()

			cal := &ical.Calendar{
				Events: []ical.Event{
					{
						UID:     "single-day@probo.com",
						Start:   time.Date(2027, 5, 15, 0, 0, 0, 0, time.UTC),
						Summary: "Single day",
					},
					{
						UID:     "earlier-end@probo.com",
						Start:   time.Date(2027, 6, 10, 0, 0, 0, 0, time.UTC),
						End:     time.Date(2027, 6, 8, 0, 0, 0, 0, time.UTC),
						Summary: "Earlier end",
					},
				},
			}

			got := string(cal.Marshal(now))

			assert.Contains(t, got, "PRODID:-//Probo//Probo//EN\r\n")
			assert.NotContains(t, got, "X-WR-CALNAME:")
			assert.Contains(t, got, "UID:single-day@probo.com\r\nDTSTAMP:20261210T120000Z\r\nDTSTART;VALUE=DATE:20270515\r\nDTEND;VALUE=DATE:20270516\r\n")
			assert.Contains(t, got, "UID:earlier-end@probo.com\r\nDTSTAMP:20261210T120000Z\r\nDTSTART;VALUE=DATE:20270610\r\nDTEND;VALUE=DATE:20270611\r\n")
		},
	)

	t.Run(
		"escapes special RFC 5545 characters and folds lines at 75 octets",
		func(t *testing.T) {
			t.Parallel()

			cal := &ical.Calendar{
				ProdID: "-//Probo//Prod;With,Special\\Chars\nLine2//EN",
				Name:   `ISO 27001, 27701; Compliance\Security Certification Program for EMEA Region`,
				Events: []ical.Event{
					{
						UID:     "evt,1;2\\3\n4@probo.com",
						Start:   time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC),
						Summary: "Audit",
					},
				},
			}

			got := string(cal.Marshal(now))

			for line := range strings.SplitSeq(got, "\r\n") {
				require.LessOrEqual(t, len(line), 75, "line exceeds 75 octets: %q", line)
			}

			unfolded := strings.ReplaceAll(got, "\r\n ", "")
			assert.Contains(
				t,
				unfolded,
				"PRODID:-//Probo//Prod\\;With\\,Special\\\\Chars\\nLine2//EN\r\n",
			)
			assert.Contains(
				t,
				unfolded,
				"X-WR-CALNAME:ISO 27001\\, 27701\\; Compliance\\\\Security Certification Program for EMEA Region\r\n",
			)
			assert.Contains(
				t,
				unfolded,
				"UID:evt\\,1\\;2\\\\3\\n4@probo.com\r\n",
			)
		},
	)
}
