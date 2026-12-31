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

package task

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.gearno.de/kit/worker"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/notification"
)

const dueNotificationLead = 24 * time.Hour

type dueNotificationHandler struct {
	pg     *pg.Client
	logger *log.Logger
}

var _ worker.Handler[coredata.Task] = (*dueNotificationHandler)(nil)

// NewDueNotificationWorker notifies assignees 24 hours before their open tasks
// are due. It only fills the inbox. The notification email worker sends from
// there.
func NewDueNotificationWorker(
	pgClient *pg.Client,
	logger *log.Logger,
	opts ...worker.Option,
) *worker.Worker[coredata.Task] {
	return worker.New(
		"task-due-notification",
		&dueNotificationHandler{
			pg:     pgClient,
			logger: logger,
		},
		logger,
		opts...,
	)
}

func (h *dueNotificationHandler) Claim(ctx context.Context) (coredata.Task, error) {
	var task coredata.Task

	err := h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := coredata.LockTaskDueNotificationClaims(ctx, tx); err != nil {
				return fmt.Errorf("cannot lock due notification claims: %w", err)
			}

			if err := task.LoadNextUnnotifiedDueForUpdateSkipLocked(
				ctx,
				tx,
				time.Now(),
				dueNotificationLead,
			); err != nil {
				return fmt.Errorf("cannot load next due task: %w", err)
			}

			return notification.InsertTaskDue(
				ctx,
				tx,
				coredata.NewScopeFromObjectID(task.ID),
				task.OrganizationID,
				task.ID,
				task.Name,
				*task.AssignedToID,
			)
		},
	)
	if errors.Is(err, coredata.ErrResourceNotFound) {
		return coredata.Task{}, worker.ErrNoTask
	}

	if err != nil {
		return coredata.Task{}, fmt.Errorf("cannot notify due task: %w", err)
	}

	h.logger.InfoCtx(
		ctx,
		"created task due notification",
		log.String("task_id", task.ID.String()),
	)

	return task, nil
}

// The notification is committed in Claim so the row lock covers the insert.
func (h *dueNotificationHandler) Process(context.Context, coredata.Task) error {
	return nil
}
