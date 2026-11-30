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
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

const (
	e2eLinearWebhookSecret  = "e2e-linear-webhook-secret"
	e2eLinearOrganizationID = "e2e-linear-org"
)

func TestTaskLinearSync_UpdateEnqueuesOutboundAndInboundDoesNotLoop(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	taskID := factory.NewTaskWithoutInternalControl(owner).
		WithName("Linear sync source").
		Create()

	externalID := "linear-issue-" + factory.SafeName("ext")
	seedTaskLinearLink(t, owner, taskID, externalID)

	const linkQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on Task {
					externalLink {
						provider
						identifier
						url
						origin
					}
				}
			}
		}
	`

	var linkResult struct {
		Node *struct {
			ExternalLink *struct {
				Provider   string `json:"provider"`
				Identifier string `json:"identifier"`
				URL        string `json:"url"`
				Origin     string `json:"origin"`
			} `json:"externalLink"`
		} `json:"node"`
	}

	err := owner.Execute(linkQuery, map[string]any{"id": taskID}, &linkResult)
	require.NoError(t, err)
	require.NotNil(t, linkResult.Node)
	require.NotNil(t, linkResult.Node.ExternalLink)
	assert.Equal(t, "LINEAR_SYNC", linkResult.Node.ExternalLink.Provider)
	assert.Equal(t, "ENG-1", linkResult.Node.ExternalLink.Identifier)
	assert.Equal(t, "https://linear.app/eng/issue/ENG-1", linkResult.Node.ExternalLink.URL)
	assert.Equal(t, "PROBO", linkResult.Node.ExternalLink.Origin)

	const updateQuery = `
		mutation UpdateTask($input: UpdateTaskInput!) {
			updateTask(input: $input) {
				task {
					id
					name
				}
			}
		}
	`

	var updateResult struct {
		UpdateTask struct {
			Task struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"task"`
		} `json:"updateTask"`
	}

	err = owner.Execute(updateQuery, map[string]any{
		"input": map[string]any{
			"taskId": taskID,
			"name":   "Linear sync updated",
		},
	}, &updateResult)
	require.NoError(t, err)
	assert.Equal(t, "Linear sync updated", updateResult.UpdateTask.Task.Name)

	require.Eventually(t, func() bool {
		return countTaskSyncJobs(t, taskID) >= 1
	}, 5*time.Second, 100*time.Millisecond)

	jobsAfterUpdate := countTaskSyncJobs(t, taskID)
	require.GreaterOrEqual(t, jobsAfterUpdate, 1)

	webhookSubscription := createWebhookSubscription(
		t,
		owner,
		unroutableWebhookEndpoint(t),
		[]string{"TASK_UPDATED", "TASK_COMMENT_CREATED"},
	)

	deliveryID := factory.SafeName("delivery")
	status := postLinearWebhook(t, deliveryID, map[string]any{
		"action":           "update",
		"type":             "Issue",
		"organizationId":   e2eLinearOrganizationID,
		"webhookTimestamp": time.Now().UnixMilli(),
		"actor":            map[string]any{"id": "linear-user-1"},
		"data": map[string]any{
			"id":          externalID,
			"identifier":  "ENG-99",
			"title":       "Inbound Linear title",
			"description": "Inbound body",
			"priority":    1,
			"dueDate":     "2026-10-01",
			"updatedAt":   time.Now().Add(time.Hour).Format(time.RFC3339),
			"url":         "https://linear.app/eng/issue/ENG-99",
			"state":       map[string]any{"type": "started"},
		},
	})
	require.Equal(t, http.StatusOK, status)

	require.Eventually(t, func() bool {
		return taskName(t, owner, taskID) == "Inbound Linear title"
	}, 30*time.Second, 200*time.Millisecond)

	webhookEvents := requireWebhookEventsEventually(t, owner, webhookSubscription.ID, 1)
	eventTypes, payloads := webhookEventPayloads(t, webhookEvents)
	assert.Equal(t, []string{"task:updated"}, eventTypes)

	payload := webhookPayloadByEventType(t, payloads, "task:updated")
	data, ok := payload["data"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, taskID, data["id"])
	assert.Equal(t, "Inbound Linear title", data["name"])

	updatedFrom, ok := payload["updatedFrom"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "Linear sync updated", updatedFrom["name"])

	activities := listTaskActivities(t, owner, taskID)
	require.GreaterOrEqual(t, activities.Node.Activities.TotalCount, 1)

	var inboundName *taskActivityNode

	for _, edge := range activities.Node.Activities.Edges {
		node := edge.Node
		if node.ActivityType != "UPDATED" || node.Field == nil || *node.Field != "NAME" {
			continue
		}

		if node.NewValue != nil && *node.NewValue == "Inbound Linear title" {
			inboundName = &node
			break
		}
	}

	require.NotNil(t, inboundName, "inbound Linear title change must write a name activity")
	assert.Nil(t, inboundName.Actor)

	commentDeliveryID := factory.SafeName("comment")
	commentStatus := postLinearWebhook(t, commentDeliveryID, map[string]any{
		"action":           "create",
		"type":             "Comment",
		"organizationId":   e2eLinearOrganizationID,
		"webhookTimestamp": time.Now().UnixMilli(),
		"actor":            map[string]any{"id": "linear-user-1"},
		"data": map[string]any{
			"id":      "comment-1",
			"issueId": externalID,
			"body":    "A Linear comment",
		},
	})
	require.Equal(t, http.StatusOK, commentStatus)

	require.Eventually(t, func() bool {
		return linearWebhookProcessed(t, commentDeliveryID)
	}, 30*time.Second, 200*time.Millisecond)

	assert.Equal(t, "Inbound Linear title", taskName(t, owner, taskID))
	assert.Equal(t, 1, countTaskComments(t, taskID))
	assert.Equal(t, jobsAfterUpdate, countTaskSyncJobs(t, taskID))

	commentActivities := listTaskActivities(t, owner, taskID)

	var inboundComment *taskActivityNode

	for _, edge := range commentActivities.Node.Activities.Edges {
		node := edge.Node
		if node.ActivityType == "COMMENTED" {
			inboundComment = &node
			break
		}
	}

	require.NotNil(t, inboundComment, "inbound Linear comment must write a comment activity")

	const commentQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on Task {
					comments(first: 1) {
						edges {
							node {
								id
								owner {
									id
								}
							}
						}
					}
				}
			}
		}
	`

	var commentResult struct {
		Node *struct {
			Comments struct {
				Edges []struct {
					Node struct {
						ID    string `json:"id"`
						Owner *struct {
							ID string `json:"id"`
						} `json:"owner"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"comments"`
		} `json:"node"`
	}

	err = owner.Execute(commentQuery, map[string]any{"id": taskID}, &commentResult)
	require.NoError(t, err)
	require.NotNil(t, commentResult.Node)
	require.Len(t, commentResult.Node.Comments.Edges, 1)
	assert.Nil(t, commentResult.Node.Comments.Edges[0].Node.Owner)
	require.NotNil(t, inboundComment.NewValue)
	assert.Equal(t, commentResult.Node.Comments.Edges[0].Node.ID, *inboundComment.NewValue)

	duplicateStatus := postLinearWebhook(t, deliveryID, map[string]any{
		"action":           "update",
		"type":             "Issue",
		"organizationId":   e2eLinearOrganizationID,
		"webhookTimestamp": time.Now().UnixMilli(),
		"actor":            map[string]any{"id": "linear-user-1"},
		"data": map[string]any{
			"id":        externalID,
			"title":     "Should not reprocess",
			"updatedAt": time.Now().Add(2 * time.Hour).Format(time.RFC3339),
			"state":     map[string]any{"type": "started"},
		},
	})
	require.Equal(t, http.StatusOK, duplicateStatus)

	require.Never(t, func() bool {
		return taskName(t, owner, taskID) != "Inbound Linear title"
	}, 3*time.Second, 200*time.Millisecond)

	assert.Equal(t, jobsAfterUpdate, countTaskSyncJobs(t, taskID))

	unchanged := loadWebhookSubscriptionNode(t, owner, webhookSubscription.ID)
	assert.Equal(t, 2, unchanged.Node.Events.TotalCount)
	unchangedTypes, _ := webhookEventPayloads(t, unchanged)
	assert.Equal(t, []string{"task-comment:created", "task:updated"}, unchangedTypes)
}

func TestTaskLinearSync_UnlinkedCreateIsIgnored(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	externalID := "unlinked-issue-" + factory.SafeName("ext")
	title := "Should be ignored " + factory.SafeName("title")
	deliveryID := factory.SafeName("unlinked")

	status := postLinearWebhook(t, deliveryID, map[string]any{
		"action":           "create",
		"type":             "Issue",
		"organizationId":   e2eLinearOrganizationID,
		"webhookTimestamp": time.Now().UnixMilli(),
		"actor":            map[string]any{"id": "linear-user-1"},
		"data": map[string]any{
			"id":        externalID,
			"title":     title,
			"updatedAt": time.Now().Format(time.RFC3339),
			"state":     map[string]any{"type": "unstarted"},
		},
	})
	require.Equal(t, http.StatusOK, status)

	require.Never(t, func() bool {
		return linearWebhookExists(t, deliveryID) || organizationHasTaskNamed(t, owner, title)
	}, 3*time.Second, 200*time.Millisecond)

	assert.Equal(t, 0, countTaskExternalLinksByExternalID(t, externalID))
}

func TestTaskLinearSync_CommentRemoveDeletesProboComment(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	taskID := factory.NewTaskWithoutInternalControl(owner).
		WithName("Linear comment remove").
		Create()

	externalID := "linear-issue-" + factory.SafeName("ext")
	commentExternalID := "linear-comment-" + factory.SafeName("c")

	seedTaskLinearLink(t, owner, taskID, externalID)
	seedSyncedTaskComment(t, taskID, commentExternalID)

	require.Equal(t, 1, countTaskComments(t, taskID))

	deliveryID := factory.SafeName("comment-remove")
	status := postLinearWebhook(t, deliveryID, map[string]any{
		"action":           "remove",
		"type":             "Comment",
		"organizationId":   e2eLinearOrganizationID,
		"webhookTimestamp": time.Now().UnixMilli(),
		"actor":            map[string]any{"id": "linear-user-1"},
		"data": map[string]any{
			"id":      commentExternalID,
			"issueId": externalID,
		},
	})
	require.Equal(t, http.StatusOK, status)

	require.Eventually(t, func() bool {
		return linearWebhookProcessed(t, deliveryID) && countTaskComments(t, taskID) == 0
	}, 30*time.Second, 200*time.Millisecond)

	assert.Equal(t, 1, countTaskExternalLinksByExternalID(t, externalID))
	assert.Equal(t, "Linear comment remove", taskName(t, owner, taskID))
}

func TestTaskLinearSync_IssueRemoveUnlinksTask(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	taskID := factory.NewTaskWithoutInternalControl(owner).
		WithName("Linear issue remove").
		Create()

	externalID := "linear-issue-" + factory.SafeName("ext")
	seedTaskLinearLink(t, owner, taskID, externalID)

	deliveryID := factory.SafeName("issue-remove")
	status := postLinearWebhook(t, deliveryID, map[string]any{
		"action":           "remove",
		"type":             "Issue",
		"organizationId":   e2eLinearOrganizationID,
		"webhookTimestamp": time.Now().UnixMilli(),
		"actor":            map[string]any{"id": "linear-user-1"},
		"data": map[string]any{
			"id":        externalID,
			"updatedAt": time.Now().Format(time.RFC3339),
		},
	})
	require.Equal(t, http.StatusOK, status)

	require.Eventually(t, func() bool {
		return linearWebhookProcessed(t, deliveryID) &&
			countTaskExternalLinksByExternalID(t, externalID) == 0
	}, 30*time.Second, 200*time.Millisecond)

	assert.Equal(t, "Linear issue remove", taskName(t, owner, taskID))
}

func seedSyncedTaskComment(t *testing.T, taskID, externalCommentID string) {
	t.Helper()

	ctx := context.Background()

	conn := dialTestPg(t, ctx)
	t.Cleanup(func() { _ = conn.Close(ctx) })

	parsedTaskID, err := gid.ParseGID(taskID)
	require.NoError(t, err)

	var (
		tenantID       gid.TenantID
		organizationID gid.GID
		connectorID    gid.GID
		ownerID        gid.GID
	)

	err = conn.QueryRow(ctx, `
		SELECT tenant_id, organization_id, connector_id
		FROM task_external_links
		WHERE task_id = $1
	`, parsedTaskID).Scan(&tenantID, &organizationID, &connectorID)
	require.NoError(t, err)

	err = conn.QueryRow(ctx, `
		SELECT id
		FROM iam_membership_profiles
		WHERE organization_id = $1
		LIMIT 1
	`, organizationID).Scan(&ownerID)
	require.NoError(t, err)

	now := time.Now().UTC()
	commentID := gid.New(tenantID, coredata.TaskCommentEntityType)
	content := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Synced comment"}]}]}`

	_, err = conn.Exec(ctx, `
		INSERT INTO task_comments (
			id, tenant_id, organization_id, task_id, owner_profile_id, content, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
	`, commentID, tenantID, organizationID, parsedTaskID, ownerID, content, now)
	require.NoError(t, err)

	_, err = conn.Exec(ctx, `
		INSERT INTO task_comment_external_links (
			task_comment_id, tenant_id, organization_id, task_id, connector_id, provider,
			external_id, content_hash, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, 'LINEAR_SYNC', $6, 'hash', $7, $7
		)
	`, commentID, tenantID, organizationID, parsedTaskID, connectorID, externalCommentID, now)
	require.NoError(t, err)

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		cleanupConn := dialTestPg(t, cleanupCtx)
		defer func() { _ = cleanupConn.Close(cleanupCtx) }()

		_, _ = cleanupConn.Exec(cleanupCtx, `DELETE FROM task_comment_external_links WHERE task_comment_id = $1`, commentID)
		_, _ = cleanupConn.Exec(cleanupCtx, `DELETE FROM task_comments WHERE id = $1`, commentID)
	})
}

func TestTaskLinearSync_AssigneeNotification(t *testing.T) {
	t.Parallel()

	t.Run("assignee change inserts one notification", func(t *testing.T) {
		t.Parallel()

		owner, employee, taskID, externalID := seedAssignedLinearTask(t)
		status := postAssigneeWebhook(t, externalID, "Inbound assignment", owner.GetEmail(), employee.GetEmail(), time.Hour)
		require.Equal(t, http.StatusOK, status)

		require.Eventually(t, func() bool {
			return taskAssignedNotificationCount(t, employee, taskID) == 1
		}, 30*time.Second, 200*time.Millisecond)
	})

	t.Run("unchanged assignee inserts none", func(t *testing.T) {
		t.Parallel()

		owner, employee, taskID, externalID := seedAssignedLinearTask(t)
		status := postAssigneeWebhook(t, externalID, "Inbound assignment", owner.GetEmail(), employee.GetEmail(), time.Hour)
		require.Equal(t, http.StatusOK, status)

		require.Eventually(t, func() bool {
			return taskAssignedNotificationCount(t, employee, taskID) == 1
		}, 30*time.Second, 200*time.Millisecond)

		status = postAssigneeWebhook(t, externalID, "Inbound assignment renamed", owner.GetEmail(), employee.GetEmail(), 2*time.Hour)
		require.Equal(t, http.StatusOK, status)

		require.Eventually(t, func() bool {
			return taskName(t, owner, taskID) == "Inbound assignment renamed"
		}, 30*time.Second, 200*time.Millisecond)

		assert.Equal(t, 1, taskAssignedNotificationCount(t, employee, taskID))
	})

	t.Run("actor who is the new assignee inserts none", func(t *testing.T) {
		t.Parallel()

		owner, employee, taskID, externalID := seedAssignedLinearTask(t)
		status := postAssigneeWebhook(t, externalID, "Self assignment", employee.GetEmail(), employee.GetEmail(), time.Hour)
		require.Equal(t, http.StatusOK, status)

		require.Eventually(t, func() bool {
			return taskName(t, owner, taskID) == "Self assignment"
		}, 30*time.Second, 200*time.Millisecond)

		assert.Equal(t, 0, taskAssignedNotificationCount(t, employee, taskID))
	})

	t.Run("closed state resolves the assignment", func(t *testing.T) {
		t.Parallel()

		owner, employee, taskID, externalID := seedAssignedLinearTask(t)
		status := postAssigneeWebhookWithState(t, externalID, "Inbound closed", owner.GetEmail(), employee.GetEmail(), "completed", time.Hour)
		require.Equal(t, http.StatusOK, status)

		require.Eventually(t, func() bool {
			return slices.Equal(taskNotificationStatuses(t, employee, taskID, "TASK_ASSIGNED"), []string{"RESOLVED"})
		}, 30*time.Second, 200*time.Millisecond)
	})

	t.Run("assignment on an already closed task is resolved", func(t *testing.T) {
		t.Parallel()

		owner, employee, taskID, externalID := seedAssignedLinearTask(t)
		next := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)

		status := postAssigneeWebhookWithState(t, externalID, "Inbound closed", owner.GetEmail(), employee.GetEmail(), "completed", time.Hour)
		require.Equal(t, http.StatusOK, status)

		require.Eventually(t, func() bool {
			return slices.Equal(taskNotificationStatuses(t, employee, taskID, "TASK_ASSIGNED"), []string{"RESOLVED"})
		}, 30*time.Second, 200*time.Millisecond)

		status = postAssigneeWebhookWithState(t, externalID, "Inbound closed again", owner.GetEmail(), next.GetEmail(), "completed", 2*time.Hour)
		require.Equal(t, http.StatusOK, status)

		require.Eventually(t, func() bool {
			return slices.Equal(taskNotificationStatuses(t, next, taskID, "TASK_ASSIGNED"), []string{"RESOLVED"})
		}, 30*time.Second, 200*time.Millisecond)
	})
}

func TestTaskLinearSync_CommentNotification(t *testing.T) {
	t.Parallel()

	postComment := func(t *testing.T, externalID, authorEmail string) {
		t.Helper()

		deliveryID := factory.SafeName("comment")
		status := postLinearWebhook(t, deliveryID, map[string]any{
			"action":           "create",
			"type":             "Comment",
			"organizationId":   e2eLinearOrganizationID,
			"webhookTimestamp": time.Now().UnixMilli(),
			"actor": map[string]any{
				"id":    "linear-user-" + factory.SafeName("actor"),
				"email": authorEmail,
			},
			"data": map[string]any{
				"id":      "linear-comment-" + factory.SafeName("c"),
				"issueId": externalID,
				"body":    "Evidence is insufficient",
			},
		})
		require.Equal(t, http.StatusOK, status)

		require.Eventually(t, func() bool {
			return linearWebhookProcessed(t, deliveryID)
		}, 30*time.Second, 200*time.Millisecond)
	}

	t.Run("comment from someone else notifies the assignee", func(t *testing.T) {
		t.Parallel()

		owner, employee, taskID, externalID := seedAssignedLinearTask(t)
		assignTask(t, owner, taskID, employee.GetProfileID().String())

		postComment(t, externalID, owner.GetEmail())

		require.Equal(t, 1, countTaskComments(t, taskID))
		assert.Equal(t, []string{"PENDING"}, taskNotificationStatuses(t, employee, taskID, "TASK_COMMENTED"))
	})

	t.Run("comment from the assignee does not notify them", func(t *testing.T) {
		t.Parallel()

		owner, employee, taskID, externalID := seedAssignedLinearTask(t)
		assignTask(t, owner, taskID, employee.GetProfileID().String())

		postComment(t, externalID, employee.GetEmail())

		require.Equal(t, 1, countTaskComments(t, taskID))
		assert.Empty(t, taskNotificationStatuses(t, employee, taskID, "TASK_COMMENTED"))
	})
}

func seedAssignedLinearTask(t *testing.T) (owner *testutil.Client, employee *testutil.Client, taskID string, externalID string) {
	t.Helper()

	owner = testutil.NewClient(t, testutil.RoleOwner)
	employee = testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
	taskID = factory.NewTaskWithoutInternalControl(owner).
		WithName("Linear assignee source").
		Create()
	externalID = "linear-issue-" + factory.SafeName("assignee")
	seedTaskLinearLink(t, owner, taskID, externalID)

	return owner, employee, taskID, externalID
}

func postAssigneeWebhook(t *testing.T, externalID, title, actorEmail, assigneeEmail string, updatedAfter time.Duration) int {
	t.Helper()

	return postAssigneeWebhookWithState(t, externalID, title, actorEmail, assigneeEmail, "started", updatedAfter)
}

func postAssigneeWebhookWithState(
	t *testing.T,
	externalID, title, actorEmail, assigneeEmail, stateType string,
	updatedAfter time.Duration,
) int {
	t.Helper()

	return postLinearWebhook(t, factory.SafeName("delivery"), map[string]any{
		"action":           "update",
		"type":             "Issue",
		"organizationId":   e2eLinearOrganizationID,
		"webhookTimestamp": time.Now().UnixMilli(),
		"actor": map[string]any{
			"id":    "linear-user-" + factory.SafeName("actor"),
			"email": actorEmail,
		},
		"data": map[string]any{
			"id":          externalID,
			"identifier":  "ENG-99",
			"title":       title,
			"description": "Inbound body",
			"priority":    1,
			"updatedAt":   time.Now().Add(updatedAfter).Format(time.RFC3339),
			"url":         "https://linear.app/eng/issue/ENG-99",
			"state":       map[string]any{"type": stateType},
			"assignee": map[string]any{
				"id":    "linear-assignee",
				"email": assigneeEmail,
			},
		},
	})
}

func taskAssignedNotificationCount(t *testing.T, client *testutil.Client, taskID string) int {
	t.Helper()

	const query = `
		query($organizationId: ID!) {
			viewer {
				notifications(
					organizationId: $organizationId
					filter: { types: [TASK_ASSIGNED] }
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

func seedTaskLinearLink(t *testing.T, owner *testutil.Client, taskID, externalID string) {
	t.Helper()

	ctx := context.Background()

	conn := dialTestPg(t, ctx)
	t.Cleanup(func() { _ = conn.Close(ctx) })

	parsedTaskID, err := gid.ParseGID(taskID)
	require.NoError(t, err)

	orgID := owner.GetOrganizationID()
	tenantID := orgID.TenantID()
	now := time.Now().UTC()

	connectorID := gid.New(tenantID, coredata.ConnectorEntityType)

	destination := fmt.Sprintf(
		`{"team_id":"team-1","linear_organization_id":%q}`,
		e2eLinearOrganizationID,
	)

	_, err = conn.Exec(ctx, `
		INSERT INTO connectors (
			id, tenant_id, organization_id, provider, protocol, name, settings, encrypted_connection, created_at, updated_at
		) VALUES (
			$1, $2, $3, 'LINEAR_SYNC', 'OAUTH2', 'Linear sync', '{}', '\x', $4, $4
		)
	`, connectorID, tenantID, orgID, now)
	require.NoError(t, err)

	_, err = conn.Exec(ctx, `
		INSERT INTO task_external_links (
			task_id, tenant_id, organization_id, connector_id, provider,
			external_id, external_identifier, external_url, destination, origin,
			remote_updated_at, metadata, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, 'LINEAR_SYNC',
			$5, 'ENG-1', 'https://linear.app/eng/issue/ENG-1', $6, 'PROBO',
			$7, '{"app_actor_id":"probo-app"}', $8, $8
		)
	`, parsedTaskID, tenantID, orgID, connectorID, externalID, destination, now.Add(-time.Hour), now)
	require.NoError(t, err)

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		cleanupConn := dialTestPg(t, cleanupCtx)
		defer func() { _ = cleanupConn.Close(cleanupCtx) }()

		_, _ = cleanupConn.Exec(cleanupCtx, `DELETE FROM task_external_links WHERE task_id = $1`, parsedTaskID)
		_, _ = cleanupConn.Exec(cleanupCtx, `DELETE FROM connectors WHERE id = $1`, connectorID)
	})
}

func linearWebhookProcessed(t *testing.T, deliveryID string) bool {
	t.Helper()

	ctx := context.Background()

	conn := dialTestPg(t, ctx)
	defer func() { _ = conn.Close(ctx) }()

	var processed bool

	err := conn.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM linear_webhook_events
			WHERE delivery_id = $1
				AND processed_at IS NOT NULL
		)
	`, deliveryID).Scan(&processed)
	require.NoError(t, err)

	return processed
}

func countTaskComments(t *testing.T, taskID string) int {
	t.Helper()

	ctx := context.Background()

	conn := dialTestPg(t, ctx)
	defer func() { _ = conn.Close(ctx) }()

	parsedTaskID, err := gid.ParseGID(taskID)
	require.NoError(t, err)

	var count int

	err = conn.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM task_comments
		WHERE task_id = $1
	`, parsedTaskID).Scan(&count)
	require.NoError(t, err)

	return count
}

func linearWebhookExists(t *testing.T, deliveryID string) bool {
	t.Helper()

	ctx := context.Background()

	conn := dialTestPg(t, ctx)
	defer func() { _ = conn.Close(ctx) }()

	var exists bool

	err := conn.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM linear_webhook_events
			WHERE delivery_id = $1
		)
	`, deliveryID).Scan(&exists)
	require.NoError(t, err)

	return exists
}

func countTaskExternalLinksByExternalID(t *testing.T, externalID string) int {
	t.Helper()

	ctx := context.Background()

	conn := dialTestPg(t, ctx)
	defer func() { _ = conn.Close(ctx) }()

	var count int

	err := conn.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM task_external_links
		WHERE provider = 'LINEAR_SYNC'
			AND external_id = $1
	`, externalID).Scan(&count)
	require.NoError(t, err)

	return count
}

func organizationHasTaskNamed(t *testing.T, owner *testutil.Client, name string) bool {
	t.Helper()

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					tasks(first: 50) {
						edges {
							node {
								name
							}
						}
					}
				}
			}
		}
	`

	var result struct {
		Node *struct {
			Tasks struct {
				Edges []struct {
					Node struct {
						Name string `json:"name"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"tasks"`
		} `json:"node"`
	}

	err := owner.Execute(query, map[string]any{"id": owner.GetOrganizationID().String()}, &result)
	require.NoError(t, err)
	require.NotNil(t, result.Node)

	for _, edge := range result.Node.Tasks.Edges {
		if edge.Node.Name == name {
			return true
		}
	}

	return false
}

func countTaskSyncJobs(t *testing.T, taskID string) int {
	t.Helper()

	ctx := context.Background()

	conn := dialTestPg(t, ctx)
	defer func() { _ = conn.Close(ctx) }()

	var count int

	err := conn.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM task_sync_jobs
		WHERE payload->>'task_id' = $1
			AND direction = 'OUTBOUND'
	`, taskID).Scan(&count)
	require.NoError(t, err)

	return count
}

func taskName(t *testing.T, owner *testutil.Client, taskID string) string {
	t.Helper()

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Task {
					name
				}
			}
		}
	`

	var result struct {
		Node *struct {
			Name string `json:"name"`
		} `json:"node"`
	}

	err := owner.Execute(query, map[string]any{"id": taskID}, &result)
	require.NoError(t, err)

	if result.Node == nil {
		return ""
	}

	return result.Node.Name
}

func postLinearWebhook(t *testing.T, deliveryID string, payload map[string]any) int {
	t.Helper()

	body, err := json.Marshal(payload)
	require.NoError(t, err)

	mac := hmac.New(sha256.New, []byte(e2eLinearWebhookSecret))
	_, _ = mac.Write(body)

	req, err := http.NewRequest(
		http.MethodPost,
		testutil.GetBaseURL()+"/api/linear/v1/webhooks",
		bytes.NewReader(body),
	)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Linear-Signature", hex.EncodeToString(mac.Sum(nil)))
	req.Header.Set("Linear-Delivery", deliveryID)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	return resp.StatusCode
}

func TestTask_LinearTeamsWhenNotConnected(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					linearTeams(first: 20) {
						edges {
							node {
								id
								name
								key
							}
						}
						pageInfo {
							hasNextPage
						}
					}
				}
			}
		}
	`

	var result struct {
		Node *struct {
			LinearTeams struct {
				Edges []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"linearTeams"`
		} `json:"node"`
	}

	err := owner.Execute(query, map[string]any{"id": owner.GetOrganizationID().String()}, &result)
	require.NoError(t, err)
	require.NotNil(t, result.Node)
	assert.Empty(t, result.Node.LinearTeams.Edges)
}

func TestTask_LinearProjectsWhenNotConnected(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	const query = `
		query($id: ID!, $teamId: String!) {
			node(id: $id) {
				... on Organization {
					linearProjects(teamId: $teamId, first: 20) {
						edges {
							node {
								id
								name
							}
						}
					}
					linearIssues(teamId: $teamId, projectId: "project-id", first: 20) {
						edges {
							node {
								id
							}
						}
					}
				}
			}
		}
	`

	var result struct {
		Node *struct {
			LinearProjects struct {
				Edges []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"linearProjects"`
			LinearIssues struct {
				Edges []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"linearIssues"`
		} `json:"node"`
	}

	err := owner.Execute(
		query,
		map[string]any{
			"id":     owner.GetOrganizationID().String(),
			"teamId": "team-id",
		},
		&result,
	)
	require.NoError(t, err)
	require.NotNil(t, result.Node)
	assert.Empty(t, result.Node.LinearProjects.Edges)
	assert.Empty(t, result.Node.LinearIssues.Edges)
}

func TestTask_PublishToLinearWithProjectWhenNotConnected(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	taskID := factory.NewTaskWithoutInternalControl(owner).Create()

	const mutation = `
		mutation($input: PublishTaskToLinearInput!) {
			publishTaskToLinear(input: $input) {
				task { id }
			}
		}
	`

	for name, projectID := range map[string]any{
		"project": "project-id",
		"none":    nil,
	} {
		err := owner.ExecuteShouldFail(mutation, map[string]any{
			"input": map[string]any{
				"taskId":    taskID,
				"teamId":    "team-id",
				"projectId": projectID,
			},
		})
		require.Error(t, err, name)
		testutil.RequireErrorCode(t, err, "INVALID")
	}
}

func TestTask_UnlinkExternalWhenNotLinked(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	taskID := factory.NewTaskWithoutInternalControl(owner).Create()

	const mutation = `
		mutation($input: UnlinkTaskExternalInput!) {
			unlinkTaskExternal(input: $input) {
				task { id }
			}
		}
	`

	err := owner.ExecuteShouldFail(mutation, map[string]any{
		"input": map[string]any{"taskId": taskID},
	})
	require.Error(t, err)
}

func TestTaskLinearSync_InvalidSignatureRejected(t *testing.T) {
	t.Parallel()

	body := []byte(`{"action":"update","type":"Issue","webhookTimestamp":1}`)
	req, err := http.NewRequest(
		http.MethodPost,
		testutil.GetBaseURL()+"/api/linear/v1/webhooks",
		bytes.NewReader(body),
	)
	require.NoError(t, err)
	req.Header.Set("Linear-Signature", "deadbeef")
	req.Header.Set("Linear-Delivery", factory.SafeName("bad-sig"))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestTask_UpdateLinearSettingsWhenNotConnected(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)

	const mutation = `
		mutation($input: UpdateLinearSettingsInput!) {
			updateLinearSettings(input: $input) {
				organization {
					linearSettings {
						issueImport
					}
				}
			}
		}
	`

	ownerErr := owner.ExecuteShouldFail(mutation, map[string]any{
		"input": map[string]any{
			"organizationId": owner.GetOrganizationID().String(),
			"defaultTeamId":  "team-id",
			"issueImport":    "ACTIVE",
		},
	})
	testutil.RequireErrorCode(t, ownerErr, "INVALID")

	projectErr := owner.ExecuteShouldFail(mutation, map[string]any{
		"input": map[string]any{
			"organizationId":   owner.GetOrganizationID().String(),
			"defaultTeamId":    "team-id",
			"defaultProjectId": "project-id",
		},
	})
	testutil.RequireErrorCode(t, projectErr, "INVALID")

	viewerErr := viewer.ExecuteShouldFail(mutation, map[string]any{
		"input": map[string]any{
			"organizationId": owner.GetOrganizationID().String(),
			"issueImport":    "ACTIVE",
		},
	})
	testutil.RequireForbiddenError(t, viewerErr)
}
