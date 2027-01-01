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

package coredata

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/policy"
	"go.probo.inc/probo/pkg/page"
)

type (
	TaskComment struct {
		ID             gid.GID   `db:"id"`
		OrganizationID gid.GID   `db:"organization_id"`
		TaskID         gid.GID   `db:"task_id"`
		OwnerID        *gid.GID  `db:"owner_profile_id"`
		Content        string    `db:"content"`
		CreatedAt      time.Time `db:"created_at"`
		UpdatedAt      time.Time `db:"updated_at"`
	}

	TaskComments []*TaskComment
)

func (tc TaskComment) CursorKey(orderBy TaskCommentOrderField) page.CursorKey {
	switch orderBy {
	case TaskCommentOrderFieldCreatedAt:
		return page.NewCursorKey(tc.ID, tc.CreatedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (tc *TaskComment) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `
SELECT
    tc.id,
    tc.organization_id,
    tc.task_id,
    p.identity_id,
    l.task_comment_id
FROM
    task_comments tc
LEFT JOIN
    iam_membership_profiles p ON p.id = tc.owner_profile_id
LEFT JOIN
    task_comment_external_links l ON l.task_comment_id = tc.id
    AND l.provider = @asana_provider
WHERE
    tc.id = ANY(@resource_ids)
`

	rows, err := conn.Query(
		ctx,
		q,
		pgx.StrictNamedArgs{
			"resource_ids":   resourceIDs,
			"asana_provider": ConnectorProviderAsana,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot query authorization attributes: %w", err)
	}

	defer rows.Close()

	attrsByID := make(policy.AttributesByID, len(resourceIDs))
	taskIDByComment := make(map[gid.GID]gid.GID, len(resourceIDs))
	taskIDs := make([]gid.GID, 0, len(resourceIDs))

	for rows.Next() {
		var id, organizationID, taskID gid.GID

		var ownerIdentityID *gid.GID

		var asanaLinkID *gid.GID

		if err := rows.Scan(&id, &organizationID, &taskID, &ownerIdentityID, &asanaLinkID); err != nil {
			return nil, fmt.Errorf("cannot scan authorization attributes: %w", err)
		}

		attrs := policy.Attributes{
			"organization_id": organizationID.String(),
		}
		if ownerIdentityID != nil {
			attrs["owner_id"] = ownerIdentityID.String()
		}

		if asanaLinkID != nil {
			attrs["asana_linked"] = "true"
		}

		attrsByID[id] = attrs
		taskIDByComment[id] = taskID
		taskIDs = append(taskIDs, taskID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate authorization attributes: %w", err)
	}

	if err := applyTaskAssigneeAttribute(ctx, conn, attrsByID, taskIDByComment, taskIDs); err != nil {
		return nil, err
	}

	return attrsByID, nil
}

func (tc *TaskComment) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	taskCommentID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    task_id,
    owner_profile_id,
    content,
    created_at,
    updated_at
FROM
    task_comments
WHERE
    %s
    AND id = @task_comment_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"task_comment_id": taskCommentID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query task comments: %w", err)
	}

	taskComment, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[TaskComment])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect task comments: %w", err)
	}

	*tc = taskComment

	return nil
}

func (tcs *TaskComments) LoadByIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	taskCommentIDs []gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    task_id,
    owner_profile_id,
    content,
    created_at,
    updated_at
FROM
    task_comments
WHERE
    %s
    AND id = ANY(@task_comment_ids)
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"task_comment_ids": taskCommentIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query task comments: %w", err)
	}

	taskComments, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[TaskComment])
	if err != nil {
		return fmt.Errorf("cannot collect task comments: %w", err)
	}

	*tcs = taskComments

	return nil
}

// LoadByIDForUpdate is LoadByID under FOR UPDATE so concurrent work on one
// comment is serialized. That includes attachments and outbound sync.
func (tc *TaskComment) LoadByIDForUpdate(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	taskCommentID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    task_id,
    owner_profile_id,
    content,
    created_at,
    updated_at
FROM
    task_comments
WHERE
    %s
    AND id = @task_comment_id
LIMIT 1
FOR UPDATE;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"task_comment_id": taskCommentID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query task comments: %w", err)
	}

	taskComment, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[TaskComment])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect task comments: %w", err)
	}

	*tc = taskComment

	return nil
}

func (tc *TaskComments) LoadByTaskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	taskID gid.GID,
	cursor *page.Cursor[TaskCommentOrderField],
) error {
	q := `
SELECT
    id,
    organization_id,
    task_id,
    owner_profile_id,
    content,
    created_at,
    updated_at
FROM
    task_comments
WHERE
    %s
    AND task_id = @task_id
    AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{
		"task_id": taskID,
	}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query task comments: %w", err)
	}

	taskComments, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[TaskComment])
	if err != nil {
		return fmt.Errorf("cannot collect task comments: %w", err)
	}

	*tc = taskComments

	return nil
}

func (tc *TaskComments) CountByTaskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	taskID gid.GID,
) (int, error) {
	q := `
SELECT
    COUNT(id)
FROM
    task_comments
WHERE
    %s
    AND task_id = @task_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"task_id": taskID}
	maps.Copy(args, scope.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int

	err := row.Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("cannot count task comments: %w", err)
	}

	return count, nil
}

func (tc TaskComment) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    task_comments (
        tenant_id,
        id,
        organization_id,
        task_id,
        owner_profile_id,
        content,
        created_at,
        updated_at
    )
VALUES (
    @tenant_id,
    @task_comment_id,
    @organization_id,
    @task_id,
    @owner_profile_id,
    @content,
    @created_at,
    @updated_at
)
`

	args := pgx.StrictNamedArgs{
		"tenant_id":        scope.GetTenantID(),
		"task_comment_id":  tc.ID,
		"organization_id":  tc.OrganizationID,
		"task_id":          tc.TaskID,
		"owner_profile_id": tc.OwnerID,
		"content":          tc.Content,
		"created_at":       tc.CreatedAt,
		"updated_at":       tc.UpdatedAt,
	}

	_, err := execRecorded(ctx, conn, scope, "task_comments", q, args)
	if err != nil {
		return fmt.Errorf("cannot insert task comment: %w", err)
	}

	return nil
}

func (tc TaskComment) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE
    task_comments
SET
    owner_profile_id = @owner_profile_id,
    content = @content,
    updated_at = @updated_at
WHERE
    %s
    AND id = @task_comment_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"task_comment_id":  tc.ID,
		"owner_profile_id": tc.OwnerID,
		"content":          tc.Content,
		"updated_at":       tc.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := execRecorded(ctx, conn, scope, "task_comments", q, args)
	if err != nil {
		return fmt.Errorf("cannot update task comment: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (tc TaskComment) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
DELETE FROM
    task_comments
WHERE
    %s
    AND id = @task_comment_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"task_comment_id": tc.ID}
	maps.Copy(args, scope.SQLArguments())

	_, err := execRecorded(ctx, conn, scope, "task_comments", q, args)
	if err != nil {
		return fmt.Errorf("cannot delete task comment: %w", err)
	}

	return nil
}

func (c *TaskComments) DeleteByOrganizationID(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	organizationID gid.GID,
) error {
	q := `
DELETE FROM task_comments
WHERE
	%s
	AND organization_id = @organization_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot delete task comments: %w", err)
	}

	return nil
}
