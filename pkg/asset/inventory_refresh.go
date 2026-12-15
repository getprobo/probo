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

package asset

import (
	"context"
	"errors"
	"fmt"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

var (
	ErrAssetSyncAlreadyRunning = errors.New("an asset sync is already running")
	ErrNoAssetSyncAccount      = errors.New("no account to sync")
	ErrAssetInventoryDisabled  = errors.New("asset inventory is not enabled")
)

// RefreshInventory inserts a queued asset sync for every syncable connector
// account that does not already have a queued or running one. A provider
// is syncable when its registration has the asset-sync capability. The
// worker claims that row on its next poll by marking it running, including
// when the last sync finished inside the usual interval. An organization
// with no syncable account is refused.
func (s *Service) RefreshInventory(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (*coredata.Organization, error) {
	organization := &coredata.Organization{}

	err := s.pg.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		if err := organization.LoadByID(ctx, tx, scope, organizationID); err != nil {
			return fmt.Errorf("cannot load organization: %w", err)
		}

		if !organization.AssetInventoryEnabled {
			return ErrAssetInventoryDisabled
		}

		var providers []coredata.ConnectorProvider
		if s.providers != nil {
			providers = s.providers.AssetSyncProviders()
		}

		counts, err := coredata.RequestAssetSyncs(
			ctx,
			tx,
			scope,
			organizationID,
			providers,
		)
		if err != nil {
			return fmt.Errorf("cannot request asset sync: %w", err)
		}

		if counts.Requested == 0 && counts.AlreadyQueued == 0 {
			if counts.AlreadyRunning > 0 {
				return ErrAssetSyncAlreadyRunning
			}

			return ErrNoAssetSyncAccount
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return organization, nil
}
