// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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
	"strings"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/validator"
)

const (
	nameMaxLength    = 100
	titleMaxLength   = 1000
	contentMaxLength = 5000
)

type Service struct {
	pg        *pg.Client
	providers *provider.Registry
}

func NewService(pgClient *pg.Client, providers *provider.Registry) *Service {
	return &Service{pg: pgClient, providers: providers}
}

type CreateAssetRequest struct {
	OrganizationID  gid.GID
	Name            string
	Amount          int
	OwnerID         *gid.GID
	AssetType       coredata.AssetType
	DataTypesStored *string
	ThirdPartyIDs   []gid.GID
	IdentityID      *gid.GID
}

type UpdateAssetRequest struct {
	ID              gid.GID
	Name            *string
	Amount          *int
	OwnerID         **gid.GID
	AssetType       *coredata.AssetType
	DataTypesStored *string
	ThirdPartyIDs   []gid.GID
	Status          *coredata.AssetStatus
	IdentityID      *gid.GID
}

func (car *CreateAssetRequest) Validate() error {
	v := validator.New()

	v.Check(car.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(car.Name, "name", validator.Required(), validator.SafeTextNoNewLine(titleMaxLength))
	v.Check(car.Amount, "amount", validator.Required(), validator.Min(1))
	v.Check(car.OwnerID, "owner_id", validator.GID(coredata.MembershipProfileEntityType))
	v.Check(car.AssetType, "asset_type", validator.Required(), validator.OneOfSlice(coredata.AssetTypes()))
	v.Check(car.IdentityID, "identity_id", validator.GID(coredata.IdentityEntityType))

	if car.DataTypesStored != nil && strings.TrimSpace(*car.DataTypesStored) != "" {
		v.Check(car.DataTypesStored, "data_types_stored", validator.SafeText(contentMaxLength))
	}

	v.CheckEach(car.ThirdPartyIDs, "third_party_ids", func(index int, item any) {
		v.Check(item, fmt.Sprintf("third_party_ids[%d]", index), validator.Required(), validator.GID(coredata.ThirdPartyEntityType))
	})

	return v.Error()
}

func (uar *UpdateAssetRequest) Validate() error {
	v := validator.New()

	v.Check(uar.ID, "id", validator.Required(), validator.GID(coredata.AssetEntityType))
	v.Check(uar.Name, "name", validator.SafeTextNoNewLine(nameMaxLength))
	v.Check(uar.Amount, "amount", validator.Min(1))
	v.Check(uar.OwnerID, "owner_id", validator.GID(coredata.MembershipProfileEntityType))
	v.Check(uar.AssetType, "asset_type", validator.OneOfSlice(coredata.AssetTypes()))
	v.Check(uar.Status, "status", validator.OneOfSlice(coredata.AssetStatuses()))
	v.Check(uar.IdentityID, "identity_id", validator.GID(coredata.IdentityEntityType))

	if uar.DataTypesStored != nil && strings.TrimSpace(*uar.DataTypesStored) != "" {
		v.Check(uar.DataTypesStored, "data_types_stored", validator.SafeText(contentMaxLength))
	}

	v.CheckEach(uar.ThirdPartyIDs, "third_party_ids", func(index int, item any) {
		v.Check(item, fmt.Sprintf("third_party_ids[%d]", index), validator.GID(coredata.ThirdPartyEntityType))
	})

	return v.Error()
}

func (s *Service) Get(
	ctx context.Context, scope coredata.Scoper,
	assetID gid.GID,
) (*coredata.Asset, error) {
	asset := &coredata.Asset{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return asset.LoadByID(ctx, conn, scope, assetID)
		},
	)
	if err != nil {
		return nil, err
	}

	return asset, nil
}

func (s *Service) GetByIDs(
	ctx context.Context,
	scope coredata.Scoper,
	assetIDs ...gid.GID,
) (coredata.Assets, error) {
	var assets coredata.Assets

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := assets.LoadByIDs(ctx, conn, scope, assetIDs); err != nil &&
				!errors.Is(err, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load assets by ids: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return assets, nil
}

func (s *Service) GetByOwnerID(
	ctx context.Context, scope coredata.Scoper,
	ownerID gid.GID,
) (*coredata.Asset, error) {
	asset := &coredata.Asset{OwnerID: &ownerID}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return asset.LoadByOwnerID(ctx, conn, scope)
		},
	)
	if err != nil {
		return nil, err
	}

	return asset, nil
}

func (s *Service) CountForOrganizationID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			assets := coredata.Assets{}

			count, err = assets.CountByOrganizationID(ctx, conn, scope, organizationID)
			if err != nil {
				return fmt.Errorf("cannot count assets: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Service) ListForOrganizationID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[coredata.AssetOrderField],
) (*page.Page[*coredata.Asset, coredata.AssetOrderField], error) {
	var assets coredata.Assets

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return assets.LoadByOrganizationID(
				ctx,
				conn,
				scope,
				organizationID,
				cursor,
			)
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(assets, cursor), nil
}

func (s *Service) CountInventoryForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	status coredata.AssetStatus,
	includeDiscovered bool,
	filter *coredata.InventoryAssetFilter,
) (int, error) {
	if filter == nil {
		filter = coredata.NewInventoryAssetFilter(nil, nil, nil, nil)
	}

	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			assets := coredata.Assets{}

			count, err = assets.CountInventoryByOrganizationID(
				ctx,
				conn,
				scope,
				organizationID,
				status,
				includeDiscovered,
				filter,
			)
			if err != nil {
				return fmt.Errorf("cannot count inventory assets: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Service) ListInventoryForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	status coredata.AssetStatus,
	includeDiscovered bool,
	filter *coredata.InventoryAssetFilter,
	cursor *page.Cursor[coredata.AssetOrderField],
) (*page.Page[*coredata.Asset, coredata.AssetOrderField], error) {
	if filter == nil {
		filter = coredata.NewInventoryAssetFilter(nil, nil, nil, nil)
	}

	var assets coredata.Assets

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return assets.LoadInventoryByOrganizationID(
				ctx,
				conn,
				scope,
				organizationID,
				status,
				includeDiscovered,
				filter,
				cursor,
			)
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(assets, cursor), nil
}

func (s *Service) ListInventoryKindsForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	includeDiscovered bool,
) ([]string, error) {
	var kinds []string

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var assets coredata.Assets

			loaded, err := assets.LoadInventoryKindsByOrganizationID(
				ctx,
				conn,
				scope,
				organizationID,
				includeDiscovered,
			)
			if err != nil {
				return fmt.Errorf("cannot load inventory asset kinds: %w", err)
			}

			kinds = loaded

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return kinds, nil
}

func (s *Service) ListInventoryProvidersForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	includeDiscovered bool,
) ([]coredata.ConnectorProvider, error) {
	var providers []coredata.ConnectorProvider

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			loaded, err := coredata.LoadInventoryProvidersByOrganizationID(
				ctx,
				conn,
				scope,
				organizationID,
				includeDiscovered,
			)
			if err != nil {
				return fmt.Errorf("cannot load inventory asset providers: %w", err)
			}

			providers = loaded

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return providers, nil
}

func (s *Service) Update(
	ctx context.Context, scope coredata.Scoper,
	req UpdateAssetRequest,
) (*coredata.Asset, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	now := time.Now()
	asset := &coredata.Asset{ID: req.ID}
	assetThirdParties := &coredata.AssetThirdParties{}

	err := s.pg.WithTx(ctx, func(ctx context.Context, conn pg.Tx) error {
		if err := asset.LoadByID(ctx, conn, scope, req.ID); err != nil {
			return fmt.Errorf("cannot load asset: %w", err)
		}

		previous := *asset

		asset.UpdatedAt = now

		if req.Name != nil && (asset.DisplayName == nil || *asset.DisplayName != *req.Name) {
			asset.DisplayName = new(*req.Name)
		}

		if req.Amount != nil {
			asset.Amount = *req.Amount
		}

		if req.OwnerID != nil {
			if *req.OwnerID != nil {
				profile := &coredata.MembershipProfile{}
				if err := profile.LoadByID(ctx, conn, scope, **req.OwnerID); err != nil {
					return fmt.Errorf("cannot load owner profile: %w", err)
				}
			}

			asset.OwnerID = *req.OwnerID
		}

		if req.AssetType != nil {
			asset.AssetType = *req.AssetType
		}

		if req.DataTypesStored != nil {
			asset.DataTypesStored = blankToNil(req.DataTypesStored)
		}

		if req.Status != nil {
			asset.Status = *req.Status
		}

		if err := asset.Update(ctx, conn, scope); err != nil {
			return fmt.Errorf("cannot update asset: %w", err)
		}

		if err := syncAssetSearch(ctx, conn, asset); err != nil {
			return err
		}

		change := coredata.AssetChangeInput{}

		if req.ThirdPartyIDs != nil {
			currentThirdPartyIDs, err := assetThirdParties.LoadThirdPartyIDsByAssetID(ctx, conn, scope, asset.ID)
			if err != nil {
				return fmt.Errorf("cannot load asset thirdParties: %w", err)
			}

			change.ThirdParties = &coredata.AssetLinkChange{
				Before: currentThirdPartyIDs,
				After:  req.ThirdPartyIDs,
			}

			if len(req.ThirdPartyIDs) > 0 {
				thirdParties := &coredata.ThirdParties{}
				if err := thirdParties.LoadByIDs(ctx, conn, scope, req.ThirdPartyIDs); err != nil {
					return fmt.Errorf("cannot load thirdParties: %w", err)
				}
			}

			if err := assetThirdParties.Merge(ctx, conn, scope, asset.ID, asset.OrganizationID, req.ThirdPartyIDs); err != nil {
				return fmt.Errorf("cannot update asset thirdParties: %w", err)
			}
		}

		if err := insertAssetChange(ctx, conn, scope, &previous, asset, change, req.IdentityID, now); err != nil {
			return fmt.Errorf("cannot record asset change: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return asset, nil
}

func (s *Service) Create(
	ctx context.Context, scope coredata.Scoper,
	req CreateAssetRequest,
) (*coredata.Asset, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	now := time.Now()
	assetID := gid.New(scope.GetTenantID(), coredata.AssetEntityType)
	assetThirdParties := &coredata.AssetThirdParties{}

	displayName := req.Name
	asset := &coredata.Asset{
		ID:              assetID,
		OrganizationID:  req.OrganizationID,
		Name:            req.Name,
		DisplayName:     &displayName,
		Amount:          req.Amount,
		OwnerID:         req.OwnerID,
		AssetType:       req.AssetType,
		DataTypesStored: blankToNil(req.DataTypesStored),
		Status:          coredata.AssetStatusActive,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	err := s.pg.WithTx(ctx, func(ctx context.Context, conn pg.Tx) error {
		if req.OwnerID != nil {
			profile := &coredata.MembershipProfile{}
			if err := profile.LoadByID(ctx, conn, scope, *req.OwnerID); err != nil {
				return fmt.Errorf("cannot load owner profile: %w", err)
			}
		}

		if err := asset.Insert(ctx, conn, scope); err != nil {
			return fmt.Errorf("cannot insert asset: %w", err)
		}

		name := ""

		if asset.DisplayName != nil {
			name = *asset.DisplayName
		}

		if err := coredata.UpsertSearchResource(
			ctx,
			conn,
			asset.ID,
			asset.OrganizationID,
			name,
			asset.SearchText(),
		); err != nil {
			return fmt.Errorf("cannot sync search: %w", err)
		}

		change := coredata.AssetChangeInput{}

		if len(req.ThirdPartyIDs) > 0 {
			thirdParties := &coredata.ThirdParties{}
			if err := thirdParties.LoadByIDs(ctx, conn, scope, req.ThirdPartyIDs); err != nil {
				return fmt.Errorf("cannot load thirdParties: %w", err)
			}

			if err := assetThirdParties.Insert(ctx, conn, scope, asset.ID, asset.OrganizationID, req.ThirdPartyIDs); err != nil {
				return fmt.Errorf("cannot create asset thirdParties: %w", err)
			}

			change.ThirdParties = &coredata.AssetLinkChange{After: req.ThirdPartyIDs}
		}

		if err := insertAssetChange(ctx, conn, scope, nil, asset, change, req.IdentityID, now); err != nil {
			return fmt.Errorf("cannot record asset change: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return asset, nil
}

func (s *Service) Delete(
	ctx context.Context,
	scope coredata.Scoper,
	assetID gid.GID,
	identityID *gid.GID,
) error {
	asset := &coredata.Asset{ID: assetID}

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := asset.LoadByID(ctx, tx, scope, assetID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return nil
				}

				return fmt.Errorf("cannot load asset: %w", err)
			}

			if asset.Status == coredata.AssetStatusDeactivated {
				return nil
			}

			previous := *asset
			now := time.Now()

			if err := asset.Deactivate(ctx, tx, scope, now); err != nil {
				return fmt.Errorf("cannot deactivate asset: %w", err)
			}

			if err := coredata.DeleteSearchIndex(ctx, tx, asset.ID); err != nil {
				return fmt.Errorf("cannot sync search: %w", err)
			}

			if err := insertAssetChange(
				ctx,
				tx,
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
		},
	)
}

// Remove permanently deletes an asset a person typed. A discovered asset is
// refused and left unchanged. A missing asset is a no-op so a retry succeeds.
func (s *Service) Remove(
	ctx context.Context,
	scope coredata.Scoper,
	assetID gid.GID,
) error {
	asset := &coredata.Asset{ID: assetID}

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := asset.LoadByID(ctx, tx, scope, assetID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return nil
				}

				return fmt.Errorf("cannot load asset: %w", err)
			}

			if !typedByPerson(asset) {
				return validator.ValidationErrors{{
					Field:   "asset",
					Code:    validator.ErrorCodeCustom,
					Message: "was discovered and cannot be deleted",
				}}
			}

			if err := coredata.DeleteSearchResource(ctx, tx, asset.ID); err != nil {
				return fmt.Errorf("cannot delete asset search: %w", err)
			}

			if err := asset.Delete(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot delete asset: %w", err)
			}

			return nil
		},
	)
}

func typedByPerson(asset *coredata.Asset) bool {
	return asset.ConnectorID == nil && asset.Kind == nil && asset.ExternalID == nil
}

func (s *Service) GetChangeEvent(
	ctx context.Context,
	scope coredata.Scoper,
	eventID gid.GID,
) (*coredata.AssetChangeEvent, error) {
	event := &coredata.AssetChangeEvent{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return event.LoadByID(ctx, conn, scope, eventID)
		},
	)
	if err != nil {
		return nil, err
	}

	return event, nil
}

func (s *Service) ListChangeEvents(
	ctx context.Context,
	scope coredata.Scoper,
	assetID gid.GID,
	cursor *page.Cursor[coredata.AssetChangeEventOrderField],
) (*page.Page[*coredata.AssetChangeEvent, coredata.AssetChangeEventOrderField], error) {
	var events coredata.AssetChangeEvents

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return events.LoadByAssetID(ctx, conn, scope, assetID, cursor)
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(events, cursor), nil
}

func (s *Service) CountChangeEvents(
	ctx context.Context,
	scope coredata.Scoper,
	assetID gid.GID,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var err error

			events := coredata.AssetChangeEvents{}

			count, err = events.CountByAssetID(ctx, conn, scope, assetID)
			if err != nil {
				return fmt.Errorf("cannot count asset change events: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func syncAssetSearch(
	ctx context.Context,
	conn pg.Querier,
	asset *coredata.Asset,
) error {
	title := ""

	if asset.DisplayName != nil {
		title = *asset.DisplayName
	}

	if asset.Status == coredata.AssetStatusActive {
		if err := coredata.UpsertSearchResource(
			ctx,
			conn,
			asset.ID,
			asset.OrganizationID,
			title,
			asset.SearchText(),
		); err != nil {
			return fmt.Errorf("cannot sync search: %w", err)
		}

		// A new index row starts with an empty tag vector. Rebuild it from
		// assignments that stayed in place while the asset was deactivated.
		if err := coredata.RefreshSearchTagVector(ctx, conn, asset.ID); err != nil {
			return fmt.Errorf("cannot sync search: %w", err)
		}

		return nil
	}

	if err := coredata.DeleteSearchIndex(ctx, conn, asset.ID); err != nil {
		return fmt.Errorf("cannot sync search: %w", err)
	}

	return nil
}

func blankToNil(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}

	trimmed := strings.TrimSpace(*value)

	return &trimmed
}
