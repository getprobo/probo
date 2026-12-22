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

package notification

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
)

func TestDefaultNotificationSlackDelivery(t *testing.T) {
	t.Parallel()

	for _, notificationType := range coredata.NotificationTypes() {
		require.Equal(
			t,
			coredata.NotificationDeliveryWeekly,
			coredata.DefaultNotificationSlackDelivery(notificationType),
		)
	}
}

func TestFormatSlackNotificationMessage(t *testing.T) {
	t.Parallel()

	text, blocks := formatSlackNotificationMessage(
		"Acme",
		"Tasks assigned to you",
		[]slackNotificationItem{
			{title: "Review <policy> & sign", url: "https://app.example.com/tasks/1"},
		},
		"https://app.example.com/notification-settings",
	)

	require.Contains(t, text, "*Acme* — Tasks assigned to you")
	require.Contains(t, text, "• <https://app.example.com/tasks/1|Review &lt;policy&gt; &amp; sign>")
	require.Contains(t, text, "⚙️ <https://app.example.com/notification-settings|Manage notification settings>")
	require.Len(t, blocks, 6)
	require.Equal(t, "header", blocks[0].(map[string]any)["type"])
	require.Equal(t, "context", blocks[1].(map[string]any)["type"])
	require.Equal(t, "divider", blocks[2].(map[string]any)["type"])
	require.Equal(t, "section", blocks[3].(map[string]any)["type"])
	require.Equal(t, "divider", blocks[4].(map[string]any)["type"])
	require.Equal(t, "context", blocks[5].(map[string]any)["type"])
}

func TestFormatSlackWeeklyDigest(t *testing.T) {
	t.Parallel()

	text, blocks := formatSlackWeeklyDigest(
		"Acme & Co",
		[]slackNotificationItem{{title: "NDA", url: "https://app.example.com/sig/1"}},
		[]slackNotificationItem{{title: "SOC 2 Policy", url: "https://app.example.com/app/1"}},
		[]slackNotificationItem{{title: "Enable MFA", url: "https://app.example.com/task/1"}},
		"https://app.example.com/notification-settings",
	)

	require.Contains(t, text, "*Acme &amp; Co* — Weekly summary")
	require.Contains(t, text, "*Documents to sign*")
	require.Contains(t, text, "• <https://app.example.com/sig/1|NDA>")
	require.Contains(t, text, "*Documents to approve*")
	require.Contains(t, text, "• <https://app.example.com/app/1|SOC 2 Policy>")
	require.Contains(t, text, "*Tasks*")
	require.Contains(t, text, "• <https://app.example.com/task/1|Enable MFA>")
	require.Contains(t, text, "⚙️ <https://app.example.com/notification-settings|Manage notification settings>")
	require.Len(t, blocks, 10)
	require.Equal(t, "header", blocks[0].(map[string]any)["type"])
	require.Equal(t, "context", blocks[1].(map[string]any)["type"])
}

func TestFormatSlackItemLineTruncatesLongTitle(t *testing.T) {
	t.Parallel()

	longTitle := strings.Repeat("a&b", 1500)
	line := formatSlackItemLine(
		slackNotificationItem{
			title: longTitle,
			url:   "https://app.example.com/tasks/1",
		},
		slackSectionLimit,
	)

	require.LessOrEqual(t, len(line), slackSectionLimit)
	require.True(t, strings.HasPrefix(line, "• <https://app.example.com/tasks/1|"))
	require.True(t, strings.HasSuffix(line, "…>\n"))
}

func TestFormatSlackNotificationMessageTruncatesAtBlockLimit(t *testing.T) {
	t.Parallel()

	items := make([]slackNotificationItem, 0, 60)
	for range 60 {
		items = append(items, slackNotificationItem{
			title: strings.Repeat("x", 2500),
			url:   "https://app.example.com/tasks/1",
		})
	}

	_, blocks := formatSlackNotificationMessage(
		"Acme",
		"Tasks assigned to you",
		items,
		"https://app.example.com/notification-settings",
	)

	require.LessOrEqual(t, len(blocks), slackBlockLimit)
	truncation := blocks[len(blocks)-3].(map[string]any)
	require.Equal(t, "context", truncation["type"])
	elements := truncation["elements"].([]any)
	require.Contains(t, elements[0].(map[string]any)["text"], "only listed in Probo.")
}
