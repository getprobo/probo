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
	"github.com/jackc/pgx/v5/pgconn"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

type (
	TreatmentPlanTask struct {
		TreatmentPlanID gid.GID               `db:"treatment_plan_id"`
		TaskID          gid.GID               `db:"task_id"`
		Type            TreatmentPlanTaskType `db:"type"`
		OrganizationID  gid.GID               `db:"organization_id"`
		TenantID        gid.TenantID          `db:"tenant_id"`
		CreatedAt       time.Time             `db:"created_at"`
	}

	TreatmentPlanTasks []*TreatmentPlanTask
)

func (m *TreatmentPlanTasks) LoadByTreatmentPlanIDAndTaskIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	treatmentPlanID gid.GID,
	taskIDs []gid.GID,
) error {
	if len(taskIDs) == 0 {
		return nil
	}

	q := `
SELECT
    treatment_plan_id,
    task_id,
    type,
    organization_id,
    tenant_id,
    created_at
FROM
    treatment_plans_tasks
WHERE
    %s
    AND treatment_plan_id = @treatment_plan_id
    AND task_id = ANY(@task_ids);
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"treatment_plan_id": treatmentPlanID,
		"task_ids":          taskIDs,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query treatment plan tasks: %w", err)
	}

	mappings, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[TreatmentPlanTask])
	if err != nil {
		return fmt.Errorf("cannot collect treatment plan tasks: %w", err)
	}

	*m = mappings

	return nil
}

func (m TreatmentPlanTask) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE
    treatment_plans_tasks
SET
    type = @type
WHERE
    %s
    AND treatment_plan_id = @treatment_plan_id
    AND task_id = @task_id;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"treatment_plan_id": m.TreatmentPlanID,
		"task_id":           m.TaskID,
		"type":              m.Type,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := execRecorded(ctx, conn, scope, "treatment_plans_tasks", q, args)
	if err != nil {
		return fmt.Errorf("cannot update treatment plan task: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (m TreatmentPlanTask) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    treatment_plans_tasks (
        treatment_plan_id,
        task_id,
        type,
        organization_id,
        tenant_id,
        created_at
    )
VALUES (
    @treatment_plan_id,
    @task_id,
    @type,
    @organization_id,
    @tenant_id,
    @created_at
);
`

	args := pgx.StrictNamedArgs{
		"treatment_plan_id": m.TreatmentPlanID,
		"task_id":           m.TaskID,
		"type":              m.Type,
		"organization_id":   m.OrganizationID,
		"tenant_id":         scope.GetTenantID(),
		"created_at":        m.CreatedAt,
	}

	_, err := execRecorded(ctx, conn, scope, "treatment_plans_tasks", q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "treatment_plans_tasks_pkey" {
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot insert treatment plan task: %w", err)
	}

	return nil
}

func (m TreatmentPlanTask) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	treatmentPlanID gid.GID,
	taskID gid.GID,
) error {
	q := `
DELETE
FROM
    treatment_plans_tasks
WHERE
    %s
    AND treatment_plan_id = @treatment_plan_id
    AND task_id = @task_id;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"treatment_plan_id": treatmentPlanID,
		"task_id":           taskID,
	}
	maps.Copy(args, scope.SQLArguments())

	if _, err := execRecorded(ctx, conn, scope, "treatment_plans_tasks", q, args); err != nil {
		return fmt.Errorf("cannot delete treatment plan task: %w", err)
	}

	return nil
}
