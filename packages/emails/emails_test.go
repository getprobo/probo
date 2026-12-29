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

package emails_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/packages/emails"
)

func TestPresenter_RenderTaskDue(t *testing.T) {
	t.Parallel()

	const url = "https://app.example.com/tasks"

	soon := emails.TaskSummary{ID: "1", Title: "Rotate keys", URL: url, DueDate: "Dec 30, 2026"}
	overdue := emails.TaskSummary{ID: "2", Title: "Renew evidence", URL: url, DueDate: "Dec 27, 2026"}

	tests := []struct {
		name    string
		dueSoon []emails.TaskSummary
		overdue []emails.TaskSummary
		want    string
		split   bool
	}{
		{
			name:    "one due soon",
			dueSoon: []emails.TaskSummary{soon},
			want:    "1 open compliance task assigned to you at Acme will soon reach its due date.",
		},
		{
			name:    "several due soon",
			dueSoon: []emails.TaskSummary{soon, soon},
			want:    "2 open compliance tasks assigned to you at Acme will soon reach their due date.",
		},
		{
			name:    "one overdue",
			overdue: []emails.TaskSummary{overdue},
			want:    "1 open compliance task assigned to you at Acme has reached its due date.",
		},
		{
			name:    "due soon and overdue",
			dueSoon: []emails.TaskSummary{soon},
			overdue: []emails.TaskSummary{overdue},
			want:    "2 open compliance tasks assigned to you at Acme need your attention.",
			split:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, text, html, err := emails.NewPresenter("https://app.example.com", "Jane").
				RenderTaskDue(t.Context(), url, "Acme", tt.dueSoon, tt.overdue, url)
			require.NoError(t, err)
			require.NotNil(t, html)

			assert.Contains(t, text, tt.want)

			if tt.split {
				assert.Contains(t, text, "\nDue soon\n- Rotate keys")
				assert.Contains(t, text, "\nOverdue\n- Renew evidence")
			} else {
				assert.NotContains(t, text, "\nDue soon\n")
				assert.NotContains(t, text, "\nOverdue\n")
			}
		})
	}
}

func TestPresenter_RenderNotificationDigest_CountsSharedTaskOnce(t *testing.T) {
	t.Parallel()

	task := emails.TaskSummary{ID: "1", Title: "Rotate keys", URL: "https://app.example.com/tasks/1"}

	_, text, _, err := emails.NewPresenter("https://app.example.com", "Jane").
		RenderNotificationDigest(
			t.Context(),
			emails.NotificationDigestOrganization{
				Name:     "Acme",
				Tasks:    []emails.TaskSummary{task},
				DueTasks: []emails.TaskSummary{task},
			},
			"https://app.example.com/settings",
		)
	require.NoError(t, err)
	assert.Contains(t, text, "Acme has 1 compliance item still waiting on you this week.")
}
