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
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const (
	taskDueWait = 30 * time.Second
	taskDuePoll = 250 * time.Millisecond
)

func TestTask_DueNotification(t *testing.T) {
	t.Parallel()

	t.Run("only open assigned tasks due within 24 hours notify", func(t *testing.T) {
		t.Parallel()

		owner := testutil.NewClient(t, testutil.RoleOwner)
		assignee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)

		later := createDueTask(t, owner, assignee, "Due later", time.Now().Add(25*time.Hour))
		overdue := createDueTask(t, owner, assignee, "Overdue", time.Now().Add(-48*time.Hour))

		closed := factory.NewTaskWithoutInternalControl(owner).WithName("Closed").Create()
		updateTask(t, owner, map[string]any{
			"taskId":       closed,
			"state":        "DONE",
			"assignedToId": assignee.GetProfileID().String(),
			"deadline":     formatDeadline(time.Now().Add(23 * time.Hour)),
		})

		unassigned := factory.NewTaskWithoutInternalControl(owner).WithName("Unassigned").Create()
		updateTask(t, owner, map[string]any{
			"taskId":   unassigned,
			"deadline": formatDeadline(time.Now().Add(23 * time.Hour)),
		})

		due := createDueTask(t, owner, assignee, "Due soon", time.Now().Add(23*time.Hour+30*time.Minute))
		waitForTaskDue(t, assignee, due)

		// Tasks are claimed soonest first, so the overdue, closed, and
		// unassigned ones were already skipped. The later one would come after,
		// so give the worker a few more scans to reach it.
		assert.Never(
			t,
			func() bool { return len(taskNotificationStatuses(t, assignee, later, "TASK_DUE")) > 0 },
			3*time.Second,
			taskDuePoll,
		)
		assert.Empty(t, taskNotificationStatuses(t, assignee, overdue, "TASK_DUE"))
		assert.Empty(t, taskNotificationStatuses(t, assignee, closed, "TASK_DUE"))
		assert.Empty(t, taskNotificationStatuses(t, owner, unassigned, "TASK_DUE"))
	})

	t.Run("resolving changes", func(t *testing.T) {
		t.Parallel()

		for _, tt := range []struct {
			name  string
			apply func(t *testing.T, owner, assignee *testutil.Client, taskID string)
			want  string
		}{
			{
				name: "done resolves",
				apply: func(t *testing.T, owner, _ *testutil.Client, taskID string) {
					updateTask(t, owner, map[string]any{"taskId": taskID, "state": "DONE"})
				},
				want: "RESOLVED",
			},
			{
				name: "clearing all notifications resolves",
				apply: func(t *testing.T, _, assignee *testutil.Client, _ string) {
					markAllNotificationsRead(t, assignee)
				},
				want: "RESOLVED",
			},
			{
				name: "opening the task resolves",
				apply: func(t *testing.T, _, assignee *testutil.Client, taskID string) {
					openTaskPage(t, assignee, taskID)
				},
				want: "RESOLVED",
			},
			{
				name: "deleting the task resolves",
				apply: func(t *testing.T, owner, _ *testutil.Client, taskID string) {
					deleteTask(t, owner, taskID)
				},
				want: "RESOLVED",
			},
			{
				name: "removing the due date resolves",
				apply: func(t *testing.T, owner, _ *testutil.Client, taskID string) {
					updateTask(t, owner, map[string]any{"taskId": taskID, "deadline": nil})
				},
				want: "RESOLVED",
			},
			{
				name: "postponing by more than two days resolves",
				apply: func(t *testing.T, owner, _ *testutil.Client, taskID string) {
					updateTask(t, owner, map[string]any{
						"taskId":   taskID,
						"deadline": formatDeadline(time.Now().Add(49 * time.Hour)),
					})
				},
				want: "RESOLVED",
			},
			{
				name: "postponing by less than two days keeps it pending",
				apply: func(t *testing.T, owner, _ *testutil.Client, taskID string) {
					updateTask(t, owner, map[string]any{
						"taskId":   taskID,
						"deadline": formatDeadline(time.Now().Add(47 * time.Hour)),
					})
				},
				want: "PENDING",
			},
		} {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				owner := testutil.NewClient(t, testutil.RoleOwner)
				assignee := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
				taskID := createDueTask(t, owner, assignee, "Due soon", time.Now().Add(20*time.Hour))
				waitForTaskDue(t, assignee, taskID)

				tt.apply(t, owner, assignee, taskID)

				// A later task gets its notification after the worker has
				// looked at this one again, so a duplicate would show here.
				next := createDueTask(t, owner, assignee, "Due next", time.Now().Add(23*time.Hour))
				waitForTaskDue(t, assignee, next)

				assert.Equal(t, []string{tt.want}, taskNotificationStatuses(t, assignee, taskID, "TASK_DUE"))
			})
		}
	})

	t.Run("reassigning moves the notification", func(t *testing.T) {
		t.Parallel()

		owner := testutil.NewClient(t, testutil.RoleOwner)
		assignee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		nextAssignee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		taskID := createDueTask(t, owner, assignee, "Due soon", time.Now().Add(20*time.Hour))
		waitForTaskDue(t, assignee, taskID)

		assignTask(t, owner, taskID, nextAssignee.GetProfileID().String())

		waitForTaskDue(t, nextAssignee, taskID)
		assert.Equal(t, []string{"RESOLVED"}, taskNotificationStatuses(t, assignee, taskID, "TASK_DUE"))
	})
}

func TestTask_DueNotificationEmail(t *testing.T) {
	t.Parallel()

	t.Run("each sends one email", func(t *testing.T) {
		t.Parallel()

		owner := testutil.NewClient(t, testutil.RoleOwner)
		assignee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		setNotificationEmail(t, assignee, "TASK_DUE", "EACH")

		deadline := time.Now().Add(20 * time.Hour)
		createDueTask(t, owner, assignee, "Rotate signing keys", deadline)

		mail := waitForMail(t, assignee, "compliance tasks due")
		assert.Contains(t, mail.Text, "Rotate signing keys (due "+deadline.UTC().Format("Jan 2, 2006")+")")

		createDueTask(t, owner, assignee, "Review access list", deadline)
		require.Eventually(
			t,
			func() bool { return len(searchMailsTo(t, assignee, "compliance tasks due")) >= 2 },
			taskDueWait,
			taskDuePoll,
		)

		// Exactly one email per task, so neither a resend of the first nor a
		// missing second one can pass.
		var bodies []string

		for _, message := range searchMailsTo(t, assignee, "compliance tasks due") {
			detail, err := assignee.GetMailpitMessage(message.ResolvedID())
			require.NoError(t, err)

			bodies = append(bodies, detail.Text)
		}

		require.Len(t, bodies, 2)

		all := strings.Join(bodies, "\n")
		assert.Equal(t, 1, strings.Count(all, "- Rotate signing keys"))
		assert.Equal(t, 1, strings.Count(all, "- Review access list"))
	})

	t.Run("weekly lists only open tasks due until the next digest", func(t *testing.T) {
		t.Parallel()
		testutil.RequireWeeklyDigestDay(t, 3*time.Minute)

		owner := testutil.NewClient(t, testutil.RoleOwner)
		assignee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)

		now := time.Now().UTC()
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

		createDueTask(t, owner, assignee, "Due today", today)
		createDueTask(t, owner, assignee, "Due midweek", today.AddDate(0, 0, 3))
		createDueTask(t, owner, assignee, "Due next digest day", today.AddDate(0, 0, 7))
		createDueTask(t, owner, assignee, "Due after next digest", today.AddDate(0, 0, 8))
		createDueTask(t, owner, assignee, "Already overdue", today.AddDate(0, 0, -1))
		done := createDueTask(t, owner, assignee, "Already done", today.AddDate(0, 0, 2))
		updateTask(t, owner, map[string]any{"taskId": done, "state": "DONE"})

		// Each recipient gets one digest a week, so the tasks have to exist
		// before the preference makes this one eligible.
		setNotificationEmail(t, assignee, "TASK_DUE", "WEEKLY")

		mail := waitForMail(t, assignee, "weekly compliance summary")

		_, section, found := strings.Cut(mail.Text, "Tasks due this week")
		require.True(t, found, "digest has no due section: %s", mail.Text)
		assert.Contains(t, section, "Due today")
		assert.Contains(t, section, "Due midweek (due "+today.AddDate(0, 0, 3).Format("Jan 2, 2006")+")")
		assert.Contains(t, section, "Due next digest day")
		assert.NotContains(t, mail.Text, "Due after next digest")
		assert.NotContains(t, mail.Text, "Already overdue")
		assert.NotContains(t, mail.Text, "Already done")
		assert.Empty(t, searchMailsTo(t, assignee, "compliance tasks due"))
	})
}

func formatDeadline(deadline time.Time) string {
	return deadline.UTC().Format(time.RFC3339)
}

func createDueTask(t *testing.T, owner, assignee *testutil.Client, name string, deadline time.Time) string {
	t.Helper()

	taskID := factory.NewTaskWithoutInternalControl(owner).WithName(name).Create()
	updateTask(t, owner, map[string]any{
		"taskId":       taskID,
		"assignedToId": assignee.GetProfileID().String(),
		"deadline":     formatDeadline(deadline),
	})

	return taskID
}

func waitForTaskDue(t *testing.T, assignee *testutil.Client, taskID string) {
	t.Helper()

	require.Eventually(
		t,
		func() bool {
			statuses := taskNotificationStatuses(t, assignee, taskID, "TASK_DUE")
			return len(statuses) == 1 && statuses[0] == "PENDING"
		},
		taskDueWait,
		taskDuePoll,
	)
}

func markAllNotificationsRead(t *testing.T, client *testutil.Client) {
	t.Helper()

	const query = `
		mutation($input: MarkAllNotificationsReadInput!) {
			markAllNotificationsRead(input: $input) {
				organizationId
			}
		}
	`

	err := client.Execute(query, map[string]any{
		"input": map[string]any{
			"organizationId": client.GetOrganizationID().String(),
		},
	}, nil)
	require.NoError(t, err)
}

// openTaskPage posts the request itself because the server recognizes a task
// page by its operationName, which the shared client does not send.
func openTaskPage(t *testing.T, client *testutil.Client, taskID string) {
	t.Helper()

	body, err := json.Marshal(map[string]any{
		"operationName": "TaskDetailsPageQuery",
		"query":         `query TaskDetailsPageQuery($taskId: ID!) { node(id: $taskId) { id } }`,
		"variables":     map[string]any{"taskId": taskID},
	})
	require.NoError(t, err)

	resp, err := client.HTTPClient().Post(
		client.BaseURL()+"/api/console/v1/graphql",
		"application/json",
		bytes.NewReader(body),
	)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NotContains(t, string(respBody), `"errors"`)
}

func setNotificationEmail(t *testing.T, client *testutil.Client, notificationType, email string) {
	t.Helper()

	const query = `
		mutation($input: UpdateNotificationPreferenceInput!) {
			updateNotificationPreference(input: $input) {
				preference { type }
			}
		}
	`

	err := client.ExecuteConnect(query, map[string]any{
		"input": map[string]any{
			"organizationId": client.GetOrganizationID().String(),
			"type":           notificationType,
			"email":          email,
		},
	}, nil)
	require.NoError(t, err)
}

func searchMailsTo(t *testing.T, client *testutil.Client, subject string) []testutil.MailpitMessage {
	t.Helper()

	result, err := client.SearchMails(`to:"` + client.GetEmail() + `" subject:"` + subject + `"`)
	require.NoError(t, err)

	return result.Messages
}

func waitForMail(t *testing.T, client *testutil.Client, subject string) *testutil.MailpitMessageDetail {
	t.Helper()

	var messages []testutil.MailpitMessage

	require.Eventually(
		t,
		func() bool {
			messages = searchMailsTo(t, client, subject)
			return len(messages) > 0
		},
		taskDueWait,
		taskDuePoll,
	)

	detail, err := client.GetMailpitMessage(messages[0].ResolvedID())
	require.NoError(t, err)

	return detail
}
