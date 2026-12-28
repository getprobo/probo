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

package calendarfeed_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/server/api/calendarfeed"
	"go.probo.inc/probo/pkg/statelesstoken"
)

const testSecret = "test-secret"

func TestToken_RoundTrip(t *testing.T) {
	t.Parallel()

	programID := gid.New(gid.NewTenantID(), coredata.AuditProgramEntityType)
	identityID := gid.New(gid.NilTenant, coredata.IdentityEntityType)

	token, err := calendarfeed.NewToken(testSecret, programID, identityID)
	require.NoError(t, err)

	data, err := calendarfeed.ValidateToken(testSecret, token)
	require.NoError(t, err)
	assert.Equal(t, programID, data.AuditProgramID)
	assert.Equal(t, identityID, data.IdentityID)
}

func TestValidateToken_WithoutIdentity(t *testing.T) {
	t.Parallel()

	programID := gid.New(gid.NewTenantID(), coredata.AuditProgramEntityType)

	token, err := statelesstoken.NewToken(
		testSecret,
		"audit_program_calendar_feed",
		time.Hour,
		map[string]any{"audit_program_id": programID},
	)
	require.NoError(t, err)

	_, err = calendarfeed.ValidateToken(testSecret, token)
	require.ErrorIs(t, err, calendarfeed.ErrWithoutIdentity)
}

func TestFormatURLs(t *testing.T) {
	t.Parallel()

	baseURL, err := baseurl.Parse("https://console.getprobo.com")
	require.NoError(t, err)

	feedURL, webcalURL, err := calendarfeed.FormatURLs(baseURL, "tok.sig")
	require.NoError(t, err)

	assert.Equal(t, "https://console.getprobo.com/api/console/v1/audit-programs/calendar.ics?token=tok.sig", feedURL)
	assert.Equal(t, "webcal://console.getprobo.com/api/console/v1/audit-programs/calendar.ics?token=tok.sig", webcalURL)
}
