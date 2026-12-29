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

package linear

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/mail"
	"go.probo.inc/probo/pkg/notification"
	"go.probo.inc/probo/pkg/task/sync/internal"
	linear "go.probo.inc/probo/pkg/task/sync/linear/client"
	"go.probo.inc/probo/pkg/webhook"
)

func (s *Service) ApplyInboundIssue(
	ctx context.Context,
	envelope *linear.WebhookEnvelope,
) error {
	if envelope.Type != "Issue" {
		return nil
	}

	if envelope.Action == "remove" {
		return s.unlinkRemovedIssue(ctx, envelope)
	}

	if envelope.Action != "update" && envelope.Action != "create" {
		return nil
	}

	data, err := envelope.IssueData()
	if err != nil {
		return err
	}

	if data.ID == "" {
		return nil
	}

	update, creates, err := s.previewInboundIssue(ctx, envelope, data)
	if err != nil {
		return err
	}

	var (
		unusedUpdate  *linearImport
		unusedCreates []preparedImportedIssue
	)

	err = s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			links := coredata.TaskExternalLinks{}
			if err := links.LoadByExternalID(
				ctx,
				tx,
				coredata.NewNoScope(),
				coredata.ConnectorProviderLinearSync,
				data.ID,
			); err != nil {
				return fmt.Errorf("cannot load task external links: %w", err)
			}

			link, ok := PickLinkForLinearOrganization(links, envelope.OrganizationID)
			if !ok {
				unusedUpdate = update

				if envelope.Action != "create" {
					return nil
				}

				return s.importCreatedLinearIssue(ctx, tx, envelope, data, creates)
			}

			unusedCreates = creates

			if isAppActor(link.Metadata, envelope.Actor.ID) {
				unusedUpdate = update

				return nil
			}

			scope := coredata.NewScope(link.OrganizationID.TenantID(), gid.Nil)
			if err := link.LoadByTaskIDForUpdate(ctx, tx, scope, link.TaskID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					unusedUpdate = update

					return nil
				}

				return fmt.Errorf("cannot lock task external link: %w", err)
			}

			if link.ExternalID != data.ID {
				unusedUpdate = update

				return nil
			}

			if isAppActor(link.Metadata, envelope.Actor.ID) {
				unusedUpdate = update

				return nil
			}

			remoteUpdatedAt := linearDateTime(data.UpdatedAt)
			if inboundEventIsStale(remoteUpdatedAt, link.RemoteUpdatedAt) {
				unusedUpdate = update

				return nil
			}

			task := &coredata.Task{}
			if err := task.LoadByIDForUpdate(ctx, tx, scope, link.TaskID); err != nil {
				return fmt.Errorf("cannot load task %q: %w", link.TaskID, err)
			}

			var metas map[string]importedFileMeta

			if data.Has("description") && update != nil {
				data.Description = update.markdown
				metas = update.metas

				if next, changed, err := mergedLinearAttachments(
					link.Metadata,
					mergeAttachmentMaps(attachmentsFromMetadata(link.Metadata), update.files),
				); err != nil {
					return err
				} else if changed {
					link.Metadata = next
				}
			}

			mapped, err := mapInboundIssue(task, data, attachmentsFromMetadata(link.Metadata))
			if err != nil {
				return err
			}

			if len(metas) > 0 {
				content, markdown, err := applyImportedFiles(mapped.Content, metas)
				if err != nil {
					return fmt.Errorf("cannot apply imported Linear files: %w", err)
				}

				mapped.Content = content
				mapped.Markdown = markdown
			}

			mentionsStructureChanged := update != nil && update.mentionsApplied && task.Content != update.mentionContent

			if update != nil && update.mentionsApplied {
				mapped.Content = update.mentionContent
				mapped.Markdown = update.mentionCanonical
			}

			oldTask := *task

			if _, err := applyInboundAssignee(
				ctx,
				tx,
				scope,
				link.OrganizationID,
				task,
				data,
			); err != nil {
				return fmt.Errorf("cannot apply Linear assignee: %w", err)
			}

			hash := ContentHash(
				mapped.Name,
				mapped.Markdown,
				mapped.State,
				mapped.Priority,
				mapped.Deadline,
				task.AssignedToID,
			)
			if inboundContentUnchanged(hash, link.ContentHash, mentionsStructureChanged) {
				return touchInboundLink(
					ctx,
					tx,
					scope,
					link,
					data,
					remoteUpdatedAt,
					hash,
					mapped.State,
					mapped.Priority,
				)
			}

			oldState := task.State
			oldPriority := task.Priority
			now := time.Now()

			task.Name = mapped.Name
			task.Content = mapped.Content
			task.State = mapped.State
			task.Priority = mapped.Priority
			task.Deadline = mapped.Deadline
			task.UpdatedAt = now

			if task.State != oldState || task.Priority != oldPriority {
				if err := task.NextRankForStatePriority(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot get next rank: %w", err)
				}
			}

			if err := task.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot update task from Linear: %w", err)
			}

			if err := coredata.UpsertSearchResource(
				ctx,
				tx,
				task.ID,
				task.OrganizationID,
				task.Name,
				task.SearchText(),
			); err != nil {
				return fmt.Errorf("cannot sync search: %w", err)
			}

			actorID, err := inboundActivityActorID(ctx, tx, scope, link.OrganizationID, envelope.Actor)
			if err != nil {
				return fmt.Errorf("cannot resolve Linear activity actor: %w", err)
			}

			if err := s.recordInboundActivities(
				ctx,
				tx,
				scope,
				&oldTask,
				task,
				actorID,
				now,
			); err != nil {
				return err
			}

			if err := internal.NotifyMentionedProfiles(
				ctx,
				tx,
				scope,
				task.OrganizationID,
				task.ID,
				task.Name,
				oldTask.Content,
				task.Content,
				actorID,
			); err != nil {
				return fmt.Errorf("cannot notify synced mentions: %w", err)
			}

			if err := notification.ResolveChangedTaskDueNotifications(ctx, tx, scope, &oldTask, task, now); err != nil {
				return fmt.Errorf("cannot resolve changed task due notifications: %w", err)
			}

			assigneeChanged := task.AssignedToID != nil &&
				(oldTask.AssignedToID == nil || *oldTask.AssignedToID != *task.AssignedToID)
			if assigneeChanged {
				if err := notification.InsertTaskAssignment(
					ctx,
					tx,
					scope,
					task.OrganizationID,
					task.ID,
					task.Name,
					*task.AssignedToID,
					actorID,
				); err != nil {
					return err
				}
			}

			if task.State.IsClosed() {
				if err := notification.ResolveLinkedTaskNotifications(
					ctx,
					tx,
					scope,
					task.OrganizationID,
					task.ID,
				); err != nil {
					return fmt.Errorf("cannot resolve closed task notifications: %w", err)
				}
			}

			internalControlIDs, err := (coredata.InternalControlTask{}).LoadInternalControlIDsByTaskID(ctx, tx, scope, task.ID)
			if err != nil {
				return fmt.Errorf("cannot load task internal controls: %w", err)
			}

			actorIdentityID, err := linearActorIdentityID(ctx, tx, scope, link.OrganizationID, envelope.Actor.Email)
			if err != nil {
				return fmt.Errorf("cannot match Linear actor: %w", err)
			}

			if err := webhook.InsertTaskUpdated(
				ctx,
				tx,
				coredata.NewScope(link.OrganizationID.TenantID(), actorIdentityID),
				&oldTask,
				task,
				internalControlIDs,
				internalControlIDs,
			); err != nil {
				return fmt.Errorf("cannot emit task updated webhook: %w", err)
			}

			return touchInboundLink(
				ctx,
				tx,
				scope,
				link,
				data,
				remoteUpdatedAt,
				hash,
				mapped.State,
				mapped.Priority,
			)
		},
	)
	if err != nil {
		txErr := err

		cleanupUpdateErr := s.discardInboundImport(ctx, update)
		cleanupCreatesErr := s.discardPreparedIssues(ctx, creates)

		return errors.Join(txErr, cleanupUpdateErr, cleanupCreatesErr)
	}

	if unusedUpdate == nil {
		s.retainInboundImport(update)
	}

	if err := s.discardInboundImport(ctx, unusedUpdate); err != nil {
		return err
	}

	if unusedCreates == nil {
		s.retainPreparedIssues(creates)
	}

	return s.discardPreparedIssues(ctx, unusedCreates)
}

func (s *Service) unlinkRemovedIssue(
	ctx context.Context,
	envelope *linear.WebhookEnvelope,
) error {
	data, err := envelope.IssueData()
	if err != nil {
		return err
	}

	if data.ID == "" {
		return nil
	}

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			link, scope, ok, err := lockedLinearLink(ctx, tx, data.ID, envelope.OrganizationID)
			if err != nil || !ok {
				return err
			}

			if err := link.Delete(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot delete task external link: %w", err)
			}

			if err := internal.DeleteCommentLinks(ctx, tx, scope, link.TaskID); err != nil {
				return err
			}

			return nil
		},
	)
}

type inboundMappedFields struct {
	Name     string
	Content  string
	Markdown string
	State    coredata.TaskState
	Priority coredata.TaskPriority
	Deadline *time.Time
}

func mapInboundIssue(
	task *coredata.Task,
	data *linear.IssueWebhookData,
	files map[string]string,
) (inboundMappedFields, error) {
	markdown, err := ContentToMarkdown(task.Content)
	if err != nil {
		return inboundMappedFields{}, err
	}

	mapped := inboundMappedFields{
		Name:     task.Name,
		Content:  task.Content,
		Markdown: markdown,
		State:    task.State,
		Priority: task.Priority,
		Deadline: task.Deadline,
	}

	if data.Has("title") {
		mapped.Name = data.Title
	}

	if data.Has("description") {
		content, err := MarkdownToContent(restoreLinearFiles(data.Description, files))
		if err != nil {
			return inboundMappedFields{}, err
		}

		canonical, err := ContentToMarkdown(content)
		if err != nil {
			return inboundMappedFields{}, err
		}

		mapped.Content = content
		mapped.Markdown = canonical
	}

	if data.Has("state") {
		mapped.State = LinearTypeToTaskState(data.State.Type)
	}

	if data.Has("priority") {
		if priority, ok := LinearPriorityToTask(data.Priority); ok {
			mapped.Priority = priority
		}
	}

	if data.Has("dueDate") {
		deadline, err := internal.DateToDeadline(data.DueDate)
		if err != nil {
			return inboundMappedFields{}, fmt.Errorf("cannot parse Linear deadline: %w", err)
		}

		mapped.Deadline = deadline
	}

	return mapped, nil
}

func (s *Service) previewInboundIssue(
	ctx context.Context,
	envelope *linear.WebhookEnvelope,
	data *linear.IssueWebhookData,
) (*linearImport, []preparedImportedIssue, error) {
	link, _, ok, err := s.loadLinearLink(ctx, data.ID, envelope.OrganizationID)
	if err != nil {
		return nil, nil, err
	}

	if ok {
		if isAppActor(link.Metadata, envelope.Actor.ID) || !data.Has("description") {
			return nil, nil, nil
		}

		imported, err := s.prepareLinearImport(
			ctx,
			coredata.NewScope(link.OrganizationID.TenantID(), gid.Nil),
			link.ConnectorID,
			link.OrganizationID,
			data.Description,
			attachmentsFromMetadata(link.Metadata),
			false,
		)
		if err != nil {
			return nil, nil, fmt.Errorf("cannot import Linear description files: %w", err)
		}

		return imported, nil, nil
	}

	if envelope.Action != "create" {
		return nil, nil, nil
	}

	creates, err := s.prepareImportedIssues(ctx, envelope, data)
	if err != nil {
		return nil, nil, err
	}

	return nil, creates, nil
}

func (s *Service) loadLinearLink(
	ctx context.Context,
	issueID string,
	linearOrganizationID string,
) (*coredata.TaskExternalLink, coredata.Scoper, bool, error) {
	if s.pg == nil {
		return nil, nil, false, fmt.Errorf("cannot load task external link: database is not configured")
	}

	links := coredata.TaskExternalLinks{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := links.LoadByExternalID(
				ctx,
				conn,
				coredata.NewNoScope(),
				coredata.ConnectorProviderLinearSync,
				issueID,
			); err != nil {
				return fmt.Errorf("cannot load task external links: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, false, err
	}

	link, ok := PickLinkForLinearOrganization(links, linearOrganizationID)
	if !ok {
		return nil, nil, false, nil
	}

	return link, coredata.NewScope(link.OrganizationID.TenantID(), gid.Nil), true, nil
}

func lockedLinearLink(
	ctx context.Context,
	tx pg.Tx,
	issueID string,
	linearOrganizationID string,
) (*coredata.TaskExternalLink, coredata.Scoper, bool, error) {
	links := coredata.TaskExternalLinks{}
	if err := links.LoadByExternalID(
		ctx,
		tx,
		coredata.NewNoScope(),
		coredata.ConnectorProviderLinearSync,
		issueID,
	); err != nil {
		return nil, nil, false, fmt.Errorf("cannot load task external links: %w", err)
	}

	link, ok := PickLinkForLinearOrganization(links, linearOrganizationID)
	if !ok {
		return nil, nil, false, nil
	}

	scope := coredata.NewScope(link.OrganizationID.TenantID(), gid.Nil)
	if err := link.LoadByTaskIDForUpdate(ctx, tx, scope, link.TaskID); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, nil, false, nil
		}

		return nil, nil, false, fmt.Errorf("cannot lock task external link: %w", err)
	}

	if link.ExternalID != issueID {
		return nil, nil, false, nil
	}

	return link, scope, true, nil
}

func PickLinkForLinearOrganization(
	links coredata.TaskExternalLinks,
	linearOrganizationID string,
) (*coredata.TaskExternalLink, bool) {
	if linearOrganizationID == "" {
		return nil, false
	}

	var match *coredata.TaskExternalLink

	for _, link := range links {
		if link.DestinationLinearOrganizationID() != linearOrganizationID {
			continue
		}

		if match != nil {
			return nil, false
		}

		match = link
	}

	if match == nil {
		return nil, false
	}

	return match, true
}

func touchInboundLink(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	link *coredata.TaskExternalLink,
	data *linear.IssueWebhookData,
	remoteUpdatedAt *time.Time,
	hash string,
	mappedState coredata.TaskState,
	mappedPriority coredata.TaskPriority,
) error {
	link.ContentHash = &hash

	if remoteUpdatedAt != nil {
		link.RemoteUpdatedAt = remoteUpdatedAt
	}

	if data.Has("identifier") && data.Identifier != "" {
		link.ExternalIdentifier = data.Identifier
	}

	if data.Has("url") && data.URL != "" {
		link.ExternalURL = data.URL
	}

	if data.Has("priority") {
		destination, err := applyLinearPriorityToDestination(
			link.Destination,
			data.Priority,
			mappedPriority,
		)
		if err != nil {
			return err
		}

		link.Destination = destination
	}

	if data.Has("state") && mappedState.IsValid() {
		destination, err := withSyncedLinearState(link.Destination, mappedState)
		if err != nil {
			return fmt.Errorf("cannot record synced linear state: %w", err)
		}

		link.Destination = destination
	}

	link.UpdatedAt = time.Now()

	if err := link.Update(ctx, tx, scope); err != nil {
		return fmt.Errorf("cannot update task external link: %w", err)
	}

	return nil
}

// inboundContentUnchanged reports whether an inbound issue update is a
// no-op: the canonical markdown hash matches the one already stored. A
// plain @Name that this update just resolved to a real mention chip
// renders the same markdown as before, so mentionsStructureChanged must
// be set to tell that structural change apart from a true no-op.
func inboundContentUnchanged(hash string, storedHash *string, mentionsStructureChanged bool) bool {
	return !mentionsStructureChanged && storedHash != nil && *storedHash == hash
}

func isAppActor(metadata json.RawMessage, actorID string) bool {
	if actorID == "" || len(metadata) == 0 {
		return false
	}

	var payload struct {
		AppActorID string `json:"app_actor_id"`
	}

	if err := json.Unmarshal(metadata, &payload); err != nil {
		return false
	}

	return payload.AppActorID != "" && payload.AppActorID == actorID
}

func inboundEventIsStale(remoteUpdatedAt, stored *time.Time) bool {
	if stored == nil {
		return false
	}

	if remoteUpdatedAt == nil {
		return true
	}

	return !remoteUpdatedAt.After(*stored)
}

func (s *Service) adoptRemoteTaskState(
	ctx context.Context,
	scope coredata.Scoper,
	taskID gid.GID,
	externalID string,
	state coredata.TaskState,
) (bool, error) {
	if !state.IsValid() {
		return false, fmt.Errorf("cannot adopt linear task state: invalid state %q", state)
	}

	if s == nil || s.pg == nil {
		return false, fmt.Errorf("cannot adopt linear task state: database is not configured")
	}

	var changed bool

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			link := &coredata.TaskExternalLink{}
			if err := link.LoadByTaskIDForUpdate(ctx, tx, scope, taskID); err != nil {
				return fmt.Errorf("cannot lock task external link: %w", err)
			}

			if link.ExternalID != externalID {
				return nil
			}

			task := &coredata.Task{}
			if err := task.LoadByIDForUpdate(ctx, tx, scope, taskID); err != nil {
				return fmt.Errorf("cannot load task %q: %w", taskID, err)
			}

			destination, err := withSyncedLinearState(link.Destination, state)
			if err != nil {
				return fmt.Errorf("cannot record synced linear state: %w", err)
			}

			link.Destination = destination

			if task.State == state {
				link.UpdatedAt = time.Now()

				if err := link.Update(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot update task external link: %w", err)
				}

				return nil
			}

			oldTask := *task
			now := time.Now()
			task.State = state
			task.UpdatedAt = now

			if err := task.NextRankForStatePriority(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot get next rank: %w", err)
			}

			if err := task.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot update task from Linear: %w", err)
			}

			if err := s.recordInboundActivities(ctx, tx, scope, &oldTask, task, nil, now); err != nil {
				return fmt.Errorf("cannot record adopted task changes: %w", err)
			}

			if task.State.IsClosed() {
				if err := notification.ResolveLinkedTaskNotifications(
					ctx,
					tx,
					scope,
					task.OrganizationID,
					task.ID,
				); err != nil {
					return fmt.Errorf("cannot resolve closed task notifications: %w", err)
				}
			}

			internalControlIDs, err := (coredata.InternalControlTask{}).LoadInternalControlIDsByTaskID(
				ctx,
				tx,
				scope,
				task.ID,
			)
			if err != nil {
				return fmt.Errorf("cannot load task internal controls: %w", err)
			}

			if err := webhook.InsertTaskUpdated(
				ctx,
				tx,
				scope,
				&oldTask,
				task,
				internalControlIDs,
				internalControlIDs,
			); err != nil {
				return fmt.Errorf("cannot emit task updated webhook: %w", err)
			}

			link.UpdatedAt = now

			if err := link.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot update task external link: %w", err)
			}

			changed = true

			return nil
		},
	)
	if err != nil {
		return false, fmt.Errorf("cannot adopt linear task state: %w", err)
	}

	return changed, nil
}

func (s *Service) recordInboundActivities(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	oldTask *coredata.Task,
	task *coredata.Task,
	actorID *gid.GID,
	now time.Time,
) error {
	if s == nil || s.recordUpdateActivities == nil {
		return nil
	}

	if err := s.recordUpdateActivities(ctx, tx, scope, oldTask, task, actorID, now); err != nil {
		return fmt.Errorf("cannot record task update events: %w", err)
	}

	return nil
}

func inboundActivityActorID(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	organizationID gid.GID,
	actor linear.WebhookActor,
) (*gid.GID, error) {
	profile, err := activeProfileByEmail(ctx, tx, scope, organizationID, actor.Email)
	if err != nil || profile == nil {
		return nil, err
	}

	return &profile.ID, nil
}

// linearActorIdentityID is the identity of the Linear user when their email
// matches one active member.
func linearActorIdentityID(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
	email string,
) (gid.GID, error) {
	profile, err := activeProfileByEmail(ctx, conn, scope, organizationID, email)
	if err != nil || profile == nil || profile.IdentityID == gid.Nil {
		return gid.Nil, err
	}

	return profile.IdentityID, nil
}

func activeProfileByEmail(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
	email string,
) (*coredata.MembershipProfile, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return nil, nil
	}

	addr, err := mail.ParseAddr(email)
	if err != nil {
		return nil, nil
	}

	profile := &coredata.MembershipProfile{}
	if err := profile.LoadByOrganizationIDAndEmail(
		ctx,
		conn,
		scope,
		organizationID,
		addr,
	); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return profile, nil
}

func linearDateTime(value string) *time.Time {
	if value == "" {
		return nil
	}

	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return &t
	}

	if t, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return &t
	}

	return nil
}
