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

package console_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func TestAsset_InventoryRecentlyDiscoveredFilter(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID()
	manualID := createManualAsset(t, owner, "Manual laptop")

	connectorID := factory.CreateConnector(owner)
	accountID := factory.CreateConnectorAccount(owner, connectorID)
	connectorGID := gid.MustParseGID(connectorID)
	accountGID := gid.MustParseGID(accountID)

	syncStarted := time.Now().UTC().Add(-time.Hour)
	oldID := insertInventoryAssetCreatedAt(
		t,
		orgID,
		connectorGID,
		"Old instance",
		syncStarted.Add(-time.Hour),
	)
	insertAssetSyncAt(t, orgID, accountGID, coredata.AssetSyncStatusSucceeded, syncStarted)
	newID := insertInventoryAssetCreatedAt(
		t,
		orgID,
		connectorGID,
		"New instance",
		syncStarted.Add(time.Minute),
	)
	setAssetInventoryEnabled(t, orgID, true)

	unfiltered := loadInventoryLists(t, owner)
	assert.ElementsMatch(
		t,
		[]string{manualID, oldID, newID},
		idsOf(unfiltered.Node.InventoryAssets.Edges),
	)

	recent := loadInventoryListsWithFilter(t, owner, inventoryListFilter{
		RecentlyDiscovered: true,
	})
	assert.ElementsMatch(t, []string{newID}, idsOf(recent.Node.InventoryAssets.Edges))
	assert.Equal(t, 1, recent.Node.InventoryAssets.TotalCount)
	assert.Empty(t, recent.Node.DeactivatedAssets.Edges)

	since := loadRecentlyDiscoveredSince(t, owner)
	require.NotNil(t, since)
	assert.WithinDuration(t, syncStarted, *since, time.Second)
}

func TestAsset_InventoryRecentlyDiscoveredFilter_NoSuccessfulSync(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID()
	connectorID := factory.CreateConnector(owner)
	insertInventoryAsset(
		t,
		orgID,
		gid.MustParseGID(connectorID),
		"Discovered instance",
		coredata.AssetStatusActive,
	)
	setAssetInventoryEnabled(t, orgID, true)

	recent := loadInventoryListsWithFilter(t, owner, inventoryListFilter{
		RecentlyDiscovered: true,
	})
	assert.Empty(t, recent.Node.InventoryAssets.Edges)
	assert.Equal(t, 0, recent.Node.InventoryAssets.TotalCount)
	assert.Nil(t, loadRecentlyDiscoveredSince(t, owner))
}

func insertInventoryAssetCreatedAt(
	t *testing.T,
	orgID gid.GID,
	connectorID gid.GID,
	name string,
	createdAt time.Time,
) string {
	t.Helper()

	id := insertInventoryAsset(t, orgID, connectorID, name, coredata.AssetStatusActive)
	err := test.PGClient(t).WithConn(
		t.Context(),
		func(ctx context.Context, conn pg.Querier) error {
			_, err := conn.Exec(
				ctx,
				`UPDATE assets SET created_at = $1, last_seen_at = $1 WHERE id = $2`,
				createdAt,
				id,
			)

			return err
		},
	)
	require.NoError(t, err)

	return id
}

func insertAssetSyncAt(
	t *testing.T,
	orgID gid.GID,
	accountID gid.GID,
	status coredata.AssetSyncStatus,
	startedAt time.Time,
) {
	t.Helper()

	syncID := gid.New(orgID.TenantID(), coredata.AssetSyncEntityType)
	completedAt := startedAt.Add(time.Minute)

	err := test.PGClient(t).WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(
			ctx,
			`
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
    $1, $2, $3, $4, $5, NULL, '{}', 1, $6, $7, $6, $7
)
`,
			syncID,
			orgID.TenantID(),
			orgID,
			accountID,
			status,
			startedAt,
			completedAt,
		)

		return err
	})
	require.NoError(t, err)
}

func loadRecentlyDiscoveredSince(t *testing.T, client *testutil.Client) *time.Time {
	t.Helper()

	const operation = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					recentlyDiscoveredSince
				}
			}
		}
	`

	var result struct {
		Node struct {
			RecentlyDiscoveredSince *time.Time `json:"recentlyDiscoveredSince"`
		} `json:"node"`
	}

	err := client.Execute(operation, map[string]any{
		"id": client.GetOrganizationID().String(),
	}, &result)
	require.NoError(t, err)

	return result.Node.RecentlyDiscoveredSince
}
