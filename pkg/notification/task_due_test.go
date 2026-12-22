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

package notification_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/notification"
)

func TestTaskDuePostponed(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 22, 14, 0, 0, 0, time.UTC)
	at := func(d time.Duration) *time.Time {
		deadline := now.Add(d)
		return &deadline
	}

	for _, tt := range []struct {
		name     string
		previous *time.Time
		current  *time.Time
		want     bool
	}{
		{name: "had no due date", previous: nil, current: at(72 * time.Hour), want: false},
		{name: "due date removed", previous: at(10 * time.Hour), current: nil, want: true},
		{name: "unchanged", previous: at(72 * time.Hour), current: at(72 * time.Hour), want: false},
		{name: "postponed to exactly two days", previous: at(10 * time.Hour), current: at(48 * time.Hour), want: false},
		{name: "postponed to more than two days", previous: at(10 * time.Hour), current: at(48*time.Hour + time.Second), want: true},
		{name: "moved earlier", previous: at(96 * time.Hour), current: at(72 * time.Hour), want: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, notification.TaskDuePostponed(tt.previous, tt.current, now))
		})
	}
}
