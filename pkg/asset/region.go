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
	"sort"
	"strings"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/validator"
)

// DiscoveredRegionKind is how many discovered assets of one kind share a
// status in one account and region.
type DiscoveredRegionKind struct {
	Kind  string
	Count int
}

// DiscoveredRegion is one region code on one connector account that already
// has a discovered asset. Counts split the assets that a deactivate or a
// restore would move.
type DiscoveredRegion struct {
	ConnectorAccountID gid.GID
	Account            coredata.ConnectorAccount
	Region             string
	ActiveCount        int
	DeactivatedCount   int
	ActiveKinds        []DiscoveredRegionKind
	DeactivatedKinds   []DiscoveredRegionKind
}

// ListDiscoveredRegions returns every account and region that already has a
// discovered asset. A manual asset and a blank region are omitted. Sync is
// not consulted: a region the cloud has enabled but never discovered is
// absent.
func (s *Service) ListDiscoveredRegions(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) ([]DiscoveredRegion, error) {
	var (
		counts   coredata.AssetRegionCounts
		accounts coredata.ConnectorAccounts
	)

	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		if err := counts.LoadByOrganizationID(ctx, conn, scope, organizationID); err != nil {
			return err
		}

		ids := make([]gid.GID, 0, len(counts))
		seen := make(map[gid.GID]struct{}, len(counts))

		for _, count := range counts {
			if _, ok := seen[count.ConnectorAccountID]; ok {
				continue
			}

			seen[count.ConnectorAccountID] = struct{}{}
			ids = append(ids, count.ConnectorAccountID)
		}

		return accounts.LoadByIDs(ctx, conn, scope, ids)
	})
	if err != nil {
		return nil, fmt.Errorf("cannot list discovered regions: %w", err)
	}

	return groupDiscoveredRegions(counts, accounts), nil
}

// SetDiscoveredRegionStatus sets the status of every discovered asset in one
// region of one connector account. A manual asset stays as it is. Rows that
// already have the target status are not updated. The count is the number of
// rows that changed. A missing account, or an account in another
// organization, is ErrResourceNotFound. An empty result is a successful
// count of zero.
func (s *Service) SetDiscoveredRegionStatus(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	accountID gid.GID,
	region string,
	status coredata.AssetStatus,
	identityID *gid.GID,
) (int, error) {
	region = strings.TrimSpace(region)
	v := validator.New()
	v.Check(region, "region", validator.Required())
	v.Check(
		organizationID,
		"organization_id",
		validator.Required(),
		validator.GID(coredata.OrganizationEntityType),
	)
	v.Check(
		accountID,
		"connector_account_id",
		validator.Required(),
		validator.GID(coredata.ConnectorAccountEntityType),
	)
	v.Check(status, "status", validator.OneOfSlice([]coredata.AssetStatus{
		coredata.AssetStatusActive,
		coredata.AssetStatusDeactivated,
	}))

	if err := v.Error(); err != nil {
		return 0, err
	}

	fromStatus := coredata.AssetStatusActive
	if status == coredata.AssetStatusActive {
		fromStatus = coredata.AssetStatusDeactivated
	}

	var updated coredata.Assets

	err := s.pg.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		account := &coredata.ConnectorAccount{}
		if err := account.LoadByID(ctx, tx, scope, accountID); err != nil {
			return err
		}

		if account.OrganizationID != organizationID {
			return coredata.ErrResourceNotFound
		}

		now := time.Now()
		if err := updated.UpdateDiscoveredRegionStatus(
			ctx,
			tx,
			scope,
			organizationID,
			accountID,
			region,
			fromStatus,
			status,
			now,
		); err != nil {
			return err
		}

		actorID, err := actorProfileID(ctx, tx, scope, identityID, organizationID)
		if err != nil {
			return err
		}

		events := make(coredata.AssetChangeEvents, 0, len(updated))
		for _, asset := range updated {
			previous := *asset
			previous.Status = fromStatus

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

			if err := syncAssetSearch(ctx, tx, asset); err != nil {
				return err
			}
		}

		if err := events.Insert(ctx, tx, scope); err != nil {
			return fmt.Errorf("cannot insert asset change events: %w", err)
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return 0, coredata.ErrResourceNotFound
		}

		return 0, err
	}

	return len(updated), nil
}

func groupDiscoveredRegions(
	counts coredata.AssetRegionCounts,
	accounts coredata.ConnectorAccounts,
) []DiscoveredRegion {
	type key struct {
		account gid.GID
		region  string
	}

	order := make([]key, 0)
	grouped := make(map[key]*DiscoveredRegion)

	for _, count := range counts {
		id := key{account: count.ConnectorAccountID, region: count.Region}
		region, ok := grouped[id]

		if !ok {
			region = &DiscoveredRegion{
				ConnectorAccountID: count.ConnectorAccountID,
				Region:             count.Region,
			}
			grouped[id] = region
			order = append(order, id)
		}

		kind := DiscoveredRegionKind{Kind: count.Kind, Count: count.Count}
		switch count.Status {
		case coredata.AssetStatusActive:
			region.ActiveCount += count.Count
			region.ActiveKinds = append(region.ActiveKinds, kind)
		case coredata.AssetStatusDeactivated:
			region.DeactivatedCount += count.Count
			region.DeactivatedKinds = append(region.DeactivatedKinds, kind)
		}
	}

	byAccount := make(map[gid.GID]*coredata.ConnectorAccount, len(accounts))
	for _, account := range accounts {
		byAccount[account.ID] = account
	}

	regions := make([]DiscoveredRegion, 0, len(order))
	for _, id := range order {
		region := grouped[id]
		if account, ok := byAccount[region.ConnectorAccountID]; ok {
			region.Account = *account
		} else {
			region.Account.ID = region.ConnectorAccountID
		}

		if region.ActiveKinds == nil {
			region.ActiveKinds = []DiscoveredRegionKind{}
		}

		if region.DeactivatedKinds == nil {
			region.DeactivatedKinds = []DiscoveredRegionKind{}
		}

		regions = append(regions, *region)
	}

	sort.SliceStable(regions, func(i, j int) bool {
		if regions[i].Region != regions[j].Region {
			return regions[i].Region < regions[j].Region
		}

		left := connectorAccountLabel(regions[i].Account.Name, regions[i].Account.ExternalAccountID)
		right := connectorAccountLabel(regions[j].Account.Name, regions[j].Account.ExternalAccountID)

		if left != right {
			return left < right
		}

		return regions[i].ConnectorAccountID.String() < regions[j].ConnectorAccountID.String()
	})

	return regions
}

func connectorAccountLabel(name string, externalID string) string {
	name = strings.TrimSpace(name)
	externalID = strings.TrimSpace(externalID)

	if name != "" && name != externalID {
		return name
	}

	if externalID != "" {
		return externalID
	}

	return name
}
