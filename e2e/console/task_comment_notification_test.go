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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestTaskCommentNotification(t *testing.T) {
	t.Parallel()

	t.Run("comment from someone else notifies the assignee", func(t *testing.T) {
		t.Parallel()

		owner := testutil.NewClient(t, testutil.RoleOwner)
		assignee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		taskID := factory.NewTaskWithoutInternalControl(owner).WithName("Comment notification task").Create()
		assignTask(t, owner, taskID, assignee.GetProfileID().String())

		createTaskCommentWithContent(t, owner, taskID, factory.ProseMirrorPlainText("Evidence is insufficient"))

		assert.Equal(t, []string{"PENDING"}, taskNotificationStatuses(t, assignee, taskID, "TASK_COMMENTED"))
		assert.Equal(t, 0, taskNotificationCount(t, assignee, taskID, "TASK_MENTIONED"))
	})

	t.Run("comment from the assignee does not notify them", func(t *testing.T) {
		t.Parallel()

		owner := testutil.NewClient(t, testutil.RoleOwner)
		assignee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		taskID := factory.NewTaskWithoutInternalControl(owner).WithName("Own comment task").Create()
		assignTask(t, owner, taskID, assignee.GetProfileID().String())

		createTaskCommentWithContent(t, assignee, taskID, factory.ProseMirrorPlainText("Evidence uploaded"))

		assert.Equal(t, 0, taskNotificationCount(t, assignee, taskID, "TASK_COMMENTED"))
	})

	t.Run("comment on an unassigned task notifies nobody", func(t *testing.T) {
		t.Parallel()

		owner := testutil.NewClient(t, testutil.RoleOwner)
		member := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		taskID := factory.NewTaskWithoutInternalControl(owner).WithName("Unassigned comment task").Create()

		createTaskCommentWithContent(t, owner, taskID, factory.ProseMirrorPlainText("Anyone there?"))

		assert.Equal(t, 0, taskNotificationCount(t, member, taskID, "TASK_COMMENTED"))
	})

	t.Run("mentioning the assignee sends only the mention", func(t *testing.T) {
		t.Parallel()

		owner := testutil.NewClient(t, testutil.RoleOwner)
		assignee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		taskID := factory.NewTaskWithoutInternalControl(owner).WithName("Mentioned assignee task").Create()
		assignTask(t, owner, taskID, assignee.GetProfileID().String())

		createTaskCommentWithContent(t, owner, taskID, mentionContent(t, assignee.GetProfileID().String(), "Assignee"))

		require.Equal(t, 1, taskNotificationCount(t, assignee, taskID, "TASK_MENTIONED"))
		assert.Equal(t, 0, taskNotificationCount(t, assignee, taskID, "TASK_COMMENTED"))
	})
}

func taskNotificationCount(t *testing.T, client *testutil.Client, taskID string, notificationType string) int {
	t.Helper()

	return len(taskNotificationStatuses(t, client, taskID, notificationType))
}
