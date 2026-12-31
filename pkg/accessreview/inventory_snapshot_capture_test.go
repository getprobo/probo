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

package accessreview

import (
	"context"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

var inventorySnapshotCaptureClaimQueueMu sync.Mutex

func lockInventorySnapshotCaptureClaimQueue(t *testing.T) {
	t.Helper()
	inventorySnapshotCaptureClaimQueueMu.Lock()
	t.Cleanup(inventorySnapshotCaptureClaimQueueMu.Unlock)
}

func newSnapshotCaptureService(t *testing.T, client *pg.Client) *Service {
	t.Helper()

	logger := log.NewLogger(log.WithOutput(io.Discard))

	return NewService(
		client,
		cipher.EncryptionKey{},
		nil,
		provider.NewBuiltinRegistry(),
		logger,
		WithInventorySnapshotCaptureInterval(time.Hour),
		WithInventorySyncInterval(time.Hour),
		WithInventorySyncSchedulerInterval(time.Hour),
		WithFetchInterval(time.Hour),
	)
}

func seedSnapshotCaptureFixture(
	t *testing.T,
	ctx context.Context,
	client *pg.Client,
) inventorySyncFixture {
	t.Helper()

	tenantID := gid.NewTenantID()
	fx := inventorySyncFixture{
		scope:          coredata.NewScope(tenantID, gid.Nil),
		organizationID: gid.New(tenantID, coredata.OrganizationEntityType),
		sourceID:       gid.New(tenantID, coredata.AccessReviewSourceEntityType),
	}
	now := time.Now().UTC()

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		org := &coredata.Organization{
			ID:        fx.organizationID,
			TenantID:  tenantID,
			Name:      "Snapshot Capture",
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := org.Insert(ctx, tx); err != nil {
			return err
		}

		source := &coredata.AccessReviewSource{
			ID:             fx.sourceID,
			OrganizationID: fx.organizationID,
			Name:           "Snapshot Capture Source",
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		_, err := source.Insert(ctx, tx, fx.scope)

		return err
	}))

	t.Cleanup(func() {
		require.NoError(t, client.WithTx(context.Background(), func(ctx context.Context, tx pg.Tx) error {
			if _, err := tx.Exec(
				ctx,
				`DELETE FROM access_inventory_snapshots WHERE organization_id = $1`,
				fx.organizationID,
			); err != nil {
				return err
			}

			if _, err := tx.Exec(
				ctx,
				`DELETE FROM access_inventory_grants WHERE access_review_source_id = $1`,
				fx.sourceID,
			); err != nil {
				return err
			}

			if _, err := tx.Exec(
				ctx,
				`DELETE FROM access_inventory_principals WHERE access_review_source_id = $1`,
				fx.sourceID,
			); err != nil {
				return err
			}

			if _, err := tx.Exec(
				ctx,
				`DELETE FROM access_inventory_resources WHERE access_review_source_id = $1`,
				fx.sourceID,
			); err != nil {
				return err
			}

			if _, err := tx.Exec(ctx, `DELETE FROM access_review_sources WHERE id = $1`, fx.sourceID); err != nil {
				return err
			}

			if _, err := tx.Exec(ctx, `DELETE FROM organizations WHERE id = $1`, fx.organizationID); err != nil {
				return err
			}

			return nil
		}))
	})

	return fx
}

func TestService_RequestAndCaptureAccessInventorySnapshot(t *testing.T) {
	t.Parallel()
	lockInventorySnapshotCaptureClaimQueue(t)

	client := test.PGClient(t)
	ctx := context.Background()
	fx := seedSnapshotCaptureFixture(t, ctx, client)
	svc := newSnapshotCaptureService(t, client)
	now := time.Now().UTC().Truncate(time.Millisecond)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		principal := &coredata.AccessInventoryPrincipal{
			ID:                   gid.New(fx.scope.GetTenantID(), coredata.AccessInventoryPrincipalEntityType),
			OrganizationID:       fx.organizationID,
			AccessReviewSourceID: fx.sourceID,
			PrincipalKey:         "capture@example.com",
			Email:                "capture@example.com",
			FullName:             "Capture User",
			ExternalID:           "",
			JobTitle:             "",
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

		resource := &coredata.AccessInventoryResource{
			ID:                   gid.New(fx.scope.GetTenantID(), coredata.AccessInventoryResourceEntityType),
			OrganizationID:       fx.organizationID,
			AccessReviewSourceID: fx.sourceID,
			ResourceKey:          "system",
			DisplayName:          "Capture Source",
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

		grant := &coredata.AccessInventoryGrant{
			ID:                      gid.New(fx.scope.GetTenantID(), coredata.AccessInventoryGrantEntityType),
			OrganizationID:          fx.organizationID,
			AccessReviewSourceID:    fx.sourceID,
			PrincipalID:             principal.ID,
			ResourceID:              resource.ID,
			PrincipalKey:            "capture@example.com",
			ResourceKey:             "system",
			EntitlementKey:          "member",
			EntitlementDisplayName:  "Member",
			Presence:                coredata.AccessInventoryGrantPresencePresent,
			ConsecutiveMissingSyncs: 0,
			FirstSeenAt:             now,
			LastSeenAt:              now,
			CreatedAt:               now,
			UpdatedAt:               now,
		}
		inserted, err = grant.Upsert(ctx, tx, fx.scope)
		require.NoError(t, err)
		require.True(t, inserted)

		return nil
	}))

	var eventCountBefore int

	require.NoError(t, client.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		return conn.QueryRow(
			ctx,
			`SELECT COUNT(*) FROM access_inventory_change_events WHERE organization_id = $1`,
			fx.organizationID,
		).Scan(&eventCountBefore)
	}))

	note := "capture test"
	snapshot, capture, err := svc.RequestAccessInventorySnapshot(
		ctx,
		fx.scope,
		RequestAccessInventorySnapshotInput{
			OrganizationID: fx.organizationID,
			Name:           "Named freeze",
			Note:           &note,
		},
	)
	require.NoError(t, err)
	require.NotNil(t, snapshot)
	require.NotNil(t, capture)
	assert.Equal(t, coredata.AccessInventorySnapshotCaptureStatusQueued, capture.Status)
	assert.Nil(t, snapshot.CapturedAt)

	// Far-past created_at wins ORDER BY against leftover QUEUED rows.
	early := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		_, err := tx.Exec(
			ctx,
			`UPDATE access_inventory_snapshot_captures
SET created_at = $2, updated_at = $2
WHERE id = $1`,
			capture.ID,
			early,
		)

		return err
	}))

	logger := log.NewLogger(log.WithOutput(io.Discard))
	h := &inventorySnapshotCaptureHandler{
		svc:    svc,
		pg:     client,
		logger: logger,
	}

	claimed, err := h.Claim(ctx)
	require.NoError(t, err)
	assert.Equal(t, capture.ID, claimed.ID)
	assert.Equal(t, coredata.AccessInventorySnapshotCaptureStatusRunning, claimed.Status)

	scope := coredata.NewScopeFromObjectID(claimed.ID)
	require.NoError(t, svc.CaptureAccessInventorySnapshot(ctx, scope, &claimed))

	require.NoError(t, client.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		loadedSnapshot := &coredata.AccessInventorySnapshot{}
		if err := loadedSnapshot.LoadByID(ctx, conn, fx.scope, snapshot.ID); err != nil {
			return err
		}

		require.NotNil(t, loadedSnapshot.CapturedAt)
		assert.Equal(t, "Named freeze", loadedSnapshot.Name)

		loadedCapture := &coredata.AccessInventorySnapshotCapture{}
		if err := loadedCapture.LoadByID(ctx, conn, fx.scope, capture.ID); err != nil {
			return err
		}

		assert.Equal(t, coredata.AccessInventorySnapshotCaptureStatusSuccess, loadedCapture.Status)
		assert.Equal(t, 1, loadedCapture.PrincipalsCapturedCount)
		assert.Equal(t, 1, loadedCapture.ResourcesCapturedCount)
		assert.Equal(t, 1, loadedCapture.GrantsCapturedCount)

		principalCursor := page.NewCursor(
			10,
			nil,
			page.Head,
			page.OrderBy[coredata.AccessInventorySnapshotPrincipalOrderField]{
				Field:     coredata.AccessInventorySnapshotPrincipalOrderFieldCreatedAt,
				Direction: page.OrderDirectionAsc,
			},
		)

		var principals coredata.AccessInventorySnapshotPrincipals
		if err := principals.LoadBySnapshotID(ctx, conn, fx.scope, snapshot.ID, principalCursor); err != nil {
			return err
		}

		require.Len(t, principals, 1)
		assert.Equal(t, "capture@example.com", principals[0].Email)
		assert.Equal(t, "capture@example.com", principals[0].PrincipalKey)

		resourceCursor := page.NewCursor(
			10,
			nil,
			page.Head,
			page.OrderBy[coredata.AccessInventorySnapshotResourceOrderField]{
				Field:     coredata.AccessInventorySnapshotResourceOrderFieldCreatedAt,
				Direction: page.OrderDirectionAsc,
			},
		)

		var resources coredata.AccessInventorySnapshotResources
		if err := resources.LoadBySnapshotID(ctx, conn, fx.scope, snapshot.ID, resourceCursor); err != nil {
			return err
		}

		require.Len(t, resources, 1)
		assert.Equal(t, "system", resources[0].ResourceKey)
		assert.Equal(t, fx.sourceID, resources[0].AccessReviewSourceID)

		grantCursor := page.NewCursor(
			10,
			nil,
			page.Head,
			page.OrderBy[coredata.AccessInventorySnapshotGrantOrderField]{
				Field:     coredata.AccessInventorySnapshotGrantOrderFieldCreatedAt,
				Direction: page.OrderDirectionAsc,
			},
		)

		var grants coredata.AccessInventorySnapshotGrants
		if err := grants.LoadBySnapshotID(ctx, conn, fx.scope, snapshot.ID, grantCursor); err != nil {
			return err
		}

		require.Len(t, grants, 1)
		assert.Equal(t, "member", grants[0].EntitlementKey)
		assert.Equal(t, principals[0].ID, grants[0].PrincipalID)
		assert.Equal(t, resources[0].ID, grants[0].ResourceID)
		require.NotNil(t, grants[0].CaptureRunID)
		assert.Equal(t, capture.ID, *grants[0].CaptureRunID)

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

func TestService_ExpireAccessInventorySnapshotsIsStub(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	svc := newSnapshotCaptureService(t, client)

	require.NoError(t, svc.ExpireAccessInventorySnapshots(context.Background()))
}
