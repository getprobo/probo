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

package tag_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/tag"
)

func TestService_AttachAndDetachRecordAssetHistory(t *testing.T) {
	t.Parallel()

	pgClient := test.PGClient(t)
	tenantID := gid.NewTenantID()
	scope := coredata.NewScope(tenantID, gid.Nil)
	now := time.Now().UTC()
	organizationID := gid.New(tenantID, coredata.OrganizationEntityType)
	assetID := gid.New(tenantID, coredata.AssetEntityType)
	documentID := gid.New(tenantID, coredata.DocumentEntityType)
	tagID := gid.New(tenantID, coredata.TagEntityType)
	tagName := "Environment:prod"

	require.NoError(t, pgClient.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		org := &coredata.Organization{
			ID:        organizationID,
			TenantID:  tenantID,
			Name:      "Tag history",
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := org.Insert(ctx, tx); err != nil {
			return err
		}

		asset := &coredata.Asset{
			ID:             assetID,
			OrganizationID: organizationID,
			Name:           "Tagged asset",
			Amount:         1,
			AssetType:      coredata.AssetTypeVirtual,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := asset.Insert(ctx, tx, scope); err != nil {
			return err
		}

		if err := coredata.UpsertSearchResource(ctx, tx, assetID, organizationID, asset.Name, nil); err != nil {
			return err
		}

		if err := coredata.UpsertSearchResource(ctx, tx, documentID, organizationID, "Policy", nil); err != nil {
			return err
		}

		row := &coredata.Tag{
			ID:             tagID,
			OrganizationID: organizationID,
			Name:           tagName,
			CreatedAt:      now,
			UpdatedAt:      now,
		}

		return row.Insert(ctx, tx, scope)
	}))

	service := tag.NewService(pgClient)
	attached, err := service.Attach(t.Context(), scope, tag.AttachRequest{
		ResourceID: assetID,
		TagID:      tagID,
	})
	require.NoError(t, err)
	require.NotNil(t, attached.Assignment)

	events := loadTagHistory(t, pgClient, scope, assetID)
	require.Len(t, events, 1)
	assert.Equal(t, coredata.AssetChangeTypeUpdated, events[0].ChangeType)
	assert.Nil(t, events[0].ActorID)
	assert.Nil(t, events[0].AssetSyncID)
	assert.Contains(t, string(events[0].After), tagName)
	assert.NotContains(t, string(events[0].Before), tagName)

	otherID := gid.New(tenantID, coredata.TagEntityType)
	otherName := "kept"

	require.NoError(t, pgClient.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		row := &coredata.Tag{
			ID:             otherID,
			OrganizationID: organizationID,
			Name:           otherName,
			CreatedAt:      now,
			UpdatedAt:      now,
		}

		return row.Insert(ctx, tx, scope)
	}))

	_, err = service.Attach(t.Context(), scope, tag.AttachRequest{
		ResourceID: assetID,
		TagID:      otherID,
	})
	require.NoError(t, err)

	events = loadTagHistory(t, pgClient, scope, assetID)
	require.Len(t, events, 2)
	assert.Contains(t, string(events[0].Before), tagName)
	assert.NotContains(t, string(events[0].Before), otherName)
	assert.Contains(t, string(events[0].After), tagName)
	assert.Contains(t, string(events[0].After), otherName)

	_, err = service.Attach(t.Context(), scope, tag.AttachRequest{
		ResourceID: assetID,
		TagID:      tagID,
	})
	require.NoError(t, err)
	assert.Len(t, loadTagHistory(t, pgClient, scope, assetID), 2)

	_, err = service.Attach(t.Context(), scope, tag.AttachRequest{
		ResourceID: documentID,
		TagID:      tagID,
	})
	require.NoError(t, err)
	assert.Empty(t, loadTagHistory(t, pgClient, scope, documentID))
	assert.Len(t, loadTagHistory(t, pgClient, scope, assetID), 2)

	detached, err := service.Detach(t.Context(), scope, tag.DetachRequest{
		ResourceID: assetID,
		TagID:      tagID,
	})
	require.NoError(t, err)
	assert.True(t, detached.Detached)

	events = loadTagHistory(t, pgClient, scope, assetID)
	require.Len(t, events, 3)
	assert.Equal(t, coredata.AssetChangeTypeUpdated, events[0].ChangeType)
	assert.Contains(t, string(events[0].Before), tagName)
	assert.Contains(t, string(events[0].Before), otherName)
	assert.NotContains(t, string(events[0].After), tagName)
	assert.Contains(t, string(events[0].After), otherName)

	missed, err := service.Detach(t.Context(), scope, tag.DetachRequest{
		ResourceID: assetID,
		TagID:      tagID,
	})
	require.NoError(t, err)
	assert.False(t, missed.Detached)
	assert.Len(t, loadTagHistory(t, pgClient, scope, assetID), 3)
}

func TestService_ApplyRecordsOneAssetHistoryRow(t *testing.T) {
	t.Parallel()

	pgClient := test.PGClient(t)
	tenantID := gid.NewTenantID()
	scope := coredata.NewScope(tenantID, gid.Nil)
	now := time.Now().UTC()
	organizationID := gid.New(tenantID, coredata.OrganizationEntityType)
	assetID := gid.New(tenantID, coredata.AssetEntityType)
	alphaID := gid.New(tenantID, coredata.TagEntityType)
	betaID := gid.New(tenantID, coredata.TagEntityType)
	keptID := gid.New(tenantID, coredata.TagEntityType)

	require.NoError(t, pgClient.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		org := &coredata.Organization{
			ID:        organizationID,
			TenantID:  tenantID,
			Name:      "Tag save",
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := org.Insert(ctx, tx); err != nil {
			return err
		}

		asset := &coredata.Asset{
			ID:             assetID,
			OrganizationID: organizationID,
			Name:           "Saved asset",
			Amount:         1,
			AssetType:      coredata.AssetTypeVirtual,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := asset.Insert(ctx, tx, scope); err != nil {
			return err
		}

		if err := coredata.UpsertSearchResource(ctx, tx, assetID, organizationID, asset.Name, nil); err != nil {
			return err
		}

		for _, row := range []*coredata.Tag{
			{
				ID:             alphaID,
				OrganizationID: organizationID,
				Name:           "alpha",
				CreatedAt:      now,
				UpdatedAt:      now,
			},
			{
				ID:             betaID,
				OrganizationID: organizationID,
				Name:           "beta",
				CreatedAt:      now,
				UpdatedAt:      now,
			},
			{
				ID:             keptID,
				OrganizationID: organizationID,
				Name:           "kept",
				CreatedAt:      now,
				UpdatedAt:      now,
			},
		} {
			if err := row.Insert(ctx, tx, scope); err != nil {
				return err
			}
		}

		kept := &coredata.TagAssignment{
			ID:             gid.New(tenantID, coredata.TagAssignmentEntityType),
			OrganizationID: organizationID,
			ResourceID:     assetID,
			TagID:          keptID,
			CreatedAt:      now,
		}

		return kept.Insert(ctx, tx, scope)
	}))

	service := tag.NewService(pgClient)
	applied, err := service.Apply(t.Context(), scope, tag.ApplyRequest{
		ResourceID:     assetID,
		OrganizationID: organizationID,
		AttachIDs:      []gid.GID{alphaID, betaID},
	})
	require.NoError(t, err)
	require.Len(t, applied.Attached, 2)

	events := loadTagHistory(t, pgClient, scope, assetID)
	require.Len(t, events, 1)
	assert.Contains(t, string(events[0].Before), "kept")
	assert.NotContains(t, string(events[0].Before), "alpha")
	assert.Contains(t, string(events[0].After), "alpha")
	assert.Contains(t, string(events[0].After), "beta")
	assert.Contains(t, string(events[0].After), "kept")

	_, err = service.Apply(t.Context(), scope, tag.ApplyRequest{
		ResourceID:     assetID,
		OrganizationID: organizationID,
		AttachIDs:      []gid.GID{alphaID, betaID},
	})
	require.NoError(t, err)
	assert.Len(t, loadTagHistory(t, pgClient, scope, assetID), 1)

	_, err = service.Apply(t.Context(), scope, tag.ApplyRequest{
		ResourceID:     assetID,
		OrganizationID: organizationID,
		DetachIDs:      []gid.GID{alphaID, betaID},
	})
	require.NoError(t, err)

	events = loadTagHistory(t, pgClient, scope, assetID)
	require.Len(t, events, 2)
	assert.Contains(t, string(events[0].Before), "alpha")
	assert.Contains(t, string(events[0].Before), "beta")
	assert.Contains(t, string(events[0].Before), "kept")
	assert.NotContains(t, string(events[0].After), "alpha")
	assert.Contains(t, string(events[0].After), "kept")
}

func loadTagHistory(
	t *testing.T,
	pgClient *pg.Client,
	scope coredata.Scoper,
	assetID gid.GID,
) coredata.AssetChangeEvents {
	t.Helper()

	var events coredata.AssetChangeEvents

	require.NoError(t, pgClient.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return events.LoadByAssetID(
			ctx,
			conn,
			scope,
			assetID,
			page.NewCursor(
				20,
				nil,
				page.Head,
				page.OrderBy[coredata.AssetChangeEventOrderField]{
					Field:     coredata.AssetChangeEventOrderFieldObservedAt,
					Direction: page.OrderDirectionDesc,
				},
			),
		)
	}))

	return events
}
