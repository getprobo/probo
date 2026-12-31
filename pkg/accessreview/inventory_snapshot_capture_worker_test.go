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
	"errors"
	"io"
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
)

func TestInventorySnapshotCaptureHandler_RecoverStale(t *testing.T) {
	t.Parallel()
	lockInventorySnapshotCaptureClaimQueue(t)

	client := test.PGClient(t)
	ctx := context.Background()

	logger := log.NewLogger(log.WithOutput(io.Discard))
	svc := NewService(client, cipher.EncryptionKey{}, nil, provider.NewBuiltinRegistry(), logger)
	fx := seedSnapshotCaptureFixture(t, ctx, client)

	staleAt := time.Date(1999, time.January, 1, 0, 0, 0, 0, time.UTC)
	snapshotID := gid.New(fx.scope.GetTenantID(), coredata.AccessInventorySnapshotEntityType)
	captureID := gid.New(fx.scope.GetTenantID(), coredata.AccessInventorySnapshotCaptureEntityType)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		snapshot := &coredata.AccessInventorySnapshot{
			ID:             snapshotID,
			OrganizationID: fx.organizationID,
			Name:           "stale capture",
			CreatedAt:      staleAt,
			UpdatedAt:      staleAt,
		}
		if err := snapshot.Insert(ctx, tx, fx.scope); err != nil {
			return err
		}

		capture := &coredata.AccessInventorySnapshotCapture{
			ID:             captureID,
			OrganizationID: fx.organizationID,
			SnapshotID:     snapshotID,
			Status:         coredata.AccessInventorySnapshotCaptureStatusRunning,
			StartedAt:      &staleAt,
			CreatedAt:      staleAt,
			UpdatedAt:      staleAt,
		}

		return capture.Insert(ctx, tx, fx.scope)
	}))

	h := &inventorySnapshotCaptureHandler{
		svc:        svc,
		pg:         client,
		logger:     logger,
		staleAfter: time.Since(staleAt.Add(time.Hour)),
	}

	require.NoError(t, h.RecoverStale(ctx))

	require.NoError(t, client.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		loaded := &coredata.AccessInventorySnapshotCapture{}
		if err := loaded.LoadByID(ctx, conn, fx.scope, captureID); err != nil {
			return err
		}

		assert.Equal(t, coredata.AccessInventorySnapshotCaptureStatusFailed, loaded.Status)
		require.NotNil(t, loaded.Error)
		assert.Equal(t, staleInventorySnapshotCaptureMessage, *loaded.Error)
		assert.Equal(t, 0, loaded.PrincipalsCapturedCount)
		assert.Equal(t, 0, loaded.ResourcesCapturedCount)
		assert.Equal(t, 0, loaded.GrantsCapturedCount)

		return nil
	}))
}

func TestInventorySnapshotCaptureHandler_FailCaptureLeavesTerminalUnchanged(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	ctx := context.Background()
	logger := log.NewLogger(log.WithOutput(io.Discard))
	svc := NewService(client, cipher.EncryptionKey{}, nil, provider.NewBuiltinRegistry(), logger)
	fx := seedSnapshotCaptureFixture(t, ctx, client)

	now := time.Now().UTC()
	snapshotID := gid.New(fx.scope.GetTenantID(), coredata.AccessInventorySnapshotEntityType)
	captureID := gid.New(fx.scope.GetTenantID(), coredata.AccessInventorySnapshotCaptureEntityType)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		snapshot := &coredata.AccessInventorySnapshot{
			ID:             snapshotID,
			OrganizationID: fx.organizationID,
			Name:           "terminal capture",
			CapturedAt:     &now,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := snapshot.Insert(ctx, tx, fx.scope); err != nil {
			return err
		}

		capture := &coredata.AccessInventorySnapshotCapture{
			ID:                      captureID,
			OrganizationID:          fx.organizationID,
			SnapshotID:              snapshotID,
			Status:                  coredata.AccessInventorySnapshotCaptureStatusSuccess,
			PrincipalsCapturedCount: 3,
			ResourcesCapturedCount:  2,
			GrantsCapturedCount:     4,
			CompletedAt:             &now,
			CreatedAt:               now,
			UpdatedAt:               now,
		}

		return capture.Insert(ctx, tx, fx.scope)
	}))

	h := &inventorySnapshotCaptureHandler{
		svc:    svc,
		pg:     client,
		logger: logger,
	}

	capture := &coredata.AccessInventorySnapshotCapture{ID: captureID}
	require.NoError(t, h.failCapture(ctx, capture, snapshotCaptureFailureMessage))

	require.NoError(t, client.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		loaded := &coredata.AccessInventorySnapshotCapture{}
		if err := loaded.LoadByID(ctx, conn, fx.scope, captureID); err != nil {
			return err
		}

		assert.Equal(t, coredata.AccessInventorySnapshotCaptureStatusSuccess, loaded.Status)
		assert.Equal(t, 3, loaded.PrincipalsCapturedCount)
		assert.Equal(t, 2, loaded.ResourcesCapturedCount)
		assert.Equal(t, 4, loaded.GrantsCapturedCount)
		assert.Nil(t, loaded.Error)

		return nil
	}))
}

func TestInventorySnapshotCaptureHandler_CommitFailedCapture(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	ctx := context.Background()
	logger := log.NewLogger(log.WithOutput(io.Discard))
	svc := NewService(client, cipher.EncryptionKey{}, nil, provider.NewBuiltinRegistry(), logger)
	fx := seedSnapshotCaptureFixture(t, ctx, client)

	now := time.Now().UTC()
	snapshotID := gid.New(fx.scope.GetTenantID(), coredata.AccessInventorySnapshotEntityType)
	captureID := gid.New(fx.scope.GetTenantID(), coredata.AccessInventorySnapshotCaptureEntityType)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		snapshot := &coredata.AccessInventorySnapshot{
			ID:             snapshotID,
			OrganizationID: fx.organizationID,
			Name:           "failed capture",
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := snapshot.Insert(ctx, tx, fx.scope); err != nil {
			return err
		}

		capture := &coredata.AccessInventorySnapshotCapture{
			ID:             captureID,
			OrganizationID: fx.organizationID,
			SnapshotID:     snapshotID,
			Status:         coredata.AccessInventorySnapshotCaptureStatusRunning,
			StartedAt:      &now,
			CreatedAt:      now,
			UpdatedAt:      now,
		}

		return capture.Insert(ctx, tx, fx.scope)
	}))

	h := &inventorySnapshotCaptureHandler{
		svc:    svc,
		pg:     client,
		logger: logger,
	}

	capture := &coredata.AccessInventorySnapshotCapture{
		ID:         captureID,
		SnapshotID: snapshotID,
	}
	require.NoError(t, h.commitFailedCapture(ctx, capture, errors.New("boom")))

	require.NoError(t, client.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		loaded := &coredata.AccessInventorySnapshotCapture{}
		if err := loaded.LoadByID(ctx, conn, fx.scope, captureID); err != nil {
			return err
		}

		assert.Equal(t, coredata.AccessInventorySnapshotCaptureStatusFailed, loaded.Status)
		require.NotNil(t, loaded.Error)
		assert.Equal(t, snapshotCaptureFailureMessage, *loaded.Error)
		assert.Equal(t, 0, loaded.PrincipalsCapturedCount)
		assert.Equal(t, 0, loaded.ResourcesCapturedCount)
		assert.Equal(t, 0, loaded.GrantsCapturedCount)

		return nil
	}))
}
