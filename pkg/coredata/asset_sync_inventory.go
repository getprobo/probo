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

// InventoryAssetSync is the sync row the register shows, with the times
// the tooltip chooses from.
type InventoryAssetSync struct {
	Status    AssetSyncStatus `db:"status"`
	CreatedAt time.Time       `db:"created_at"`
	UpdatedAt time.Time       `db:"updated_at"`
}

// ShownAt is the time next to this status. Queued and running use the
// creation time. Running has no later timestamp of its own: a row inserted
// already running shares that instant with started_at. A finished sync
// uses the update time.
func (s InventoryAssetSync) ShownAt() time.Time {
	switch s.Status {
	case AssetSyncStatusSucceeded, AssetSyncStatusFailed:
		return s.UpdatedAt
	default:
		return s.CreatedAt
	}
}

// RollupAssetSyncStatus is the status the register shows. A running sync
// wins over a queued one. When nothing is open, the latest completed sync
// is the result. No syncs at all returns nil.
func RollupAssetSyncStatus(
	running int,
	queued int,
	latestCompleted *AssetSyncStatus,
) *AssetSyncStatus {
	if running > 0 {
		status := AssetSyncStatusRunning

		return &status
	}

	if queued > 0 {
		status := AssetSyncStatusQueued

		return &status
	}

	return latestCompleted
}

// LoadInventoryAssetSync reads the register's sync rollup and the times
// on that row. Running wins over queued. When nothing is open, this is
// the latest completed sync. No syncs at all returns nil.
func LoadInventoryAssetSync(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) (*InventoryAssetSync, error) {
	q := `
SELECT
    status,
    created_at,
    updated_at
FROM
    asset_syncs
WHERE
    %s
    AND organization_id = @organization_id
ORDER BY
    CASE status
        WHEN @running_status::asset_sync_status THEN 0
        WHEN @queued_status::asset_sync_status THEN 1
        ELSE 2
    END ASC,
    CASE
        WHEN status IN (
            @succeeded_status::asset_sync_status,
            @failed_status::asset_sync_status
        ) THEN completed_at
    END DESC NULLS LAST,
    CASE
        WHEN status IN (
            @succeeded_status::asset_sync_status,
            @failed_status::asset_sync_status
        ) THEN updated_at
    END DESC,
    created_at DESC,
    id DESC
LIMIT 1
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id":  organizationID,
		"running_status":   AssetSyncStatusRunning,
		"queued_status":    AssetSyncStatusQueued,
		"succeeded_status": AssetSyncStatusSucceeded,
		"failed_status":    AssetSyncStatusFailed,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query inventory asset sync: %w", err)
	}

	sync, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[InventoryAssetSync])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("cannot collect inventory asset sync: %w", err)
	}

	return &sync, nil
}

// LoadLastSuccessfulAssetSyncStartedAt is the start of the organization's
// latest succeeded sync. Nil when none have succeeded. Recently discovered
// rows are those written at or after this instant.
func LoadLastSuccessfulAssetSyncStartedAt(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) (*time.Time, error) {
	q := `
SELECT
    started_at
FROM
    asset_syncs
WHERE
    %s
    AND organization_id = @organization_id
    AND status = @succeeded_status::asset_sync_status
ORDER BY
    completed_at DESC NULLS LAST,
    updated_at DESC,
    id DESC
LIMIT 1
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id":  organizationID,
		"succeeded_status": AssetSyncStatusSucceeded,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query last successful asset sync: %w", err)
	}

	startedAt, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[time.Time])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("cannot collect last successful asset sync: %w", err)
	}

	return &startedAt, nil
}
