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
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

type (
	// AssetSyncRequestCounts is the outcome of asking the worker to sync
	// an organization's accounts now.
	AssetSyncRequestCounts struct {
		Requested      int
		AlreadyQueued  int
		AlreadyRunning int
	}

	assetSyncAccountRow struct {
		ID gid.GID `db:"id"`
	}
)

// RequestAssetSyncs inserts one queued asset sync for each account of
// the given providers that does not already have a queued or running
// sync. The worker claims that row, including when the latest sync
// finished inside the usual interval. A second request does not insert
// another row. An empty provider list queues nothing.
func RequestAssetSyncs(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	organizationID gid.GID,
	providers []ConnectorProvider,
) (AssetSyncRequestCounts, error) {
	if len(providers) == 0 {
		return AssetSyncRequestCounts{}, nil
	}

	accounts, err := loadAssetSyncAccountsForUpdate(ctx, conn, scope, organizationID, providers)
	if err != nil {
		return AssetSyncRequestCounts{}, err
	}

	if len(accounts) == 0 {
		return AssetSyncRequestCounts{}, nil
	}

	open, err := loadOpenAssetSyncStatuses(ctx, conn, scope, accountIDs(accounts))
	if err != nil {
		return AssetSyncRequestCounts{}, err
	}

	counts := AssetSyncRequestCounts{}
	toQueue := make([]gid.GID, 0, len(accounts))

	for _, account := range accounts {
		switch open[account.ID] {
		case AssetSyncStatusQueued:
			counts.AlreadyQueued++
		case AssetSyncStatusRunning:
			counts.AlreadyRunning++
		default:
			toQueue = append(toQueue, account.ID)
		}
	}

	if len(toQueue) == 0 {
		return counts, nil
	}

	if err := insertQueuedAssetSyncs(ctx, conn, scope, organizationID, toQueue); err != nil {
		return AssetSyncRequestCounts{}, err
	}

	counts.Requested = len(toQueue)

	return counts, nil
}

func insertQueuedAssetSyncs(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	organizationID gid.GID,
	accountIDs []gid.GID,
) error {
	now := time.Now()
	ids := make([]string, len(accountIDs))
	connectorAccountIDs := make([]string, len(accountIDs))

	for i, accountID := range accountIDs {
		ids[i] = gid.New(organizationID.TenantID(), AssetSyncEntityType).String()
		connectorAccountIDs[i] = accountID.String()
	}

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
)
SELECT
    id,
    @tenant_id,
    @organization_id,
    connector_account_id,
    @status::asset_sync_status,
    NULL,
    @completed_kinds::text[],
    @attempt_number,
    @started_at,
    NULL,
    @created_at,
    @updated_at
FROM unnest(
    @ids::text[],
    @connector_account_ids::text[]
) AS queued(
    id,
    connector_account_id
)
`
	args := pgx.StrictNamedArgs{
		"tenant_id":             scope.GetTenantID(),
		"organization_id":       organizationID,
		"status":                AssetSyncStatusQueued,
		"completed_kinds":       AssetSyncCompletedKinds(nil),
		"attempt_number":        1,
		"started_at":            now,
		"created_at":            now,
		"updated_at":            now,
		"ids":                   ids,
		"connector_account_ids": connectorAccountIDs,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot queue asset sync: %w", err)
	}

	return nil
}

func loadAssetSyncAccountsForUpdate(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	organizationID gid.GID,
	providers []ConnectorProvider,
) ([]assetSyncAccountRow, error) {
	q := `
SELECT
    id
FROM
    connector_accounts
WHERE
    %s
    AND organization_id = @organization_id
    AND connector_id IN (
        SELECT
            id
        FROM
            connectors
        WHERE
            %s
            AND organization_id = @organization_id
            AND provider = ANY(@providers::connector_provider[])
    )
ORDER BY
    id
FOR UPDATE
`
	q = fmt.Sprintf(q, scope.SQLFragment(), scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"providers":       connectorProviderStrings(providers),
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query connector accounts for asset sync: %w", err)
	}

	accounts, err := pgx.CollectRows(rows, pgx.RowToStructByName[assetSyncAccountRow])
	if err != nil {
		return nil, fmt.Errorf("cannot collect connector accounts for asset sync: %w", err)
	}

	return accounts, nil
}

func loadOpenAssetSyncStatuses(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	accountIDs []gid.GID,
) (map[gid.GID]AssetSyncStatus, error) {
	q := `
SELECT
    connector_account_id,
    status
FROM
    asset_syncs
WHERE
    %s
    AND connector_account_id = ANY(@account_ids::text[])
    AND status IN (
        @queued_status::asset_sync_status,
        @running_status::asset_sync_status
    )
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"account_ids":    accountIDs,
		"queued_status":  AssetSyncStatusQueued,
		"running_status": AssetSyncStatusRunning,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query open asset syncs: %w", err)
	}
	defer rows.Close()

	open := map[gid.GID]AssetSyncStatus{}

	for rows.Next() {
		var accountID gid.GID

		var status AssetSyncStatus

		if err := rows.Scan(&accountID, &status); err != nil {
			return nil, fmt.Errorf("cannot scan open asset sync: %w", err)
		}

		// An in-progress sync wins over a queued row for the same account.
		if open[accountID] == AssetSyncStatusRunning {
			continue
		}

		open[accountID] = status
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate open asset syncs: %w", err)
	}

	return open, nil
}

func accountIDs(accounts []assetSyncAccountRow) []gid.GID {
	ids := make([]gid.GID, len(accounts))
	for i, account := range accounts {
		ids[i] = account.ID
	}

	return ids
}
