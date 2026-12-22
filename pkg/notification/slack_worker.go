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
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.gearno.de/kit/worker"
	"go.probo.inc/probo/packages/emails"
	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/server/web/employeeportal"
)

type (
	SlackSender interface {
		SendDirectMessage(
			ctx context.Context,
			organizationID gid.GID,
			slackUserID string,
			text string,
			blocks []any,
		) error
	}

	notificationSlackTaskKind string

	notificationSlackTask struct {
		kind               notificationSlackTaskKind
		notifications      coredata.Notifications
		organizationID     gid.GID
		recipientProfileID gid.GID
	}

	notificationSlackHandler struct {
		pg               *pg.Client
		baseURL          string
		sender           SlackSender
		logger           *log.Logger
		debounceDelay    time.Duration
		reminderInterval time.Duration
		weeklyWeekday    time.Weekday
		weeklyHour       int
		mu               sync.Mutex
		deferredGroups   map[notificationEmailGroupKey]time.Time
	}

	slackNotificationItem struct {
		title   string
		url     string
		dueDate string
	}

	slackOutboundMessage struct {
		slackUserID string
		text        string
		blocks      []any
	}
)

const (
	notificationSlackTaskReminder notificationSlackTaskKind = "REMINDER"
	notificationSlackTaskWeekly   notificationSlackTaskKind = "WEEKLY"
)

var (
	errNotificationSlackDeferred   = errors.New("notification slack deferred")
	errNotificationSlackIneligible = errors.New("notification slack recipient ineligible")
)

func NewSlackWorker(
	pgClient *pg.Client,
	baseURL string,
	sender SlackSender,
	logger *log.Logger,
	cfg WorkerConfig,
	opts ...worker.Option,
) *worker.Worker[notificationSlackTask] {
	h := &notificationSlackHandler{
		pg:               pgClient,
		baseURL:          baseURL,
		sender:           sender,
		logger:           logger,
		debounceDelay:    cfg.DebounceDelay,
		reminderInterval: cfg.ReminderInterval,
		weeklyWeekday:    cfg.WeeklyWeekday,
		weeklyHour:       cfg.WeeklyHour,
		deferredGroups:   map[notificationEmailGroupKey]time.Time{},
	}

	return worker.New(
		"notification-slack-worker",
		h,
		logger,
		opts...,
	)
}

func (h *notificationSlackHandler) Claim(ctx context.Context) (notificationSlackTask, error) {
	attempted := map[notificationEmailGroupKey]struct{}{}

	for {
		now := time.Now()
		debounceBefore := now.Add(-h.debounceDelay)

		notifications, key, err := h.claimReminder(ctx, now, debounceBefore)
		if errors.Is(err, errNotificationSlackDeferred) {
			if _, seen := attempted[key]; seen {
				return notificationSlackTask{}, fmt.Errorf("cannot defer notification slack group: %w", err)
			}

			attempted[key] = struct{}{}

			continue
		}

		if err != nil {
			h.logger.ErrorCtx(ctx, "cannot send notification slack message", log.Error(err))

			return notificationSlackTask{}, fmt.Errorf("cannot claim notification slack message: %w", err)
		}

		if len(notifications) == 0 {
			if !h.weeklySendDue(now) {
				return notificationSlackTask{}, worker.ErrNoTask
			}

			return h.claimWeekly(ctx, now)
		}

		return notificationSlackTask{
			kind:          notificationSlackTaskReminder,
			notifications: notifications,
		}, nil
	}
}

func (h *notificationSlackHandler) Process(context.Context, notificationSlackTask) error {
	return nil
}

func (h *notificationSlackHandler) claimReminder(
	ctx context.Context,
	now time.Time,
	debounceBefore time.Time,
) (coredata.Notifications, notificationEmailGroupKey, error) {
	skip := h.notificationSlackSkip(now)

	var (
		notifications   coredata.Notifications
		group           coredata.NotificationEmailGroup
		previousByID    map[gid.GID]*time.Time
		outboundMessage *slackOutboundMessage
	)

	err := h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			var (
				each      coredata.NotificationEmailGroup
				reminders coredata.NotificationEmailGroup
			)

			eachErr := each.LoadNextSlackEachDue(ctx, tx, now, skip)
			if eachErr != nil && !errors.Is(eachErr, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load next each slack notification: %w", eachErr)
			}

			remindersErr := reminders.LoadNextSlackRemindersDue(
				ctx,
				tx,
				now,
				debounceBefore,
				h.reminderInterval,
				skip,
			)
			if remindersErr != nil && !errors.Is(remindersErr, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load next reminder slack notification: %w", remindersErr)
			}

			useEach := eachErr == nil && (remindersErr != nil || !reminders.CreatedAt.Before(each.CreatedAt))
			switch {
			case useEach:
				group = each

				states, err := coredata.LoadPendingSlackStatesForUpdate(ctx, tx, each)
				if err != nil {
					return fmt.Errorf("cannot lock pending each slack notifications: %w", err)
				}

				previousByID = make(map[gid.GID]*time.Time, len(states))
				for _, state := range states {
					previousByID[state.ID] = state.LastSlackedAt
				}

				if err := notifications.UpdateDueSlackEach(ctx, tx, each, now); err != nil {
					return fmt.Errorf("cannot claim each slack notification: %w", err)
				}
			case remindersErr == nil:
				group = reminders

				states, err := coredata.LoadPendingSlackStatesForUpdate(ctx, tx, reminders)
				if err != nil {
					return fmt.Errorf("cannot lock pending reminder slack notifications: %w", err)
				}

				previousByID = make(map[gid.GID]*time.Time, len(states))
				for _, state := range states {
					previousByID[state.ID] = state.LastSlackedAt
				}

				if err := notifications.UpdateDueSlackReminders(ctx, tx, reminders, now, debounceBefore, h.reminderInterval); err != nil {
					return fmt.Errorf("cannot claim reminder slack notification: %w", err)
				}

				if len(notifications) == 0 {
					return nil
				}

				var open coredata.Notifications

				if err := open.UpdateOpenSlackReminders(ctx, tx, reminders, now); err != nil {
					return fmt.Errorf("cannot claim open reminder slack notifications: %w", err)
				}

				notifications = append(notifications, open...)
			default:
				return nil
			}

			if len(notifications) == 0 {
				return nil
			}

			msg, err := h.prepareReminder(ctx, tx, notifications)
			if err != nil {
				if ctx.Err() != nil || errors.Is(err, errNotificationSlackIneligible) {
					return err
				}

				return fmt.Errorf("%w: %w", errNotificationSlackDeferred, err)
			}

			outboundMessage = msg

			return nil
		},
	)
	if errors.Is(err, errNotificationSlackIneligible) {
		return nil, notificationEmailGroupKey{}, nil
	}

	if err == nil && outboundMessage != nil && h.sender != nil {
		if sendErr := h.sender.SendDirectMessage(
			ctx,
			group.OrganizationID,
			outboundMessage.slackUserID,
			outboundMessage.text,
			outboundMessage.blocks,
		); sendErr != nil {
			h.revertClaimedReminders(ctx, notifications, previousByID, now)

			if ctx.Err() != nil {
				return nil, notificationEmailGroupKey{}, sendErr
			}

			err = fmt.Errorf("%w: cannot send slack notification dm: %w", errNotificationSlackDeferred, sendErr)
		}
	}

	if errors.Is(err, errNotificationSlackDeferred) {
		key := notificationEmailGroupKey{
			organizationID:     group.OrganizationID,
			recipientProfileID: group.RecipientProfileID,
			notificationType:   group.Type,
		}

		h.deferNotificationSlackGroup(key, time.Now())

		h.logger.ErrorCtx(
			ctx,
			"cannot send notification slack message",
			log.Error(err),
			log.String("organization_id", group.OrganizationID.String()),
			log.String("recipient_profile_id", group.RecipientProfileID.String()),
			log.String("notification_type", group.Type.String()),
		)

		return nil, key, err
	}

	if err != nil {
		return nil, notificationEmailGroupKey{}, err
	}

	return notifications, notificationEmailGroupKey{}, nil
}

func (h *notificationSlackHandler) revertClaimedReminders(
	ctx context.Context,
	notifications coredata.Notifications,
	previousByID map[gid.GID]*time.Time,
	claimedAt time.Time,
) {
	if len(notifications) == 0 {
		return
	}

	ids := make([]gid.GID, len(notifications))
	previousLastSlackedAt := make([]*time.Time, len(notifications))

	for i, item := range notifications {
		ids[i] = item.ID
		previousLastSlackedAt[i] = previousByID[item.ID]
	}

	backoffs := []time.Duration{0, 200 * time.Millisecond, 500 * time.Millisecond}

	var lastErr error

	for attempt, delay := range backoffs {
		if delay > 0 {
			time.Sleep(delay)
		}

		revertCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)

		err := h.pg.WithTx(
			revertCtx,
			func(ctx context.Context, tx pg.Tx) error {
				return coredata.RevertSlackClaims(ctx, tx, ids, previousLastSlackedAt, claimedAt, time.Now())
			},
		)

		cancel()

		if err == nil {
			return
		}

		lastErr = err

		h.logger.WarnCtx(
			ctx,
			"cannot revert slack notification claims, retrying",
			log.Error(err),
			log.Int("attempt", attempt+1),
		)
	}

	h.logger.ErrorCtx(
		context.WithoutCancel(ctx),
		"cannot revert slack notification claims after retries",
		log.Error(lastErr),
	)
}

func (h *notificationSlackHandler) notificationSlackSkip(now time.Time) coredata.NotificationEmailSkip {
	h.mu.Lock()
	defer h.mu.Unlock()

	skip := coredata.NotificationEmailSkip{
		OrganizationIDs:     []string{},
		RecipientProfileIDs: []string{},
		Types:               []string{},
	}

	for key, until := range h.deferredGroups {
		if !until.After(now) {
			delete(h.deferredGroups, key)

			continue
		}

		skip.OrganizationIDs = append(skip.OrganizationIDs, key.organizationID.String())
		skip.RecipientProfileIDs = append(skip.RecipientProfileIDs, key.recipientProfileID.String())
		skip.Types = append(skip.Types, key.notificationType.String())
	}

	return skip
}

func (h *notificationSlackHandler) deferNotificationSlackGroup(key notificationEmailGroupKey, now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.deferredGroups[key] = now.Add(notificationEmailGroupBackoff)
}

func (h *notificationSlackHandler) claimWeekly(ctx context.Context, now time.Time) (notificationSlackTask, error) {
	weekStart := weekStartUTC(now)

	for {
		var recipient coredata.WeeklyNotificationRecipient

		err := h.pg.WithTx(
			ctx,
			func(ctx context.Context, tx pg.Tx) error {
				var claimErr error

				recipient, claimErr = coredata.ClaimNextWeeklySlackNotificationRecipient(ctx, tx, weekStart, now)

				return claimErr
			},
		)
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return notificationSlackTask{}, worker.ErrNoTask
		}

		if err != nil {
			return notificationSlackTask{}, fmt.Errorf("cannot claim weekly slack notification: %w", err)
		}

		var outboundMessage *slackOutboundMessage

		err = h.pg.WithConn(
			ctx,
			func(ctx context.Context, conn pg.Querier) error {
				var prepareErr error

				outboundMessage, prepareErr = h.prepareWeekly(ctx, conn, recipient.OrganizationID, recipient.RecipientProfileID)

				return prepareErr
			},
		)
		if err == nil && outboundMessage != nil && h.sender != nil {
			if sendErr := h.sender.SendDirectMessage(
				ctx,
				recipient.OrganizationID,
				outboundMessage.slackUserID,
				outboundMessage.text,
				outboundMessage.blocks,
			); sendErr != nil {
				err = fmt.Errorf("cannot send weekly slack notification dm: %w", sendErr)
			}
		}

		if err != nil {
			h.logger.ErrorCtx(ctx, "cannot send weekly slack notification", log.Error(err))

			if ctx.Err() != nil {
				return notificationSlackTask{}, err
			}

			continue
		}

		return notificationSlackTask{
			kind:               notificationSlackTaskWeekly,
			organizationID:     recipient.OrganizationID,
			recipientProfileID: recipient.RecipientProfileID,
		}, nil
	}
}

func (h *notificationSlackHandler) weeklySendDue(now time.Time) bool {
	utc := now.UTC()

	return utc.Weekday() == h.weeklyWeekday && utc.Hour() >= h.weeklyHour
}

func (h *notificationSlackHandler) prepareReminder(
	ctx context.Context,
	conn pg.Querier,
	notifications coredata.Notifications,
) (*slackOutboundMessage, error) {
	if len(notifications) == 0 || h.sender == nil {
		return nil, nil
	}

	first := notifications[0]
	scope := coredata.NewScopeFromObjectID(first.OrganizationID)

	profile := &coredata.MembershipProfile{}
	if err := profile.LoadByID(ctx, conn, scope, first.RecipientProfileID); err != nil {
		return nil, fmt.Errorf("cannot load slack notification recipient: %w", err)
	}

	slackUserID, ok, err := loadSlackUserID(ctx, conn, scope, first.OrganizationID, profile.IdentityID)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, errNotificationSlackIneligible
	}

	organization := &coredata.Organization{}
	if err := organization.LoadByID(ctx, conn, scope, first.OrganizationID); err != nil {
		return nil, fmt.Errorf("cannot load slack notification organization: %w", err)
	}

	seen := make(map[gid.GID]struct{}, len(notifications))

	subjectIDs := make([]gid.GID, 0, len(notifications))
	for _, item := range notifications {
		if _, dup := seen[item.SubjectID]; dup {
			continue
		}

		seen[item.SubjectID] = struct{}{}
		subjectIDs = append(subjectIDs, item.SubjectID)
	}

	var (
		title string
		items []slackNotificationItem
	)

	switch first.Type {
	case coredata.NotificationTypeDocumentSignatureRequested:
		title = "Documents awaiting your signature"
		items, err = h.loadDocumentItems(ctx, conn, scope, first.OrganizationID, subjectIDs, notificationKindSigning)
	case coredata.NotificationTypeDocumentApprovalRequested:
		title = "Documents awaiting your approval"
		items, err = h.loadDocumentItems(ctx, conn, scope, first.OrganizationID, subjectIDs, notificationKindApproval)
	case coredata.NotificationTypeTaskAssigned:
		title = "Tasks assigned to you"
		items, err = h.loadTaskItems(ctx, conn, scope, first.OrganizationID, subjectIDs)
	case coredata.NotificationTypeTaskMentioned:
		title = "You were mentioned in tasks"
		items, err = h.loadTaskItems(ctx, conn, scope, first.OrganizationID, subjectIDs)
	case coredata.NotificationTypeTaskDue:
		dueSoon, overdue, err := h.loadTaskDueItems(ctx, conn, scope, first.OrganizationID, subjectIDs, time.Now())
		if err != nil {
			return nil, err
		}

		if len(dueSoon) == 0 && len(overdue) == 0 {
			return nil, nil
		}

		settingsURL, err := h.settingsURL(first.OrganizationID)
		if err != nil {
			return nil, err
		}

		text, blocks := formatSlackTaskDueMessage(organization.Name, dueSoon, overdue, settingsURL)

		return &slackOutboundMessage{
			slackUserID: slackUserID,
			text:        text,
			blocks:      blocks,
		}, nil
	default:
		return nil, fmt.Errorf("unknown notification slack type %q", first.Type)
	}

	if err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, nil
	}

	settingsURL, err := h.settingsURL(first.OrganizationID)
	if err != nil {
		return nil, err
	}

	text, blocks := formatSlackNotificationMessage(organization.Name, title, items, settingsURL)

	return &slackOutboundMessage{
		slackUserID: slackUserID,
		text:        text,
		blocks:      blocks,
	}, nil
}

func (h *notificationSlackHandler) prepareWeekly(
	ctx context.Context,
	conn pg.Querier,
	organizationID gid.GID,
	recipientProfileID gid.GID,
) (*slackOutboundMessage, error) {
	if h.sender == nil {
		return nil, nil
	}

	scope := coredata.NewScopeFromObjectID(organizationID)

	profile := &coredata.MembershipProfile{}
	if err := profile.LoadByID(ctx, conn, scope, recipientProfileID); err != nil {
		return nil, fmt.Errorf("cannot load weekly slack notification recipient: %w", err)
	}

	now := time.Now()
	if !profileCanReceiveNotification(profile, now) {
		return nil, nil
	}

	slackUserID, ok, err := loadSlackUserID(ctx, conn, scope, organizationID, profile.IdentityID)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, nil
	}

	var preferences coredata.NotificationPreferences
	if err := preferences.LoadByProfileID(ctx, conn, scope, profile.ID); err != nil {
		return nil, fmt.Errorf("cannot load weekly slack notification preferences: %w", err)
	}

	byType := make(map[coredata.NotificationType]coredata.NotificationDelivery, len(preferences))
	for _, preference := range preferences {
		byType[preference.Type] = preference.SlackDelivery
	}

	weeklyTypes := map[coredata.NotificationType]struct{}{}

	for _, notificationType := range coredata.NotificationTypes() {
		delivery, exists := byType[notificationType]
		if !exists {
			delivery = coredata.DefaultNotificationSlackDelivery(notificationType)
		}

		if delivery == coredata.NotificationDeliveryWeekly {
			weeklyTypes[notificationType] = struct{}{}
		}
	}

	if len(weeklyTypes) == 0 {
		return nil, nil
	}

	organization := &coredata.Organization{}
	if err := organization.LoadByID(ctx, conn, scope, organizationID); err != nil {
		return nil, fmt.Errorf("cannot load weekly slack notification organization: %w", err)
	}

	var (
		signatures []slackNotificationItem
		approvals  []slackNotificationItem
		tasks      []slackNotificationItem
		dueTasks   []slackNotificationItem
	)

	if _, ok := weeklyTypes[coredata.NotificationTypeDocumentSignatureRequested]; ok {
		ids, err := h.pendingNotificationSubjects(ctx, conn, scope, profile, coredata.NotificationTypeDocumentSignatureRequested)
		if err != nil {
			return nil, err
		}

		signatures, err = h.loadDocumentItems(ctx, conn, scope, organizationID, ids, notificationKindSigning)
		if err != nil {
			return nil, err
		}
	}

	if _, ok := weeklyTypes[coredata.NotificationTypeDocumentApprovalRequested]; ok {
		ids, err := h.pendingNotificationSubjects(ctx, conn, scope, profile, coredata.NotificationTypeDocumentApprovalRequested)
		if err != nil {
			return nil, err
		}

		approvals, err = h.loadDocumentItems(ctx, conn, scope, organizationID, ids, notificationKindApproval)
		if err != nil {
			return nil, err
		}
	}

	var taskIDs []gid.GID

	seenTasks := map[gid.GID]struct{}{}

	for _, taskType := range []coredata.NotificationType{
		coredata.NotificationTypeTaskAssigned,
		coredata.NotificationTypeTaskMentioned,
	} {
		if _, ok := weeklyTypes[taskType]; !ok {
			continue
		}

		ids, err := h.pendingNotificationSubjects(ctx, conn, scope, profile, taskType)
		if err != nil {
			return nil, err
		}

		for _, id := range ids {
			if _, dup := seenTasks[id]; dup {
				continue
			}

			seenTasks[id] = struct{}{}
			taskIDs = append(taskIDs, id)
		}
	}

	if len(taskIDs) > 0 {
		tasks, err = h.loadTaskItems(ctx, conn, scope, organizationID, taskIDs)
		if err != nil {
			return nil, err
		}
	}

	if _, ok := weeklyTypes[coredata.NotificationTypeTaskDue]; ok {
		dueTasks, err = h.loadWeeklyDueTaskItems(ctx, conn, scope, profile, now)
		if err != nil {
			return nil, err
		}
	}

	if len(signatures) == 0 && len(approvals) == 0 && len(tasks) == 0 && len(dueTasks) == 0 {
		return nil, nil
	}

	settingsURL, err := h.settingsURL(organizationID)
	if err != nil {
		return nil, err
	}

	text, blocks := formatSlackWeeklyDigest(organization.Name, signatures, approvals, tasks, dueTasks, settingsURL)

	return &slackOutboundMessage{
		slackUserID: slackUserID,
		text:        text,
		blocks:      blocks,
	}, nil
}

func (h *notificationSlackHandler) loadDocumentItems(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
	documentIDs []gid.GID,
	kind notificationKind,
) ([]slackNotificationItem, error) {
	if len(documentIDs) == 0 {
		return nil, nil
	}

	var documents coredata.Documents
	if err := documents.LoadByIDs(ctx, conn, scope, documentIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
		return nil, fmt.Errorf("cannot load documents for slack notification: %w", err)
	}

	items := make([]slackNotificationItem, 0, len(documents))
	for _, document := range documents {
		if document.ArchivedAt != nil {
			continue
		}

		path, err := documentDestinationPath(kind, organizationID, document.ID)
		if err != nil {
			return nil, err
		}

		base, err := baseurl.Parse(h.baseURL)
		if err != nil {
			return nil, fmt.Errorf("cannot parse base url: %w", err)
		}

		itemURL, err := base.WithPath(path).String()
		if err != nil {
			return nil, fmt.Errorf("cannot build document url: %w", err)
		}

		items = append(items, slackNotificationItem{
			title: document.Title,
			url:   itemURL,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].title < items[j].title
	})

	return items, nil
}

func (h *notificationSlackHandler) loadTaskItems(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
	taskIDs []gid.GID,
) ([]slackNotificationItem, error) {
	if len(taskIDs) == 0 {
		return nil, nil
	}

	var tasks coredata.Tasks
	if err := tasks.LoadByIDs(ctx, conn, scope, taskIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
		return nil, fmt.Errorf("cannot load tasks for slack notification: %w", err)
	}

	return h.buildSlackTaskItems(organizationID, tasks, false)
}

func (h *notificationSlackHandler) loadTaskDueItems(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
	taskIDs []gid.GID,
	now time.Time,
) (dueSoon []slackNotificationItem, overdue []slackNotificationItem, err error) {
	if len(taskIDs) == 0 {
		return nil, nil, nil
	}

	var tasks coredata.Tasks
	if err := tasks.LoadByIDs(ctx, conn, scope, taskIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
		return nil, nil, fmt.Errorf("cannot load due tasks for slack notification: %w", err)
	}

	items, err := h.buildSlackTaskItems(organizationID, tasks, true)
	if err != nil {
		return nil, nil, err
	}

	today := weekStartUTC(now)

	for i, task := range tasks {
		if task.Deadline != nil && task.Deadline.Before(today) {
			overdue = append(overdue, items[i])
		} else {
			dueSoon = append(dueSoon, items[i])
		}
	}

	return dueSoon, overdue, nil
}

func (h *notificationSlackHandler) loadWeeklyDueTaskItems(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	profile *coredata.MembershipProfile,
	now time.Time,
) ([]slackNotificationItem, error) {
	from, to := weeklyDueWindow(now, h.weeklyHour)

	var tasks coredata.Tasks
	if err := tasks.LoadOpenByAssigneeDueBetween(
		ctx,
		conn,
		scope,
		profile.OrganizationID,
		profile.ID,
		from,
		to,
		notificationDigestItemLimit,
	); err != nil {
		return nil, fmt.Errorf("cannot load tasks due this week for slack: %w", err)
	}

	return h.buildSlackTaskItems(profile.OrganizationID, tasks, true)
}

func (h *notificationSlackHandler) buildSlackTaskItems(
	organizationID gid.GID,
	tasks coredata.Tasks,
	includeDueDate bool,
) ([]slackNotificationItem, error) {
	items := make([]slackNotificationItem, 0, len(tasks))
	for _, task := range tasks {
		path, err := employeeportal.OrganizationPath(organizationID.String(), "tasks", task.ID.String())
		if err != nil {
			return nil, fmt.Errorf("cannot build task path: %w", err)
		}

		base, err := baseurl.Parse(h.baseURL)
		if err != nil {
			return nil, fmt.Errorf("cannot parse base url: %w", err)
		}

		itemURL, err := base.WithPath(path).String()
		if err != nil {
			return nil, fmt.Errorf("cannot build task url: %w", err)
		}

		var dueDate string
		if includeDueDate {
			dueDate = emails.FormatDueDate(task.Deadline)
		}

		items = append(items, slackNotificationItem{
			title:   task.Name,
			url:     itemURL,
			dueDate: dueDate,
		})
	}

	return items, nil
}

func (h *notificationSlackHandler) pendingNotificationSubjects(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	profile *coredata.MembershipProfile,
	notificationType coredata.NotificationType,
) ([]gid.GID, error) {
	var notifications coredata.Notifications

	cursor := page.NewCursor(
		notificationDigestItemLimit,
		nil,
		page.Head,
		page.OrderBy[coredata.NotificationOrderField]{
			Field:     coredata.NotificationOrderFieldCreatedAt,
			Direction: page.OrderDirectionDesc,
		},
	)

	filter := coredata.NewNotificationFilter(
		[]coredata.NotificationType{notificationType},
		[]coredata.NotificationStatus{coredata.NotificationStatusPending},
	)
	if err := notifications.LoadByRecipientProfileID(
		ctx,
		conn,
		scope,
		profile.OrganizationID,
		profile.ID,
		cursor,
		filter,
	); err != nil {
		return nil, fmt.Errorf("cannot load weekly slack notifications: %w", err)
	}

	ids := make([]gid.GID, 0, len(notifications))
	for _, item := range notifications {
		ids = append(ids, item.SubjectID)
	}

	return ids, nil
}

func (h *notificationSlackHandler) settingsURL(organizationID gid.GID) (string, error) {
	path, err := employeeportal.OrganizationPath(organizationID.String(), "notification-settings")
	if err != nil {
		return "", fmt.Errorf("cannot build notification settings path: %w", err)
	}

	base, err := baseurl.Parse(h.baseURL)
	if err != nil {
		return "", fmt.Errorf("cannot parse base url: %w", err)
	}

	u, err := base.WithPath(path).String()
	if err != nil {
		return "", fmt.Errorf("cannot build notification settings url: %w", err)
	}

	return u, nil
}

func loadSlackUserID(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
	identityID gid.GID,
) (string, bool, error) {
	installation := &coredata.SlackbotInstallation{}
	if err := installation.LoadByOrganizationID(ctx, conn, scope, organizationID); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return "", false, nil
		}

		return "", false, fmt.Errorf("cannot load slackbot installation: %w", err)
	}

	if installation.Status != coredata.SlackbotInstallationStatusActive {
		return "", false, nil
	}

	binding := &coredata.ProbotIdentityBinding{}
	if err := binding.LoadByIdentityAndExternalTenant(ctx, conn, identityID, "slack", installation.TeamID); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return "", false, nil
		}

		return "", false, fmt.Errorf("cannot load probot identity binding: %w", err)
	}

	return binding.ExternalUserID, true, nil
}

const (
	slackHeaderLimit  = 150
	slackSectionLimit = 3000
	slackBlockLimit   = 50
)

func formatSlackNotificationMessage(
	organizationName string,
	title string,
	items []slackNotificationItem,
	settingsURL string,
) (string, []any) {
	var b strings.Builder

	fmt.Fprintf(&b, "*%s* — %s\n", escapeSlackMrkdwn(organizationName), escapeSlackMrkdwn(title))

	for _, item := range items {
		b.WriteString(formatSlackItemPlain(item))
	}

	fmt.Fprintf(&b, "\n⚙️ <%s|Manage notification settings>", settingsURL)

	blocks := []any{
		slackHeaderBlock(title),
		slackContextBlock("*" + escapeSlackMrkdwn(organizationName) + "*"),
		slackDividerBlock(),
	}

	var omitted int

	blocks, omitted = appendSlackItemBlocks(blocks, "", items, slackBlockLimit-3)
	if omitted > 0 {
		blocks = append(blocks, slackTruncationBlock(omitted))
	}

	blocks = append(
		blocks,
		slackDividerBlock(),
		slackContextBlock(fmt.Sprintf("⚙️ <%s|Manage notification settings>", settingsURL)),
	)

	return b.String(), blocks
}

func formatSlackTaskDueMessage(
	organizationName string,
	dueSoon []slackNotificationItem,
	overdue []slackNotificationItem,
	settingsURL string,
) (string, []any) {
	if len(overdue) == 0 {
		return formatSlackNotificationMessage(organizationName, "Tasks due soon", dueSoon, settingsURL)
	}

	if len(dueSoon) == 0 {
		return formatSlackNotificationMessage(organizationName, "Overdue tasks", overdue, settingsURL)
	}

	return formatSlackSectionedMessage(
		organizationName,
		"Tasks due",
		[]slackNotificationSection{
			{title: "Due soon", items: dueSoon},
			{title: "Overdue", items: overdue},
		},
		settingsURL,
	)
}

type slackNotificationSection struct {
	title string
	items []slackNotificationItem
}

func formatSlackWeeklyDigest(
	organizationName string,
	signatures []slackNotificationItem,
	approvals []slackNotificationItem,
	tasks []slackNotificationItem,
	dueTasks []slackNotificationItem,
	settingsURL string,
) (string, []any) {
	return formatSlackSectionedMessage(
		organizationName,
		"Weekly summary",
		[]slackNotificationSection{
			{title: "Documents to sign", items: signatures},
			{title: "Documents to approve", items: approvals},
			{title: "Tasks", items: tasks},
			{title: "Tasks due this week", items: dueTasks},
		},
		settingsURL,
	)
}

func formatSlackSectionedMessage(
	organizationName string,
	header string,
	sections []slackNotificationSection,
	settingsURL string,
) (string, []any) {
	var b strings.Builder

	fmt.Fprintf(&b, "*%s* — %s\n", escapeSlackMrkdwn(organizationName), escapeSlackMrkdwn(header))

	blocks := []any{
		slackHeaderBlock(header),
		slackContextBlock("*" + escapeSlackMrkdwn(organizationName) + "*"),
	}

	// Reserve 2 blocks at the end for the footer divider + settings link, and
	// 1 block for a truncation notice if needed.
	maxBodyBlocks := slackBlockLimit - 2
	omitted := 0

	for _, section := range sections {
		if len(section.items) == 0 {
			continue
		}

		fmt.Fprintf(&b, "\n*%s*\n", section.title)

		for _, item := range section.items {
			b.WriteString(formatSlackItemPlain(item))
		}

		if len(blocks)+2 <= maxBodyBlocks {
			blocks = append(blocks, slackDividerBlock())

			var sectionOmitted int

			blocks, sectionOmitted = appendSlackItemBlocks(blocks, "*"+section.title+"*", section.items, maxBodyBlocks)
			omitted += sectionOmitted
		} else {
			omitted += len(section.items)
		}
	}

	if omitted > 0 {
		if len(blocks) >= maxBodyBlocks {
			blocks = blocks[:maxBodyBlocks-1]
		}

		blocks = append(blocks, slackTruncationBlock(omitted))
	}

	fmt.Fprintf(&b, "\n⚙️ <%s|Manage notification settings>", settingsURL)

	blocks = append(
		blocks,
		slackDividerBlock(),
		slackContextBlock(fmt.Sprintf("⚙️ <%s|Manage notification settings>", settingsURL)),
	)

	return b.String(), blocks
}

func slackHeaderBlock(text string) map[string]any {
	runes := []rune(text)
	if len(runes) > slackHeaderLimit {
		text = string(runes[:slackHeaderLimit-1]) + "…"
	}

	return map[string]any{
		"type": "header",
		"text": map[string]any{
			"type": "plain_text",
			"text": text,
		},
	}
}

func slackDividerBlock() map[string]any {
	return map[string]any{"type": "divider"}
}

func slackSectionBlock(mrkdwn string) map[string]any {
	return map[string]any{
		"type": "section",
		"text": map[string]any{
			"type": "mrkdwn",
			"text": mrkdwn,
		},
	}
}

func slackContextBlock(mrkdwn string) map[string]any {
	return map[string]any{
		"type": "context",
		"elements": []any{
			map[string]any{
				"type": "mrkdwn",
				"text": mrkdwn,
			},
		},
	}
}

func slackTruncationBlock(hiddenCount int) map[string]any {
	noun := "items are"
	if hiddenCount == 1 {
		noun = "item is"
	}

	return slackContextBlock(fmt.Sprintf("%d more %s only listed in Probo.", hiddenCount, noun))
}

func formatSlackItemPlain(item slackNotificationItem) string {
	if item.dueDate != "" {
		return fmt.Sprintf("• <%s|%s> (due %s)\n", item.url, escapeSlackMrkdwn(item.title), item.dueDate)
	}

	return fmt.Sprintf("• <%s|%s>\n", item.url, escapeSlackMrkdwn(item.title))
}

func formatSlackItemLine(item slackNotificationItem, maxLen int) string {
	prefix := "• <" + item.url + "|"

	suffix := ">\n"
	if item.dueDate != "" {
		suffix = "> (due " + item.dueDate + ")\n"
	}

	escapedTitle := escapeSlackMrkdwn(item.title)
	if len(prefix)+len(escapedTitle)+len(suffix) <= maxLen {
		return prefix + escapedTitle + suffix
	}

	// Truncate the raw title by rune until the escaped line fits within maxLen.
	budget := maxLen - len(prefix) - len(suffix)
	if budget <= len("…") {
		return "• " + item.url + "\n"
	}

	runes := []rune(item.title)

	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2

		candidate := escapeSlackMrkdwn(string(runes[:mid])) + "…"
		if len(candidate) <= budget {
			lo = mid
		} else {
			hi = mid - 1
		}
	}

	return prefix + escapeSlackMrkdwn(string(runes[:lo])) + "…" + suffix
}

func appendSlackItemBlocks(
	blocks []any,
	sectionTitle string,
	items []slackNotificationItem,
	maxBlocks int,
) ([]any, int) {
	var chunk strings.Builder
	if sectionTitle != "" {
		chunk.WriteString(sectionTitle)
		chunk.WriteString("\n")
	}

	emitted := 0
	chunkItems := 0

	for _, item := range items {
		line := formatSlackItemLine(item, slackSectionLimit)
		if chunk.Len()+len(line) > slackSectionLimit && chunk.Len() > 0 {
			if len(blocks) >= maxBlocks {
				return blocks, len(items) - emitted
			}

			blocks = append(blocks, slackSectionBlock(strings.TrimRight(chunk.String(), "\n")))
			emitted += chunkItems
			chunkItems = 0

			chunk.Reset()
		}

		chunk.WriteString(line)

		chunkItems++
	}

	if chunk.Len() > 0 {
		if len(blocks) >= maxBlocks {
			return blocks, len(items) - emitted
		}

		blocks = append(blocks, slackSectionBlock(strings.TrimRight(chunk.String(), "\n")))
		emitted += chunkItems
	}

	return blocks, len(items) - emitted
}

func escapeSlackMrkdwn(s string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

	return replacer.Replace(s)
}
