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

// ResolveLinkedTaskNotifications marks every pending assignment notification
// for the task resolved. Mention and comment notifications stay pending.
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
		},
	)
}

// ResolveDeletedTaskNotifications marks every pending assignment and mention
// notification for a deleted task resolved.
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
			coredata.NotificationTypeTaskCommented,
		},
	)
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
