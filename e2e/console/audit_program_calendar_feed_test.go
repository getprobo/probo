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
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func exportCalendarFeedURL(t *testing.T, c *testutil.Client, programID string) string {
	t.Helper()

	var result struct {
		ExportAuditProgramCalendar struct {
			FeedURL string `json:"feedUrl"`
		} `json:"exportAuditProgramCalendar"`
	}

	err := c.Execute(
		`mutation($input: ExportAuditProgramCalendarInput!) {
			exportAuditProgramCalendar(input: $input) { feedUrl }
		}`,
		map[string]any{"input": map[string]any{"auditProgramId": programID}},
		&result,
	)
	require.NoError(t, err)

	feedURL, err := url.Parse(result.ExportAuditProgramCalendar.FeedURL)
	require.NoError(t, err)

	baseURL, err := url.Parse(c.BaseURL())
	require.NoError(t, err)

	feedURL.Scheme = baseURL.Scheme
	feedURL.Host = baseURL.Host

	return feedURL.String()
}

// fetchCalendarFeed sends no cookies, as a calendar app would.
func fetchCalendarFeed(t *testing.T, feedURL string) (int, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, feedURL, nil)
	require.NoError(t, err)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp.StatusCode, string(body)
}

func TestAuditProgram_CalendarFeed_FollowsUserAccess(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		revoke func(t *testing.T, owner *testutil.Client, member *testutil.Client)
	}{
		{
			name: "removed user",
			revoke: func(t *testing.T, owner *testutil.Client, member *testutil.Client) {
				err := owner.ExecuteConnect(
					`mutation($input: RemoveUserInput!) {
						removeUser(input: $input) { deletedProfileId }
					}`,
					map[string]any{
						"input": map[string]any{
							"organizationId": owner.GetOrganizationID().String(),
							"profileId":      member.GetProfileID().String(),
						},
					},
					nil,
				)
				require.NoError(t, err)
			},
		},
		{
			name: "deactivated user",
			revoke: func(t *testing.T, owner *testutil.Client, member *testutil.Client) {
				err := owner.ExecuteConnect(
					`mutation($input: DeactivateUserInput!) {
						deactivateUser(input: $input) { __typename }
					}`,
					map[string]any{
						"input": map[string]any{
							"organizationId": owner.GetOrganizationID().String(),
							"profileId":      member.GetProfileID().String(),
						},
					},
					nil,
				)
				require.NoError(t, err)
			},
		},
		{
			name: "user whose role no longer reads audit programs",
			revoke: func(t *testing.T, owner *testutil.Client, member *testutil.Client) {
				var profile struct {
					Node struct {
						Membership struct {
							ID string `json:"id"`
						} `json:"membership"`
					} `json:"node"`
				}

				err := owner.ExecuteConnect(
					`query($id: ID!) { node(id: $id) { ... on Profile { membership { id } } } }`,
					map[string]any{"id": member.GetProfileID().String()},
					&profile,
				)
				require.NoError(t, err)

				err = owner.ExecuteConnect(
					`mutation($input: UpdateMembershipInput!) {
						updateMembership(input: $input) { membership { role } }
					}`,
					map[string]any{
						"input": map[string]any{
							"organizationId": owner.GetOrganizationID().String(),
							"membershipId":   profile.Node.Membership.ID,
							"role":           "EMPLOYEE",
						},
					},
					nil,
				)
				require.NoError(t, err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				owner := testutil.NewClient(t, testutil.RoleOwner)
				member := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
				programID := factory.CreateAuditProgram(owner, factory.CreateFramework(owner))

				ownerFeedURL := exportCalendarFeedURL(t, owner, programID)
				memberFeedURL := exportCalendarFeedURL(t, member, programID)

				status, body := fetchCalendarFeed(t, memberFeedURL)
				require.Equal(t, http.StatusOK, status, body)
				require.Contains(t, body, "BEGIN:VCALENDAR")

				tt.revoke(t, owner, member)

				status, body = fetchCalendarFeed(t, memberFeedURL)
				assert.Equal(t, http.StatusForbidden, status)
				assert.NotContains(t, body, "BEGIN:VCALENDAR")

				status, body = fetchCalendarFeed(t, ownerFeedURL)
				assert.Equal(t, http.StatusOK, status)
				assert.Contains(t, body, "BEGIN:VCALENDAR")
			},
		)
	}
}
