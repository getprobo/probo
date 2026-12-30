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

package testutil

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TaskMentionNotificationCount returns how many TASK_MENTIONED notifications
// the client has for taskID.
func TaskMentionNotificationCount(t *testing.T, client *Client, taskID string) int {
	t.Helper()

	const query = `
		query($organizationId: ID!, $after: CursorKey) {
			viewer {
				notifications(
					organizationId: $organizationId
					filter: { types: [TASK_MENTIONED] }
					first: 50
					after: $after
				) {
					edges {
						node {
							subjectId
						}
					}
					pageInfo {
						hasNextPage
						endCursor
					}
				}
			}
		}
	`

	count := 0

	var after *string

	for {
		var result struct {
			Viewer struct {
				Notifications struct {
					Edges []struct {
						Node struct {
							SubjectID string `json:"subjectId"`
						} `json:"node"`
					} `json:"edges"`
					PageInfo PageInfo `json:"pageInfo"`
				} `json:"notifications"`
			} `json:"viewer"`
		}

		vars := map[string]any{
			"organizationId": client.GetOrganizationID().String(),
		}

		if after != nil {
			vars["after"] = *after
		}

		err := client.Execute(query, vars, &result)
		require.NoError(t, err)

		for _, edge := range result.Viewer.Notifications.Edges {
			if edge.Node.SubjectID == taskID {
				count++
			}
		}

		if !result.Viewer.Notifications.PageInfo.HasNextPage {
			return count
		}

		require.NotNil(t, result.Viewer.Notifications.PageInfo.EndCursor)
		after = result.Viewer.Notifications.PageInfo.EndCursor
	}
}
