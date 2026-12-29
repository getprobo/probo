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

func TestAsset_RefreshInventory_Permissions(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	employee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)

	assert.True(t, canRefreshAssetInventory(t, owner))
	assert.True(t, canRefreshAssetInventory(t, admin))
	assert.False(t, canRefreshAssetInventory(t, viewer))
	assert.False(t, canRefreshAssetInventory(t, employee))
}

func TestAsset_RefreshInventory_QueuesRecentAccount(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	employee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
	orgID := owner.GetOrganizationID()

	awsAccountID := gid.MustParseGID(factory.CreateConnectorAccount(
		owner,
		factory.CreateConnector(owner),
		factory.Attrs{"externalAccountId": "222222222222"},
	))
	gcpAccountID := gid.MustParseGID(factory.CreateConnectorAccount(
		owner,
		factory.CreateConnector(owner, factory.Attrs{"provider": "GCP"}),
		factory.Attrs{"externalAccountId": "123456789012"},
	))

	insertAssetSync(t, orgID, awsAccountID, coredata.AssetSyncStatusSucceeded)
	insertAssetSync(t, orgID, gcpAccountID, coredata.AssetSyncStatusSucceeded)
	setAssetInventoryEnabled(t, orgID, true)

	err := viewer.ExecuteShouldFail(refreshAssetInventoryMutation, refreshAssetInventoryVars(orgID))
	testutil.RequireForbiddenError(t, err)
	err = employee.ExecuteShouldFail(refreshAssetInventoryMutation, refreshAssetInventoryVars(orgID))
	testutil.RequireForbiddenError(t, err)
	assert.Equal(t, 0, loadAccountSyncState(t, awsAccountID).Queued)

	var result refreshAssetInventoryResult
	require.NoError(t, admin.Execute(
		refreshAssetInventoryMutation,
		refreshAssetInventoryVars(orgID),
		&result,
	))
	assert.Equal(t, orgID.String(), result.RefreshAssetInventory.Organization.ID)

	aws := loadAccountSyncState(t, awsAccountID)
	assert.Equal(t, 2, aws.Total)

	gcp := loadAccountSyncState(t, gcpAccountID)
	assert.Equal(t, 2, gcp.Total)

	// Re-read: the worker can claim or finish the queued row before
	// the second refresh. A running sync is refused; a finished one
	// is queued again.
	aws = loadAccountSyncState(t, awsAccountID)
	if aws.Queued != 1 {
		return
	}

	err = owner.Execute(
		refreshAssetInventoryMutation,
		refreshAssetInventoryVars(orgID),
		&refreshAssetInventoryResult{},
	)
	again := loadAccountSyncState(t, awsAccountID)

	if err != nil {
		require.Equal(t, 0, again.Queued)
		testutil.RequireConflictError(t, err)
		assert.Equal(t, 2, again.Total)

		return
	}

	assert.LessOrEqual(t, again.Queued, 1)
	assert.LessOrEqual(t, again.Running, 1)
	assert.LessOrEqual(t, again.Queued+again.Running, 1)
}

func TestAsset_RefreshInventory_RefusesRunningSync(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID()
	accountID := gid.MustParseGID(factory.CreateConnectorAccount(
		owner,
		factory.CreateConnector(owner),
		factory.Attrs{"externalAccountId": "333333333333"},
	))
	// The connector's role ARN is enabled as its own account. Refresh
	// conflicts only when every AWS account already has a running sync.
	for _, id := range awsConnectorAccountIDs(t, orgID) {
		insertAssetSync(t, orgID, id, coredata.AssetSyncStatusRunning)
	}

	setAssetInventoryEnabled(t, orgID, true)

	err := owner.ExecuteShouldFail(refreshAssetInventoryMutation, refreshAssetInventoryVars(orgID))
	testutil.RequireConflictError(t, err, "a running sync must be refused")

	state := loadAccountSyncState(t, accountID)
	assert.Equal(t, 0, state.Queued)
	assert.Equal(t, 1, state.Total)
	assert.Equal(t, 1, state.Running)
}

func TestAsset_RefreshInventory_RefusesWhenNoAccount(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID()
	setAssetInventoryEnabled(t, orgID, true)

	err := owner.ExecuteShouldFail(refreshAssetInventoryMutation, refreshAssetInventoryVars(orgID))
	testutil.RequireErrorCode(t, err, "INVALID", "an organization with no syncable account must be refused")
}

func TestAsset_RefreshInventory_RefusesWhenInventoryDisabled(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID()
	accountID := gid.MustParseGID(factory.CreateConnectorAccount(
		owner,
		factory.CreateConnector(owner),
		factory.Attrs{"externalAccountId": "444444444444"},
	))

	err := owner.ExecuteShouldFail(refreshAssetInventoryMutation, refreshAssetInventoryVars(orgID))
	testutil.RequireForbiddenError(t, err, "inventory flag off must be refused")

	state := loadAccountSyncState(t, accountID)
	assert.Equal(t, 0, state.Queued)
	assert.Equal(t, 0, state.Total)
}

const refreshAssetInventoryMutation = `
	mutation($input: RefreshAssetInventoryInput!) {
		refreshAssetInventory(input: $input) {
			organization { id }
		}
	}
`

func refreshAssetInventoryVars(orgID gid.GID) map[string]any {
	return map[string]any{
		"input": map[string]any{
			"organizationId": orgID.String(),
		},
	}
}

type refreshAssetInventoryResult struct {
	RefreshAssetInventory struct {
		Organization struct {
			ID string `json:"id"`
		} `json:"organization"`
	} `json:"refreshAssetInventory"`
}

func canRefreshAssetInventory(t *testing.T, client *testutil.Client) bool {
	t.Helper()

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					canRefreshAssetInventory: permission(action: "core:asset:refresh")
				}
			}
		}
	`

	var result struct {
		Node struct {
			CanRefreshAssetInventory bool `json:"canRefreshAssetInventory"`
		} `json:"node"`
	}

	require.NoError(t, client.Execute(query, map[string]any{
		"id": client.GetOrganizationID().String(),
	}, &result))

	return result.Node.CanRefreshAssetInventory
}

type accountSyncState struct {
	Total   int
	Running int
	Queued  int
}

func loadAccountSyncState(t *testing.T, accountID gid.GID) accountSyncState {
	t.Helper()

	var state accountSyncState

	err := test.PGClient(t).WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return conn.QueryRow(
			ctx,
			`
SELECT
    COUNT(*),
    COUNT(*) FILTER (WHERE status = 'RUNNING'),
    COUNT(*) FILTER (WHERE status = 'QUEUED')
FROM
    asset_syncs
WHERE
    connector_account_id = $1
`,
			accountID,
		).Scan(&state.Total, &state.Running, &state.Queued)
	})
	require.NoError(t, err)

	return state
}

func awsConnectorAccountIDs(t *testing.T, orgID gid.GID) []gid.GID {
	t.Helper()

	var ids []gid.GID

	err := test.PGClient(t).WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		rows, err := conn.Query(
			ctx,
			`
SELECT
    a.id
FROM
    connector_accounts a
    INNER JOIN connectors c ON c.id = a.connector_id
WHERE
    a.organization_id = $1
    AND c.provider = 'AWS'
ORDER BY
    a.id
`,
			orgID,
		)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var id gid.GID
			if err := rows.Scan(&id); err != nil {
				return err
			}

			ids = append(ids, id)
		}

		return rows.Err()
	})
	require.NoError(t, err)
	require.NotEmpty(t, ids)

	return ids
}

func insertAssetSync(
	t *testing.T,
	orgID gid.GID,
	accountID gid.GID,
	status coredata.AssetSyncStatus,
) {
	t.Helper()

	now := time.Now().UTC()
	syncID := gid.New(orgID.TenantID(), coredata.AssetSyncEntityType)

	var completedAt *time.Time
	if status != coredata.AssetSyncStatusRunning {
		completedAt = &now
	}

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
    $1, $2, $3, $4, $5, NULL, '{}', 1, $6, $7, $6, $6
)
`,
			syncID,
			orgID.TenantID(),
			orgID,
			accountID,
			status,
			now,
			completedAt,
		)

		return err
	})
	require.NoError(t, err)
}
