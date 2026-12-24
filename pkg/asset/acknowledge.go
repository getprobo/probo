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
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

var ErrAssetNotDiscovered = errors.New("asset is not discovered")

func (s *Service) Acknowledge(
	ctx context.Context,
	scope coredata.Scoper,
	assetID gid.GID,
	identityID *gid.GID,
) (*coredata.Asset, error) {
	now := time.Now()
	asset := &coredata.Asset{ID: assetID}

	err := s.pg.WithTx(ctx, func(ctx context.Context, conn pg.Tx) error {
		if err := asset.LoadByID(ctx, conn, scope, assetID); err != nil {
			return fmt.Errorf("cannot load asset: %w", err)
		}

		if !asset.IsDiscovered() {
			return ErrAssetNotDiscovered
		}

		if asset.AcknowledgedAt != nil {
			return nil
		}

		previous := *asset

		actorID, err := actorProfileID(ctx, conn, scope, identityID, asset.OrganizationID)
		if err != nil {
			return err
		}

		if err := asset.Acknowledge(ctx, conn, scope, now, actorID); err != nil {
			return fmt.Errorf("cannot acknowledge asset: %w", err)
		}

		if err := insertAssetChange(
			ctx,
			conn,
			scope,
			&previous,
			asset,
			coredata.AssetChangeInput{},
			identityID,
			now,
		); err != nil {
			return fmt.Errorf("cannot record asset change: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return asset, nil
}

func (s *Service) AcknowledgeDiscovered(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	identityID *gid.GID,
) (int, error) {
	now := time.Now()

	var updated coredata.Assets

	err := s.pg.WithTx(ctx, func(ctx context.Context, conn pg.Tx) error {
		actorID, err := actorProfileID(ctx, conn, scope, identityID, organizationID)
		if err != nil {
			return err
		}

		if err := updated.AcknowledgeUnacknowledgedDiscovered(
			ctx,
			conn,
			scope,
			organizationID,
			now,
			actorID,
		); err != nil {
			return err
		}

		events := make(coredata.AssetChangeEvents, 0, len(updated))
		for _, asset := range updated {
			previous := *asset
			previous.AcknowledgedAt = nil
			previous.AcknowledgedByProfileID = nil

			changeType, beforeJSON, afterJSON, write, err := coredata.DiffAssetChange(
				&previous,
				asset,
				coredata.AssetChangeInput{},
			)
			if err != nil {
				return fmt.Errorf("cannot diff asset: %w", err)
			}

			if write {
				events = append(events, &coredata.AssetChangeEvent{
					ID:             gid.New(scope.GetTenantID(), coredata.AssetChangeEventEntityType),
					OrganizationID: asset.OrganizationID,
					AssetID:        asset.ID,
					ObservedAt:     now,
					ActorID:        actorID,
					ChangeType:     changeType,
					Before:         beforeJSON,
					After:          afterJSON,
				})
			}
		}

		if err := events.Insert(ctx, conn, scope); err != nil {
			return fmt.Errorf("cannot insert asset change events: %w", err)
		}

		return nil
	})
	if err != nil {
		return 0, err
	}

	return len(updated), nil
}
