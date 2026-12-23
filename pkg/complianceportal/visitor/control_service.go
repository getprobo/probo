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

func (s *Service) GetControlForCompliancePortalID(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePortalID gid.GID,
	controlID gid.GID,
) (*coredata.PublishedControl, error) {
	control := &coredata.PublishedControl{}
	compliancePortal := &coredata.CompliancePortal{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := loadPortalByID(ctx, conn, scope, compliancePortalID, compliancePortal); err != nil {
				return err
			}

			if !compliancePortal.Capabilities.Controls {
				return ErrControlNotFound
			}

			err := control.LoadByCompliancePortalIDAndControlID(
				ctx,
				conn,
				scope,
				compliancePortalID,
				controlID,
			)
			if err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrControlNotFound
				}

				return fmt.Errorf("cannot load compliance portal security practice: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return control, nil
}

func (s *Service) ListControlsForCompliancePortalID(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePortalID gid.GID,
	cursor *page.Cursor[coredata.InternalControlOrderField],
	filter coredata.PublishedControlFilter,
) (*page.Page[*coredata.PublishedControl, coredata.InternalControlOrderField], error) {
	var controls coredata.PublishedControls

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

			err := controls.LoadByCompliancePortalID(
				ctx,
				conn,
				scope,
				compliancePortalID,
				cursor,
				filter,
			)
			if err != nil {
				return fmt.Errorf("cannot load security practices: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(controls, cursor), nil
}

func (s *Service) CountControlsForCompliancePortalID(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePortalID gid.GID,
	filter coredata.PublishedControlFilter,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			compliancePortal := &coredata.CompliancePortal{}
			if err := loadPortalByID(ctx, conn, scope, compliancePortalID, compliancePortal); err != nil {
				return fmt.Errorf("cannot load compliance portal: %w", err)
			}

			if !compliancePortal.Capabilities.Controls {
				return nil
			}

			controls := &coredata.PublishedControls{}

			count, err = controls.CountByCompliancePortalID(
				ctx,
				conn,
				scope,
				compliancePortalID,
				filter,
			)
			if err != nil {
				return fmt.Errorf("cannot count security practices: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Service) ListDistinctPortalControlCategoriesForPortalID(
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

			controls := &coredata.PublishedControls{}

			result, err := controls.LoadDistinctCompliancePortalCategoriesByCompliancePortalID(
				ctx,
				conn,
				scope,
				compliancePortalID,
			)
			if err != nil {
				return fmt.Errorf("cannot load security practice categories: %w", err)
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

func (s *Service) GetLatestControlUpdatedAtForCompliancePortalID(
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

			controls := &coredata.PublishedControls{}

			result, err := controls.LoadLatestCompliancePortalUpdatedAtByCompliancePortalID(
				ctx,
				conn,
				scope,
				compliancePortalID,
			)
			if err != nil {
				return fmt.Errorf("cannot load security practice updated_at: %w", err)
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
