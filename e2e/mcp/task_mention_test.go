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

package mcp_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestMCP_TaskMention_RoundTrip(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	member := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()
	profileID := member.GetProfileID().String()
	mention := fmt.Sprintf("@[Member](probo://%s)", profileID)

	var addResult struct {
		Task struct {
			ID      string  `json:"id"`
			Content *string `json:"content"`
		} `json:"task"`
	}
	mc.CallToolInto("addTask", map[string]any{
		"organization_id": orgID,
		"name":            factory.SafeName("Mention Task"),
		"content":         "Please review " + mention,
	}, &addResult)
	require.NotEmpty(t, addResult.Task.ID)
	require.NotNil(t, addResult.Task.Content)
	assert.Equal(t, "Please review "+mention+"\n", *addResult.Task.Content)

	var getResult struct {
		Task struct {
			Content *string `json:"content"`
		} `json:"task"`
	}
	mc.CallToolInto("getTask", map[string]any{
		"id": addResult.Task.ID,
	}, &getResult)
	require.NotNil(t, getResult.Task.Content)
	assert.Equal(t, "Please review "+mention+"\n", *getResult.Task.Content)

	var listResult struct {
		Tasks []struct {
			ID      string  `json:"id"`
			Content *string `json:"content"`
		} `json:"tasks"`
	}
	mc.CallToolInto("listTasks", map[string]any{
		"organization_id": orgID,
	}, &listResult)

	var listed *string
	for _, task := range listResult.Tasks {
		if task.ID == addResult.Task.ID {
			listed = task.Content
			break
		}
	}
	require.NotNil(t, listed)
	assert.Equal(t, "Please review "+mention+"\n", *listed)

	var updateResult struct {
		Task struct {
			Content *string `json:"content"`
		} `json:"task"`
	}
	mc.CallToolInto("updateTask", map[string]any{
		"id":      addResult.Task.ID,
		"content": *getResult.Task.Content,
	}, &updateResult)
	require.NotNil(t, updateResult.Task.Content)
	assert.Equal(t, "Please review "+mention+"\n", *updateResult.Task.Content)

	assert.Equal(t, 1, mcpTaskMentionNotificationCount(t, member, addResult.Task.ID))
}

func TestMCP_TaskCommentMention_RoundTrip(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	member := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
	mc := testutil.NewMCPClient(t, owner)
	taskID := factory.NewTaskWithoutInternalControl(owner).Create()
	profileID := member.GetProfileID().String()
	mention := fmt.Sprintf("[@Member](probo://%s)", profileID)

	var addResult struct {
		TaskComment struct {
			ID      string `json:"id"`
			Content string `json:"content"`
		} `json:"task_comment"`
	}
	mc.CallToolInto("addTaskComment", map[string]any{
		"task_id": taskID,
		"content": "Ping " + mention,
	}, &addResult)
	require.NotEmpty(t, addResult.TaskComment.ID)
	assert.Equal(t, "Ping @[Member](probo://"+profileID+")\n", addResult.TaskComment.Content)

	var getResult struct {
		TaskComment struct {
			Content string `json:"content"`
		} `json:"task_comment"`
	}
	mc.CallToolInto("getTaskComment", map[string]any{
		"id": addResult.TaskComment.ID,
	}, &getResult)
	assert.Equal(t, "Ping @[Member](probo://"+profileID+")\n", getResult.TaskComment.Content)

	var listResult struct {
		TaskComments []struct {
			ID      string `json:"id"`
			Content string `json:"content"`
		} `json:"task_comments"`
	}
	mc.CallToolInto("listTaskComments", map[string]any{
		"task_id": taskID,
	}, &listResult)
	require.NotEmpty(t, listResult.TaskComments)
	assert.Equal(t, addResult.TaskComment.ID, listResult.TaskComments[0].ID)
	assert.Equal(t, "Ping @[Member](probo://"+profileID+")\n", listResult.TaskComments[0].Content)

	var updateResult struct {
		TaskComment struct {
			Content string `json:"content"`
		} `json:"task_comment"`
	}
	mc.CallToolInto("updateTaskComment", map[string]any{
		"id":      addResult.TaskComment.ID,
		"content": getResult.TaskComment.Content,
	}, &updateResult)
	assert.Equal(t, "Ping @[Member](probo://"+profileID+")\n", updateResult.TaskComment.Content)

	assert.Equal(t, 1, mcpTaskMentionNotificationCount(t, member, taskID))
}

func TestMCP_TaskMention_RejectsNonMember(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	outsider := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()
	mention := fmt.Sprintf("@[Outsider](probo://%s)", outsider.GetProfileID().String())

	errText := mc.CallToolExpectToolError("addTask", map[string]any{
		"organization_id": orgID,
		"name":            factory.SafeName("Outsider Mention Task"),
		"content":         mention,
	})
	assert.Contains(t, errText, "mentioned profile is not a member of the organization")

	taskID := factory.NewTaskWithoutInternalControl(owner).Create()
	errText = mc.CallToolExpectToolError("addTaskComment", map[string]any{
		"task_id": taskID,
		"content": mention,
	})
	assert.Contains(t, errText, "mentioned profile is not a member of the organization")
}

func mcpTaskMentionNotificationCount(t *testing.T, client *testutil.Client, taskID string) int {
	t.Helper()

	const query = `
		query($organizationId: ID!) {
			viewer {
				notifications(
					organizationId: $organizationId
					filter: { types: [TASK_MENTIONED] }
					first: 20
				) {
					edges {
						node {
							subjectId
						}
					}
				}
			}
		}
	`

	var result struct {
		Viewer struct {
			Notifications struct {
				Edges []struct {
					Node struct {
						SubjectID string `json:"subjectId"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"notifications"`
		} `json:"viewer"`
	}

	err := client.Execute(query, map[string]any{
		"organizationId": client.GetOrganizationID().String(),
	}, &result)
	require.NoError(t, err)

	count := 0
	for _, edge := range result.Viewer.Notifications.Edges {
		if edge.Node.SubjectID == taskID {
			count++
		}
	}

	return count
}
