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

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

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

// LoadInventoryAssetSyncStatus reads the register's sync rollup.
func LoadInventoryAssetSyncStatus(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) (*AssetSyncStatus, error) {
	running, queued, err := countOpenAssetSyncs(ctx, conn, scope, organizationID)
	if err != nil {
		return nil, err
	}

	latest, err := loadLatestCompletedAssetSyncStatus(ctx, conn, scope, organizationID)
	if err != nil {
		return nil, err
	}

	return RollupAssetSyncStatus(running, queued, latest), nil
}

func countOpenAssetSyncs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) (int, int, error) {
	q := `
SELECT
    COUNT(*) FILTER (WHERE status = @running_status::asset_sync_status),
    COUNT(*) FILTER (WHERE status = @queued_status::asset_sync_status)
FROM
    asset_syncs
WHERE
    %s
    AND organization_id = @organization_id
    AND status IN (
        @running_status::asset_sync_status,
        @queued_status::asset_sync_status
    )
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"running_status":  AssetSyncStatusRunning,
		"queued_status":   AssetSyncStatusQueued,
	}
	maps.Copy(args, scope.SQLArguments())

	var (
		running int
		queued  int
	)

	if err := conn.QueryRow(ctx, q, args).Scan(&running, &queued); err != nil {
		return 0, 0, fmt.Errorf("cannot count open asset syncs: %w", err)
	}

	return running, queued, nil
}

func loadLatestCompletedAssetSyncStatus(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) (*AssetSyncStatus, error) {
	q := `
SELECT
    status
FROM
    asset_syncs
WHERE
    %s
    AND organization_id = @organization_id
    AND status IN (
        @succeeded_status::asset_sync_status,
        @failed_status::asset_sync_status
    )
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
		"failed_status":    AssetSyncStatusFailed,
	}
	maps.Copy(args, scope.SQLArguments())

	var status AssetSyncStatus

	err := conn.QueryRow(ctx, q, args).Scan(&status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("cannot query latest asset sync: %w", err)
	}

	return &status, nil
}
