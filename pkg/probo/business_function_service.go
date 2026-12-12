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

package probo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/asset"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/validator"
)

type BusinessFunctionService struct {
	svc *Service
}

type (
	CreateBusinessFunctionRequest struct {
		OrganizationID  gid.GID
		Name            string
		Classification  coredata.BusinessFunctionClassification
		MTDMinutes      int
		RTOMinutes      int
		RPOMinutes      int
		ImpactTolerance *string
		Notes           *string
		OwnerID         *gid.GID
		AssetIDs        []gid.GID
		ThirdPartyIDs   []gid.GID
		IdentityID      *gid.GID
	}

	UpdateBusinessFunctionRequest struct {
		ID              gid.GID
		Name            *string
		Classification  *coredata.BusinessFunctionClassification
		MTDMinutes      *int
		RTOMinutes      *int
		RPOMinutes      *int
		ImpactTolerance **string
		Notes           **string
		OwnerID         **gid.GID
		AssetIDs        *[]gid.GID
		ThirdPartyIDs   *[]gid.GID
		IdentityID      *gid.GID
	}
)

func (r *CreateBusinessFunctionRequest) Validate() error {
	v := validator.New()

	v.Check(r.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(r.Name, "name", validator.Required(), validator.SafeText(TitleMaxLength))
	v.Check(r.Classification, "classification", validator.Required(), validator.OneOfSlice(coredata.BusinessFunctionClassifications()))
	v.Check(r.MTDMinutes, "mtd_minutes", validator.Required(), validator.Min(0))
	v.Check(r.RTOMinutes, "rto_minutes", validator.Required(), validator.Min(0))
	v.Check(r.RPOMinutes, "rpo_minutes", validator.Required(), validator.Min(0))
	v.Check(r.ImpactTolerance, "impact_tolerance", validator.SafeText(ContentMaxLength))
	v.Check(r.Notes, "notes", validator.SafeText(ContentMaxLength))
	v.Check(r.OwnerID, "owner_id", validator.GID(coredata.MembershipProfileEntityType))
	v.Check(r.IdentityID, "identity_id", validator.GID(coredata.IdentityEntityType))
	v.CheckEach(
		r.AssetIDs,
		"asset_ids",
		func(index int, item any) {
			v.Check(item, fmt.Sprintf("asset_ids[%d]", index), validator.Required(), validator.GID(coredata.AssetEntityType))
		},
	)
	v.CheckEach(
		r.ThirdPartyIDs,
		"third_party_ids",
		func(index int, item any) {
			v.Check(item, fmt.Sprintf("third_party_ids[%d]", index), validator.Required(), validator.GID(coredata.ThirdPartyEntityType))
		},
	)

	return v.Error()
}

func (r *UpdateBusinessFunctionRequest) Validate() error {
	v := validator.New()

	v.Check(r.ID, "id", validator.Required(), validator.GID(coredata.BusinessFunctionEntityType))
	v.Check(r.Name, "name", validator.SafeText(TitleMaxLength))
	v.Check(r.Classification, "classification", validator.OneOfSlice(coredata.BusinessFunctionClassifications()))
	v.Check(r.MTDMinutes, "mtd_minutes", validator.Min(0))
	v.Check(r.RTOMinutes, "rto_minutes", validator.Min(0))
	v.Check(r.RPOMinutes, "rpo_minutes", validator.Min(0))
	v.Check(r.ImpactTolerance, "impact_tolerance", validator.SafeText(ContentMaxLength))
	v.Check(r.Notes, "notes", validator.SafeText(ContentMaxLength))
	v.Check(r.OwnerID, "owner_id", validator.GID(coredata.MembershipProfileEntityType))
	v.Check(r.IdentityID, "identity_id", validator.GID(coredata.IdentityEntityType))
	v.CheckEach(
		r.AssetIDs,
		"asset_ids",
		func(index int, item any) {
			v.Check(item, fmt.Sprintf("asset_ids[%d]", index), validator.GID(coredata.AssetEntityType))
		},
	)
	v.CheckEach(
		r.ThirdPartyIDs,
		"third_party_ids",
		func(index int, item any) {
			v.Check(item, fmt.Sprintf("third_party_ids[%d]", index), validator.GID(coredata.ThirdPartyEntityType))
		},
	)

	return v.Error()
}

func (s BusinessFunctionService) Get(
	ctx context.Context,
	scope coredata.Scoper,
	businessFunctionID gid.GID,
) (*coredata.BusinessFunction, error) {
	businessFunction := &coredata.BusinessFunction{}

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return businessFunction.LoadByID(ctx, conn, scope, businessFunctionID)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot get business function: %w", err)
	}

	return businessFunction, nil
}

func (s BusinessFunctionService) GetByIDs(
	ctx context.Context,
	scope coredata.Scoper,
	businessFunctionIDs ...gid.GID,
) (coredata.BusinessFunctions, error) {
	var businessFunctions coredata.BusinessFunctions

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := businessFunctions.LoadByIDs(ctx, conn, scope, businessFunctionIDs); err != nil &&
				!errors.Is(err, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load business functions by ids: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return businessFunctions, nil
}

func (s *BusinessFunctionService) Create(
	ctx context.Context,
	scope coredata.Scoper,
	req *CreateBusinessFunctionRequest,
) (*coredata.BusinessFunction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	now := time.Now()

	businessFunction := &coredata.BusinessFunction{
		ID:              gid.New(scope.GetTenantID(), coredata.BusinessFunctionEntityType),
		OrganizationID:  req.OrganizationID,
		Name:            req.Name,
		Classification:  req.Classification,
		MTDMinutes:      req.MTDMinutes,
		RTOMinutes:      req.RTOMinutes,
		RPOMinutes:      req.RPOMinutes,
		ImpactTolerance: req.ImpactTolerance,
		Notes:           req.Notes,
		OwnerID:         req.OwnerID,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, conn, scope, req.OrganizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			if req.OwnerID != nil {
				owner := &coredata.MembershipProfile{}
				if err := owner.LoadByID(ctx, conn, scope, *req.OwnerID); err != nil {
					return fmt.Errorf("cannot load owner profile: %w", err)
				}

				if owner.OrganizationID != req.OrganizationID {
					return fmt.Errorf("cannot load owner profile: %w", coredata.ErrResourceNotFound)
				}
			}

			if len(req.AssetIDs) > 0 {
				assets := &coredata.Assets{}
				if err := assets.LoadByIDs(ctx, conn, scope, req.AssetIDs); err != nil {
					return fmt.Errorf("cannot load assets: %w", err)
				}

				for _, asset := range *assets {
					if asset.OrganizationID != req.OrganizationID {
						return fmt.Errorf("cannot load asset: %w", coredata.ErrResourceNotFound)
					}
				}
			}

			if len(req.ThirdPartyIDs) > 0 {
				thirdParties := &coredata.ThirdParties{}
				if err := thirdParties.LoadByIDs(ctx, conn, scope, req.ThirdPartyIDs); err != nil {
					return fmt.Errorf("cannot load third parties: %w", err)
				}

				for _, thirdParty := range *thirdParties {
					if thirdParty.OrganizationID != req.OrganizationID {
						return fmt.Errorf("cannot load third party: %w", coredata.ErrResourceNotFound)
					}
				}
			}

			if err := businessFunction.Insert(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot insert business function: %w", err)
			}

			if err := coredata.UpsertSearchResource(
				ctx,
				conn,
				businessFunction.ID,
				businessFunction.OrganizationID,
				businessFunction.Name,
				businessFunction.SearchText(),
			); err != nil {
				return fmt.Errorf("cannot sync search: %w", err)
			}

			if len(req.AssetIDs) > 0 {
				if err := asset.RecordBusinessFunctionAssetChanges(
					ctx,
					conn,
					scope,
					req.OrganizationID,
					businessFunction.ID,
					nil,
					req.AssetIDs,
					req.IdentityID,
					now,
				); err != nil {
					return err
				}

				businessFunctionAssets := coredata.BusinessFunctionAssets{}
				if err := businessFunctionAssets.Insert(ctx, conn, scope, businessFunction.ID, req.OrganizationID, req.AssetIDs); err != nil {
					return fmt.Errorf("cannot insert business function assets: %w", err)
				}
			}

			if len(req.ThirdPartyIDs) > 0 {
				businessFunctionThirdParties := coredata.BusinessFunctionThirdParties{}
				if err := businessFunctionThirdParties.Insert(ctx, conn, scope, businessFunction.ID, req.OrganizationID, req.ThirdPartyIDs); err != nil {
					return fmt.Errorf("cannot insert business function third parties: %w", err)
				}
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return businessFunction, nil
}

func (s *BusinessFunctionService) Update(
	ctx context.Context,
	scope coredata.Scoper,
	req *UpdateBusinessFunctionRequest,
) (*coredata.BusinessFunction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	businessFunction := &coredata.BusinessFunction{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			if err := businessFunction.LoadByID(ctx, conn, scope, req.ID); err != nil {
				return fmt.Errorf("cannot load business function: %w", err)
			}

			if req.Name != nil {
				businessFunction.Name = *req.Name
			}

			if req.Classification != nil {
				businessFunction.Classification = *req.Classification
			}

			if req.MTDMinutes != nil {
				businessFunction.MTDMinutes = *req.MTDMinutes
			}

			if req.RTOMinutes != nil {
				businessFunction.RTOMinutes = *req.RTOMinutes
			}

			if req.RPOMinutes != nil {
				businessFunction.RPOMinutes = *req.RPOMinutes
			}

			if req.ImpactTolerance != nil {
				businessFunction.ImpactTolerance = *req.ImpactTolerance
			}

			if req.Notes != nil {
				businessFunction.Notes = *req.Notes
			}

			if req.OwnerID != nil {
				if *req.OwnerID != nil {
					owner := &coredata.MembershipProfile{}
					if err := owner.LoadByID(ctx, conn, scope, **req.OwnerID); err != nil {
						return fmt.Errorf("cannot load owner profile: %w", err)
					}

					if owner.OrganizationID != businessFunction.OrganizationID {
						return fmt.Errorf("cannot load owner profile: %w", coredata.ErrResourceNotFound)
					}
				}

				businessFunction.OwnerID = *req.OwnerID
			}

			if req.AssetIDs != nil {
				if err := coredata.LockID(ctx, conn, scope, "business_functions", businessFunction.ID); err != nil {
					return err
				}

				if len(*req.AssetIDs) > 0 {
					assets := &coredata.Assets{}
					if err := assets.LoadByIDs(ctx, conn, scope, *req.AssetIDs); err != nil {
						return fmt.Errorf("cannot load assets: %w", err)
					}

					for _, asset := range *assets {
						if asset.OrganizationID != businessFunction.OrganizationID {
							return fmt.Errorf("cannot load asset: %w", coredata.ErrResourceNotFound)
						}
					}
				}

				currentAssetIDs, err := businessFunctionAssetIDs(ctx, conn, scope, businessFunction.ID)
				if err != nil {
					return err
				}

				if err := asset.RecordBusinessFunctionAssetChanges(
					ctx,
					conn,
					scope,
					businessFunction.OrganizationID,
					businessFunction.ID,
					currentAssetIDs,
					*req.AssetIDs,
					req.IdentityID,
					time.Now(),
				); err != nil {
					return err
				}

				businessFunctionAssets := coredata.BusinessFunctionAssets{}
				if err := businessFunctionAssets.Merge(ctx, conn, scope, businessFunction.ID, businessFunction.OrganizationID, *req.AssetIDs); err != nil {
					return fmt.Errorf("cannot merge business function assets: %w", err)
				}
			}

			if req.ThirdPartyIDs != nil {
				if len(*req.ThirdPartyIDs) > 0 {
					thirdParties := &coredata.ThirdParties{}
					if err := thirdParties.LoadByIDs(ctx, conn, scope, *req.ThirdPartyIDs); err != nil {
						return fmt.Errorf("cannot load third parties: %w", err)
					}

					for _, thirdParty := range *thirdParties {
						if thirdParty.OrganizationID != businessFunction.OrganizationID {
							return fmt.Errorf("cannot load third party: %w", coredata.ErrResourceNotFound)
						}
					}
				}

				businessFunctionThirdParties := coredata.BusinessFunctionThirdParties{}
				if err := businessFunctionThirdParties.Merge(ctx, conn, scope, businessFunction.ID, businessFunction.OrganizationID, *req.ThirdPartyIDs); err != nil {
					return fmt.Errorf("cannot merge business function third parties: %w", err)
				}
			}

			businessFunction.UpdatedAt = time.Now()

			if err := businessFunction.Update(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot update business function: %w", err)
			}

			if err := coredata.UpsertSearchResource(
				ctx,
				conn,
				businessFunction.ID,
				businessFunction.OrganizationID,
				businessFunction.Name,
				businessFunction.SearchText(),
			); err != nil {
				return fmt.Errorf("cannot sync search: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return businessFunction, nil
}

func (s BusinessFunctionService) Delete(
	ctx context.Context,
	scope coredata.Scoper,
	businessFunctionID gid.GID,
	identityID *gid.GID,
) error {
	businessFunction := &coredata.BusinessFunction{}

	return s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := coredata.LockID(ctx, tx, scope, "business_functions", businessFunctionID); err != nil {
				return err
			}

			if err := businessFunction.LoadByID(ctx, tx, scope, businessFunctionID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return nil
				}

				return fmt.Errorf("cannot load business function: %w", err)
			}

			assetIDs, err := businessFunctionAssetIDs(ctx, tx, scope, businessFunction.ID)
			if err != nil {
				return err
			}

			if err := asset.RecordBusinessFunctionAssetChanges(
				ctx,
				tx,
				scope,
				businessFunction.OrganizationID,
				businessFunction.ID,
				assetIDs,
				nil,
				identityID,
				time.Now(),
			); err != nil {
				return err
			}

			if err := businessFunction.Delete(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot delete business function: %w", err)
			}

			if err := coredata.DeleteSearchResource(ctx, tx, businessFunction.ID); err != nil {
				return fmt.Errorf("cannot sync search: %w", err)
			}

			return nil
		},
	)
}

func (s BusinessFunctionService) ListForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[coredata.BusinessFunctionOrderField],
	filter *coredata.BusinessFunctionFilter,
) (*page.Page[*coredata.BusinessFunction, coredata.BusinessFunctionOrderField], error) {
	var businessFunctions coredata.BusinessFunctions

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			err := businessFunctions.LoadByOrganizationID(ctx, conn, scope, organizationID, cursor, filter)
			if err != nil {
				return fmt.Errorf("cannot load business functions: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(businessFunctions, cursor), nil
}

func (s BusinessFunctionService) CountForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	filter *coredata.BusinessFunctionFilter,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			businessFunctions := coredata.BusinessFunctions{}

			count, err = businessFunctions.CountByOrganizationID(ctx, conn, scope, organizationID, filter)
			if err != nil {
				return fmt.Errorf("cannot count business functions: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s BusinessFunctionService) ListAssets(
	ctx context.Context,
	scope coredata.Scoper,
	businessFunctionID gid.GID,
	cursor *page.Cursor[coredata.AssetOrderField],
) (*page.Page[*coredata.Asset, coredata.AssetOrderField], error) {
	var assets coredata.Assets

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			businessFunctionAssets := coredata.BusinessFunctionAssets{}

			assetIDs, err := businessFunctionAssets.LoadAssetIDsByBusinessFunctionID(ctx, conn, scope, businessFunctionID)
			if err != nil {
				return fmt.Errorf("cannot load business function asset ids: %w", err)
			}

			if err := assets.LoadByIDsWithCursor(ctx, conn, scope, assetIDs, cursor); err != nil {
				return fmt.Errorf("cannot load business function assets: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(assets, cursor), nil
}

func (s BusinessFunctionService) CountAssets(
	ctx context.Context,
	scope coredata.Scoper,
	businessFunctionID gid.GID,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			businessFunctionAssets := coredata.BusinessFunctionAssets{}

			assetIDs, err := businessFunctionAssets.LoadAssetIDsByBusinessFunctionID(ctx, conn, scope, businessFunctionID)
			if err != nil {
				return fmt.Errorf("cannot load business function asset ids: %w", err)
			}

			assets := coredata.Assets{}

			count, err = assets.CountByIDs(ctx, conn, scope, assetIDs)
			if err != nil {
				return fmt.Errorf("cannot count business function assets: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s BusinessFunctionService) ListThirdParties(
	ctx context.Context,
	scope coredata.Scoper,
	businessFunctionID gid.GID,
	cursor *page.Cursor[coredata.ThirdPartyOrderField],
) (*page.Page[*coredata.ThirdParty, coredata.ThirdPartyOrderField], error) {
	var thirdParties coredata.ThirdParties

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			businessFunctionThirdParties := coredata.BusinessFunctionThirdParties{}

			thirdPartyIDs, err := businessFunctionThirdParties.LoadThirdPartyIDsByBusinessFunctionID(ctx, conn, scope, businessFunctionID)
			if err != nil {
				return fmt.Errorf("cannot load business function third party ids: %w", err)
			}

			if err := thirdParties.LoadByIDsWithCursor(ctx, conn, scope, thirdPartyIDs, cursor); err != nil {
				return fmt.Errorf("cannot load business function third parties: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(thirdParties, cursor), nil
}

func (s BusinessFunctionService) CountThirdParties(
	ctx context.Context,
	scope coredata.Scoper,
	businessFunctionID gid.GID,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			businessFunctionThirdParties := coredata.BusinessFunctionThirdParties{}

			thirdPartyIDs, err := businessFunctionThirdParties.LoadThirdPartyIDsByBusinessFunctionID(ctx, conn, scope, businessFunctionID)
			if err != nil {
				return fmt.Errorf("cannot load business function third party ids: %w", err)
			}

			thirdParties := coredata.ThirdParties{}

			count, err = thirdParties.CountByIDs(ctx, conn, scope, thirdPartyIDs)
			if err != nil {
				return fmt.Errorf("cannot count business function third parties: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func businessFunctionAssetIDs(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	businessFunctionID gid.GID,
) ([]gid.GID, error) {
	links := &coredata.BusinessFunctionAssets{}

	ids, err := links.LoadAssetIDsByBusinessFunctionID(ctx, conn, scope, businessFunctionID)
	if err != nil {
		return nil, fmt.Errorf("cannot load business function assets: %w", err)
	}

	return ids, nil
}
