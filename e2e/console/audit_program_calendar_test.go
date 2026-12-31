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

package console_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/url"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
	"go.probo.inc/probo/internal/test"
)

const (
	auditProgramCalendarPath = "/api/calendar/v1/audit-programs"
	exportCalendar           = `mutation ExportCalendar($id: ID!) {
		calendar: exportAuditProgramCalendar(input: {auditProgramId: $id}) { data filename }
	}`
	createCalendarFeed = `mutation CreateCalendarFeed($id: ID!) {
		calendar: createAuditProgramCalendarFeed(input: {auditProgramId: $id}) { feedUrl webcalUrl }
	}`
	deleteCalendarProgram = `mutation($id: ID!) {
		deleteAuditProgram(input: {auditProgramId: $id}) { deletedAuditProgramId }
	}`
)

func newCalendarProgram(t *testing.T, owner *testutil.Client) string {
	t.Helper()

	frameworkID := factory.NewFramework(owner).Create()
	id := factory.NewAuditProgram(owner, frameworkID).WithName("Calendar Program").Create()

	t.Cleanup(func() {
		_, _ = owner.Do(deleteCalendarProgram, map[string]any{"id": id})
	})

	return id
}

func calendarFeedCount(t *testing.T, programID string) int {
	t.Helper()

	var count int

	err := test.PGClient(t).WithConn(
		t.Context(),
		func(ctx context.Context, conn pg.Querier) error {
			return conn.QueryRow(
				ctx,
				`SELECT COUNT(*) FROM audit_program_calendar_feeds WHERE audit_program_id = $1`,
				programID,
			).Scan(&count)
		},
	)
	require.NoError(t, err)

	return count
}

func runCalendarMutation(t *testing.T, c *testutil.Client, id, mutation string) map[string]string {
	t.Helper()

	var result struct {
		Calendar map[string]string `json:"calendar"`
	}

	err := c.Execute(mutation, map[string]any{"id": id}, &result)
	require.True(t, err == nil, "calendar mutation failed (%T)", err)

	return result.Calendar
}

// Keep bearer URLs, tokens and URL-bearing errors out of assertion output.
func calendarToken(t *testing.T, rawURL, scheme, programID string) string {
	t.Helper()

	u, err := url.Parse(rawURL)
	require.True(t, err == nil, "invalid calendar URL")
	base, err := url.Parse(testutil.GetBaseURL())
	require.NoError(t, err)

	wantPath := path.Join(auditProgramCalendarPath, url.PathEscape(programID), "calendar.ics")
	require.True(t, u.Scheme == scheme && u.Host == base.Host && u.Path == wantPath, "unexpected calendar endpoint")

	token := u.Query().Get("token")
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	require.True(t, err == nil && len(raw) == 32 && len(token) == 43, "expected a 32-byte raw base64url token")

	return token
}

func checkPublicCalendar(t *testing.T, feedURL string, wantStatus int) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, feedURL, nil)
	require.True(t, err == nil, "invalid calendar request")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	require.True(t, err == nil, "calendar request failed")

	defer func() { _ = resp.Body.Close() }()

	require.Equal(t, wantStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	if wantStatus == http.StatusOK {
		assert.Contains(t, resp.Header.Get("Content-Type"), "text/calendar")
		assert.Equal(t, "private, max-age=300", resp.Header.Get("Cache-Control"))
		assert.Equal(t, "no-referrer", resp.Header.Get("Referrer-Policy"))
		assert.True(t, strings.Contains(string(body), "X-WR-CALNAME:Calendar Program\r\n"), "expected the exported program's calendar")
	} else {
		var problem map[string]string
		require.True(t, json.Unmarshal(body, &problem) == nil, "expected a JSON error")
		assert.True(t, maps.Equal(problem, map[string]string{"error": "not_found", "message": "resource not found"}), "expected an opaque error")
	}
}

func TestAuditProgramCalendar_Download(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	id := newCalendarProgram(t, owner)
	export := runCalendarMutation(t, owner, id, exportCalendar)
	assert.Equal(t, "calendar-program.ics", export["filename"])
	data, ok := strings.CutPrefix(export["data"], "data:text/calendar;charset=utf-8;base64,")
	require.True(t, ok, "expected a calendar data URL")

	ics, err := base64.StdEncoding.DecodeString(data)
	require.NoError(t, err)
	assert.Contains(t, string(ics), "X-WR-CALNAME:Calendar Program\r\n")
	assert.Equal(t, 0, calendarFeedCount(t, id))
}

func TestAuditProgramCalendar_FeedLifecycle(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	id := newCalendarProgram(t, owner)
	base, err := url.Parse(testutil.GetBaseURL())
	require.NoError(t, err)

	both := runCalendarMutation(t, viewer, id, createCalendarFeed)
	first := calendarToken(t, both["feedUrl"], base.Scheme, id)
	assert.True(t, first == calendarToken(t, both["webcalUrl"], "webcal", id), "both URLs must share a token")
	require.Equal(t, 1, calendarFeedCount(t, id))

	feed := runCalendarMutation(t, viewer, id, createCalendarFeed)
	second := calendarToken(t, feed["feedUrl"], base.Scheme, id)
	assert.True(t, first != second, "each subscription must have its own token")
	require.Equal(t, 2, calendarFeedCount(t, id))

	runCalendarMutation(t, viewer, id, exportCalendar)
	checkPublicCalendar(t, both["feedUrl"], http.StatusOK)
	checkPublicCalendar(t, both["feedUrl"], http.StatusOK)
	checkPublicCalendar(t, strings.Replace(feed["webcalUrl"], "webcal:", base.Scheme+":", 1), http.StatusOK)
	assert.Equal(t, 2, calendarFeedCount(t, id))

	owner.MustExecute(deleteCalendarProgram, map[string]any{"id": id}, nil)
	assert.Equal(t, 0, calendarFeedCount(t, id))
	checkPublicCalendar(t, both["feedUrl"], http.StatusNotFound)
}

func TestAuditProgramCalendar_Authorization(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	id := newCalendarProgram(t, owner)
	employee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)

	otherOwner := testutil.NewClient(t, testutil.RoleOwner)
	for _, c := range []*testutil.Client{employee, otherOwner} {
		for _, mutation := range []string{exportCalendar, createCalendarFeed} {
			_, err := c.Do(mutation, map[string]any{"id": id})
			testutil.RequireForbiddenError(t, err, mutation)
			assert.Equal(t, 0, calendarFeedCount(t, id))
		}
	}
}

func TestAuditProgramCalendar_InvalidAndRevokedTokens(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	id := newCalendarProgram(t, owner)
	feed := runCalendarMutation(t, owner, id, createCalendarFeed)
	require.Equal(t, 1, calendarFeedCount(t, id))
	checkPublicCalendar(t, feed["feedUrl"], http.StatusOK)

	endpoint, err := url.Parse(feed["feedUrl"])
	require.True(t, err == nil, "invalid calendar URL")

	for _, wrongID := range []string{"malformed", owner.GetOrganizationID().String(), newCalendarProgram(t, owner)} {
		wrong := *endpoint
		wrong.Path = path.Join(auditProgramCalendarPath, url.PathEscape(wrongID), "calendar.ics")
		checkPublicCalendar(t, wrong.String(), http.StatusNotFound)
	}

	endpoint.RawQuery = ""
	checkPublicCalendar(t, endpoint.String(), http.StatusNotFound)

	for _, token := range []string{"invalid!", base64.RawURLEncoding.EncodeToString(make([]byte, 32))} {
		endpoint.RawQuery = url.Values{"token": {token}}.Encode()
		checkPublicCalendar(t, endpoint.String(), http.StatusNotFound)
	}

	err = test.PGClient(t).WithTx(
		t.Context(),
		func(ctx context.Context, tx pg.Tx) error {
			_, err := tx.Exec(
				ctx,
				`UPDATE audit_program_calendar_feeds SET created_at = NOW() - INTERVAL '10 years' WHERE audit_program_id = $1`,
				id,
			)

			return err
		},
	)
	require.NoError(t, err)
	checkPublicCalendar(t, feed["feedUrl"], http.StatusOK)

	err = test.PGClient(t).WithTx(
		t.Context(),
		func(ctx context.Context, tx pg.Tx) error {
			_, err := tx.Exec(ctx, `DELETE FROM audit_program_calendar_feeds WHERE audit_program_id = $1`, id)
			return err
		},
	)
	require.NoError(t, err)
	checkPublicCalendar(t, feed["feedUrl"], http.StatusNotFound)
}
