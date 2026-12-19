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

package visitor

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

// GetInternalControlForCompliancePortalID loads an internal control as
// published on the given compliance portal. An internal control that is not
// published on this portal is reported as not found.
func (s *Service) GetInternalControlForCompliancePortalID(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePortalID gid.GID,
	internalControlID gid.GID,
) (*coredata.InternalControl, error) {
	internalControl := &coredata.InternalControl{}
	portalInternalControl := &coredata.CompliancePortalInternalControl{}
	compliancePortal := &coredata.CompliancePortal{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := loadPortalByID(ctx, conn, scope, compliancePortalID, compliancePortal); err != nil {
				return err
			}

			if !compliancePortal.Capabilities.Controls {
				return ErrInternalControlNotFound
			}

			err := portalInternalControl.LoadByCompliancePortalIDAndInternalControlID(
				ctx,
				conn,
				scope,
				compliancePortalID,
				internalControlID,
			)
			if err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrInternalControlNotFound
				}

				return fmt.Errorf("cannot load compliance portal internal control: %w", err)
			}

			if err := internalControl.LoadByID(ctx, conn, scope, internalControlID); err != nil {
				return fmt.Errorf("cannot load internal control: %w", err)
			}

			if internalControl.OrganizationID != compliancePortal.OrganizationID {
				return ErrInternalControlNotFound
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return internalControl, nil
}

func (s *Service) ListInternalControlsForCompliancePortalID(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePortalID gid.GID,
	cursor *page.Cursor[coredata.InternalControlOrderField],
	filter *coredata.InternalControlFilter,
) (*page.Page[*coredata.InternalControl, coredata.InternalControlOrderField], error) {
	var internalControls coredata.InternalControls

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			compliancePortal := &coredata.CompliancePortal{}
			if err := loadPortalByID(ctx, conn, scope, compliancePortalID, compliancePortal); err != nil {
				return err
			}

			if !compliancePortal.Capabilities.Controls {
				return nil
			}

			err := internalControls.LoadByCompliancePortalID(
				ctx,
				conn,
				scope,
				compliancePortalID,
				compliancePortal.OrganizationID,
				cursor,
				filter,
			)
			if err != nil {
				return fmt.Errorf("cannot load internal controls: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(internalControls, cursor), nil
}

func (s *Service) CountInternalControlsForCompliancePortalID(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePortalID gid.GID,
	filter *coredata.InternalControlFilter,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			compliancePortal := &coredata.CompliancePortal{}
			if err := compliancePortal.LoadByID(ctx, conn, scope, compliancePortalID); err != nil {
				return fmt.Errorf("cannot load compliance portal: %w", err)
			}

			if !compliancePortal.Capabilities.Controls {
				return nil
			}

			internalControls := &coredata.InternalControls{}

			count, err = internalControls.CountByCompliancePortalID(
				ctx,
				conn,
				scope,
				compliancePortalID,
				compliancePortal.OrganizationID,
				filter,
			)
			if err != nil {
				return fmt.Errorf("cannot count internal controls: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Service) ListDistinctPortalInternalControlCategoriesForPortalID(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePortalID gid.GID,
) ([]string, error) {
	categories := []string{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			compliancePortal := &coredata.CompliancePortal{}
			if err := loadPortalByID(ctx, conn, scope, compliancePortalID, compliancePortal); err != nil {
				return err
			}

			if !compliancePortal.Capabilities.Controls {
				return nil
			}

			internalControls := &coredata.InternalControls{}

			result, err := internalControls.LoadDistinctCompliancePortalCategoriesByCompliancePortalID(
				ctx,
				conn,
				scope,
				compliancePortalID,
			)
			if err != nil {
				return fmt.Errorf("cannot load internal control categories: %w", err)
			}

			categories = result

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return categories, nil
}

func (s *Service) GetLatestInternalControlUpdatedAtForCompliancePortalID(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePortalID gid.GID,
) (*time.Time, error) {
	var updatedAt *time.Time

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			compliancePortal := &coredata.CompliancePortal{}
			if err := loadPortalByID(ctx, conn, scope, compliancePortalID, compliancePortal); err != nil {
				return err
			}

			if !compliancePortal.Capabilities.Controls {
				return nil
			}

			internalControls := &coredata.InternalControls{}

			result, err := internalControls.LoadLatestCompliancePortalUpdatedAtByCompliancePortalID(
				ctx,
				conn,
				scope,
				compliancePortalID,
			)
			if err != nil {
				return fmt.Errorf("cannot load internal control updated_at: %w", err)
			}

			updatedAt = result

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return updatedAt, nil
}
