// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

package types

import (
	"fmt"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

func NewTask(t *coredata.Task, internalControlIDs []gid.GID) *Task {
	content, err := taskRichTextToMarkdown(t.Content)
	if err != nil {
		panic(fmt.Errorf("cannot convert task content to markdown: %w", err))
	}

	if internalControlIDs == nil {
		internalControlIDs = []gid.GID{}
	}

	return &Task{
		ID:                 t.ID,
		OrganizationID:     t.OrganizationID,
		InternalControlIds: internalControlIDs,
		Name:               t.Name,
		Content:            content,
		State:              t.State,
		Priority:           t.Priority,
		Rank:               t.Rank,
		TimeEstimate:       t.TimeEstimate,
		AssignedToID:       t.AssignedToID,
		CreatedAt:          t.CreatedAt,
		UpdatedAt:          t.UpdatedAt,
		Deadline:           t.Deadline,
		RecurrenceInterval: t.Recurrence,
	}
}

func NewTaskExternalLink(link *coredata.TaskExternalLink) *TaskExternalLink {
	return &TaskExternalLink{
		Provider:   string(link.Provider),
		Identifier: link.ExternalIdentifier,
		URL:        link.ExternalURL,
		Origin:     link.Origin,
	}
}

func NewTaskWithLink(t *coredata.Task, link *coredata.TaskExternalLink, internalControlIDs []gid.GID) *Task {
	result := NewTask(t, internalControlIDs)
	if link != nil {
		result.ExternalLink = NewTaskExternalLink(link)
	}

	return result
}

func NewListInternalControlTasksOutput(
	taskPage *page.Page[*coredata.Task, coredata.TaskOrderField],
	links map[gid.GID]*coredata.TaskExternalLink,
	internalControlIDs map[gid.GID][]gid.GID,
) ListInternalControlTasksOutput {
	tasks := make([]*Task, 0, len(taskPage.Data))
	for _, v := range taskPage.Data {
		tasks = append(tasks, NewTaskWithLink(v, links[v.ID], internalControlIDs[v.ID]))
	}

	var nextCursor *page.CursorKey

	if len(taskPage.Data) > 0 {
		cursorKey := taskPage.Data[len(taskPage.Data)-1].CursorKey(taskPage.Cursor.OrderBy.Field)
		nextCursor = &cursorKey
	}

	return ListInternalControlTasksOutput{
		NextCursor: nextCursor,
		Tasks:      tasks,
	}
}

func NewListFindingTasksOutput(
	taskPage *page.Page[*coredata.Task, coredata.TaskOrderField],
	links map[gid.GID]*coredata.TaskExternalLink,
	internalControlIDs map[gid.GID][]gid.GID,
) ListFindingTasksOutput {
	tasks := make([]*Task, 0, len(taskPage.Data))
	for _, v := range taskPage.Data {
		tasks = append(tasks, NewTaskWithLink(v, links[v.ID], internalControlIDs[v.ID]))
	}

	var nextCursor *page.CursorKey

	if len(taskPage.Data) > 0 {
		cursorKey := taskPage.Data[len(taskPage.Data)-1].CursorKey(taskPage.Cursor.OrderBy.Field)
		nextCursor = &cursorKey
	}

	return ListFindingTasksOutput{
		NextCursor: nextCursor,
		Tasks:      tasks,
	}
}

func NewListTasksOutput(
	taskPage *page.Page[*coredata.Task, coredata.TaskOrderField],
	links map[gid.GID]*coredata.TaskExternalLink,
	internalControlIDs map[gid.GID][]gid.GID,
) ListTasksOutput {
	tasks := make([]*Task, 0, len(taskPage.Data))
	for _, v := range taskPage.Data {
		tasks = append(tasks, NewTaskWithLink(v, links[v.ID], internalControlIDs[v.ID]))
	}

	var nextCursor *page.CursorKey

	if len(taskPage.Data) > 0 {
		cursorKey := taskPage.Data[len(taskPage.Data)-1].CursorKey(taskPage.Cursor.OrderBy.Field)
		nextCursor = &cursorKey
	}

	return ListTasksOutput{
		NextCursor: nextCursor,
		Tasks:      tasks,
	}
}
