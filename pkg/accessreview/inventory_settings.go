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
	"fmt"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/timespan"
	"go.probo.inc/probo/pkg/validator"
)

type (
	UpdateInventorySettingsRequest struct {
		OrganizationID        gid.GID
		HideAfterMissingSyncs int
	}

	UpdateInventoryProviderSyncConfigRequest struct {
		OrganizationID gid.GID
		ProviderKey    coredata.AccessInventoryProviderKey
		SyncCadence    timespan.TimeSpan
	}
)

func (req *UpdateInventorySettingsRequest) Validate() error {
	v := validator.New()
	v.Check(req.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(req.HideAfterMissingSyncs, "hide_after_missing_syncs", validator.Min(coredata.MinHideAfterMissingSyncs), validator.Max(coredata.MaxHideAfterMissingSyncs))

	return v.Error()
}

func (req *UpdateInventoryProviderSyncConfigRequest) Validate() error {
	v := validator.New()
	v.Check(req.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(string(req.ProviderKey), "provider_key", validator.Required())

	return v.Error()
}

func (s *Service) GetInventorySettings(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (*coredata.AccessInventorySettings, error) {
	settings := &coredata.AccessInventorySettings{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return settings.LoadByOrganizationID(ctx, conn, scope, organizationID)
		},
	)
	if err != nil {
		return nil, err
	}

	return settings, nil
}

func (s *Service) GetInventorySettingsByID(
	ctx context.Context,
	scope coredata.Scoper,
	id gid.GID,
) (*coredata.AccessInventorySettings, error) {
	settings := &coredata.AccessInventorySettings{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return settings.LoadByID(ctx, conn, scope, id)
		},
	)
	if err != nil {
		return nil, err
	}

	return settings, nil
}

func (s *Service) UpdateInventorySettings(
	ctx context.Context,
	scope coredata.Scoper,
	req *UpdateInventorySettingsRequest,
) (*coredata.AccessInventorySettings, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	now := time.Now()
	settings := &coredata.AccessInventorySettings{
		ID:                    gid.New(scope.GetTenantID(), coredata.AccessInventorySettingsEntityType),
		OrganizationID:        req.OrganizationID,
		HideAfterMissingSyncs: req.HideAfterMissingSyncs,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			existing := &coredata.AccessInventorySettings{}

			err := existing.LoadByOrganizationID(ctx, tx, scope, req.OrganizationID)
			switch {
			case err == nil:
				settings.ChangeEventRetention = existing.ChangeEventRetention
				settings.SnapshotRetention = existing.SnapshotRetention
			case errors.Is(err, coredata.ErrResourceNotFound):
			default:
				return fmt.Errorf("cannot load access inventory settings: %w", err)
			}

			if _, err := settings.Upsert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot upsert access inventory settings: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return settings, nil
}

func (s *Service) GetInventoryProviderSyncConfig(
	ctx context.Context,
	scope coredata.Scoper,
	id gid.GID,
) (*coredata.AccessInventoryProviderSyncConfig, error) {
	config := &coredata.AccessInventoryProviderSyncConfig{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return config.LoadByID(ctx, conn, scope, id)
		},
	)
	if err != nil {
		return nil, err
	}

	return config, nil
}

func (s *Service) ListInventoryProviderSyncConfigs(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[coredata.AccessInventoryProviderSyncConfigOrderField],
) (*page.Page[*coredata.AccessInventoryProviderSyncConfig, coredata.AccessInventoryProviderSyncConfigOrderField], error) {
	var configs coredata.AccessInventoryProviderSyncConfigs

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return configs.LoadByOrganizationID(ctx, conn, scope, organizationID, cursor)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list access inventory provider sync configs: %w", err)
	}

	return page.NewPage(configs, cursor), nil
}

func (s *Service) CountInventoryProviderSyncConfigs(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var configs coredata.AccessInventoryProviderSyncConfigs

			var err error

			count, err = configs.CountByOrganizationID(ctx, conn, scope, organizationID)

			return err
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count access inventory provider sync configs: %w", err)
	}

	return count, nil
}

func (s *Service) UpdateInventoryProviderSyncConfig(
	ctx context.Context,
	scope coredata.Scoper,
	req *UpdateInventoryProviderSyncConfigRequest,
) (*coredata.AccessInventoryProviderSyncConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	if !req.ProviderKey.IsValid() {
		return nil, fmt.Errorf("invalid access inventory provider key: %q", req.ProviderKey)
	}

	now := time.Now()
	config := &coredata.AccessInventoryProviderSyncConfig{
		ID:             gid.New(scope.GetTenantID(), coredata.AccessInventoryProviderSyncConfigEntityType),
		OrganizationID: req.OrganizationID,
		ProviderKey:    req.ProviderKey,
		SyncCadence:    req.SyncCadence,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if _, err := config.Upsert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot upsert access inventory provider sync config: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return config, nil
}
