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
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestTask_AuditorReadOnly(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	auditor := testutil.NewClientInOrg(t, testutil.RoleAuditor, owner)

	taskID := factory.NewTaskWithoutInternalControl(owner).
		WithName(factory.SafeName("Corrective action")).
		Create()
	findingID := createFindingForPublish(t, owner, "Backups are not tested")

	_, err := owner.Do(
		`
			mutation($input: CreateFindingTaskMappingInput!) {
				createFindingTaskMapping(input: $input) {
					taskEdge { node { id } }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"findingId": findingID,
				"taskId":    taskID,
			},
		},
	)
	require.NoError(t, err)

	commentID := factory.NewTaskComment(owner, taskID).
		WithContent("Restore test done on the staging copy").
		Create()

	factory.NewConnector(owner).Create()

	png, err := base64.StdEncoding.DecodeString(richTextPNG)
	require.NoError(t, err)

	restoreLog, err := uploadRichTextFile(owner, "restore-log.png", "image/png", png)
	require.NoError(t, err)

	content, err := richTextContent(richTextFile(restoreLog))
	require.NoError(t, err)
	require.NoError(t, setTaskContent(owner, taskID, content))

	t.Run(
		"auditor lists tasks",
		func(t *testing.T) {
			t.Parallel()

			var result struct {
				Node struct {
					Tasks struct {
						Edges []struct {
							Node struct {
								ID string `json:"id"`
							} `json:"node"`
						} `json:"edges"`
					} `json:"tasks"`
				} `json:"node"`
			}

			err := auditor.Execute(
				`
					query($id: ID!) {
						node(id: $id) {
							... on Organization {
								tasks(first: 50) {
									edges { node { id } }
								}
							}
						}
					}
				`,
				map[string]any{"id": owner.GetOrganizationID().String()},
				&result,
			)
			require.NoError(t, err)

			ids := make([]string, 0, len(result.Node.Tasks.Edges))
			for _, edge := range result.Node.Tasks.Edges {
				ids = append(ids, edge.Node.ID)
			}

			assert.Contains(t, ids, taskID)
		},
	)

	t.Run(
		"auditor loads tasks with the connector list",
		func(t *testing.T) {
			t.Parallel()

			type tasksPage struct {
				Node struct {
					Tasks struct {
						Edges []struct {
							Node struct {
								ID string `json:"id"`
							} `json:"node"`
						} `json:"edges"`
					} `json:"tasks"`
					LinearConnectors []struct {
						ID string `json:"id"`
					} `json:"linearConnectors"`
					Connectors []struct {
						ID string `json:"id"`
					} `json:"connectors"`
				} `json:"node"`
			}

			const query = `
				query($id: ID!) {
					node(id: $id) {
						... on Organization {
							tasks(first: 50) {
								edges { node { id } }
							}
							linearConnectors: connectors(filter: { providers: [LINEAR_SYNC] }) {
								id
							}
							connectors {
								id
							}
						}
					}
				}
			`

			variables := map[string]any{"id": owner.GetOrganizationID().String()}

			var ownerPage tasksPage

			err := owner.ForTest(t).Execute(query, variables, &ownerPage)
			require.NoError(t, err)
			require.NotEmpty(t, ownerPage.Node.Connectors, "the organization has a connector")

			var auditorPage tasksPage

			err = auditor.ForTest(t).Execute(query, variables, &auditorPage)
			require.NoError(t, err, "a member who cannot list connectors gets none")
			assert.NotEmpty(t, auditorPage.Node.Tasks.Edges)
			assert.Empty(t, auditorPage.Node.LinearConnectors)
			assert.Empty(t, auditorPage.Node.Connectors)
		},
	)

	t.Run(
		"auditor downloads a task file and cannot upload one",
		func(t *testing.T) {
			t.Parallel()

			client := auditor.ForTest(t)

			_, err := downloadPrivateFile(client, restoreLog.ID)
			require.NoError(t, err, "the auditor downloads a file attached to a task")

			_, err = uploadRichTextFile(client, "auditor-note.png", "image/png", png)
			testutil.RequireForbiddenError(t, err, "the auditor cannot upload a file")
		},
	)

	t.Run(
		"auditor opens a task linked to a finding",
		func(t *testing.T) {
			t.Parallel()

			var result struct {
				Node struct {
					ID         string `json:"id"`
					CanUpdate  bool   `json:"canUpdate"`
					CanDelete  bool   `json:"canDelete"`
					CanAssign  bool   `json:"canAssign"`
					CanComment bool   `json:"canComment"`
					Findings   struct {
						Edges []struct {
							Node struct {
								ID string `json:"id"`
							} `json:"node"`
						} `json:"edges"`
					} `json:"findings"`
					Comments struct {
						Edges []struct {
							Node struct {
								ID string `json:"id"`
							} `json:"node"`
						} `json:"edges"`
					} `json:"comments"`
					Activities struct {
						TotalCount int `json:"totalCount"`
					} `json:"activities"`
				} `json:"node"`
			}

			err := auditor.Execute(
				`
					query($id: ID!) {
						node(id: $id) {
							... on Task {
								id
								canUpdate: permission(action: "core:task:update")
								canDelete: permission(action: "core:task:delete")
								canAssign: permission(action: "core:task:assign")
								canComment: permission(action: "core:task-comment:create")
								findings(first: 10) {
									edges { node { id } }
								}
								comments(first: 10) {
									edges { node { id } }
								}
								activities(first: 10) {
									totalCount
								}
							}
						}
					}
				`,
				map[string]any{"id": taskID},
				&result,
			)
			require.NoError(t, err)

			assert.Equal(t, taskID, result.Node.ID)
			require.Len(t, result.Node.Findings.Edges, 1)
			assert.Equal(t, findingID, result.Node.Findings.Edges[0].Node.ID)
			require.Len(t, result.Node.Comments.Edges, 1)
			assert.Equal(t, commentID, result.Node.Comments.Edges[0].Node.ID)
			assert.Positive(t, result.Node.Activities.TotalCount)
			assert.False(t, result.Node.CanUpdate)
			assert.False(t, result.Node.CanDelete)
			assert.False(t, result.Node.CanAssign)
			assert.False(t, result.Node.CanComment)
		},
	)

	t.Run(
		"auditor cannot change tasks",
		func(t *testing.T) {
			t.Parallel()

			tests := []struct {
				name  string
				query string
				input map[string]any
			}{
				{
					name: "create",
					query: `
						mutation($input: CreateTaskInput!) {
							createTask(input: $input) {
								taskEdge { node { id } }
							}
						}
					`,
					input: map[string]any{
						"organizationId": owner.GetOrganizationID().String(),
						"name":           factory.SafeName("Auditor task"),
						"priority":       "MEDIUM",
					},
				},
				{
					name: "update",
					query: `
						mutation($input: UpdateTaskInput!) {
							updateTask(input: $input) {
								task { id }
							}
						}
					`,
					input: map[string]any{
						"taskId": taskID,
						"name":   "Renamed by auditor",
					},
				},
				{
					name: "assign",
					query: `
						mutation($input: UpdateTaskInput!) {
							updateTask(input: $input) {
								task { id }
							}
						}
					`,
					input: map[string]any{
						"taskId":       taskID,
						"assignedToId": auditor.GetProfileID().String(),
					},
				},
				{
					name: "comment",
					query: `
						mutation($input: CreateTaskCommentInput!) {
							createTaskComment(input: $input) {
								taskCommentEdge { node { id } }
							}
						}
					`,
					input: map[string]any{
						"taskId":  taskID,
						"content": factory.ProseMirrorPlainText("Auditor comment"),
					},
				},
				{
					name: "delete",
					query: `
						mutation($input: DeleteTaskInput!) {
							deleteTask(input: $input) {
								deletedTaskId
							}
						}
					`,
					input: map[string]any{
						"taskId": taskID,
					},
				},
			}

			for _, tt := range tests {
				t.Run(
					tt.name,
					func(t *testing.T) {
						t.Parallel()

						_, err := auditor.Do(tt.query, map[string]any{"input": tt.input})
						testutil.RequireForbiddenError(t, err, "auditor cannot "+tt.name+" a task")
					},
				)
			}
		},
	)
}
