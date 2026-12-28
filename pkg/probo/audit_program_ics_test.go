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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/probodconfig"
	"go.probo.inc/probo/pkg/statelesstoken"
)

func TestCalendarFeedSecret_ExistingSubscriptions(t *testing.T) {
	t.Parallel()

	// Frozen output of the original derivation for a 32-byte zero test key.
	const legacy = "47bbb005a2ea75b2632f801ba4641df50c4a64ac349bebdf8984a29ca32733d1"

	data := auditProgramCalendarFeedTokenData{AuditProgramID: gid.New(gid.NewTenantID(), coredata.AuditProgramEntityType)}
	token, err := statelesstoken.NewToken(legacy, auditProgramCalendarFeedTokenType, auditProgramCalendarFeedTokenTTL, data)
	require.NoError(t, err)

	cfg := probodconfig.Config{EncryptionKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="}
	secret, err := cfg.CalendarSigningSecret()
	require.NoError(t, err)
	require.Equal(t, legacy, secret)

	cfg.CalendarFeedSecret = secret
	cfg.EncryptionKey = ""
	secret, err = cfg.CalendarSigningSecret()
	require.NoError(t, err)

	s := AuditProgramService{svc: &Service{calendarFeedSecret: secret}}
	payload, err := statelesstoken.ValidateToken[auditProgramCalendarFeedTokenData](s.calendarFeedSecret(), auditProgramCalendarFeedTokenType, token)
	require.NoError(t, err)
	assert.Equal(t, data, payload.Data)
}

func TestBuildAuditProgramICS(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()
	programID := gid.New(tenantID, coredata.AuditProgramEntityType)
	auditID := gid.New(tenantID, coredata.AuditEntityType)
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	t.Run(
		"includes scheduled audits and certificate expiry",
		func(t *testing.T) {
			t.Parallel()

			validFrom := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			validUntil := time.Date(2029, 1, 1, 0, 0, 0, 0, time.UTC)
			auditStart := time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC)
			auditEnd := time.Date(2026, 5, 12, 0, 0, 0, 0, time.UTC)

			program := &coredata.AuditProgram{
				ID:         programID,
				Name:       "ISO 27001 Certification",
				ValidFrom:  &validFrom,
				ValidUntil: &validUntil,
			}
			framework := &coredata.Framework{Name: "ISO 27001:2022"}
			audits := coredata.Audits{
				{
					ID:               auditID,
					Name:             new("Initial audit"),
					AuditProgramRole: new("INITIAL"),
					State:            coredata.AuditStateCompleted,
					AuditStartDate:   &auditStart,
					AuditEndDate:     &auditEnd,
				},
			}

			ics := string(BuildAuditProgramICS(program, framework, audits, now))

			assert.True(t, strings.HasSuffix(ics, "\r\n"))
			assert.Contains(t, ics, "BEGIN:VCALENDAR\r\n")
			assert.Contains(t, ics, "VERSION:2.0\r\n")
			assert.Contains(t, ics, "X-WR-CALNAME:ISO 27001 Certification\r\n")
			assert.Contains(t, ics, "DTSTAMP:20261210T120000Z\r\n")

			// Audit event spans May 10-12 (exclusive DTEND is May 13)
			assert.Contains(t, ics, "UID:audit-"+auditID.String()+"@probo.com\r\n")
			assert.Contains(t, ics, "DTSTART;VALUE=DATE:20260510\r\n")
			assert.Contains(t, ics, "DTEND;VALUE=DATE:20260513\r\n")
			assert.Contains(t, ics, "SUMMARY:ISO 27001 Certification - Initial audit\r\n")
			assert.Contains(t, ics, "DESCRIPTION:Framework: ISO 27001:2022\\nRole: INITIAL\\nState: Completed\r\n")

			// Certificate expiration
			assert.Contains(t, ics, "UID:audit-program-"+programID.String()+"-expiry@probo.com\r\n")
			assert.Contains(t, ics, "DTSTART;VALUE=DATE:20290101\r\n")
			assert.Contains(t, ics, "DTEND;VALUE=DATE:20290102\r\n")
			assert.Contains(t, ics, "END:VCALENDAR\r\n")
		},
	)

	t.Run(
		"uses end date when audit has no start date and skips audits without dates",
		func(t *testing.T) {
			t.Parallel()

			auditEnd := time.Date(2027, 5, 15, 0, 0, 0, 0, time.UTC)
			unscheduledID := gid.New(tenantID, coredata.AuditEntityType)

			program := &coredata.AuditProgram{
				ID:   programID,
				Name: "SOC 2",
			}
			framework := &coredata.Framework{Name: "SOC 2 Type II"}
			audits := coredata.Audits{
				{
					ID:           auditID,
					Name:         new("Surveillance 1"),
					State:        coredata.AuditStateAuditBooked,
					AuditEndDate: &auditEnd,
				},
				{
					ID:    unscheduledID,
					Name:  new("Not scheduled yet"),
					State: coredata.AuditStateToBook,
				},
			}

			ics := string(BuildAuditProgramICS(program, framework, audits, now))

			assert.Contains(t, ics, "UID:audit-"+auditID.String()+"@probo.com\r\n")
			assert.Contains(t, ics, "DTSTART;VALUE=DATE:20270515\r\n")
			assert.Contains(t, ics, "DTEND;VALUE=DATE:20270516\r\n")
			assert.NotContains(t, ics, "UID:audit-"+unscheduledID.String()+"@probo.com")
			assert.NotContains(t, ics, "-expiry@probo.com")
		},
	)

	t.Run(
		"escapes special RFC 5545 characters and folds lines at 75 octets",
		func(t *testing.T) {
			t.Parallel()

			validUntil := time.Date(2027, 12, 31, 0, 0, 0, 0, time.UTC)
			program := &coredata.AuditProgram{
				ID:         programID,
				Name:       "ISO 27001, 27701; Compliance & Security Certification Program for EMEA Region",
				ValidUntil: &validUntil,
			}
			framework := &coredata.Framework{Name: "ISO 27001"}

			ics := string(BuildAuditProgramICS(program, framework, nil, now))

			for line := range strings.SplitSeq(ics, "\r\n") {
				require.LessOrEqual(t, len(line), 75, "line exceeds 75 octets: %q", line)
			}

			unfolded := strings.ReplaceAll(ics, "\r\n ", "")
			assert.Contains(
				t,
				unfolded,
				"X-WR-CALNAME:ISO 27001\\, 27701\\; Compliance & Security Certification Program for EMEA Region\r\n",
			)
		},
	)
}

func TestFormatAuditProgramICSFilename(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "iso-27001-certification.ics", FormatAuditProgramICSFilename("ISO 27001 Certification!"))
	assert.Equal(t, "audit-program.ics", FormatAuditProgramICSFilename("   "))
}

func TestFormatAuditProgramCalendarFeedURLs(t *testing.T) {
	t.Parallel()

	baseURL, err := baseurl.Parse("https://console.getprobo.com")
	require.NoError(t, err)

	feedURL, webcalURL, err := FormatAuditProgramCalendarFeedURLs(baseURL, "tok.sig")
	require.NoError(t, err)

	assert.Equal(t, "https://console.getprobo.com/api/console/v1/audit-programs/calendar.ics?token=tok.sig", feedURL)
	assert.Equal(t, "webcal://console.getprobo.com/api/console/v1/audit-programs/calendar.ics?token=tok.sig", webcalURL)
}
