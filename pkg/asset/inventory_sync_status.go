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
	"fmt"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

// InventorySyncStatus is the sync the register should show. Nil when the
// organization has never synced.
func (s *Service) InventorySyncStatus(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (*coredata.AssetSyncStatus, error) {
	var status *coredata.AssetSyncStatus

	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		loaded, err := coredata.LoadInventoryAssetSyncStatus(ctx, conn, scope, organizationID)
		if err != nil {
			return fmt.Errorf("cannot load inventory asset sync: %w", err)
		}

		status = loaded

		return nil
	})
	if err != nil {
		return nil, err
	}

	return status, nil
}
