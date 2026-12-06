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

package riskmanagement

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/validator"
)

type (
	CreateRiskTreatmentPlanRequest struct {
		RiskID             gid.GID
		RiskAnalysisID     gid.GID
		Treatment          coredata.RiskTreatment
		OwnerID            gid.GID
		InherentLikelihood int
		InherentImpact     int
		ResidualLikelihood *int
		ResidualImpact     *int
	}

	UpdateRiskTreatmentPlanRequest struct {
		ID                 gid.GID
		Treatment          *coredata.RiskTreatment
		OwnerID            **gid.GID
		InherentLikelihood *int
		InherentImpact     *int
		ResidualLikelihood *int
		ResidualImpact     *int
	}
)

func (r *CreateRiskTreatmentPlanRequest) Validate() error {
	v := validator.New()
	v.Check(r.RiskID, "risk_id", validator.Required(), validator.GID(coredata.RiskEntityType))
	v.Check(r.RiskAnalysisID, "risk_analysis_id", validator.Required(), validator.GID(coredata.RiskAnalysisEntityType))
	v.Check(r.Treatment, "treatment", validator.Required(), validator.OneOfSlice(coredata.RiskTreatments()))
	v.Check(r.OwnerID, "owner_id", validator.Required(), validator.GID(coredata.MembershipProfileEntityType))
	v.Check(r.InherentLikelihood, "inherent_likelihood", validator.Required(), validator.Min(1))
	v.Check(r.InherentImpact, "inherent_impact", validator.Required(), validator.Min(1))
	v.Check(r.ResidualLikelihood, "residual_likelihood", validator.Min(1))
	v.Check(r.ResidualImpact, "residual_impact", validator.Min(1))
	requireResidualPair(v, r.ResidualLikelihood, r.ResidualImpact)
	requireAcceptedScoresMatchInherent(
		v,
		r.Treatment,
		r.InherentLikelihood,
		r.InherentImpact,
		residualOrInherent(r.ResidualLikelihood, r.InherentLikelihood),
		residualOrInherent(r.ResidualImpact, r.InherentImpact),
	)

	return v.Error()
}

func (r *UpdateRiskTreatmentPlanRequest) Validate() error {
	v := validator.New()
	v.Check(r.ID, "id", validator.Required(), validator.GID(coredata.RiskTreatmentPlanEntityType))
	v.Check(r.Treatment, "treatment", validator.OneOfSlice(coredata.RiskTreatments()))

	if r.OwnerID != nil {
		v.Check(r.OwnerID, "owner_id", validator.Required(), validator.GID(coredata.MembershipProfileEntityType))
	}

	v.Check(r.InherentLikelihood, "inherent_likelihood", validator.Min(1))
	v.Check(r.InherentImpact, "inherent_impact", validator.Min(1))
	v.Check(r.ResidualLikelihood, "residual_likelihood", validator.Min(1))
	v.Check(r.ResidualImpact, "residual_impact", validator.Min(1))

	return v.Error()
}

func requireResidualPair(v *validator.Validator, likelihood, impact *int) {
	if (likelihood == nil) == (impact == nil) {
		return
	}

	missing := "residual_likelihood"
	other := "residual_impact"

	if likelihood != nil {
		missing = "residual_impact"
		other = "residual_likelihood"
	}

	v.Check(
		missing,
		missing,
		func(any) *validator.ValidationError {
			return &validator.ValidationError{
				Code:    validator.ErrorCodeCustom,
				Message: fmt.Sprintf("must be set together with %s", other),
			}
		},
	)
}

func residualOrInherent(residual *int, inherent int) int {
	if residual != nil {
		return *residual
	}

	return inherent
}

func requireAcceptedScoresMatchInherent(
	v *validator.Validator,
	treatment coredata.RiskTreatment,
	inherentLikelihood int,
	inherentImpact int,
	residualLikelihood int,
	residualImpact int,
) {
	if treatment != coredata.RiskTreatmentAccepted {
		return
	}

	if residualLikelihood != inherentLikelihood {
		v.Check(
			residualLikelihood,
			"residual_likelihood",
			func(any) *validator.ValidationError {
				return &validator.ValidationError{
					Code:    validator.ErrorCodeInvalidFormat,
					Message: "must equal inherent_likelihood when treatment is ACCEPTED",
				}
			},
		)
	}

	if residualImpact != inherentImpact {
		v.Check(
			residualImpact,
			"residual_impact",
			func(any) *validator.ValidationError {
				return &validator.ValidationError{
					Code:    validator.ErrorCodeInvalidFormat,
					Message: "must equal inherent_impact when treatment is ACCEPTED",
				}
			},
		)
	}
}

func validateScoresAgainstMatrix(
	v *validator.Validator,
	analysis *coredata.RiskAnalysis,
	likelihood int,
	impact int,
	likelihoodField string,
	impactField string,
) {
	v.Check(likelihood, likelihoodField, validator.Max(analysis.MatrixRows))
	v.Check(impact, impactField, validator.Max(analysis.MatrixCols))
}

func riskNotOnAnalysisScenarioError() error {
	return validator.ValidationErrors{
		{
			Field:   "risk_id",
			Code:    validator.ErrorCodeCustom,
			Message: "must be linked to a scenario of this analysis",
		},
	}
}

func (s *Service) CreateRiskTreatmentPlan(
	ctx context.Context,
	scope coredata.Scoper,
	req CreateRiskTreatmentPlanRequest,
) (*coredata.RiskTreatmentPlan, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	now := time.Now()
	tp := &coredata.RiskTreatmentPlan{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := coredata.LockID(ctx, tx, scope, "risks", req.RiskID); err != nil {
				return fmt.Errorf("cannot lock risk: %w", err)
			}

			risk := &coredata.Risk{}
			if err := risk.LoadByID(ctx, tx, scope, req.RiskID); err != nil {
				return fmt.Errorf("cannot load risk: %w", err)
			}

			analysis := &coredata.RiskAnalysis{}
			if err := analysis.LoadByID(ctx, tx, scope, req.RiskAnalysisID); err != nil {
				return fmt.Errorf("cannot load risk analysis: %w", err)
			}

			if risk.OrganizationID != analysis.OrganizationID {
				return fmt.Errorf("cannot verify risk organization: %w", coredata.ErrResourceNotFound)
			}

			linked, err := s.riskLinkedToAnalysis(ctx, tx, scope, req.RiskID, req.RiskAnalysisID)
			if err != nil {
				return fmt.Errorf("cannot check scenario link: %w", err)
			}

			if !linked {
				return fmt.Errorf("cannot create risk treatment plan without scenario link: %w", riskNotOnAnalysisScenarioError())
			}

			owner := &coredata.MembershipProfile{}
			if err := owner.LoadByID(ctx, tx, scope, req.OwnerID); err != nil {
				return fmt.Errorf("cannot load owner profile: %w", err)
			}

			if owner.OrganizationID != risk.OrganizationID {
				return fmt.Errorf("cannot verify owner organization: %w", coredata.ErrResourceNotFound)
			}

			residualLikelihood := req.InherentLikelihood
			residualImpact := req.InherentImpact

			if req.ResidualLikelihood != nil {
				residualLikelihood = *req.ResidualLikelihood
			}

			if req.ResidualImpact != nil {
				residualImpact = *req.ResidualImpact
			}

			v := validator.New()
			validateScoresAgainstMatrix(
				v,
				analysis,
				req.InherentLikelihood,
				req.InherentImpact,
				"inherent_likelihood",
				"inherent_impact",
			)
			validateScoresAgainstMatrix(
				v,
				analysis,
				residualLikelihood,
				residualImpact,
				"residual_likelihood",
				"residual_impact",
			)

			if err := v.Error(); err != nil {
				return fmt.Errorf("cannot validate scores: %w", err)
			}

			*tp = coredata.RiskTreatmentPlan{
				ID:                 gid.New(scope.GetTenantID(), coredata.RiskTreatmentPlanEntityType),
				OrganizationID:     risk.OrganizationID,
				RiskID:             risk.ID,
				RiskAnalysisID:     analysis.ID,
				Treatment:          req.Treatment,
				OwnerID:            req.OwnerID,
				InherentLikelihood: req.InherentLikelihood,
				InherentImpact:     req.InherentImpact,
				ResidualLikelihood: residualLikelihood,
				ResidualImpact:     residualImpact,
				Category:           risk.Category,
				CreatedAt:          now,
				UpdatedAt:          now,
			}

			if err := tp.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert risk treatment plan: %w", err)
			}

			if err := insertRiskTreatmentPlanEvent(
				ctx,
				tx,
				scope,
				tp,
				coredata.RiskTreatmentPlanEventTypeCreated,
				nil,
				now,
			); err != nil {
				return fmt.Errorf("cannot record risk treatment plan created event: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot create risk treatment plan: %w", err)
	}

	return tp, nil
}

func (s *Service) GetRiskTreatmentPlan(
	ctx context.Context,
	scope coredata.Scoper,
	id gid.GID,
) (*coredata.RiskTreatmentPlan, error) {
	tp := &coredata.RiskTreatmentPlan{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := tp.LoadByID(ctx, conn, scope, id); err != nil {
				return fmt.Errorf("cannot load risk treatment plan: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot get risk treatment plan: %w", err)
	}

	return tp, nil
}

func (s *Service) UpdateRiskTreatmentPlan(
	ctx context.Context,
	scope coredata.Scoper,
	req UpdateRiskTreatmentPlanRequest,
) (*coredata.RiskTreatmentPlan, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	tp := &coredata.RiskTreatmentPlan{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := tp.LoadByIDForUpdate(ctx, tx, scope, req.ID); err != nil {
				return fmt.Errorf("cannot load risk treatment plan: %w", err)
			}

			previousTreatment := tp.Treatment

			if req.Treatment != nil {
				tp.Treatment = *req.Treatment
			}

			if req.OwnerID != nil {
				tp.OwnerID = **req.OwnerID
			}

			if req.InherentLikelihood != nil {
				tp.InherentLikelihood = *req.InherentLikelihood
			}

			if req.InherentImpact != nil {
				tp.InherentImpact = *req.InherentImpact
			}

			if req.ResidualLikelihood != nil {
				tp.ResidualLikelihood = *req.ResidualLikelihood
			}

			if req.ResidualImpact != nil {
				tp.ResidualImpact = *req.ResidualImpact
			}

			owner := &coredata.MembershipProfile{}
			if err := owner.LoadByID(ctx, tx, scope, tp.OwnerID); err != nil {
				return fmt.Errorf("cannot load owner profile: %w", err)
			}

			if owner.OrganizationID != tp.OrganizationID {
				return fmt.Errorf("cannot verify owner organization: %w", coredata.ErrResourceNotFound)
			}

			analysis := &coredata.RiskAnalysis{}
			if err := analysis.LoadByID(ctx, tx, scope, tp.RiskAnalysisID); err != nil {
				return fmt.Errorf("cannot load risk analysis: %w", err)
			}

			v := validator.New()
			validateScoresAgainstMatrix(
				v,
				analysis,
				tp.InherentLikelihood,
				tp.InherentImpact,
				"inherent_likelihood",
				"inherent_impact",
			)
			validateScoresAgainstMatrix(
				v,
				analysis,
				tp.ResidualLikelihood,
				tp.ResidualImpact,
				"residual_likelihood",
				"residual_impact",
			)
			requireAcceptedScoresMatchInherent(
				v,
				tp.Treatment,
				tp.InherentLikelihood,
				tp.InherentImpact,
				tp.ResidualLikelihood,
				tp.ResidualImpact,
			)

			if err := v.Error(); err != nil {
				return fmt.Errorf("cannot validate scores: %w", err)
			}

			if tp.Treatment == coredata.RiskTreatmentAccepted && previousTreatment != coredata.RiskTreatmentAccepted {
				var mappings coredata.RiskTreatmentPlanInternalControls
				if err := mappings.LoadByRiskTreatmentPlanIDs(ctx, tx, scope, []gid.GID{tp.ID}); err != nil {
					return fmt.Errorf("cannot load risk treatment plan internal controls: %w", err)
				}

				if len(mappings) > 0 {
					return fmt.Errorf("cannot accept risk treatment plan with internal controls: %w", errInternalControlsNotAllowedForAccepted())
				}
			}

			tp.UpdatedAt = time.Now()
			if err := tp.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot persist risk treatment plan: %w", err)
			}

			internalControlIDs, err := loadRiskTreatmentPlanInternalControlIDs(ctx, tx, scope, tp.ID)
			if err != nil {
				return fmt.Errorf("cannot load risk treatment plan internal control ids: %w", err)
			}

			if err := insertRiskTreatmentPlanEvent(
				ctx,
				tx,
				scope,
				tp,
				coredata.RiskTreatmentPlanEventTypeUpdated,
				internalControlIDs,
				tp.UpdatedAt,
			); err != nil {
				return fmt.Errorf("cannot record risk treatment plan updated event: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot update risk treatment plan: %w", err)
	}

	return tp, nil
}

func (s *Service) DeleteRiskTreatmentPlan(ctx context.Context, scope coredata.Scoper, id gid.GID) error {
	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			tp := &coredata.RiskTreatmentPlan{}
			if err := tp.LoadByIDForUpdate(ctx, tx, scope, id); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return nil
				}

				return fmt.Errorf("cannot load risk treatment plan: %w", err)
			}

			internalControlIDs, err := loadRiskTreatmentPlanInternalControlIDs(ctx, tx, scope, tp.ID)
			if err != nil {
				return fmt.Errorf("cannot load risk treatment plan internal control ids: %w", err)
			}

			if err := insertRiskTreatmentPlanEvent(
				ctx,
				tx,
				scope,
				tp,
				coredata.RiskTreatmentPlanEventTypeDeleted,
				internalControlIDs,
				time.Now(),
			); err != nil {
				return fmt.Errorf("cannot record risk treatment plan deleted event: %w", err)
			}

			if err := tp.Delete(ctx, tx, scope, id); err != nil {
				return fmt.Errorf("cannot delete risk treatment plan row: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return fmt.Errorf("cannot delete risk treatment plan: %w", err)
	}

	return nil
}

func (s *Service) ListRiskTreatmentPlansForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[coredata.RiskTreatmentPlanOrderField],
	filter *coredata.RiskTreatmentPlanFilter,
) (*page.Page[*coredata.RiskTreatmentPlan, coredata.RiskTreatmentPlanOrderField], error) {
	var results coredata.RiskTreatmentPlans

	filter, err := prepareRiskTreatmentPlanFilter(filter)
	if err != nil {
		return nil, err
	}

	err = s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := results.LoadByOrganizationID(ctx, conn, scope, organizationID, cursor, filter); err != nil {
				return fmt.Errorf("cannot list risk treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list organization risk treatment plans: %w", err)
	}

	return page.NewPage(results, cursor), nil
}

func (s *Service) CountRiskTreatmentPlansForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	filter *coredata.RiskTreatmentPlanFilter,
) (int, error) {
	var count int

	filter, err := prepareRiskTreatmentPlanFilter(filter)
	if err != nil {
		return 0, err
	}

	err = s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			tps := &coredata.RiskTreatmentPlans{}

			count, err = tps.CountByOrganizationID(ctx, conn, scope, organizationID, filter)
			if err != nil {
				return fmt.Errorf("cannot count risk treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count organization risk treatment plans: %w", err)
	}

	return count, nil
}

func (s *Service) ListRiskTreatmentPlansForRiskID(
	ctx context.Context,
	scope coredata.Scoper,
	riskID gid.GID,
	cursor *page.Cursor[coredata.RiskTreatmentPlanOrderField],
	filter *coredata.RiskTreatmentPlanFilter,
) (*page.Page[*coredata.RiskTreatmentPlan, coredata.RiskTreatmentPlanOrderField], error) {
	var results coredata.RiskTreatmentPlans

	filter, err := prepareRiskTreatmentPlanFilter(filter)
	if err != nil {
		return nil, err
	}

	err = s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := results.LoadByRiskID(ctx, conn, scope, riskID, cursor, filter); err != nil {
				return fmt.Errorf("cannot list risk treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list risk treatment plans: %w", err)
	}

	return page.NewPage(results, cursor), nil
}

func (s *Service) CountRiskTreatmentPlansForRiskID(
	ctx context.Context,
	scope coredata.Scoper,
	riskID gid.GID,
	filter *coredata.RiskTreatmentPlanFilter,
) (int, error) {
	var count int

	filter, err := prepareRiskTreatmentPlanFilter(filter)
	if err != nil {
		return 0, err
	}

	err = s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			tps := &coredata.RiskTreatmentPlans{}

			count, err = tps.CountByRiskID(ctx, conn, scope, riskID, filter)
			if err != nil {
				return fmt.Errorf("cannot count risk treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count risk treatment plans: %w", err)
	}

	return count, nil
}

func (s *Service) ListRiskTreatmentPlansForRiskAnalysisID(
	ctx context.Context,
	scope coredata.Scoper,
	riskAnalysisID gid.GID,
	cursor *page.Cursor[coredata.RiskTreatmentPlanOrderField],
	filter *coredata.RiskTreatmentPlanFilter,
) (*page.Page[*coredata.RiskTreatmentPlan, coredata.RiskTreatmentPlanOrderField], error) {
	var results coredata.RiskTreatmentPlans

	filter, err := prepareRiskTreatmentPlanFilter(filter)
	if err != nil {
		return nil, err
	}

	err = s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := results.LoadByRiskAnalysisID(ctx, conn, scope, riskAnalysisID, cursor, filter); err != nil {
				return fmt.Errorf("cannot list risk treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list analysis treatment plans: %w", err)
	}

	return page.NewPage(results, cursor), nil
}

func (s *Service) CountRiskTreatmentPlansForRiskAnalysisID(
	ctx context.Context,
	scope coredata.Scoper,
	riskAnalysisID gid.GID,
	filter *coredata.RiskTreatmentPlanFilter,
) (int, error) {
	var count int

	filter, err := prepareRiskTreatmentPlanFilter(filter)
	if err != nil {
		return 0, err
	}

	err = s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			tps := &coredata.RiskTreatmentPlans{}

			count, err = tps.CountByRiskAnalysisID(ctx, conn, scope, riskAnalysisID, filter)
			if err != nil {
				return fmt.Errorf("cannot count risk treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count analysis treatment plans: %w", err)
	}

	return count, nil
}

func errInternalControlsNotAllowedForAccepted() error {
	return validator.ValidationErrors{
		{
			Field:   "internal_control_id",
			Code:    validator.ErrorCodeCustom,
			Message: "cannot be linked to an accepted risk treatment plan",
		},
	}
}

func (s *Service) CreateInternalControlMapping(
	ctx context.Context,
	scope coredata.Scoper,
	riskTreatmentPlanID gid.GID,
	internalControlID gid.GID,
) (*coredata.RiskTreatmentPlan, *coredata.InternalControl, error) {
	tp := &coredata.RiskTreatmentPlan{}
	internalControl := &coredata.InternalControl{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := tp.LoadByIDForUpdate(ctx, tx, scope, riskTreatmentPlanID); err != nil {
				return fmt.Errorf("cannot load risk treatment plan: %w", err)
			}

			if tp.Treatment == coredata.RiskTreatmentAccepted {
				return fmt.Errorf("cannot link internal controls to accepted risk treatment plan: %w", errInternalControlsNotAllowedForAccepted())
			}

			if err := internalControl.LoadByID(ctx, tx, scope, internalControlID); err != nil {
				return fmt.Errorf("cannot load internal control: %w", err)
			}

			if internalControl.OrganizationID != tp.OrganizationID {
				return fmt.Errorf("cannot verify internal control organization: %w", coredata.ErrResourceNotFound)
			}

			now := time.Now()
			mapping := &coredata.RiskTreatmentPlanInternalControl{
				RiskTreatmentPlanID: tp.ID,
				InternalControlID:   internalControl.ID,
				OrganizationID:      tp.OrganizationID,
				CreatedAt:           now,
			}

			if err := mapping.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert risk treatment plan internal control: %w", err)
			}

			internalControlIDs, err := loadRiskTreatmentPlanInternalControlIDs(ctx, tx, scope, tp.ID)
			if err != nil {
				return fmt.Errorf("cannot load risk treatment plan internal control ids: %w", err)
			}

			if err := insertRiskTreatmentPlanEvent(
				ctx,
				tx,
				scope,
				tp,
				coredata.RiskTreatmentPlanEventTypeInternalControlLinked,
				internalControlIDs,
				now,
			); err != nil {
				return fmt.Errorf("cannot record risk treatment plan internal control linked event: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot create risk treatment plan internal control: %w", err)
	}

	return tp, internalControl, nil
}

func (s *Service) DeleteInternalControlMapping(
	ctx context.Context,
	scope coredata.Scoper,
	riskTreatmentPlanID gid.GID,
	internalControlID gid.GID,
) (*coredata.RiskTreatmentPlan, *coredata.InternalControl, error) {
	tp := &coredata.RiskTreatmentPlan{}
	internalControl := &coredata.InternalControl{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := tp.LoadByIDForUpdate(ctx, tx, scope, riskTreatmentPlanID); err != nil {
				return fmt.Errorf("cannot load risk treatment plan: %w", err)
			}

			if err := internalControl.LoadByID(ctx, tx, scope, internalControlID); err != nil {
				return fmt.Errorf("cannot load internal control: %w", err)
			}

			mapping := coredata.RiskTreatmentPlanInternalControl{}

			deleted, err := mapping.Delete(ctx, tx, scope, tp.ID, internalControl.ID)
			if err != nil {
				return fmt.Errorf("cannot delete risk treatment plan internal control: %w", err)
			}

			if !deleted {
				return nil
			}

			internalControlIDs, err := loadRiskTreatmentPlanInternalControlIDs(ctx, tx, scope, tp.ID)
			if err != nil {
				return fmt.Errorf("cannot load risk treatment plan internal control ids: %w", err)
			}

			if err := insertRiskTreatmentPlanEvent(
				ctx,
				tx,
				scope,
				tp,
				coredata.RiskTreatmentPlanEventTypeInternalControlUnlinked,
				internalControlIDs,
				time.Now(),
			); err != nil {
				return fmt.Errorf("cannot record risk treatment plan internal control unlinked event: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot remove risk treatment plan internal control: %w", err)
	}

	return tp, internalControl, nil
}

func (s *Service) ListRiskTreatmentPlansForInternalControlID(
	ctx context.Context,
	scope coredata.Scoper,
	internalControlID gid.GID,
	cursor *page.Cursor[coredata.RiskTreatmentPlanOrderField],
	filter *coredata.RiskTreatmentPlanFilter,
) (*page.Page[*coredata.RiskTreatmentPlan, coredata.RiskTreatmentPlanOrderField], error) {
	var results coredata.RiskTreatmentPlans

	filter, err := prepareRiskTreatmentPlanFilter(filter)
	if err != nil {
		return nil, err
	}

	err = s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := results.LoadByInternalControlID(ctx, conn, scope, internalControlID, cursor, filter); err != nil {
				return fmt.Errorf("cannot list risk treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list internal control risk treatment plans: %w", err)
	}

	return page.NewPage(results, cursor), nil
}

func (s *Service) CountRiskTreatmentPlansForInternalControlID(
	ctx context.Context,
	scope coredata.Scoper,
	internalControlID gid.GID,
	filter *coredata.RiskTreatmentPlanFilter,
) (int, error) {
	var count int

	filter, err := prepareRiskTreatmentPlanFilter(filter)
	if err != nil {
		return 0, err
	}

	err = s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			tps := &coredata.RiskTreatmentPlans{}

			count, err = tps.CountByInternalControlID(ctx, conn, scope, internalControlID, filter)
			if err != nil {
				return fmt.Errorf("cannot count risk treatment plans: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count internal control risk treatment plans: %w", err)
	}

	return count, nil
}

func (s *Service) GetRiskAnalysisMatrixCells(
	ctx context.Context,
	scope coredata.Scoper,
	riskAnalysisID gid.GID,
	asOf *time.Time,
) ([]*coredata.RiskAnalysisMatrixCell, error) {
	if asOf != nil {
		cells, err := s.loadMatrixCellsAsOf(ctx, scope, riskAnalysisID, *asOf)
		if err != nil {
			return nil, fmt.Errorf("cannot get risk analysis matrix cells: %w", err)
		}

		return cells, nil
	}

	var counts []*coredata.RiskAnalysisMatrixCell

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			tps := coredata.RiskTreatmentPlans{}

			var err error

			counts, err = tps.CountMatrixCellsByRiskAnalysisID(ctx, conn, scope, riskAnalysisID)
			if err != nil {
				return fmt.Errorf("cannot count risk analysis matrix cells: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot get risk analysis matrix cells: %w", err)
	}

	if counts == nil {
		return []*coredata.RiskAnalysisMatrixCell{}, nil
	}

	return counts, nil
}

func riskTreatmentPlanFilterOrEmpty(filter *coredata.RiskTreatmentPlanFilter) *coredata.RiskTreatmentPlanFilter {
	if filter != nil {
		return filter
	}

	return coredata.NewRiskTreatmentPlanFilter(nil, nil, nil)
}

func prepareRiskTreatmentPlanFilter(filter *coredata.RiskTreatmentPlanFilter) (*coredata.RiskTreatmentPlanFilter, error) {
	filter = riskTreatmentPlanFilterOrEmpty(filter)
	if err := validateRiskTreatmentPlanFilter(filter); err != nil {
		return nil, err
	}

	return filter, nil
}

func validateRiskTreatmentPlanFilter(filter *coredata.RiskTreatmentPlanFilter) error {
	if filter.IsEmpty() {
		return nil
	}

	v := validator.New()
	v.Check(
		filter.ScoreType(),
		"score_type",
		validator.Required(),
		validator.OneOfSlice(coredata.RiskTreatmentPlanScoreTypes()),
	)
	v.Check(filter.Likelihood(), "likelihood", validator.Required(), validator.Min(1))
	v.Check(filter.Impact(), "impact", validator.Required(), validator.Min(1))

	return v.Error()
}

func (s *Service) riskLinkedToAnalysis(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	riskID gid.GID,
	analysisID gid.GID,
) (bool, error) {
	var links coredata.RiskAnalysisScenarioRisks
	if err := links.LoadByRiskID(ctx, conn, scope, riskID); err != nil {
		return false, fmt.Errorf("cannot load scenario risks: %w", err)
	}

	if len(links) == 0 {
		return false, nil
	}

	scenarioIDs := make([]gid.GID, 0, len(links))
	seenScenarios := make(map[gid.GID]struct{}, len(links))

	for _, link := range links {
		if _, seen := seenScenarios[link.RiskAnalysisScenarioID]; seen {
			continue
		}

		seenScenarios[link.RiskAnalysisScenarioID] = struct{}{}
		scenarioIDs = append(scenarioIDs, link.RiskAnalysisScenarioID)
	}

	var scenarios coredata.RiskAnalysisScenarios
	if err := scenarios.LoadByIDs(ctx, conn, scope, scenarioIDs); err != nil {
		return false, fmt.Errorf("cannot load risk analysis scenarios: %w", err)
	}

	diagramIDs := make([]gid.GID, 0, len(scenarios))
	seenDiagrams := make(map[gid.GID]struct{}, len(scenarios))

	for _, scenario := range scenarios {
		if _, seen := seenDiagrams[scenario.RiskAnalysisDiagramID]; seen {
			continue
		}

		seenDiagrams[scenario.RiskAnalysisDiagramID] = struct{}{}
		diagramIDs = append(diagramIDs, scenario.RiskAnalysisDiagramID)
	}

	var diagrams coredata.RiskAnalysisDiagrams
	if err := diagrams.LoadByIDs(ctx, conn, scope, diagramIDs); err != nil {
		return false, fmt.Errorf("cannot load risk analysis diagrams: %w", err)
	}

	for _, diagram := range diagrams {
		if diagram.RiskAnalysisID == analysisID {
			return true, nil
		}
	}

	return false, nil
}

func (s *Service) GetTreatmentProgress(
	ctx context.Context,
	scope coredata.Scoper,
	riskTreatmentPlanID gid.GID,
) (TreatmentProgress, error) {
	progressByID, err := s.GetTreatmentProgressByIDs(ctx, scope, []gid.GID{riskTreatmentPlanID})
	if err != nil {
		return TreatmentProgress{}, err
	}

	return progressByID[riskTreatmentPlanID], nil
}

func (s *Service) GetTreatmentProgressByIDs(
	ctx context.Context,
	scope coredata.Scoper,
	riskTreatmentPlanIDs []gid.GID,
) (map[gid.GID]TreatmentProgress, error) {
	var progress map[gid.GID]TreatmentProgress

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var err error

			progress, err = s.loadTreatmentProgress(ctx, conn, scope, riskTreatmentPlanIDs)
			if err != nil {
				return fmt.Errorf("cannot load treatment progress: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot get treatment progress: %w", err)
	}

	return progress, nil
}

func (s *Service) loadTreatmentProgress(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	riskTreatmentPlanIDs []gid.GID,
) (map[gid.GID]TreatmentProgress, error) {
	progress := make(map[gid.GID]TreatmentProgress, len(riskTreatmentPlanIDs))
	for _, id := range riskTreatmentPlanIDs {
		progress[id] = TreatmentProgress{}
	}

	if len(riskTreatmentPlanIDs) == 0 {
		return progress, nil
	}

	mappings := coredata.RiskTreatmentPlanInternalControls{}
	if err := mappings.LoadByRiskTreatmentPlanIDs(ctx, conn, scope, riskTreatmentPlanIDs); err != nil {
		return nil, fmt.Errorf("cannot load risk treatment plan internal controls: %w", err)
	}

	internalControlIDs := make([]gid.GID, 0, len(mappings))
	seenInternalControls := make(map[gid.GID]struct{}, len(mappings))

	for _, mapping := range mappings {
		if _, seen := seenInternalControls[mapping.InternalControlID]; seen {
			continue
		}

		seenInternalControls[mapping.InternalControlID] = struct{}{}
		internalControlIDs = append(internalControlIDs, mapping.InternalControlID)
	}

	internalControls := coredata.InternalControls{}
	if len(internalControlIDs) > 0 {
		if err := internalControls.LoadByIDs(ctx, conn, scope, internalControlIDs); err != nil {
			return nil, fmt.Errorf("cannot load internal controls: %w", err)
		}
	}

	byID := make(map[gid.GID]*coredata.InternalControl, len(internalControls))
	for _, internalControl := range internalControls {
		byID[internalControl.ID] = internalControl
	}

	for _, mapping := range mappings {
		planProgress := progress[mapping.RiskTreatmentPlanID]
		planProgress.Total++

		internalControl := byID[mapping.InternalControlID]
		if internalControl == nil {
			return nil, fmt.Errorf("cannot load internal control %q for risk treatment plan", mapping.InternalControlID)
		}

		switch internalControl.State {
		case coredata.InternalControlStateImplemented:
			planProgress.Done++
		case coredata.InternalControlStateInProgress:
			planProgress.InProgress++
		case coredata.InternalControlStateNotImplemented:
			planProgress.NotImplemented++
		}

		progress[mapping.RiskTreatmentPlanID] = planProgress
	}

	return progress, nil
}
