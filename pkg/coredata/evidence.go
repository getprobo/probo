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
	"github.com/jackc/pgx/v5/pgconn"
	"go.gearno.de/kit/pg"
	"go.gearno.de/x/ref"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/policy"
	"go.probo.inc/probo/pkg/page"
)

var (
	_ Searchable = (*Evidence)(nil)
)

type (
	Evidence struct {
		ID                             gid.GID                   `db:"id"`
		OrganizationID                 gid.GID                   `db:"organization_id"`
		InternalControlID              gid.GID                   `db:"internal_control_id"`
		TaskID                         *gid.GID                  `db:"task_id"`
		State                          EvidenceState             `db:"state"`
		ReferenceID                    string                    `db:"reference_id"`
		Type                           EvidenceType              `db:"type"`
		URL                            string                    `db:"url"`
		EvidenceFileId                 *gid.GID                  `db:"evidence_file_id"`
		Description                    *string                   `db:"description"`
		DescriptionStatus              EvidenceDescriptionStatus `db:"description_status"`
		DescriptionProcessingStartedAt *time.Time                `db:"description_processing_started_at"`
		PeriodStart                    *time.Time                `db:"period_start"`
		PeriodEnd                      *time.Time                `db:"period_end"`
		ValidUntil                     *time.Time                `db:"valid_until"`
		CreatedAt                      time.Time                 `db:"created_at"`
		UpdatedAt                      time.Time                 `db:"updated_at"`
	}

	Evidences []*Evidence
)

func (e Evidence) CursorKey(orderBy EvidenceOrderField) page.CursorKey {
	switch orderBy {
	case EvidenceOrderFieldCreatedAt:
		return page.NewCursorKey(e.ID, e.CreatedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (e Evidence) SearchText() []string {
	return []string{e.ReferenceID, ref.UnrefOrZero(e.Description), e.URL}
}

// AuthorizationAttributes returns the authorization attributes for policy evaluation.
func (e *Evidence) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM evidences WHERE id = ANY(@resource_ids::text[])`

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

func (e *Evidence) Upsert(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
) error {
	q := `
INSERT INTO
    evidences (
        tenant_id,
        id,
        internal_control_id,
        task_id,
        reference_id,
        state,
        type,
        url,
        evidence_file_id,
        description,
        description_status,
        description_processing_started_at,
        created_at,
        updated_at
    )
VALUES (
    @tenant_id,
    @evidence_id,
    @internal_control_id,
    @task_id,
    @reference_id,
    @state,
    @type,
    @url,
    @evidence_file_id,
    @description,
    @description_status,
    @description_processing_started_at,
    @created_at,
    @updated_at
)
ON CONFLICT (task_id, reference_id) DO UPDATE SET
	description = @description,
	type = @type,
	updated_at = @updated_at
WHERE evidences.state = 'REQUESTED'
RETURNING id;
`

	args := pgx.StrictNamedArgs{
		"tenant_id":                         scope.GetTenantID(),
		"evidence_id":                       e.ID,
		"internal_control_id":               e.InternalControlID,
		"task_id":                           e.TaskID,
		"reference_id":                      e.ReferenceID,
		"evidence_file_id":                  e.EvidenceFileId,
		"created_at":                        e.CreatedAt,
		"updated_at":                        e.UpdatedAt,
		"state":                             e.State,
		"type":                              e.Type,
		"url":                               e.URL,
		"description":                       e.Description,
		"description_status":                e.DescriptionStatus,
		"description_processing_started_at": e.DescriptionProcessingStartedAt,
	}

	var id gid.GID

	err := conn.QueryRow(ctx, q, args).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		err = conn.QueryRow(
			ctx,
			`SELECT id FROM evidences WHERE task_id = @task_id AND reference_id = @reference_id`,
			pgx.StrictNamedArgs{
				"task_id":      e.TaskID,
				"reference_id": e.ReferenceID,
			},
		).Scan(&id)
	}

	if err != nil {
		return fmt.Errorf("cannot upsert evidence: %w", err)
	}

	e.ID = id

	return nil
}

func (e Evidence) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    evidences (
        tenant_id,
        id,
        organization_id,
        internal_control_id,
        task_id,
        reference_id,
        state,
        type,
        url,
        evidence_file_id,
        description,
        description_status,
        description_processing_started_at,
        period_start,
        period_end,
        valid_until,
        created_at,
        updated_at
    )
VALUES (
    @tenant_id,
    @evidence_id,
    @organization_id,
    @internal_control_id,
    @task_id,
    @reference_id,
    @state,
    @type,
    @url,
    @evidence_file_id,
    @description,
    @description_status,
    @description_processing_started_at,
    @period_start,
    @period_end,
    @valid_until,
    @created_at,
    @updated_at
)
`

	args := pgx.StrictNamedArgs{
		"tenant_id":                         scope.GetTenantID(),
		"evidence_id":                       e.ID,
		"organization_id":                   e.OrganizationID,
		"internal_control_id":               e.InternalControlID,
		"task_id":                           e.TaskID,
		"reference_id":                      e.ReferenceID,
		"evidence_file_id":                  e.EvidenceFileId,
		"created_at":                        e.CreatedAt,
		"updated_at":                        e.UpdatedAt,
		"state":                             e.State,
		"type":                              e.Type,
		"url":                               e.URL,
		"description":                       e.Description,
		"description_status":                e.DescriptionStatus,
		"description_processing_started_at": e.DescriptionProcessingStartedAt,
		"period_start":                      e.PeriodStart,
		"period_end":                        e.PeriodEnd,
		"valid_until":                       e.ValidUntil,
	}

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "evidences_reference_id_key" {
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot insert evidence: %w", err)
	}

	return nil
}

func (e *Evidence) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	evidenceID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    task_id,
    internal_control_id,
    reference_id,
    state,
    type,
    url,
    evidence_file_id,
    description,
    description_status,
    description_processing_started_at,
    period_start,
    period_end,
    valid_until,
    created_at,
    updated_at
FROM
    evidences
WHERE
    %s
    AND id = @evidence_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"evidence_id": evidenceID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query evidence: %w", err)
	}

	evidence, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Evidence])
	if err != nil {
		return fmt.Errorf("cannot collect evidence: %w", err)
	}

	*e = evidence

	return nil
}

func (e *Evidences) LoadByIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	evidenceIDs []gid.GID,
) error {
	if len(evidenceIDs) == 0 {
		*e = nil
		return nil
	}

	q := `
SELECT
	id,
	organization_id,
	task_id,
	internal_control_id,
	reference_id,
	state,
	type,
	url,
	evidence_file_id,
	description,
	description_status,
	description_processing_started_at,
	period_start,
	period_end,
	valid_until,
	created_at,
	updated_at
FROM
	evidences
WHERE
	%s
	AND id = ANY(@evidence_ids)
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"evidence_ids": evidenceIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query evidences: %w", err)
	}

	items, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Evidence])
	if err != nil {
		return fmt.Errorf("cannot collect evidences: %w", err)
	}

	*e = items

	if len(items) != len(gid.NewSet(evidenceIDs...)) {
		return ErrResourceNotFound
	}

	return nil
}

func (e *Evidences) CountByInternalControlID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	internalControlID gid.GID,
) (int, error) {
	q := `
SELECT
	COUNT(id)
FROM
	evidences
WHERE
	%s
	AND internal_control_id = @internal_control_id
	`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"internal_control_id": internalControlID}
	maps.Copy(args, scope.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int

	err := row.Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("cannot collect evidence: %w", err)
	}

	return count, nil
}

func LoadEvidenceIDsByInternalControlID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	internalControlID gid.GID,
) ([]gid.GID, error) {
	return loadEvidenceIDs(ctx, conn, scope, "internal_control_id", internalControlID)
}

func LoadEvidenceIDsByTaskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	taskID gid.GID,
) ([]gid.GID, error) {
	return loadEvidenceIDs(ctx, conn, scope, "task_id", taskID)
}

func loadEvidenceIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	column string,
	parentID gid.GID,
) ([]gid.GID, error) {
	q := fmt.Sprintf(
		`SELECT id FROM evidences WHERE %s AND %s = @parent_id ORDER BY id`,
		scope.SQLFragment(),
		column,
	)

	args := pgx.StrictNamedArgs{"parent_id": parentID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query evidence ids: %w", err)
	}

	ids, err := pgx.CollectRows(rows, pgx.RowTo[gid.GID])
	if err != nil {
		return nil, fmt.Errorf("cannot collect evidence ids: %w", err)
	}

	return ids, nil
}

func (e *Evidences) LoadByInternalControlID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	internalControlID gid.GID,
	cursor *page.Cursor[EvidenceOrderField],
) error {
	q := `
SELECT
	id,
	organization_id,
	internal_control_id,
	task_id,
	reference_id,
	state,
	type,
	url,
	evidence_file_id,
	description,
	description_status,
	description_processing_started_at,
	period_start,
	period_end,
	valid_until,
	created_at,
	updated_at
FROM
	evidences
WHERE
	%s
	AND internal_control_id = @internal_control_id
	AND %s
	`

	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"internal_control_id": internalControlID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query evidence: %w", err)
	}

	evidences, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Evidence])
	if err != nil {
		return fmt.Errorf("cannot collect evidence: %w", err)
	}

	*e = evidences

	return nil
}

func (e *Evidences) CountByTaskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	taskID gid.GID,
) (int, error) {
	q := `
SELECT
    COUNT(id)
FROM
    evidences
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
		return 0, fmt.Errorf("cannot collect evidence: %w", err)
	}

	return count, nil
}

func (e *Evidences) LoadByTaskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	taskID gid.GID,
	cursor *page.Cursor[EvidenceOrderField],
) error {
	q := `
SELECT
    id,
    organization_id,
    internal_control_id,
    task_id,
    reference_id,
    state,
    type,
    url,
    evidence_file_id,
    description,
    description_status,
    description_processing_started_at,
    period_start,
    period_end,
    valid_until,
    created_at,
    updated_at
FROM
    evidences
WHERE
    %s
    AND task_id = @task_id
    AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"task_id": taskID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query evidence: %w", err)
	}

	evidences, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Evidence])
	if err != nil {
		return fmt.Errorf("cannot collect evidence: %w", err)
	}

	*e = evidences

	return nil
}

func (e Evidence) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE
    evidences
SET
	type = @type,
	state = @state,
	evidence_file_id = @evidence_file_id,
	url = @url,
	description = @description,
	description_status = @description_status,
	description_processing_started_at = @description_processing_started_at,
	updated_at = @updated_at
WHERE
    %s
	AND id = @evidence_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"evidence_id":                       e.ID,
		"type":                              e.Type,
		"state":                             e.State,
		"evidence_file_id":                  e.EvidenceFileId,
		"url":                               e.URL,
		"description":                       e.Description,
		"description_status":                e.DescriptionStatus,
		"description_processing_started_at": e.DescriptionProcessingStartedAt,
		"updated_at":                        e.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

// UpdateValidity writes the period covered and the valid until date on their
// own, so it cannot revert a concurrent update of the description.
func (e Evidence) UpdateValidity(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE
    evidences
SET
	period_start = @period_start,
	period_end = @period_end,
	valid_until = @valid_until,
	updated_at = @updated_at
WHERE
    %s
	AND id = @evidence_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"evidence_id":  e.ID,
		"period_start": e.PeriodStart,
		"period_end":   e.PeriodEnd,
		"valid_until":  e.ValidUntil,
		"updated_at":   e.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update evidence validity: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (e Evidence) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
DELETE FROM
    evidences
WHERE
    %s
    AND id = @evidence_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"evidence_id": e.ID}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot delete evidence: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (e *Evidence) LoadNextPendingDescriptionForUpdateSkipLocked(
	ctx context.Context,
	conn pg.Tx,
) error {
	q := `
SELECT
    id,
    organization_id,
    task_id,
    internal_control_id,
    reference_id,
    state,
    type,
    url,
    evidence_file_id,
    description,
    description_status,
    description_processing_started_at,
    period_start,
    period_end,
    valid_until,
    created_at,
    updated_at
FROM
    evidences
WHERE
    description_status = 'PENDING'
    AND evidence_file_id IS NOT NULL
ORDER BY
    created_at ASC
LIMIT 1
FOR UPDATE SKIP LOCKED;
`

	rows, err := conn.Query(ctx, q)
	if err != nil {
		return fmt.Errorf("cannot query evidence: %w", err)
	}

	evidence, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Evidence])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect evidence: %w", err)
	}

	*e = evidence

	return nil
}

func ResetStaleDescriptionProcessing(
	ctx context.Context,
	conn pg.Querier,
	staleAfter time.Duration,
) error {
	q := `
UPDATE evidences
SET
    description_status = 'PENDING',
    description_processing_started_at = NULL
WHERE
    description_status = 'PROCESSING'
    AND description_processing_started_at < $1;
`

	_, err := conn.Exec(ctx, q, time.Now().Add(-staleAfter))

	return err
}
