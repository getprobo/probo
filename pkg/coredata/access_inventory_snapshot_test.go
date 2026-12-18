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

package coredata_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

var accessInventorySnapshotCaptureClaimQueueMu sync.Mutex

func lockAccessInventorySnapshotCaptureClaimQueue(t *testing.T) {
	t.Helper()
	accessInventorySnapshotCaptureClaimQueueMu.Lock()
	t.Cleanup(accessInventorySnapshotCaptureClaimQueueMu.Unlock)
}

func insertAccessInventorySnapshot(
	t *testing.T,
	ctx context.Context,
	client *pg.Client,
	fx accessInventoryFixture,
	name string,
	now time.Time,
) gid.GID {
	t.Helper()

	tenantID := fx.scope.GetTenantID()
	snapshotID := gid.New(tenantID, coredata.AccessInventorySnapshotEntityType)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		snapshot := &coredata.AccessInventorySnapshot{
			ID:             snapshotID,
			OrganizationID: fx.organizationID,
			Name:           name,
			CreatedAt:      now,
			UpdatedAt:      now,
		}

		return snapshot.Insert(ctx, tx, fx.scope)
	}))

	t.Cleanup(func() {
		_ = client.WithTx(context.Background(), func(ctx context.Context, tx pg.Tx) error {
			_, err := tx.Exec(ctx, `DELETE FROM access_inventory_snapshots WHERE id = $1`, snapshotID)

			return err
		})
	})

	return snapshotID
}

func insertAccessInventorySnapshotCapture(
	t *testing.T,
	ctx context.Context,
	client *pg.Client,
	fx accessInventoryFixture,
	snapshotID gid.GID,
	status coredata.AccessInventorySnapshotCaptureStatus,
	updatedAt time.Time,
) gid.GID {
	t.Helper()

	tenantID := fx.scope.GetTenantID()
	captureID := gid.New(tenantID, coredata.AccessInventorySnapshotCaptureEntityType)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		capture := &coredata.AccessInventorySnapshotCapture{
			ID:             captureID,
			OrganizationID: fx.organizationID,
			SnapshotID:     snapshotID,
			Status:         status,
			CreatedAt:      updatedAt,
			UpdatedAt:      updatedAt,
		}

		return capture.Insert(ctx, tx, fx.scope)
	}))

	return captureID
}

func drainInFlightAccessInventorySnapshotCaptures(t *testing.T, ctx context.Context, client *pg.Client) {
	t.Helper()

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		_, err := tx.Exec(
			ctx,
			`DELETE FROM access_inventory_snapshot_captures WHERE status IN ('QUEUED', 'RUNNING')`,
		)

		return err
	}))
}

func seedLiveInventoryForSnapshot(
	t *testing.T,
	ctx context.Context,
	client *pg.Client,
	fx accessInventoryFixture,
) (principalID, resourceID, grantID gid.GID) {
	t.Helper()

	tenantID := fx.scope.GetTenantID()
	now := time.Now().UTC().Truncate(time.Millisecond)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		principal := &coredata.AccessInventoryPrincipal{
			ID:                   gid.New(tenantID, coredata.AccessInventoryPrincipalEntityType),
			OrganizationID:       fx.organizationID,
			AccessReviewSourceID: fx.sourceID,
			PrincipalKey:         "snapshot@example.com|ext-snap",
			Email:                "snapshot@example.com",
			FullName:             "Snapshot User",
			ExternalID:           "ext-snap",
			JobTitle:             "Engineer",
			MFAStatus:            coredata.MFAStatusUnknown,
			AuthMethod:           coredata.AccessReviewEntryAuthMethodUnknown,
			AccountType:          coredata.AccessReviewEntryAccountTypeUser,
			FirstSeenAt:          now,
			LastSeenAt:           now,
			CreatedAt:            now,
			UpdatedAt:            now,
		}

		inserted, err := principal.Upsert(ctx, tx, fx.scope)
		if err != nil {
			return err
		}

		require.True(t, inserted)

		principalID = principal.ID

		resource := &coredata.AccessInventoryResource{
			ID:                   gid.New(tenantID, coredata.AccessInventoryResourceEntityType),
			OrganizationID:       fx.organizationID,
			AccessReviewSourceID: fx.sourceID,
			ResourceKey:          "system",
			DisplayName:          "Snapshot Source",
			Kind:                 "system",
			FirstSeenAt:          now,
			LastSeenAt:           now,
			CreatedAt:            now,
			UpdatedAt:            now,
		}

		inserted, err = resource.Upsert(ctx, tx, fx.scope)
		if err != nil {
			return err
		}

		require.True(t, inserted)

		resourceID = resource.ID

		grant := &coredata.AccessInventoryGrant{
			ID:                      gid.New(tenantID, coredata.AccessInventoryGrantEntityType),
			OrganizationID:          fx.organizationID,
			AccessReviewSourceID:    fx.sourceID,
			PrincipalID:             principalID,
			ResourceID:              resourceID,
			PrincipalKey:            "snapshot@example.com|ext-snap",
			ResourceKey:             "system",
			EntitlementKey:          "admin",
			EntitlementDisplayName:  "Admin",
			Presence:                coredata.AccessInventoryGrantPresencePresent,
			ConsecutiveMissingSyncs: 0,
			FirstSeenAt:             now,
			LastSeenAt:              now,
			CreatedAt:               now,
			UpdatedAt:               now,
		}

		inserted, err = grant.Upsert(ctx, tx, fx.scope)
		if err != nil {
			return err
		}

		require.True(t, inserted)

		grantID = grant.ID

		return nil
	}))

	return principalID, resourceID, grantID
}

func TestAccessInventorySnapshot_InsertAndLoadByID(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	ctx := context.Background()
	fx := seedAccessInventoryFixture(t, ctx, client)
	now := time.Now().UTC().Truncate(time.Millisecond)
	note := "quarterly evidence"

	snapshotID := insertAccessInventorySnapshot(t, ctx, client, fx, "Q4 freeze", now)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		snapshot := &coredata.AccessInventorySnapshot{}
		if err := snapshot.LoadByID(ctx, tx, fx.scope, snapshotID); err != nil {
			return err
		}

		assert.Equal(t, "Q4 freeze", snapshot.Name)
		assert.Equal(t, fx.organizationID, snapshot.OrganizationID)
		assert.Nil(t, snapshot.CapturedAt)

		snapshot.Note = &note
		snapshot.UpdatedAt = now.Add(time.Second)

		return snapshot.Update(ctx, tx, fx.scope)
	}))

	require.NoError(t, client.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		snapshot := &coredata.AccessInventorySnapshot{}
		if err := snapshot.LoadByID(ctx, conn, fx.scope, snapshotID); err != nil {
			return err
		}

		require.NotNil(t, snapshot.Note)
		assert.Equal(t, note, *snapshot.Note)

		return nil
	}))
}

func TestAccessInventorySnapshotCapture_LoadNextQueuedForUpdateSkipLocked(t *testing.T) {
	t.Parallel()
	lockAccessInventorySnapshotCaptureClaimQueue(t)

	client := test.PGClient(t)
	ctx := context.Background()
	drainInFlightAccessInventorySnapshotCaptures(t, ctx, client)

	fx := seedAccessInventoryFixture(t, ctx, client)
	createdAt := time.Now().UTC()
	snapshotID := insertAccessInventorySnapshot(t, ctx, client, fx, "claim test", createdAt)
	captureID := insertAccessInventorySnapshotCapture(
		t,
		ctx,
		client,
		fx,
		snapshotID,
		coredata.AccessInventorySnapshotCaptureStatusQueued,
		createdAt,
	)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		claimed := &coredata.AccessInventorySnapshotCapture{}
		if err := claimed.LoadNextQueuedForUpdateSkipLocked(ctx, tx); err != nil {
			return err
		}

		assert.Equal(t, captureID, claimed.ID)
		assert.Equal(t, coredata.AccessInventorySnapshotCaptureStatusQueued, claimed.Status)

		startedAt := createdAt
		claimed.Status = coredata.AccessInventorySnapshotCaptureStatusRunning
		claimed.StartedAt = &startedAt
		claimed.UpdatedAt = createdAt

		scope := coredata.NewScopeFromObjectID(claimed.ID)

		return claimed.Update(ctx, tx, scope)
	}))

	require.NoError(t, client.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		ours := &coredata.AccessInventorySnapshotCapture{}
		if err := ours.LoadByID(ctx, conn, fx.scope, captureID); err != nil {
			return err
		}

		assert.Equal(t, coredata.AccessInventorySnapshotCaptureStatusRunning, ours.Status)

		return nil
	}))
}

func TestAccessInventorySnapshotCapture_LoadStaleRunningForUpdateSkipLocked(t *testing.T) {
	t.Parallel()
	lockAccessInventorySnapshotCaptureClaimQueue(t)

	client := test.PGClient(t)
	ctx := context.Background()
	drainInFlightAccessInventorySnapshotCaptures(t, ctx, client)

	fx := seedAccessInventoryFixture(t, ctx, client)
	staleAt := time.Now().UTC().Add(-time.Hour)
	snapshotID := insertAccessInventorySnapshot(t, ctx, client, fx, "stale test", staleAt)
	captureID := insertAccessInventorySnapshotCapture(
		t,
		ctx,
		client,
		fx,
		snapshotID,
		coredata.AccessInventorySnapshotCaptureStatusRunning,
		staleAt,
	)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		var stale coredata.AccessInventorySnapshotCaptures
		if err := stale.LoadStaleRunningForUpdateSkipLocked(
			ctx,
			tx,
			time.Now().UTC().Add(-30*time.Minute),
			10,
		); err != nil {
			return err
		}

		require.NotEmpty(t, stale)

		found := false

		for _, capture := range stale {
			if capture.ID == captureID {
				found = true
				break
			}
		}

		assert.True(t, found)

		return nil
	}))
}

func TestAccessInventorySnapshot_MaterialiseFromLiveInventory(t *testing.T) {
	t.Parallel()
	// Shares the cross-tenant capture queue with claim tests; drain must not
	// delete this RUNNING row mid-test.
	lockAccessInventorySnapshotCaptureClaimQueue(t)

	client := test.PGClient(t)
	ctx := context.Background()
	fx := seedAccessInventoryFixture(t, ctx, client)
	livePrincipalID, liveResourceID, liveGrantID := seedLiveInventoryForSnapshot(t, ctx, client, fx)

	now := time.Now().UTC().Truncate(time.Millisecond)
	snapshotID := insertAccessInventorySnapshot(t, ctx, client, fx, "materialise", now)
	captureID := insertAccessInventorySnapshotCapture(
		t,
		ctx,
		client,
		fx,
		snapshotID,
		coredata.AccessInventorySnapshotCaptureStatusRunning,
		now,
	)

	var eventCountBefore int

	require.NoError(t, client.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		return conn.QueryRow(
			ctx,
			`SELECT COUNT(*) FROM access_inventory_change_events WHERE organization_id = $1`,
			fx.organizationID,
		).Scan(&eventCountBefore)
	}))

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		tenantID := fx.scope.GetTenantID()
		captureRunID := captureID

		snapshotPrincipalID := gid.New(tenantID, coredata.AccessInventorySnapshotPrincipalEntityType)
		principal := &coredata.AccessInventorySnapshotPrincipal{
			ID:                   snapshotPrincipalID,
			OrganizationID:       fx.organizationID,
			SnapshotID:           snapshotID,
			SourcePrincipalID:    livePrincipalID,
			AccessReviewSourceID: fx.sourceID,
			PrincipalKey:         "snapshot@example.com|ext-snap",
			Email:                "snapshot@example.com",
			FullName:             "Snapshot User",
			ExternalID:           "ext-snap",
			JobTitle:             "Engineer",
			MFAStatus:            coredata.MFAStatusUnknown,
			AuthMethod:           coredata.AccessReviewEntryAuthMethodUnknown,
			AccountType:          coredata.AccessReviewEntryAccountTypeUser,
			FirstSeenAt:          now,
			LastSeenAt:           now,
			CaptureRunID:         &captureRunID,
			CreatedAt:            now,
		}

		if err := principal.Insert(ctx, tx, fx.scope); err != nil {
			return err
		}

		snapshotResourceID := gid.New(tenantID, coredata.AccessInventorySnapshotResourceEntityType)
		resource := &coredata.AccessInventorySnapshotResource{
			ID:                   snapshotResourceID,
			OrganizationID:       fx.organizationID,
			SnapshotID:           snapshotID,
			SourceResourceID:     liveResourceID,
			AccessReviewSourceID: fx.sourceID,
			ResourceKey:          "system",
			DisplayName:          "Snapshot Source",
			Kind:                 "system",
			FirstSeenAt:          now,
			LastSeenAt:           now,
			CaptureRunID:         &captureRunID,
			CreatedAt:            now,
		}

		if err := resource.Insert(ctx, tx, fx.scope); err != nil {
			return err
		}

		grant := &coredata.AccessInventorySnapshotGrant{
			ID:                      gid.New(tenantID, coredata.AccessInventorySnapshotGrantEntityType),
			OrganizationID:          fx.organizationID,
			SnapshotID:              snapshotID,
			SourceGrantID:           liveGrantID,
			AccessReviewSourceID:    fx.sourceID,
			PrincipalID:             snapshotPrincipalID,
			ResourceID:              snapshotResourceID,
			PrincipalKey:            "snapshot@example.com|ext-snap",
			ResourceKey:             "system",
			EntitlementKey:          "admin",
			EntitlementDisplayName:  "Admin",
			Presence:                coredata.AccessInventoryGrantPresencePresent,
			ConsecutiveMissingSyncs: 0,
			FirstSeenAt:             now,
			LastSeenAt:              now,
			CaptureRunID:            &captureRunID,
			CreatedAt:               now,
		}

		if err := grant.Insert(ctx, tx, fx.scope); err != nil {
			return err
		}

		snapshot := &coredata.AccessInventorySnapshot{}
		if err := snapshot.LoadByID(ctx, tx, fx.scope, snapshotID); err != nil {
			return err
		}

		snapshot.CapturedAt = &now
		snapshot.UpdatedAt = now

		if err := snapshot.Update(ctx, tx, fx.scope); err != nil {
			return err
		}

		capture := &coredata.AccessInventorySnapshotCapture{}
		if err := capture.LoadByID(ctx, tx, fx.scope, captureID); err != nil {
			return err
		}

		capture.Status = coredata.AccessInventorySnapshotCaptureStatusSuccess
		capture.PrincipalsCapturedCount = 1
		capture.ResourcesCapturedCount = 1
		capture.GrantsCapturedCount = 1
		capture.CompletedAt = &now
		capture.UpdatedAt = now

		return capture.Update(ctx, tx, fx.scope)
	}))

	require.NoError(t, client.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		snapshot := &coredata.AccessInventorySnapshot{}
		if err := snapshot.LoadByID(ctx, conn, fx.scope, snapshotID); err != nil {
			return err
		}

		require.NotNil(t, snapshot.CapturedAt)

		cursor := page.NewCursor(
			10,
			nil,
			page.Head,
			page.OrderBy[coredata.AccessInventorySnapshotGrantOrderField]{
				Field:     coredata.AccessInventorySnapshotGrantOrderFieldCreatedAt,
				Direction: page.OrderDirectionAsc,
			},
		)

		var grants coredata.AccessInventorySnapshotGrants
		if err := grants.LoadBySnapshotID(ctx, conn, fx.scope, snapshotID, cursor); err != nil {
			return err
		}

		require.Len(t, grants, 1)
		assert.Equal(t, liveGrantID, grants[0].SourceGrantID)
		require.NotNil(t, grants[0].CaptureRunID)
		assert.Equal(t, captureID, *grants[0].CaptureRunID)

		var eventCountAfter int
		if err := conn.QueryRow(
			ctx,
			`SELECT COUNT(*) FROM access_inventory_change_events WHERE organization_id = $1`,
			fx.organizationID,
		).Scan(&eventCountAfter); err != nil {
			return err
		}

		assert.Equal(t, eventCountBefore, eventCountAfter)

		return nil
	}))
}

func TestAccessInventorySnapshots_ExpireBeforeIsStub(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	ctx := context.Background()
	fx := seedAccessInventoryFixture(t, ctx, client)
	now := time.Now().UTC()
	_ = insertAccessInventorySnapshot(t, ctx, client, fx, "retain me", now)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		var snapshots coredata.AccessInventorySnapshots

		deleted, err := snapshots.ExpireBefore(ctx, tx, fx.scope, now.Add(time.Hour))
		if err != nil {
			return err
		}

		assert.Equal(t, int64(0), deleted)

		return nil
	}))
}
