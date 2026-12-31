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
	AccessInventorySnapshotCapture struct {
		ID                      gid.GID                              `db:"id"`
		OrganizationID          gid.GID                              `db:"organization_id"`
		SnapshotID              gid.GID                              `db:"snapshot_id"`
		Status                  AccessInventorySnapshotCaptureStatus `db:"status"`
		PrincipalsCapturedCount int                                  `db:"principals_captured_count"`
		ResourcesCapturedCount  int                                  `db:"resources_captured_count"`
		GrantsCapturedCount     int                                  `db:"grants_captured_count"`
		Error                   *string                              `db:"error"`
		StartedAt               *time.Time                           `db:"started_at"`
		CompletedAt             *time.Time                           `db:"completed_at"`
		CreatedAt               time.Time                            `db:"created_at"`
		UpdatedAt               time.Time                            `db:"updated_at"`
	}

	AccessInventorySnapshotCaptures []*AccessInventorySnapshotCapture
)

var (
	ErrNoAccessInventorySnapshotCaptureAvailable = errors.New("no access inventory snapshot capture available")
)

func (c AccessInventorySnapshotCapture) CursorKey(
	orderBy AccessInventorySnapshotCaptureOrderField,
) page.CursorKey {
	switch orderBy {
	case AccessInventorySnapshotCaptureOrderFieldCreatedAt:
		return page.NewCursorKey(c.ID, c.CreatedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (c *AccessInventorySnapshotCapture) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM access_inventory_snapshot_captures WHERE id = ANY(@resource_ids::text[])`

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

func (c *AccessInventorySnapshotCapture) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	id gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    snapshot_id,
    status,
    principals_captured_count,
    resources_captured_count,
    grants_captured_count,
    error,
    started_at,
    completed_at,
    created_at,
    updated_at
FROM
    access_inventory_snapshot_captures
WHERE
    %s
    AND id = @id
LIMIT 1;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": id}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query access_inventory_snapshot_captures: %w", err)
	}

	capture, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AccessInventorySnapshotCapture])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect access inventory snapshot capture: %w", err)
	}

	*c = capture

	return nil
}

func (c *AccessInventorySnapshotCapture) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO access_inventory_snapshot_captures (
    id,
    tenant_id,
    organization_id,
    snapshot_id,
    status,
    principals_captured_count,
    resources_captured_count,
    grants_captured_count,
    error,
    started_at,
    completed_at,
    created_at,
    updated_at
) VALUES (
    @id,
    @tenant_id,
    @organization_id,
    @snapshot_id,
    @status,
    @principals_captured_count,
    @resources_captured_count,
    @grants_captured_count,
    @error,
    @started_at,
    @completed_at,
    @created_at,
    @updated_at
)
`

	args := pgx.StrictNamedArgs{
		"id":                        c.ID,
		"tenant_id":                 scope.GetTenantID(),
		"organization_id":           c.OrganizationID,
		"snapshot_id":               c.SnapshotID,
		"status":                    c.Status,
		"principals_captured_count": c.PrincipalsCapturedCount,
		"resources_captured_count":  c.ResourcesCapturedCount,
		"grants_captured_count":     c.GrantsCapturedCount,
		"error":                     c.Error,
		"started_at":                c.StartedAt,
		"completed_at":              c.CompletedAt,
		"created_at":                c.CreatedAt,
		"updated_at":                c.UpdatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert access inventory snapshot capture: %w", err)
	}

	return nil
}

// Update writes lifecycle fields on a non-terminal capture. Terminal rows
// (SUCCESS / FAILED) are immutable: the WHERE clause rejects them so a stale
// writer cannot overwrite a completed capture.
func (c *AccessInventorySnapshotCapture) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE access_inventory_snapshot_captures
SET
    status = @status,
    principals_captured_count = @principals_captured_count,
    resources_captured_count = @resources_captured_count,
    grants_captured_count = @grants_captured_count,
    error = @error,
    started_at = @started_at,
    completed_at = @completed_at,
    updated_at = @updated_at
WHERE
    %s
    AND id = @id
    AND status IN (@queued_status, @running_status)
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":                        c.ID,
		"status":                    c.Status,
		"principals_captured_count": c.PrincipalsCapturedCount,
		"resources_captured_count":  c.ResourcesCapturedCount,
		"grants_captured_count":     c.GrantsCapturedCount,
		"error":                     c.Error,
		"started_at":                c.StartedAt,
		"completed_at":              c.CompletedAt,
		"updated_at":                c.UpdatedAt,
		"queued_status":             AccessInventorySnapshotCaptureStatusQueued,
		"running_status":            AccessInventorySnapshotCaptureStatusRunning,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update access inventory snapshot capture: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (c *AccessInventorySnapshotCapture) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
DELETE FROM access_inventory_snapshot_captures
WHERE
    %s
    AND id = @id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": c.ID}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot delete access inventory snapshot capture: %w", err)
	}

	return nil
}

// LoadNextQueuedForUpdateSkipLocked is intentionally cross-tenant: the
// background worker claims the next available capture regardless of tenant.
// The caller builds a Scope with NewScopeFromObjectID for later scoped writes.
//
// Only one capture may be in flight per snapshot_id: a queued row is skipped
// while another capture for that snapshot is RUNNING, or while an older QUEUED
// row for the same snapshot still exists.
func (c *AccessInventorySnapshotCapture) LoadNextQueuedForUpdateSkipLocked(
	ctx context.Context,
	conn pg.Tx,
) error {
	q := `
SELECT
    id,
    organization_id,
    snapshot_id,
    status,
    principals_captured_count,
    resources_captured_count,
    grants_captured_count,
    error,
    started_at,
    completed_at,
    created_at,
    updated_at
FROM access_inventory_snapshot_captures candidate
WHERE
    candidate.status = @queued_status
    AND NOT EXISTS (
        SELECT 1
        FROM access_inventory_snapshot_captures other
        WHERE
            other.snapshot_id = candidate.snapshot_id
            AND (
                other.status = @running_status
                OR (
                    other.status = @queued_status
                    AND (other.created_at, other.id) < (candidate.created_at, candidate.id)
                )
            )
    )
ORDER BY candidate.created_at ASC, candidate.id ASC
LIMIT 1
FOR UPDATE OF candidate SKIP LOCKED
`
	args := pgx.StrictNamedArgs{
		"queued_status":  AccessInventorySnapshotCaptureStatusQueued,
		"running_status": AccessInventorySnapshotCaptureStatusRunning,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query next queued access inventory snapshot capture: %w", err)
	}

	capture, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AccessInventorySnapshotCapture])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoAccessInventorySnapshotCaptureAvailable
		}

		return fmt.Errorf("cannot collect access inventory snapshot capture: %w", err)
	}

	*c = capture

	return nil
}

// LoadStaleRunningForUpdateSkipLocked locks RUNNING rows whose updated_at is
// older than staleThreshold, skipping rows locked elsewhere. Cross-tenant so
// a recovery worker can sweep all orgs. Limit caps the batch size.
func (cs *AccessInventorySnapshotCaptures) LoadStaleRunningForUpdateSkipLocked(
	ctx context.Context,
	conn pg.Tx,
	staleThreshold time.Time,
	limit int,
) error {
	q := `
SELECT
    id,
    organization_id,
    snapshot_id,
    status,
    principals_captured_count,
    resources_captured_count,
    grants_captured_count,
    error,
    started_at,
    completed_at,
    created_at,
    updated_at
FROM access_inventory_snapshot_captures
WHERE
    status = @running_status
    AND updated_at < @stale_threshold
ORDER BY updated_at ASC, id ASC
LIMIT @limit
FOR UPDATE SKIP LOCKED
`
	args := pgx.StrictNamedArgs{
		"running_status":  AccessInventorySnapshotCaptureStatusRunning,
		"stale_threshold": staleThreshold,
		"limit":           limit,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query stale access inventory snapshot captures: %w", err)
	}

	captures, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[AccessInventorySnapshotCapture])
	if err != nil {
		return fmt.Errorf("cannot collect stale access inventory snapshot captures: %w", err)
	}

	*cs = captures

	return nil
}
