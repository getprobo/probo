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

package asset_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/asset"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/validator"
)

func TestService_Remove(t *testing.T) {
	t.Parallel()

	pgClient := test.PGClient(t)
	tenantID := gid.NewTenantID()
	scope := coredata.NewScope(tenantID, gid.Nil)
	now := time.Now().UTC()
	organizationID := gid.New(tenantID, coredata.OrganizationEntityType)
	svc := asset.NewService(pgClient, nil)

	require.NoError(t, pgClient.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		org := &coredata.Organization{
			ID:        organizationID,
			TenantID:  tenantID,
			Name:      "Manual assets",
			CreatedAt: now,
			UpdatedAt: now,
		}

		return org.Insert(ctx, tx)
	}))

	manual, err := svc.Create(t.Context(), scope, asset.CreateAssetRequest{
		OrganizationID: organizationID,
		Name:           "Laptop",
		Amount:         1,
		AssetType:      coredata.AssetTypePhysical,
	})
	require.NoError(t, err)

	require.NoError(t, svc.Remove(t.Context(), scope, manual.ID))
	assertAssetGone(t, pgClient, scope, manual.ID)
	assert.Zero(t, assetChangeCount(t, pgClient, manual.ID))
	require.NoError(t, svc.Remove(t.Context(), scope, manual.ID))

	kind := "ec2"
	externalID := "i-abc"
	discoveredKind := insertAsset(t, pgClient, scope, organizationID, now, &kind, nil)
	discoveredExternal := insertAsset(t, pgClient, scope, organizationID, now, nil, &externalID)

	err = svc.Remove(t.Context(), scope, discoveredKind.ID)
	require.ErrorAs(t, err, new(validator.ValidationErrors))
	assertAssetStatus(t, pgClient, scope, discoveredKind.ID, coredata.AssetStatusActive)

	err = svc.Remove(t.Context(), scope, discoveredExternal.ID)
	require.ErrorAs(t, err, new(validator.ValidationErrors))
	assertAssetStatus(t, pgClient, scope, discoveredExternal.ID, coredata.AssetStatusActive)

	kept, err := svc.Create(t.Context(), scope, asset.CreateAssetRequest{
		OrganizationID: organizationID,
		Name:           "Desk",
		Amount:         1,
		AssetType:      coredata.AssetTypePhysical,
	})
	require.NoError(t, err)
	require.NoError(t, svc.Delete(t.Context(), scope, kept.ID, nil))
	assertAssetStatus(t, pgClient, scope, kept.ID, coredata.AssetStatusDeactivated)
	assertSearchGone(t, pgClient, kept.ID)
}

func insertAsset(
	t *testing.T,
	pgClient *pg.Client,
	scope coredata.Scoper,
	organizationID gid.GID,
	now time.Time,
	kind *string,
	externalID *string,
) *coredata.Asset {
	t.Helper()

	row := &coredata.Asset{
		ID:             gid.New(scope.GetTenantID(), coredata.AssetEntityType),
		OrganizationID: organizationID,
		Name:           "Discovered",
		Amount:         1,
		AssetType:      coredata.AssetTypeVirtual,
		Kind:           kind,
		ExternalID:     externalID,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	require.NoError(t, pgClient.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		if err := row.Insert(ctx, tx, scope); err != nil {
			return err
		}

		return coredata.UpsertSearchResource(ctx, tx, row.ID, organizationID, row.Name, nil)
	}))

	return row
}

func assertAssetGone(t *testing.T, pgClient *pg.Client, scope coredata.Scoper, assetID gid.GID) {
	t.Helper()

	err := pgClient.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return (&coredata.Asset{}).LoadByID(ctx, conn, scope, assetID)
	})
	require.ErrorIs(t, err, coredata.ErrResourceNotFound)
	assertSearchGone(t, pgClient, assetID)
}

func assertAssetStatus(
	t *testing.T,
	pgClient *pg.Client,
	scope coredata.Scoper,
	assetID gid.GID,
	status coredata.AssetStatus,
) {
	t.Helper()

	row := &coredata.Asset{}

	require.NoError(t, pgClient.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return row.LoadByID(ctx, conn, scope, assetID)
	}))
	assert.Equal(t, status, row.Status)
}

func assertSearchGone(t *testing.T, pgClient *pg.Client, assetID gid.GID) {
	t.Helper()

	var exists bool

	require.NoError(t, pgClient.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		var err error

		exists, err = coredata.SearchResourceExists(ctx, conn, assetID)

		return err
	}))
	assert.False(t, exists)
}

func assetChangeCount(t *testing.T, pgClient *pg.Client, assetID gid.GID) int {
	t.Helper()

	var count int

	require.NoError(t, pgClient.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return conn.QueryRow(
			ctx,
			`SELECT COUNT(*) FROM asset_change_events WHERE asset_id = $1`,
			assetID,
		).Scan(&count)
	}))

	return count
}
