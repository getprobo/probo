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

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/validator"
)

type TreatmentPlanService struct {
	svc *Service
}

type (
	CreateTreatmentPlanRequest struct {
		OrganizationID gid.GID
		FindingID      *gid.GID
		Title          string
		Description    *string
		OwnerID        *gid.GID
		DueDate        *time.Time
	}

	UpdateTreatmentPlanRequest struct {
		ID          gid.GID
		Title       *string
		Description **string
		OwnerID     **gid.GID
		DueDate     **time.Time
	}
)

func (r *CreateTreatmentPlanRequest) Validate() error {
	v := validator.New()

	v.Check(r.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(r.FindingID, "finding_id", validator.GID(coredata.FindingEntityType))
	v.Check(r.Title, "title", validator.Required(), validator.SafeTextNoNewLine(TitleMaxLength))
	v.Check(r.Description, "description", validator.SafeText(ContentMaxLength))
	v.Check(r.OwnerID, "owner_id", validator.GID(coredata.MembershipProfileEntityType))

	return v.Error()
}

func (r *UpdateTreatmentPlanRequest) Validate() error {
	v := validator.New()

	v.Check(r.ID, "id", validator.Required(), validator.GID(coredata.TreatmentPlanEntityType))
	v.Check(r.Title, "title", validator.SafeTextNoNewLine(TitleMaxLength))
	v.Check(r.Description, "description", validator.SafeText(ContentMaxLength))
	v.Check(r.OwnerID, "owner_id", validator.GID(coredata.MembershipProfileEntityType))

	return v.Error()
}

func (s TreatmentPlanService) Get(
	ctx context.Context,
	scope coredata.Scoper,
	treatmentPlanID gid.GID,
) (*coredata.TreatmentPlan, error) {
	plan := &coredata.TreatmentPlan{}

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := plan.LoadByID(ctx, conn, scope, treatmentPlanID); err != nil {
				return fmt.Errorf("cannot load treatment plan: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return plan, nil
}

func (s TreatmentPlanService) Create(
	ctx context.Context,
	scope coredata.Scoper,
	req *CreateTreatmentPlanRequest,
) (*coredata.TreatmentPlan, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	now := time.Now()
	plan := &coredata.TreatmentPlan{
		ID:             gid.New(scope.GetTenantID(), coredata.TreatmentPlanEntityType),
		OrganizationID: req.OrganizationID,
		Title:          req.Title,
		Description:    req.Description,
		OwnerID:        req.OwnerID,
		DueDate:        req.DueDate,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, req.OrganizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			if req.OwnerID != nil {
				if err := loadOrganizationProfile(ctx, tx, scope, *req.OwnerID, req.OrganizationID); err != nil {
					return fmt.Errorf("cannot load owner profile: %w", err)
				}
			}

			if err := plan.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert treatment plan: %w", err)
			}

			if req.FindingID != nil {
				finding := &coredata.Finding{}
				if err := finding.LoadByID(ctx, tx, scope, *req.FindingID); err != nil {
					if errors.Is(err, pgx.ErrNoRows) {
						return fmt.Errorf("cannot load finding: %w", coredata.ErrResourceNotFound)
					}

					return fmt.Errorf("cannot load finding: %w", err)
				}

				if finding.OrganizationID != plan.OrganizationID {
					return fmt.Errorf("cannot verify finding organization: %w", coredata.ErrResourceNotFound)
				}

				mapping := coredata.TreatmentPlanFinding{
					TreatmentPlanID: plan.ID,
					FindingID:       finding.ID,
					OrganizationID:  plan.OrganizationID,
					CreatedAt:       now,
				}

				if err := mapping.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert treatment plan finding: %w", err)
				}
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return plan, nil
}

func (s TreatmentPlanService) Update(
	ctx context.Context,
	scope coredata.Scoper,
	req *UpdateTreatmentPlanRequest,
) (*coredata.TreatmentPlan, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	plan := &coredata.TreatmentPlan{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := plan.LoadByID(ctx, tx, scope, req.ID); err != nil {
				return fmt.Errorf("cannot load treatment plan: %w", err)
			}

			if req.Title != nil {
				plan.Title = *req.Title
			}

			if req.Description != nil {
				plan.Description = *req.Description
			}

			if req.OwnerID != nil {
				if *req.OwnerID != nil {
					if err := loadOrganizationProfile(ctx, tx, scope, **req.OwnerID, plan.OrganizationID); err != nil {
						return fmt.Errorf("cannot load owner profile: %w", err)
					}
				}

				plan.OwnerID = *req.OwnerID
			}

			if req.DueDate != nil {
				plan.DueDate = *req.DueDate
			}

			plan.UpdatedAt = time.Now()

			if err := plan.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot update treatment plan: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return plan, nil
}

func (s TreatmentPlanService) Delete(
	ctx context.Context,
	scope coredata.Scoper,
	treatmentPlanID gid.GID,
) error {
	plan := &coredata.TreatmentPlan{ID: treatmentPlanID}

	return s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := plan.Delete(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot delete treatment plan: %w", err)
			}

			return nil
		},
	)
}

func (s TreatmentPlanService) ListForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[coredata.TreatmentPlanOrderField],
) (*page.Page[*coredata.TreatmentPlan, coredata.TreatmentPlanOrderField], error) {
	var plans coredata.TreatmentPlans

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := plans.LoadByOrganizationID(ctx, conn, scope, organizationID, cursor); err != nil {
				return fmt.Errorf("cannot load treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(plans, cursor), nil
}

func (s TreatmentPlanService) CountForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			plans := coredata.TreatmentPlans{}

			count, err = plans.CountByOrganizationID(ctx, conn, scope, organizationID)
			if err != nil {
				return fmt.Errorf("cannot count treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s TreatmentPlanService) ListForFindingID(
	ctx context.Context,
	scope coredata.Scoper,
	findingID gid.GID,
	cursor *page.Cursor[coredata.TreatmentPlanOrderField],
) (*page.Page[*coredata.TreatmentPlan, coredata.TreatmentPlanOrderField], error) {
	var plans coredata.TreatmentPlans

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := plans.LoadByFindingID(ctx, conn, scope, findingID, cursor); err != nil {
				return fmt.Errorf("cannot load treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(plans, cursor), nil
}

func (s TreatmentPlanService) CountForFindingID(
	ctx context.Context,
	scope coredata.Scoper,
	findingID gid.GID,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			plans := coredata.TreatmentPlans{}

			count, err = plans.CountByFindingID(ctx, conn, scope, findingID)
			if err != nil {
				return fmt.Errorf("cannot count treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s TreatmentPlanService) ListForTaskID(
	ctx context.Context,
	scope coredata.Scoper,
	taskID gid.GID,
	cursor *page.Cursor[coredata.TreatmentPlanOrderField],
) (*page.Page[*coredata.TreatmentPlan, coredata.TreatmentPlanOrderField], error) {
	var plans coredata.TreatmentPlans

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := plans.LoadByTaskID(ctx, conn, scope, taskID, cursor); err != nil {
				return fmt.Errorf("cannot load treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(plans, cursor), nil
}

func (s TreatmentPlanService) CountForTaskID(
	ctx context.Context,
	scope coredata.Scoper,
	taskID gid.GID,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			plans := coredata.TreatmentPlans{}

			count, err = plans.CountByTaskID(ctx, conn, scope, taskID)
			if err != nil {
				return fmt.Errorf("cannot count treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s TreatmentPlanService) CreateFindingMapping(
	ctx context.Context,
	scope coredata.Scoper,
	treatmentPlanID gid.GID,
	findingID gid.GID,
) (*coredata.TreatmentPlan, *coredata.Finding, error) {
	plan := &coredata.TreatmentPlan{}
	finding := &coredata.Finding{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := plan.LoadByID(ctx, tx, scope, treatmentPlanID); err != nil {
				return fmt.Errorf("cannot load treatment plan: %w", err)
			}

			if err := finding.LoadByID(ctx, tx, scope, findingID); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return fmt.Errorf("cannot load finding: %w", coredata.ErrResourceNotFound)
				}

				return fmt.Errorf("cannot load finding: %w", err)
			}

			if finding.OrganizationID != plan.OrganizationID {
				return fmt.Errorf("cannot verify finding organization: %w", coredata.ErrResourceNotFound)
			}

			mapping := coredata.TreatmentPlanFinding{
				TreatmentPlanID: plan.ID,
				FindingID:       finding.ID,
				OrganizationID:  plan.OrganizationID,
				CreatedAt:       time.Now(),
			}

			if err := mapping.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert treatment plan finding: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot create treatment plan finding mapping: %w", err)
	}

	return plan, finding, nil
}

func (s TreatmentPlanService) DeleteFindingMapping(
	ctx context.Context,
	scope coredata.Scoper,
	treatmentPlanID gid.GID,
	findingID gid.GID,
) (*coredata.TreatmentPlan, *coredata.Finding, error) {
	plan := &coredata.TreatmentPlan{}
	finding := &coredata.Finding{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := plan.LoadByID(ctx, tx, scope, treatmentPlanID); err != nil {
				return fmt.Errorf("cannot load treatment plan: %w", err)
			}

			if err := finding.LoadByID(ctx, tx, scope, findingID); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return fmt.Errorf("cannot load finding: %w", coredata.ErrResourceNotFound)
				}

				return fmt.Errorf("cannot load finding: %w", err)
			}

			mapping := coredata.TreatmentPlanFinding{}
			if err := mapping.Delete(ctx, tx, scope, plan.ID, finding.ID); err != nil {
				return fmt.Errorf("cannot delete treatment plan finding: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot delete treatment plan finding mapping: %w", err)
	}

	return plan, finding, nil
}

func (s TreatmentPlanService) CreateTaskMapping(
	ctx context.Context,
	scope coredata.Scoper,
	treatmentPlanID gid.GID,
	taskID gid.GID,
	taskType coredata.TreatmentPlanTaskType,
) (*coredata.TreatmentPlan, *coredata.Task, error) {
	v := validator.New()
	v.Check(taskType, "type", validator.Required(), validator.OneOfSlice(coredata.TreatmentPlanTaskTypes()))

	if err := v.Error(); err != nil {
		return nil, nil, fmt.Errorf("invalid request: %w", err)
	}

	plan := &coredata.TreatmentPlan{}
	task := &coredata.Task{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := plan.LoadByID(ctx, tx, scope, treatmentPlanID); err != nil {
				return fmt.Errorf("cannot load treatment plan: %w", err)
			}

			if err := task.LoadByID(ctx, tx, scope, taskID); err != nil {
				return fmt.Errorf("cannot load task: %w", err)
			}

			if task.OrganizationID != plan.OrganizationID {
				return fmt.Errorf("cannot verify task organization: %w", coredata.ErrResourceNotFound)
			}

			mapping := coredata.TreatmentPlanTask{
				TreatmentPlanID: plan.ID,
				TaskID:          task.ID,
				Type:            taskType,
				OrganizationID:  plan.OrganizationID,
				CreatedAt:       time.Now(),
			}

			if err := mapping.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert treatment plan task: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot create treatment plan task mapping: %w", err)
	}

	return plan, task, nil
}

func (s TreatmentPlanService) UpdateTaskMapping(
	ctx context.Context,
	scope coredata.Scoper,
	treatmentPlanID gid.GID,
	taskID gid.GID,
	taskType coredata.TreatmentPlanTaskType,
) (*coredata.TreatmentPlan, *coredata.Task, error) {
	v := validator.New()
	v.Check(taskType, "type", validator.Required(), validator.OneOfSlice(coredata.TreatmentPlanTaskTypes()))

	if err := v.Error(); err != nil {
		return nil, nil, fmt.Errorf("invalid request: %w", err)
	}

	plan := &coredata.TreatmentPlan{}
	task := &coredata.Task{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := plan.LoadByID(ctx, tx, scope, treatmentPlanID); err != nil {
				return fmt.Errorf("cannot load treatment plan: %w", err)
			}

			if err := task.LoadByID(ctx, tx, scope, taskID); err != nil {
				return fmt.Errorf("cannot load task: %w", err)
			}

			mapping := coredata.TreatmentPlanTask{
				TreatmentPlanID: plan.ID,
				TaskID:          task.ID,
				Type:            taskType,
			}

			if err := mapping.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot update treatment plan task: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot update treatment plan task mapping: %w", err)
	}

	return plan, task, nil
}

func (s TreatmentPlanService) ListTaskTypesByTreatmentPlanIDAndTaskIDs(
	ctx context.Context,
	scope coredata.Scoper,
	treatmentPlanID gid.GID,
	taskIDs []gid.GID,
) (map[gid.GID]coredata.TreatmentPlanTaskType, error) {
	var mappings coredata.TreatmentPlanTasks

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := mappings.LoadByTreatmentPlanIDAndTaskIDs(ctx, conn, scope, treatmentPlanID, taskIDs); err != nil {
				return fmt.Errorf("cannot load treatment plan tasks: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	result := make(map[gid.GID]coredata.TreatmentPlanTaskType, len(mappings))
	for _, mapping := range mappings {
		result[mapping.TaskID] = mapping.Type
	}

	return result, nil
}

func (s TreatmentPlanService) DeleteTaskMapping(
	ctx context.Context,
	scope coredata.Scoper,
	treatmentPlanID gid.GID,
	taskID gid.GID,
) (*coredata.TreatmentPlan, *coredata.Task, error) {
	plan := &coredata.TreatmentPlan{}
	task := &coredata.Task{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := plan.LoadByID(ctx, tx, scope, treatmentPlanID); err != nil {
				return fmt.Errorf("cannot load treatment plan: %w", err)
			}

			if err := task.LoadByID(ctx, tx, scope, taskID); err != nil {
				return fmt.Errorf("cannot load task: %w", err)
			}

			mapping := coredata.TreatmentPlanTask{}
			if err := mapping.Delete(ctx, tx, scope, plan.ID, task.ID); err != nil {
				return fmt.Errorf("cannot delete treatment plan task: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot delete treatment plan task mapping: %w", err)
	}

	return plan, task, nil
}

func loadOrganizationProfile(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	profileID gid.GID,
	organizationID gid.GID,
) error {
	profile := &coredata.MembershipProfile{}
	if err := profile.LoadByID(ctx, conn, scope, profileID); err != nil {
		return fmt.Errorf("cannot load profile: %w", err)
	}

	if profile.OrganizationID != organizationID {
		return fmt.Errorf("cannot verify profile organization: %w", coredata.ErrResourceNotFound)
	}

	return nil
}
