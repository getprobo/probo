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
	TreatmentPlan struct {
		ID             gid.GID    `db:"id"`
		OrganizationID gid.GID    `db:"organization_id"`
		Title          string     `db:"title"`
		Description    *string    `db:"description"`
		OwnerID        *gid.GID   `db:"owner_profile_id"`
		DueDate        *time.Time `db:"due_date"`
		DocumentID     *gid.GID   `db:"document_id"`
		CreatedAt      time.Time  `db:"created_at"`
		UpdatedAt      time.Time  `db:"updated_at"`
	}

	TreatmentPlans []*TreatmentPlan
)

func (p *TreatmentPlan) CursorKey(field TreatmentPlanOrderField) page.CursorKey {
	switch field {
	case TreatmentPlanOrderFieldCreatedAt:
		return page.NewCursorKey(p.ID, p.CreatedAt)
	case TreatmentPlanOrderFieldDueDate:
		return page.NewCursorKey(p.ID, p.DueDate)
	}

	panic(fmt.Sprintf("unsupported order by: %s", field))
}

func (p *TreatmentPlan) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM treatment_plans WHERE id = ANY(@resource_ids::text[])`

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
		var id, organizationID gid.GID

		if err := rows.Scan(&id, &organizationID); err != nil {
			return nil, fmt.Errorf("cannot scan authorization attributes: %w", err)
		}

		attrsByID[id] = policy.Attributes{
			"organization_id": organizationID.String(),
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate authorization attributes: %w", err)
	}

	return attrsByID, nil
}

func (p *TreatmentPlan) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	treatmentPlanID gid.GID,
) error {
	q := `
SELECT
	id,
	organization_id,
	title,
	description,
	owner_profile_id,
	due_date,
	document_id,
	created_at,
	updated_at
FROM
	treatment_plans
WHERE
	%s
	AND id = @treatment_plan_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"treatment_plan_id": treatmentPlanID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query treatment plan: %w", err)
	}

	plan, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[TreatmentPlan])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect treatment plan: %w", err)
	}

	*p = plan

	return nil
}

func (p *TreatmentPlan) LoadByIDForUpdate(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	treatmentPlanID gid.GID,
) error {
	q := `
SELECT
	id,
	organization_id,
	title,
	description,
	owner_profile_id,
	due_date,
	document_id,
	created_at,
	updated_at
FROM
	treatment_plans
WHERE
	%s
	AND id = @treatment_plan_id
LIMIT 1
FOR UPDATE;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"treatment_plan_id": treatmentPlanID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query treatment plan: %w", err)
	}

	plan, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[TreatmentPlan])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect treatment plan: %w", err)
	}

	*p = plan

	return nil
}

func (p *TreatmentPlan) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO treatment_plans (
	id,
	tenant_id,
	organization_id,
	title,
	description,
	owner_profile_id,
	due_date,
	document_id,
	created_at,
	updated_at
)
VALUES (
	@id,
	@tenant_id,
	@organization_id,
	@title,
	@description,
	@owner_profile_id,
	@due_date,
	@document_id,
	@created_at,
	@updated_at
)
`

	args := pgx.StrictNamedArgs{
		"id":               p.ID,
		"tenant_id":        scope.GetTenantID(),
		"organization_id":  p.OrganizationID,
		"title":            p.Title,
		"description":      p.Description,
		"owner_profile_id": p.OwnerID,
		"due_date":         p.DueDate,
		"document_id":      p.DocumentID,
		"created_at":       p.CreatedAt,
		"updated_at":       p.UpdatedAt,
	}

	if _, err := execRecorded(ctx, conn, scope, "treatment_plans", q, args); err != nil {
		return fmt.Errorf("cannot insert treatment plan: %w", err)
	}

	return nil
}

func (p *TreatmentPlan) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE treatment_plans
SET
	title = @title,
	description = @description,
	owner_profile_id = @owner_profile_id,
	due_date = @due_date,
	document_id = @document_id,
	updated_at = @updated_at
WHERE
	%s
	AND id = @id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":               p.ID,
		"title":            p.Title,
		"description":      p.Description,
		"owner_profile_id": p.OwnerID,
		"due_date":         p.DueDate,
		"document_id":      p.DocumentID,
		"updated_at":       p.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := execRecorded(ctx, conn, scope, "treatment_plans", q, args)
	if err != nil {
		return fmt.Errorf("cannot update treatment plan: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (p *TreatmentPlan) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
DELETE FROM treatment_plans
WHERE
	%s
	AND id = @id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": p.ID}
	maps.Copy(args, scope.SQLArguments())

	if _, err := execRecorded(ctx, conn, scope, "treatment_plans", q, args); err != nil {
		return fmt.Errorf("cannot delete treatment plan: %w", err)
	}

	return nil
}

func (ps *TreatmentPlans) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[TreatmentPlanOrderField],
) error {
	q := `
SELECT
	id,
	organization_id,
	title,
	description,
	owner_profile_id,
	due_date,
	document_id,
	created_at,
	updated_at
FROM
	treatment_plans
WHERE
	%s
	AND organization_id = @organization_id
	AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query treatment plans: %w", err)
	}

	plans, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[TreatmentPlan])
	if err != nil {
		return fmt.Errorf("cannot collect treatment plans: %w", err)
	}

	*ps = plans

	return nil
}

func (ps *TreatmentPlans) CountByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) (int, error) {
	q := `
SELECT
	COUNT(id)
FROM
	treatment_plans
WHERE
	%s
	AND organization_id = @organization_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())

	var count int
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count treatment plans: %w", err)
	}

	return count, nil
}

func (ps *TreatmentPlans) LoadByFindingID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	findingID gid.GID,
	cursor *page.Cursor[TreatmentPlanOrderField],
) error {
	q := `
SELECT
	id,
	organization_id,
	title,
	description,
	owner_profile_id,
	due_date,
	document_id,
	created_at,
	updated_at
FROM
	treatment_plans
WHERE
	%s
	AND id IN (
		SELECT
			treatment_plan_id
		FROM
			treatment_plans_findings
		WHERE
			finding_id = @finding_id
	)
	AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"finding_id": findingID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query treatment plans: %w", err)
	}

	plans, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[TreatmentPlan])
	if err != nil {
		return fmt.Errorf("cannot collect treatment plans: %w", err)
	}

	*ps = plans

	return nil
}

func (ps *TreatmentPlans) CountByFindingID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	findingID gid.GID,
) (int, error) {
	q := `
SELECT
	COUNT(id)
FROM
	treatment_plans
WHERE
	%s
	AND id IN (
		SELECT
			treatment_plan_id
		FROM
			treatment_plans_findings
		WHERE
			finding_id = @finding_id
	)
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"finding_id": findingID}
	maps.Copy(args, scope.SQLArguments())

	var count int
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count treatment plans: %w", err)
	}

	return count, nil
}

func (ps *TreatmentPlans) LoadByTaskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	taskID gid.GID,
	cursor *page.Cursor[TreatmentPlanOrderField],
) error {
	q := `
SELECT
	id,
	organization_id,
	title,
	description,
	owner_profile_id,
	due_date,
	document_id,
	created_at,
	updated_at
FROM
	treatment_plans
WHERE
	%s
	AND id IN (
		SELECT
			treatment_plan_id
		FROM
			treatment_plans_tasks
		WHERE
			task_id = @task_id
	)
	AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"task_id": taskID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query treatment plans: %w", err)
	}

	plans, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[TreatmentPlan])
	if err != nil {
		return fmt.Errorf("cannot collect treatment plans: %w", err)
	}

	*ps = plans

	return nil
}

func (ps *TreatmentPlans) CountByTaskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	taskID gid.GID,
) (int, error) {
	q := `
SELECT
	COUNT(id)
FROM
	treatment_plans
WHERE
	%s
	AND id IN (
		SELECT
			treatment_plan_id
		FROM
			treatment_plans_tasks
		WHERE
			task_id = @task_id
	)
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"task_id": taskID}
	maps.Copy(args, scope.SQLArguments())

	var count int
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count treatment plans: %w", err)
	}

	return count, nil
}

func (p TreatmentPlan) ClearDocumentIDByDocumentIDs(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	documentIDs []gid.GID,
) error {
	ids := make([]string, len(documentIDs))
	for i, id := range documentIDs {
		ids[i] = id.String()
	}

	_, err := execRecorded(
		ctx,
		conn,
		scope,
		"treatment_plans",
		`
UPDATE
	treatment_plans
SET
	document_id = NULL,
	updated_at = @now
WHERE
	document_id = ANY(@ids)
`,
		pgx.StrictNamedArgs{
			"ids": ids,
			"now": time.Now(),
		},
	)
	if err != nil {
		return fmt.Errorf("cannot clear treatment plan document references: %w", err)
	}

	return nil
}
