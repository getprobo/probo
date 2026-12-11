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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/coredata"
)

func TestRollupAssetSyncStatus(t *testing.T) {
	t.Parallel()

	succeeded := coredata.AssetSyncStatusSucceeded
	failed := coredata.AssetSyncStatusFailed

	t.Run("running wins over a queued sync", func(t *testing.T) {
		t.Parallel()

		status := coredata.RollupAssetSyncStatus(1, 2, &succeeded)

		if assert.NotNil(t, status) {
			assert.Equal(t, coredata.AssetSyncStatusRunning, *status)
		}
	})

	t.Run("queued is the status when nothing is running", func(t *testing.T) {
		t.Parallel()

		status := coredata.RollupAssetSyncStatus(0, 1, &failed)

		if assert.NotNil(t, status) {
			assert.Equal(t, coredata.AssetSyncStatusQueued, *status)
		}
	})

	t.Run("the latest completed sync is the status when nothing is open", func(t *testing.T) {
		t.Parallel()

		status := coredata.RollupAssetSyncStatus(0, 0, &failed)

		if assert.NotNil(t, status) {
			assert.Equal(t, coredata.AssetSyncStatusFailed, *status)
		}
	})

	t.Run("no syncs returns nothing", func(t *testing.T) {
		t.Parallel()

		assert.Nil(t, coredata.RollupAssetSyncStatus(0, 0, nil))
	})
}

func TestInventoryAssetSync_ShownAt(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, 12, 11, 16, 0, 0, 0, time.UTC)
	updated := time.Date(2026, 12, 11, 16, 8, 0, 0, time.UTC)

	t.Run("queued uses the creation time", func(t *testing.T) {
		t.Parallel()

		sync := coredata.InventoryAssetSync{
			Status:    coredata.AssetSyncStatusQueued,
			CreatedAt: created,
			UpdatedAt: updated,
		}

		assert.Equal(t, created, sync.ShownAt())
	})

	t.Run("running uses the creation time", func(t *testing.T) {
		t.Parallel()

		sync := coredata.InventoryAssetSync{
			Status:    coredata.AssetSyncStatusRunning,
			CreatedAt: created,
			UpdatedAt: updated,
		}

		assert.Equal(t, created, sync.ShownAt())
	})

	t.Run("a succeeded sync uses the update time", func(t *testing.T) {
		t.Parallel()

		sync := coredata.InventoryAssetSync{
			Status:    coredata.AssetSyncStatusSucceeded,
			CreatedAt: created,
			UpdatedAt: updated,
		}

		assert.Equal(t, updated, sync.ShownAt())
	})

	t.Run("a failed sync uses the update time", func(t *testing.T) {
		t.Parallel()

		sync := coredata.InventoryAssetSync{
			Status:    coredata.AssetSyncStatusFailed,
			CreatedAt: created,
			UpdatedAt: updated,
		}

		assert.Equal(t, updated, sync.ShownAt())
	})
}
