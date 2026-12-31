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
	"context"
	"fmt"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

// A due date moved further away than this resolves the due notification. A
// shorter move keeps it pending, because the task is still about to be due.
const taskDuePostponedAfter = 48 * time.Hour

func Resolve(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	organizationID gid.GID,
	recipientProfileID gid.GID,
	notificationType coredata.NotificationType,
	subjectID gid.GID,
) error {
	if err := (&coredata.Notifications{}).ResolvePendingBySubject(
		ctx,
		tx,
		scope,
		organizationID,
		recipientProfileID,
		notificationType,
		subjectID,
		time.Now(),
	); err != nil {
		return fmt.Errorf("cannot resolve notification: %w", err)
	}

	return nil
}

// ResolveLinkedTaskNotifications marks every pending assignment and due
// notification for the task resolved. Mention notifications stay pending.
func ResolveLinkedTaskNotifications(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	organizationID gid.GID,
	taskID gid.GID,
) error {
	return resolveTaskNotificationTypes(
		ctx,
		tx,
		scope,
		organizationID,
		taskID,
		[]coredata.NotificationType{
			coredata.NotificationTypeTaskAssigned,
			coredata.NotificationTypeTaskDue,
		},
	)
}

// ResolveDeletedTaskNotifications marks every pending assignment, mention,
// and due notification for a deleted task resolved.
func ResolveDeletedTaskNotifications(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	organizationID gid.GID,
	taskID gid.GID,
) error {
	return resolveTaskNotificationTypes(
		ctx,
		tx,
		scope,
		organizationID,
		taskID,
		[]coredata.NotificationType{
			coredata.NotificationTypeTaskAssigned,
			coredata.NotificationTypeTaskMentioned,
			coredata.NotificationTypeTaskDue,
		},
	)
}

// ResolveChangedTaskDueNotifications resolves the due notifications that a
// task update made obsolete: the due date was removed, it was postponed to more
// than two days after now, or the task left its assignee.
func ResolveChangedTaskDueNotifications(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	previous *coredata.Task,
	current *coredata.Task,
	now time.Time,
) error {
	if previous.Deadline == nil || previous.AssignedToID == nil {
		return nil
	}

	if TaskDuePostponed(previous.Deadline, current.Deadline, now) {
		return resolveTaskNotificationTypes(
			ctx,
			tx,
			scope,
			current.OrganizationID,
			current.ID,
			[]coredata.NotificationType{coredata.NotificationTypeTaskDue},
		)
	}

	if current.AssignedToID != nil && *current.AssignedToID == *previous.AssignedToID {
		return nil
	}

	return Resolve(
		ctx,
		tx,
		scope,
		current.OrganizationID,
		*previous.AssignedToID,
		coredata.NotificationTypeTaskDue,
		current.ID,
	)
}

// TaskDuePostponed reports whether the due date was removed or moved later, to
// more than two days after now.
func TaskDuePostponed(previous *time.Time, current *time.Time, now time.Time) bool {
	if previous == nil {
		return false
	}

	if current == nil {
		return true
	}

	return current.After(*previous) && current.After(now.Add(taskDuePostponedAfter))
}

func resolveTaskNotificationTypes(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	organizationID gid.GID,
	taskID gid.GID,
	types []coredata.NotificationType,
) error {
	if err := (&coredata.Notifications{}).ResolvePendingBySubjectTypes(
		ctx,
		tx,
		scope,
		organizationID,
		taskID,
		types,
		time.Now(),
	); err != nil {
		return fmt.Errorf("cannot resolve task notifications: %w", err)
	}

	return nil
}
