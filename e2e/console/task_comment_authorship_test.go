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

// Comment authorship always comes from the caller's session. There is no
// owner field on create or update, so an assigned employee cannot post or
// re-attribute a comment to another profile.
func TestTaskComment_AuthorshipIsFixed(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	employee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
	impersonated := testutil.NewClientInOrg(t, testutil.RoleOwner, owner)
	taskID := factory.NewTaskWithoutInternalControl(owner).WithName("Comment authorship task").Create()
	assignTask(t, owner, taskID, employee.GetProfileID().String())

	const createMutation = `
		mutation($input: CreateTaskCommentInput!) {
			createTaskComment(input: $input) {
				taskCommentEdge { node { id } }
			}
		}
	`

	const updateMutation = `
		mutation($input: UpdateTaskCommentInput!) {
			updateTaskComment(input: $input) {
				taskComment { id }
			}
		}
	`

	const ownerQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on TaskComment {
					owner { id }
				}
			}
		}
	`

	ownerOf := func(t *testing.T, commentID string) string {
		t.Helper()

		var result struct {
			Node struct {
				Owner struct {
					ID string `json:"id"`
				} `json:"owner"`
			} `json:"node"`
		}

		err := owner.Execute(ownerQuery, map[string]any{"id": commentID}, &result)
		require.NoError(t, err)

		return result.Node.Owner.ID
	}

	t.Run("create records the caller as author", func(t *testing.T) {
		t.Parallel()

		commentID := createTaskCommentWithContent(t, employee, taskID, factory.ProseMirrorPlainText("Employee comment"))

		assert.Equal(t, employee.GetProfileID().String(), ownerOf(t, commentID))
	})

	t.Run("create rejects an ownerId field", func(t *testing.T) {
		t.Parallel()

		_, err := employee.Do(createMutation, map[string]any{
			"input": map[string]any{
				"taskId":  taskID,
				"ownerId": impersonated.GetProfileID().String(),
				"content": factory.ProseMirrorPlainText("Forged comment"),
			},
		})
		require.Error(t, err)
		assert.ErrorContains(t, err, "unknown field")
		assert.ErrorContains(t, err, "ownerId")
	})

	t.Run("update cannot change the author", func(t *testing.T) {
		t.Parallel()

		commentID := createTaskCommentWithContent(t, employee, taskID, factory.ProseMirrorPlainText("Own comment"))

		_, err := employee.Do(updateMutation, map[string]any{
			"input": map[string]any{
				"taskCommentId": commentID,
				"ownerId":       impersonated.GetProfileID().String(),
			},
		})
		require.Error(t, err)
		assert.ErrorContains(t, err, "unknown field")
		assert.ErrorContains(t, err, "ownerId")

		assert.Equal(t, employee.GetProfileID().String(), ownerOf(t, commentID))
	})

	t.Run("content update keeps the author", func(t *testing.T) {
		t.Parallel()

		commentID := createTaskCommentWithContent(t, employee, taskID, factory.ProseMirrorPlainText("Before edit"))

		updateTaskCommentContent(t, employee, commentID, factory.ProseMirrorPlainText("After edit"))

		assert.Equal(t, employee.GetProfileID().String(), ownerOf(t, commentID))
	})
}
