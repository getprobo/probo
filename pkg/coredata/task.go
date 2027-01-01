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
	"go.probo.inc/probo/pkg/timespan"
)

var (
	_ Searchable = (*Task)(nil)
)

type (
	Task struct {
		ID             gid.GID            `db:"id"`
		OrganizationID gid.GID            `db:"organization_id"`
		Name           string             `db:"name"`
		Content        string             `db:"content"`
		State          TaskState          `db:"state"`
		Priority       TaskPriority       `db:"priority"`
		ReferenceID    string             `db:"reference_id"`
		TimeEstimate   *timespan.TimeSpan `db:"time_estimate"`
		AssignedToID   *gid.GID           `db:"assigned_to_profile_id"`
		Deadline       *time.Time         `db:"deadline"`
		Recurrence     *timespan.TimeSpan `db:"recurrence"`
		Rank           int                `db:"rank"`
		CreatedAt      time.Time          `db:"created_at"`
		UpdatedAt      time.Time          `db:"updated_at"`

		// ordering only
		PriorityRank int `db:"priority_rank"`
	}

	Tasks []*Task
)

func (t Task) CursorKey(orderBy TaskOrderField) page.CursorKey {
	switch orderBy {
	case TaskOrderFieldPriorityRank:
		return page.NewCursorKey(t.ID, t.PriorityRank)
	case TaskOrderFieldCreatedAt:
		return page.NewCursorKey(t.ID, t.CreatedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (t Task) SearchText() []string {
	return []string{t.Name, t.ReferenceID, t.Content}
}

func (t *Task) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id, assigned_to_profile_id FROM tasks WHERE id = ANY(@resource_ids::text[])`

	args := pgx.StrictNamedArgs{
		"resource_ids": resourceIDs,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query authorization attributes: %w", err)
	}

	defer rows.Close()

	attrsByID := make(policy.AttributesByID)

	for rows.Next() {
		var (
			id             gid.GID
			organizationID gid.GID
			assignedToID   *gid.GID
		)

		if err := rows.Scan(&id, &organizationID, &assignedToID); err != nil {
			return nil, fmt.Errorf("cannot scan authorization attributes: %w", err)
		}

		attrs := policy.Attributes{
			"organization_id": organizationID.String(),
		}
		if assignedToID != nil {
			attrs["assigned_to_profile_id"] = assignedToID.String()
		}

		attrsByID[id] = attrs
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate authorization attributes: %w", err)
	}

	return attrsByID, nil
}

func LoadAssignedToByIDs(
	ctx context.Context,
	conn pg.Querier,
	taskIDs []gid.GID,
) (map[gid.GID]*gid.GID, error) {
	assignedByID := make(map[gid.GID]*gid.GID, len(taskIDs))
	if len(taskIDs) == 0 {
		return assignedByID, nil
	}

	q := `SELECT id, assigned_to_profile_id FROM tasks WHERE id = ANY(@task_ids)`

	rows, err := conn.Query(ctx, q, pgx.StrictNamedArgs{"task_ids": taskIDs})
	if err != nil {
		return nil, fmt.Errorf("cannot query task assignees: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var (
			id           gid.GID
			assignedToID *gid.GID
		)

		if err := rows.Scan(&id, &assignedToID); err != nil {
			return nil, fmt.Errorf("cannot scan task assignee: %w", err)
		}

		assignedByID[id] = assignedToID
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate task assignees: %w", err)
	}

	return assignedByID, nil
}

func applyTaskAssigneeAttribute(
	ctx context.Context,
	conn pg.Querier,
	attrsByID policy.AttributesByID,
	taskIDByResource map[gid.GID]gid.GID,
	taskIDs []gid.GID,
) error {
	assignedByTask, err := LoadAssignedToByIDs(ctx, conn, taskIDs)
	if err != nil {
		return err
	}

	for resourceID, taskID := range taskIDByResource {
		assignedToID := assignedByTask[taskID]
		if assignedToID == nil {
			continue
		}

		attrsByID[resourceID]["assigned_to_profile_id"] = assignedToID.String()
	}

	return nil
}

func (t *Task) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	taskID gid.GID,
) error {
	q := `
SELECT
    id,
	organization_id,
    name,
    content,
    state,
    priority,
    reference_id,
    time_estimate,
    assigned_to_profile_id,
    deadline,
    recurrence,
    rank,
    priority_rank,
    created_at,
    updated_at
FROM
    tasks
WHERE
    %s
    AND id = @task_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"task_id": taskID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query tasks: %w", err)
	}

	task, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Task])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect tasks: %w", err)
	}

	*t = task

	return nil
}

func (t *Task) LoadByInternalControlIDAndReferenceID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	internalControlID gid.GID,
	referenceID string,
) error {
	q := `
WITH linked AS (
    SELECT
        t.id,
        t.organization_id,
        t.name,
        t.content,
        t.state,
        t.priority,
        t.reference_id,
        t.time_estimate,
        t.assigned_to_profile_id,
        t.deadline,
        t.recurrence,
        t.rank,
        t.priority_rank,
        t.created_at,
        t.updated_at,
        t.tenant_id
    FROM
        tasks t
    INNER JOIN
        internal_controls_tasks ict ON ict.task_id = t.id
    WHERE
        ict.internal_control_id = @internal_control_id
        AND t.reference_id = @reference_id
)
SELECT
    id,
    organization_id,
    name,
    content,
    state,
    priority,
    reference_id,
    time_estimate,
    assigned_to_profile_id,
    deadline,
    recurrence,
    rank,
    priority_rank,
    created_at,
    updated_at
FROM
    linked
WHERE
    %s
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"internal_control_id": internalControlID,
		"reference_id":        referenceID,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query tasks: %w", err)
	}

	task, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Task])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect tasks: %w", err)
	}

	*t = task

	return nil
}

func (t *Task) LoadByIDForUpdate(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	taskID gid.GID,
) error {
	q := `
SELECT
    id,
	organization_id,
    name,
    content,
    state,
    priority,
    reference_id,
    time_estimate,
    assigned_to_profile_id,
    deadline,
    recurrence,
    rank,
    priority_rank,
    created_at,
    updated_at
FROM
    tasks
WHERE
    %s
    AND id = @task_id
LIMIT 1
FOR UPDATE;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"task_id": taskID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query tasks: %w", err)
	}

	task, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Task])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect tasks: %w", err)
	}

	*t = task

	return nil
}

// LoadNextDueRecurringForUpdateSkipLocked locks the earliest recurring task
// whose deadline is at or before now. It scans every tenant. State is
// ignored: the deadline is what moves the series forward.
func (t *Task) LoadNextDueRecurringForUpdateSkipLocked(
	ctx context.Context,
	conn pg.Tx,
	now time.Time,
) error {
	q := `
SELECT
    id,
	organization_id,
    name,
    content,
    state,
    priority,
    reference_id,
    time_estimate,
    assigned_to_profile_id,
    deadline,
    recurrence,
    rank,
    priority_rank,
    created_at,
    updated_at
FROM
    tasks
WHERE
    recurrence IS NOT NULL
    AND deadline IS NOT NULL
    AND deadline <= @now
ORDER BY
    deadline,
    id
LIMIT 1
FOR UPDATE SKIP LOCKED
`

	args := pgx.StrictNamedArgs{"now": now}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query due recurring tasks: %w", err)
	}

	task, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Task])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect due recurring task: %w", err)
	}

	*t = task

	return nil
}

// LockTaskDueNotificationClaims serializes due notification claims. Inserting a
// notification does not change the task row, so the row lock alone lets a second
// worker with an older snapshot claim the same task again.
func LockTaskDueNotificationClaims(ctx context.Context, tx pg.Tx) error {
	q := `SELECT pg_advisory_xact_lock(hashtext('task_due_notifications_claim'))`

	if _, err := tx.Exec(ctx, q); err != nil {
		return fmt.Errorf("cannot lock task due notification claims: %w", err)
	}

	return nil
}

// LoadNextUnnotifiedDueForUpdateSkipLocked locks the next open, assigned task
// that is due within lead of now and whose assignee has no due notification
// yet. It scans every tenant. A deadline is a calendar day stored at midnight
// UTC, so a task stays eligible through the end of its due day.
// Call it while holding LockTaskDueNotificationClaims.
//
// A notification created inside the current deadline's lead window counts, even
// once resolved, so a read notification is not sent again. Moving the deadline
// later moves that window, which allows a new one.
func (t *Task) LoadNextUnnotifiedDueForUpdateSkipLocked(
	ctx context.Context,
	conn pg.Tx,
	now time.Time,
	lead time.Duration,
) error {
	q := `
SELECT
    id,
    organization_id,
    name,
    content,
    state,
    priority,
    reference_id,
    time_estimate,
    assigned_to_profile_id,
    deadline,
    recurrence,
    rank,
    priority_rank,
    created_at,
    updated_at
FROM
    tasks
WHERE
    deadline >= date_trunc('day', @now::timestamptz, 'UTC')
    AND deadline <= @now::timestamptz + make_interval(secs => @lead_seconds)
    AND state = ANY(@open_states::task_state[])
    AND EXISTS (
        SELECT
            1
        FROM
            iam_membership_profiles
        WHERE
            iam_membership_profiles.id = tasks.assigned_to_profile_id
            AND iam_membership_profiles.state <> @deactivated
    )
    AND NOT EXISTS (
        SELECT
            1
        FROM
            notifications
        WHERE
            notifications.subject_id = tasks.id
            AND notifications.recipient_profile_id = tasks.assigned_to_profile_id
            AND notifications.type = @notification_type
            AND (
                notifications.status = @pending
                OR notifications.created_at >= tasks.deadline - make_interval(secs => @lead_seconds)
            )
    )
ORDER BY
    deadline,
    id
LIMIT 1
FOR UPDATE SKIP LOCKED
`

	args := pgx.StrictNamedArgs{
		"now":               now,
		"lead_seconds":      lead.Seconds(),
		"open_states":       OpenTaskStates(),
		"deactivated":       ProfileStateDeactivated,
		"notification_type": NotificationTypeTaskDue,
		"pending":           NotificationStatusPending,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query unnotified due tasks: %w", err)
	}

	task, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Task])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect unnotified due task: %w", err)
	}

	*t = task

	return nil
}

// LoadOpenByAssigneeDueBetween loads the assignee's open tasks whose deadline
// is between from and to, both included, soonest first.
func (t *Tasks) LoadOpenByAssigneeDueBetween(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	assigneeID gid.GID,
	from time.Time,
	to time.Time,
	limit int,
) error {
	q := `
SELECT
    id,
    organization_id,
    name,
    content,
    state,
    priority,
    reference_id,
    time_estimate,
    assigned_to_profile_id,
    deadline,
    recurrence,
    rank,
    priority_rank,
    created_at,
    updated_at
FROM
    tasks
WHERE
    %s
    AND organization_id = @organization_id
    AND assigned_to_profile_id = @assignee_id
    AND state = ANY(@open_states::task_state[])
    AND deadline BETWEEN @from AND @to
ORDER BY
    deadline,
    id
LIMIT @limit
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"assignee_id":     assigneeID,
		"open_states":     OpenTaskStates(),
		"from":            from,
		"to":              to,
		"limit":           limit,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query tasks by assignee and deadline: %w", err)
	}

	tasks, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Task])
	if err != nil {
		return fmt.Errorf("cannot collect tasks by assignee and deadline: %w", err)
	}

	*t = tasks

	return nil
}

func (t *Tasks) LoadByIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	taskIDs []gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    name,
    content,
    state,
    priority,
    reference_id,
    time_estimate,
    assigned_to_profile_id,
    deadline,
    recurrence,
    rank,
    priority_rank,
    created_at,
    updated_at
FROM
    tasks
WHERE
    %s
    AND id = ANY(@task_ids)
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"task_ids": taskIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query tasks: %w", err)
	}

	tasks, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Task])
	if err != nil {
		return fmt.Errorf("cannot collect tasks: %w", err)
	}

	*t = tasks

	if len(tasks) != len(gid.NewSet(taskIDs...)) {
		return ErrResourceNotFound
	}

	return nil
}

func lockTaskRank(
	ctx context.Context,
	conn pg.Querier,
	organizationID gid.GID,
	state TaskState,
	priority TaskPriority,
) error {
	q := `
SELECT pg_advisory_xact_lock(
    hashtext(@organization_id::text || ':' || @state::text || ':' || @priority::text)
)
`

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"state":           state,
		"priority":        priority,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot acquire task rank lock: %w", err)
	}

	return nil
}

func (t *Task) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	if err := lockTaskRank(ctx, conn, t.OrganizationID, t.State, t.Priority); err != nil {
		return fmt.Errorf("cannot insert task: %w", err)
	}

	q := `
WITH next_rank AS (
    SELECT COALESCE(MAX(rank), 0) + 1 AS value
    FROM tasks
    WHERE organization_id = @organization_id AND state = @state AND priority = @priority
)
INSERT INTO
    tasks (
        tenant_id,
        id,
		organization_id,
        name,
        content,
        reference_id,
        state,
        priority,
        time_estimate,
        assigned_to_profile_id,
        deadline,
        recurrence,
        rank,
        created_at,
        updated_at
    )
VALUES (
    @tenant_id,
    @task_id,
	@organization_id,
    @name,
    @content,
    @reference_id,
    @state,
    @priority,
    @time_estimate,
    @assigned_to_profile_id,
    @deadline,
    @recurrence,
    (SELECT value FROM next_rank),
    @created_at,
    @updated_at
)
RETURNING rank, priority_rank;
`

	args := pgx.StrictNamedArgs{
		"tenant_id":              scope.GetTenantID(),
		"task_id":                t.ID,
		"organization_id":        t.OrganizationID,
		"name":                   t.Name,
		"content":                t.Content,
		"reference_id":           t.ReferenceID,
		"state":                  t.State,
		"priority":               t.Priority,
		"time_estimate":          t.TimeEstimate,
		"assigned_to_profile_id": t.AssignedToID,
		"deadline":               t.Deadline,
		"recurrence":             t.Recurrence,
		"created_at":             t.CreatedAt,
		"updated_at":             t.UpdatedAt,
	}

	err := queryRowRecorded(ctx, conn, scope, "tasks", q, args).Scan(&t.Rank, &t.PriorityRank)
	if err != nil {
		return fmt.Errorf("cannot insert task: %w", err)
	}

	return nil
}

func (t *Tasks) CountByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	filter *TaskFilter,
) (int, error) {
	q := `
	SELECT
		COUNT(id)
	FROM
		tasks
	WHERE
		%s
		AND organization_id = @organization_id
		AND %s
	`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int

	err := row.Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("cannot collect tasks: %w", err)
	}

	return count, nil
}

func (t *Tasks) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[TaskOrderField],
	filter *TaskFilter,
) error {
	q := `
	SELECT
		id,
		organization_id,
		name,
		content,
		state,
		priority,
		reference_id,
		time_estimate,
		assigned_to_profile_id,
		deadline,
		recurrence,
		rank,
		priority_rank,
		created_at,
		updated_at
	FROM
		tasks
	WHERE
		%s
		AND organization_id = @organization_id
		AND %s
		AND %s
	`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query tasks: %w", err)
	}

	tasks, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Task])
	if err != nil {
		return fmt.Errorf("cannot collect tasks: %w", err)
	}

	*t = tasks

	return nil
}

func (t *Tasks) CountByInternalControlID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	internalControlID gid.GID,
	filter *TaskFilter,
) (int, error) {
	q := `
WITH linked_tasks AS (
    SELECT
        t.id,
        t.tenant_id,
        t.name,
        t.state,
        t.assigned_to_profile_id,
        t.deadline
    FROM
        tasks t
    INNER JOIN
        internal_controls_tasks ict ON ict.task_id = t.id
    WHERE
        ict.internal_control_id = @internal_control_id
)
SELECT
    COUNT(id)
FROM
    linked_tasks
WHERE
    %s
    AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.StrictNamedArgs{"internal_control_id": internalControlID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int

	err := row.Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("cannot collect tasks: %w", err)
	}

	return count, nil
}

func (t *Tasks) LoadByInternalControlID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	internalControlID gid.GID,
	cursor *page.Cursor[TaskOrderField],
	filter *TaskFilter,
) error {
	q := `
WITH linked_tasks AS (
    SELECT
        t.id,
        t.organization_id,
        t.name,
        t.content,
        t.state,
        t.priority,
        t.reference_id,
        t.time_estimate,
        t.assigned_to_profile_id,
        t.deadline,
        t.recurrence,
        t.rank,
        t.priority_rank,
        t.created_at,
        t.updated_at,
        t.tenant_id
    FROM
        tasks t
    INNER JOIN
        internal_controls_tasks ict ON ict.task_id = t.id
    WHERE
        ict.internal_control_id = @internal_control_id
)
SELECT
    id,
    organization_id,
    name,
    content,
    state,
    priority,
    reference_id,
    time_estimate,
    assigned_to_profile_id,
    deadline,
    recurrence,
    rank,
    priority_rank,
    created_at,
    updated_at
FROM
    linked_tasks
WHERE
    %s
    AND %s
    AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"internal_control_id": internalControlID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query tasks: %w", err)
	}

	tasks, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Task])
	if err != nil {
		return fmt.Errorf("cannot collect tasks: %w", err)
	}

	*t = tasks

	return nil
}

func (t *Tasks) CountByFindingID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	findingID gid.GID,
	filter *TaskFilter,
) (int, error) {
	q := `
WITH linked_tasks AS (
    SELECT
        t.id,
        t.tenant_id,
        t.name,
        t.state,
        t.assigned_to_profile_id,
        t.deadline
    FROM
        tasks t
    WHERE
        t.id IN (
            SELECT
                tpt.task_id
            FROM
                treatment_plans_tasks tpt
            INNER JOIN
                treatment_plans_findings tpf ON tpf.treatment_plan_id = tpt.treatment_plan_id
            WHERE
                tpf.finding_id = @finding_id
        )
)
SELECT
    COUNT(id)
FROM
    linked_tasks
WHERE
    %s
    AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.StrictNamedArgs{"finding_id": findingID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int

	err := row.Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("cannot count finding tasks: %w", err)
	}

	return count, nil
}

func (t *Tasks) LoadByFindingID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	findingID gid.GID,
	cursor *page.Cursor[TaskOrderField],
	filter *TaskFilter,
) error {
	q := `
WITH linked_tasks AS (
    SELECT
        t.id,
        t.organization_id,
        t.name,
        t.content,
        t.state,
        t.priority,
        t.reference_id,
        t.time_estimate,
        t.assigned_to_profile_id,
        t.deadline,
        t.recurrence,
        t.rank,
        t.priority_rank,
        t.created_at,
        t.updated_at,
        t.tenant_id
    FROM
        tasks t
    WHERE
        t.id IN (
            SELECT
                tpt.task_id
            FROM
                treatment_plans_tasks tpt
            INNER JOIN
                treatment_plans_findings tpf ON tpf.treatment_plan_id = tpt.treatment_plan_id
            WHERE
                tpf.finding_id = @finding_id
        )
)
SELECT
    id,
    organization_id,
    name,
    content,
    state,
    priority,
    reference_id,
    time_estimate,
    assigned_to_profile_id,
    deadline,
    recurrence,
    rank,
    priority_rank,
    created_at,
    updated_at
FROM
    linked_tasks
WHERE
    %s
    AND %s
    AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"finding_id": findingID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query finding tasks: %w", err)
	}

	tasks, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Task])
	if err != nil {
		return fmt.Errorf("cannot collect finding tasks: %w", err)
	}

	*t = tasks

	return nil
}

func (t *Tasks) CountByTreatmentPlanID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	treatmentPlanID gid.GID,
	filter *TaskFilter,
) (int, error) {
	q := `
WITH linked_tasks AS (
    SELECT
        t.id,
        t.tenant_id,
        t.name,
        t.state,
        t.assigned_to_profile_id,
        t.deadline
    FROM
        tasks t
    WHERE
        t.id IN (
            SELECT
                tpt.task_id
            FROM
                treatment_plans_tasks tpt
            WHERE
                tpt.treatment_plan_id = @treatment_plan_id
        )
)
SELECT
    COUNT(id)
FROM
    linked_tasks
WHERE
    %s
    AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.StrictNamedArgs{"treatment_plan_id": treatmentPlanID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int

	err := row.Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("cannot count treatment plan tasks: %w", err)
	}

	return count, nil
}

func (t *Tasks) LoadByTreatmentPlanID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	treatmentPlanID gid.GID,
	cursor *page.Cursor[TaskOrderField],
	filter *TaskFilter,
) error {
	q := `
WITH linked_tasks AS (
    SELECT
        t.id,
        t.organization_id,
        t.name,
        t.content,
        t.state,
        t.priority,
        t.reference_id,
        t.time_estimate,
        t.assigned_to_profile_id,
        t.deadline,
        t.recurrence,
        t.rank,
        t.priority_rank,
        t.created_at,
        t.updated_at,
        t.tenant_id
    FROM
        tasks t
    WHERE
        t.id IN (
            SELECT
                tpt.task_id
            FROM
                treatment_plans_tasks tpt
            WHERE
                tpt.treatment_plan_id = @treatment_plan_id
        )
)
SELECT
    id,
    organization_id,
    name,
    content,
    state,
    priority,
    reference_id,
    time_estimate,
    assigned_to_profile_id,
    deadline,
    recurrence,
    rank,
    priority_rank,
    created_at,
    updated_at
FROM
    linked_tasks
WHERE
    %s
    AND %s
    AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"treatment_plan_id": treatmentPlanID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query treatment plan tasks: %w", err)
	}

	tasks, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Task])
	if err != nil {
		return fmt.Errorf("cannot collect treatment plan tasks: %w", err)
	}

	*t = tasks

	return nil
}

func (t *Task) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE tasks
SET
  name = @name,
  content = @content,
  state = @state,
  priority = @priority,
  rank = @rank,
  time_estimate = @time_estimate,
  updated_at = @updated_at,
  assigned_to_profile_id = @assigned_to_profile_id,
  deadline = @deadline,
  recurrence = @recurrence
WHERE %s
    AND id = @task_id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.NamedArgs{
		"task_id":                t.ID,
		"name":                   t.Name,
		"content":                t.Content,
		"state":                  t.State,
		"priority":               t.Priority,
		"rank":                   t.Rank,
		"time_estimate":          t.TimeEstimate,
		"updated_at":             t.UpdatedAt,
		"assigned_to_profile_id": t.AssignedToID,
		"deadline":               t.Deadline,
		"recurrence":             t.Recurrence,
	}

	maps.Copy(args, scope.SQLArguments())

	_, err := execRecorded(ctx, conn, scope, "tasks", q, args)

	return err
}

func (t *Task) UpdateNameAndContent(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE
    tasks
SET
    name = @name,
    content = @content,
    updated_at = @updated_at
WHERE
    %s
    AND id = @task_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"task_id":    t.ID,
		"name":       t.Name,
		"content":    t.Content,
		"updated_at": t.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	if _, err := execRecorded(ctx, conn, scope, "tasks", q, args); err != nil {
		return fmt.Errorf("cannot update task name and content: %w", err)
	}

	return nil
}

func (t *Task) NextRankForStatePriority(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
) error {
	if err := lockTaskRank(ctx, conn, t.OrganizationID, t.State, t.Priority); err != nil {
		return fmt.Errorf("cannot get next rank: %w", err)
	}

	q := `
SELECT COALESCE(MAX(rank), 0) + 1
FROM tasks
WHERE
    organization_id = @organization_id
    AND state = @state
    AND priority = @priority
    AND id != @id
    AND %s;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":              t.ID,
		"organization_id": t.OrganizationID,
		"state":           t.State,
		"priority":        t.Priority,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot get next rank: %w", err)
	}

	rank, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[int])
	if err != nil {
		return fmt.Errorf("cannot get next rank: %w", err)
	}

	t.Rank = rank

	return nil
}

func (t *Task) UpdateRank(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
WITH old AS (
  SELECT
	rank AS old_rank
  FROM tasks
  WHERE %s AND id = @id AND organization_id = @organization_id AND state = @state AND priority = @priority
)

UPDATE tasks
SET
    rank = CASE
        WHEN id = @id THEN @new_rank
        ELSE rank + CASE
            WHEN @new_rank < old.old_rank THEN 1
            WHEN @new_rank > old.old_rank THEN -1
        END
    END,
    updated_at = @updated_at
FROM old
WHERE %s
  AND organization_id = @organization_id
  AND state = @state
  AND priority = @priority
  AND (
    id = @id
    OR (rank BETWEEN LEAST(old.old_rank, @new_rank) AND GREATEST(old.old_rank, @new_rank))
  );
`

	scopeFragment := scope.SQLFragment()
	q = fmt.Sprintf(q, scopeFragment, scopeFragment)

	args := pgx.StrictNamedArgs{
		"id":              t.ID,
		"new_rank":        t.Rank,
		"organization_id": t.OrganizationID,
		"state":           t.State,
		"priority":        t.Priority,
		"updated_at":      t.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	_, err := execRecorded(ctx, conn, scope, "tasks", q, args)
	if err != nil {
		return fmt.Errorf("cannot update task rank: %w", err)
	}

	return nil
}

func (t *Task) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
DELETE FROM tasks
WHERE %s
    AND id = @task_id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.NamedArgs{
		"task_id": t.ID,
	}

	maps.Copy(args, scope.SQLArguments())

	_, err := execRecorded(ctx, conn, scope, "tasks", q, args)
	if err != nil {
		return fmt.Errorf("cannot delete task: %w", err)
	}

	return nil
}

func (t *Tasks) LoadByStateAndAssignee(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	assigneeID gid.GID,
	states []TaskState,
	cursor *page.Cursor[TaskOrderField],
) error {
	q := `
SELECT
    id,
    organization_id,
    name,
    content,
    state,
    priority,
    reference_id,
    time_estimate,
    assigned_to_profile_id,
    deadline,
    recurrence,
    rank,
    priority_rank,
    created_at,
    updated_at
FROM
    tasks
WHERE
    %s
    AND assigned_to_profile_id = @assignee_id
    AND state::text = ANY(@states::text[])
    AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	stateValues := make([]string, len(states))
	for i, state := range states {
		stateValues[i] = state.String()
	}

	args := pgx.StrictNamedArgs{
		"assignee_id": assigneeID,
		"states":      stateValues,
	}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query tasks by state and assignee: %w", err)
	}

	tasks, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Task])
	if err != nil {
		return fmt.Errorf("cannot collect tasks by state and assignee: %w", err)
	}

	*t = tasks

	return nil
}
