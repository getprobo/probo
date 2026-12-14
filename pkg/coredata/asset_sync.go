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
)

type (
	AssetSync struct {
		ID                 gid.GID                 `db:"id"`
		TenantID           gid.TenantID            `db:"tenant_id"`
		OrganizationID     gid.GID                 `db:"organization_id"`
		ConnectorAccountID gid.GID                 `db:"connector_account_id"`
		Status             AssetSyncStatus         `db:"status"`
		Error              *string                 `db:"error"`
		CompletedKinds     AssetSyncCompletedKinds `db:"completed_kinds"`
		AttemptNumber      int                     `db:"attempt_number"`
		StartedAt          time.Time               `db:"started_at"`
		CompletedAt        *time.Time              `db:"completed_at"`
		CreatedAt          time.Time               `db:"created_at"`
		UpdatedAt          time.Time               `db:"updated_at"`
	}
)

func (y *AssetSync) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO asset_syncs (
    id,
    tenant_id,
    organization_id,
    connector_account_id,
    status,
    error,
    completed_kinds,
    attempt_number,
    started_at,
    completed_at,
    created_at,
    updated_at
) VALUES (
    @id,
    @tenant_id,
    @organization_id,
    @connector_account_id,
    @status,
    @error,
    @completed_kinds::text[],
    @attempt_number,
    @started_at,
    @completed_at,
    @created_at,
    @updated_at
)
`

	args := pgx.StrictNamedArgs{
		"id":                   y.ID,
		"tenant_id":            scope.GetTenantID(),
		"organization_id":      y.OrganizationID,
		"connector_account_id": y.ConnectorAccountID,
		"status":               y.Status,
		"error":                y.Error,
		"completed_kinds":      y.CompletedKinds,
		"attempt_number":       y.AttemptNumber,
		"started_at":           y.StartedAt,
		"completed_at":         y.CompletedAt,
		"created_at":           y.CreatedAt,
		"updated_at":           y.UpdatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert asset sync: %w", err)
	}

	return nil
}

func (y *AssetSync) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	id gid.GID,
) error {
	row, err := queryAssetSync(
		ctx,
		conn,
		scope,
		"AND id = @id",
		pgx.StrictNamedArgs{"id": id},
		"cannot query asset sync",
		"cannot collect asset sync",
	)
	if err != nil {
		return err
	}

	*y = row

	return nil
}

func (y *AssetSync) LoadLatestByConnectorAccountID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	accountID gid.GID,
) error {
	row, err := queryAssetSync(
		ctx,
		conn,
		scope,
		"AND connector_account_id = @connector_account_id ORDER BY created_at DESC",
		pgx.StrictNamedArgs{"connector_account_id": accountID},
		"cannot query latest asset sync",
		"cannot collect latest asset sync",
	)
	if err != nil {
		return err
	}

	*y = row

	return nil
}

// LoadNextQueuedForUpdateSkipLocked locks the oldest refresh row whose
// organization has asset inventory enabled. onlyAccount restricts the
// claim to one account.
func (y *AssetSync) LoadNextQueuedForUpdateSkipLocked(
	ctx context.Context,
	conn pg.Tx,
	onlyAccount *gid.GID,
) error {
	args := pgx.StrictNamedArgs{
		"queued_status":           AssetSyncStatusQueued,
		"asset_inventory_enabled": true,
		"only_account_id":         onlyAccount,
	}

	q := `
SELECT
    s.id,
    s.tenant_id,
    s.organization_id,
    s.connector_account_id,
    s.status,
    s.error,
    s.completed_kinds,
    s.attempt_number,
    s.started_at,
    s.completed_at,
    s.created_at,
    s.updated_at
FROM
    asset_syncs s
    INNER JOIN organizations o ON o.id = s.organization_id
WHERE
    s.status = @queued_status::asset_sync_status
    AND o.asset_inventory_enabled = @asset_inventory_enabled
    AND (
        @only_account_id::text IS NULL
        OR s.connector_account_id = @only_account_id
    )
ORDER BY
    s.created_at ASC
LIMIT 1
FOR UPDATE OF s SKIP LOCKED
`

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query queued asset sync: %w", err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AssetSync])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect queued asset sync: %w", err)
	}

	*y = row

	return nil
}

// ClaimQueued marks a queued refresh running and records when the
// worker took it. False means another worker took it.
func (y *AssetSync) ClaimQueued(
	ctx context.Context,
	conn pg.Tx,
	startedAt time.Time,
) (bool, error) {
	q := `
UPDATE
    asset_syncs
SET
    status = @running_status::asset_sync_status,
    started_at = @started_at,
    updated_at = @updated_at
WHERE
    id = @id
    AND status = @queued_status::asset_sync_status
`

	args := pgx.StrictNamedArgs{
		"id":             y.ID,
		"queued_status":  AssetSyncStatusQueued,
		"running_status": AssetSyncStatusRunning,
		"started_at":     startedAt,
		"updated_at":     startedAt,
	}

	tag, err := conn.Exec(ctx, q, args)
	if err != nil {
		return false, fmt.Errorf("cannot claim queued asset sync: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return false, nil
	}

	y.Status = AssetSyncStatusRunning
	y.StartedAt = startedAt
	y.UpdatedAt = startedAt

	return true, nil
}

// FinishIfRunning records the outcome when the sync is still running.
// A stale sweep may have failed it already; false leaves that row alone.
func (y *AssetSync) FinishIfRunning(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	status AssetSyncStatus,
	syncErr *string,
	completedKinds AssetSyncCompletedKinds,
	completedAt time.Time,
) (bool, error) {
	q := `
UPDATE asset_syncs
SET
    status = @status,
    error = @error,
    completed_kinds = @completed_kinds::text[],
    completed_at = @completed_at,
    updated_at = @updated_at
WHERE
    %s
    AND id = @id
    AND status = @running_status::asset_sync_status
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":              y.ID,
		"status":          status,
		"running_status":  AssetSyncStatusRunning,
		"error":           syncErr,
		"completed_kinds": completedKinds,
		"completed_at":    completedAt,
		"updated_at":      completedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	tag, err := conn.Exec(ctx, q, args)
	if err != nil {
		return false, fmt.Errorf("cannot finish asset sync: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return false, nil
	}

	y.Status = status
	y.Error = syncErr
	y.CompletedKinds = completedKinds
	y.CompletedAt = &completedAt
	y.UpdatedAt = completedAt

	return true, nil
}

// FailStaleAssetSyncs fails running syncs that started at or before
// staleBefore. A refresh row still waiting to be claimed is left alone;
// its clock starts when the worker claims it. onlyAccount limits the
// sweep to one account.
func FailStaleAssetSyncs(
	ctx context.Context,
	conn pg.Tx,
	staleBefore time.Time,
	message string,
	onlyAccount *gid.GID,
) ([]AssetSync, error) {
	now := time.Now()
	args := pgx.StrictNamedArgs{
		"failed_status":        AssetSyncStatusFailed,
		"running_status":       AssetSyncStatusRunning,
		"error":                message,
		"completed_at":         now,
		"updated_at":           now,
		"stale_before":         staleBefore,
		"connector_account_id": onlyAccount,
	}

	q := `
UPDATE asset_syncs
SET
    status = @failed_status::asset_sync_status,
    error = @error,
    completed_at = @completed_at,
    updated_at = @updated_at
WHERE
    status = @running_status::asset_sync_status
    AND started_at <= @stale_before
    AND (
        @connector_account_id::text IS NULL
        OR connector_account_id = @connector_account_id
    )
RETURNING
    id,
    tenant_id,
    organization_id,
    connector_account_id,
    status,
    error,
    completed_kinds,
    attempt_number,
    started_at,
    completed_at,
    created_at,
    updated_at
`

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query stale asset syncs: %w", err)
	}

	syncs, err := pgx.CollectRows(rows, pgx.RowToStructByName[AssetSync])
	if err != nil {
		return nil, fmt.Errorf("cannot collect stale asset syncs: %w", err)
	}

	return syncs, nil
}

func queryAssetSync(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	where string,
	args pgx.StrictNamedArgs,
	queryErr string,
	collectErr string,
) (AssetSync, error) {
	q := `
SELECT
    id,
    tenant_id,
    organization_id,
    connector_account_id,
    status,
    error,
    completed_kinds,
    attempt_number,
    started_at,
    completed_at,
    created_at,
    updated_at
FROM
    asset_syncs
WHERE
    %s
    %s
LIMIT 1
`
	q = fmt.Sprintf(q, scope.SQLFragment(), where)
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return AssetSync{}, fmt.Errorf("%s: %w", queryErr, err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AssetSync])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AssetSync{}, ErrResourceNotFound
		}

		return AssetSync{}, fmt.Errorf("%s: %w", collectErr, err)
	}

	return row, nil
}
