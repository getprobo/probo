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
	"slices"
	"strings"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/validator"
)

type AuditProgramService struct {
	svc *Service
}

type (
	CreateAuditProgramRequest struct {
		OrganizationID gid.GID
		FrameworkID    gid.GID
		Name           string
		ValidFrom      *time.Time
		ValidUntil     *time.Time
	}

	UpdateAuditProgramRequest struct {
		ID          gid.GID
		Name        *string
		ValidFrom   **time.Time
		ValidUntil  **time.Time
		FrameworkID *gid.GID
	}

	PlanNextAuditRequest struct {
		AuditProgramID gid.GID
		// AuditProgramRole is the free-text role of the planned audit, such as
		// "Surveillance 1".
		AuditProgramRole *string
	}
)

func (r *CreateAuditProgramRequest) Validate() error {
	v := validator.New()

	v.Check(r.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(r.FrameworkID, "framework_id", validator.Required(), validator.GID(coredata.FrameworkEntityType))
	v.Check(r.Name, "name", validator.Required(), validator.SafeTextNoNewLine(TitleMaxLength))
	v.Check(r.ValidUntil, "valid_until", validator.After(r.ValidFrom), auditProgramWindowLimit(r.ValidFrom))

	return v.Error()
}

func (r *UpdateAuditProgramRequest) Validate() error {
	v := validator.New()

	v.Check(r.ID, "id", validator.Required(), validator.GID(coredata.AuditProgramEntityType))

	if r.Name != nil {
		v.Check(*r.Name, "name", validator.Required(), validator.SafeTextNoNewLine(TitleMaxLength))
	}

	v.Check(r.FrameworkID, "framework_id", validator.GID(coredata.FrameworkEntityType))

	return v.Error()
}

func (r *PlanNextAuditRequest) Validate() error {
	v := validator.New()

	v.Check(r.AuditProgramID, "id", validator.Required(), validator.GID(coredata.AuditProgramEntityType))
	v.Check(normalizeAuditProgramRole(r.AuditProgramRole), "audit_program_role", validator.SafeTextNoNewLine(TitleMaxLength))

	return v.Error()
}

// auditProgramWindowLimit refuses a certificate window longer than the
// yearly slots the cycle can split it into.
func auditProgramWindowLimit(validFrom *time.Time) validator.ValidatorFunc {
	return func(value any) *validator.ValidationError {
		validUntil, ok := value.(time.Time)
		if !ok || validFrom == nil {
			return nil
		}

		if !validUntil.After(validFrom.AddDate(auditProgramMaxSlots, 0, 0)) {
			return nil
		}

		return &validator.ValidationError{
			Code:    validator.ErrorCodeCustom,
			Message: fmt.Sprintf("the certificate window cannot exceed %d years", auditProgramMaxSlots),
		}
	}
}

// loadAuditProgramFramework loads the framework a program covers, which
// must belong to the program's organization.
func loadAuditProgramFramework(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
	frameworkID gid.GID,
) error {
	framework := &coredata.Framework{}
	if err := framework.LoadByID(ctx, conn, scope, frameworkID); err != nil {
		return fmt.Errorf("cannot load framework: %w", err)
	}

	if framework.OrganizationID != organizationID {
		return fmt.Errorf("framework %q: %w", frameworkID, coredata.ErrResourceNotFound)
	}

	return nil
}

func (s AuditProgramService) Get(
	ctx context.Context,
	scope coredata.Scoper,
	auditProgramID gid.GID,
) (*coredata.AuditProgram, error) {
	auditProgram := &coredata.AuditProgram{}

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := auditProgram.LoadByID(ctx, conn, scope, auditProgramID); err != nil {
				return fmt.Errorf("cannot load audit program: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return auditProgram, nil
}

func (s AuditProgramService) GetByIDs(
	ctx context.Context,
	scope coredata.Scoper,
	auditProgramIDs ...gid.GID,
) (coredata.AuditPrograms, error) {
	var auditPrograms coredata.AuditPrograms

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := auditPrograms.LoadByIDs(
				ctx,
				conn,
				scope,
				auditProgramIDs,
			); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load audit programs by ids: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return auditPrograms, nil
}

func (s *AuditProgramService) Create(
	ctx context.Context,
	scope coredata.Scoper,
	req *CreateAuditProgramRequest,
) (*coredata.AuditProgram, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	now := time.Now()
	auditProgram := &coredata.AuditProgram{
		ID:             gid.New(scope.GetTenantID(), coredata.AuditProgramEntityType),
		OrganizationID: req.OrganizationID,
		FrameworkID:    req.FrameworkID,
		Name:           strings.TrimSpace(req.Name),
		ValidFrom:      req.ValidFrom,
		ValidUntil:     req.ValidUntil,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, conn, scope, req.OrganizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			if err := loadAuditProgramFramework(ctx, conn, scope, organization.ID, req.FrameworkID); err != nil {
				return err
			}

			if err := auditProgram.Insert(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot insert audit program: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return auditProgram, nil
}

func (s *AuditProgramService) Update(
	ctx context.Context,
	scope coredata.Scoper,
	req *UpdateAuditProgramRequest,
) (*coredata.AuditProgram, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	auditProgram := &coredata.AuditProgram{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			if err := auditProgram.LoadByID(ctx, conn, scope, req.ID); err != nil {
				return fmt.Errorf("cannot load audit program: %w", err)
			}

			if req.Name != nil {
				auditProgram.Name = strings.TrimSpace(*req.Name)
			}

			if req.ValidFrom != nil {
				auditProgram.ValidFrom = *req.ValidFrom
			}

			if req.ValidUntil != nil {
				auditProgram.ValidUntil = *req.ValidUntil
			}

			frameworkChanged := req.FrameworkID != nil && *req.FrameworkID != auditProgram.FrameworkID
			if frameworkChanged {
				if err := loadAuditProgramFramework(ctx, conn, scope, auditProgram.OrganizationID, *req.FrameworkID); err != nil {
					return err
				}

				auditProgram.FrameworkID = *req.FrameworkID
			}

			v := validator.New()
			v.Check(
				auditProgram.ValidUntil,
				"valid_until",
				validator.After(auditProgram.ValidFrom),
				auditProgramWindowLimit(auditProgram.ValidFrom),
			)

			if err := v.Error(); err != nil {
				return fmt.Errorf("invalid request: %w", err)
			}

			auditProgram.UpdatedAt = time.Now()

			if err := auditProgram.Update(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot update audit program: %w", err)
			}

			if !frameworkChanged {
				return nil
			}

			audits := coredata.Audits{}

			orphans, err := audits.CountByAuditProgramIDWithoutFramework(ctx, conn, scope, auditProgram.ID, auditProgram.FrameworkID)
			if err != nil {
				return fmt.Errorf("cannot count audits: %w", err)
			}

			v = validator.New()
			v.Check(auditProgram.FrameworkID, "framework_id", func(any) *validator.ValidationError {
				if orphans == 0 {
					return nil
				}

				return &validator.ValidationError{
					Code:    validator.ErrorCodeCustom,
					Message: "every linked audit must cover the program framework",
				}
			})

			if err := v.Error(); err != nil {
				return fmt.Errorf("invalid request: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return auditProgram, nil
}

func (s AuditProgramService) Delete(
	ctx context.Context,
	scope coredata.Scoper,
	auditProgramID gid.GID,
) error {
	auditProgram := coredata.AuditProgram{ID: auditProgramID}

	return s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := auditProgram.Delete(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot delete audit program: %w", err)
			}

			return nil
		},
	)
}

func (s AuditProgramService) ListForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[coredata.AuditProgramOrderField],
) (*page.Page[*coredata.AuditProgram, coredata.AuditProgramOrderField], error) {
	var auditPrograms coredata.AuditPrograms

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := auditPrograms.LoadByOrganizationID(ctx, conn, scope, organizationID, cursor); err != nil {
				return fmt.Errorf("cannot load audit programs: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(auditPrograms, cursor), nil
}

func (s AuditProgramService) CountForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			auditPrograms := coredata.AuditPrograms{}

			count, err = auditPrograms.CountByOrganizationID(ctx, conn, scope, organizationID)
			if err != nil {
				return fmt.Errorf("cannot count audit programs: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s AuditProgramService) ListAuditsForAuditProgramID(
	ctx context.Context,
	scope coredata.Scoper,
	auditProgramID gid.GID,
	cursor *page.Cursor[coredata.AuditOrderField],
) (*page.Page[*coredata.Audit, coredata.AuditOrderField], error) {
	var audits coredata.Audits

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := audits.LoadByAuditProgramID(ctx, conn, scope, auditProgramID, cursor); err != nil {
				return fmt.Errorf("cannot load audits: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(audits, cursor), nil
}

func (s AuditProgramService) CountAuditsForAuditProgramID(
	ctx context.Context,
	scope coredata.Scoper,
	auditProgramID gid.GID,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			audits := coredata.Audits{}

			count, err = audits.CountByAuditProgramID(ctx, conn, scope, auditProgramID)
			if err != nil {
				return fmt.Errorf("cannot count audits: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// auditProgramCoversFramework reports whether the program's framework is
// one of frameworkIDs.
func auditProgramCoversFramework(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	auditProgramID gid.GID,
	frameworkIDs []gid.GID,
) (bool, error) {
	auditProgram := &coredata.AuditProgram{}
	if err := auditProgram.LoadByID(ctx, conn, scope, auditProgramID); err != nil {
		return false, fmt.Errorf("cannot load audit program: %w", err)
	}

	return slices.Contains(frameworkIDs, auditProgram.FrameworkID), nil
}

// checkAuditProgramLink returns NotFound when the program is not visible
// in the audit's organization, and a validation error on
// audit_program_id when frameworkIDs lack the program framework.
func checkAuditProgramLink(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
	auditProgramID gid.GID,
	frameworkIDs []gid.GID,
) error {
	auditProgram := &coredata.AuditProgram{}
	if err := auditProgram.LoadByID(ctx, conn, scope, auditProgramID); err != nil {
		return fmt.Errorf("cannot load audit program: %w", err)
	}

	if auditProgram.OrganizationID != organizationID {
		return fmt.Errorf("audit program %q: %w", auditProgramID, coredata.ErrResourceNotFound)
	}

	v := validator.New()
	v.Check(auditProgramID, "audit_program_id", func(any) *validator.ValidationError {
		if slices.Contains(frameworkIDs, auditProgram.FrameworkID) {
			return nil
		}

		return &validator.ValidationError{
			Code:    validator.ErrorCodeCustom,
			Message: "the audit must cover the program framework",
		}
	})

	if err := v.Error(); err != nil {
		return fmt.Errorf("invalid request: %w", err)
	}

	return nil
}

func (s AuditProgramService) CyclesByAuditPrograms(
	ctx context.Context,
	scope coredata.Scoper,
	auditPrograms coredata.AuditPrograms,
) (map[gid.GID]*AuditProgramCycle, error) {
	auditProgramIDs := make([]gid.GID, 0, len(auditPrograms))
	for _, auditProgram := range auditPrograms {
		auditProgramIDs = append(auditProgramIDs, auditProgram.ID)
	}

	var audits coredata.Audits

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := audits.LoadAllByAuditProgramIDs(ctx, conn, scope, auditProgramIDs); err != nil {
				return fmt.Errorf("cannot load audits: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	byProgram := make(map[gid.GID]coredata.Audits, len(auditPrograms))
	for _, audit := range audits {
		byProgram[*audit.AuditProgramID] = append(byProgram[*audit.AuditProgramID], audit)
	}

	now := time.Now()

	cycles := make(map[gid.GID]*AuditProgramCycle, len(auditPrograms))
	for _, auditProgram := range auditPrograms {
		cycles[auditProgram.ID] = NewAuditProgramCycle(auditProgram, byProgram[auditProgram.ID], now)
	}

	return cycles, nil
}

func (s AuditProgramService) Cycle(
	ctx context.Context,
	scope coredata.Scoper,
	auditProgram *coredata.AuditProgram,
) (*AuditProgramCycle, error) {
	cycles, err := s.CyclesByAuditPrograms(ctx, scope, coredata.AuditPrograms{auditProgram})
	if err != nil {
		return nil, err
	}

	return cycles[auditProgram.ID], nil
}

// PlanNextAudit creates the next audit of the cycle, linked to the program,
// with the program framework, the firm of the latest audit, and the
// requested role. It refuses while another linked audit is still open.
func (s *AuditProgramService) PlanNextAudit(
	ctx context.Context,
	scope coredata.Scoper,
	req *PlanNextAuditRequest,
) (*coredata.Audit, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	auditProgramID := req.AuditProgramID
	role := normalizeAuditProgramRole(req.AuditProgramRole)

	var audit *coredata.Audit

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			auditProgram := &coredata.AuditProgram{}
			if err := auditProgram.LoadByIDForUpdate(ctx, conn, scope, auditProgramID); err != nil {
				return fmt.Errorf("cannot load audit program: %w", err)
			}

			var audits coredata.Audits
			if err := audits.LoadAllByAuditProgramIDs(ctx, conn, scope, []gid.GID{auditProgram.ID}); err != nil {
				return fmt.Errorf("cannot load audits: %w", err)
			}

			v := validator.New()
			v.Check(auditProgramID, "id", func(any) *validator.ValidationError {
				for _, existing := range audits {
					if isOpenAuditState(existing.State) {
						return &validator.ValidationError{
							Code:    validator.ErrorCodeCustom,
							Message: "an open audit is already planned for this program",
						}
					}
				}

				return nil
			})

			if err := v.Error(); err != nil {
				return fmt.Errorf("invalid request: %w", err)
			}

			now := time.Now()
			cycle := NewAuditProgramCycle(auditProgram, audits, now)

			year := now.Year()
			if cycle.NextAuditDueAt != nil {
				year = cycle.NextAuditDueAt.Year()
			}

			name := plannedAuditName(auditProgram.Name, role, year)

			audit = &coredata.Audit{
				ID:               gid.New(scope.GetTenantID(), coredata.AuditEntityType),
				Name:             &name,
				OrganizationID:   auditProgram.OrganizationID,
				AuditProgramID:   &auditProgram.ID,
				AuditProgramRole: role,
				State:            coredata.AuditStateToBook,
				CreatedAt:        now,
				UpdatedAt:        now,
			}

			if latest := latestAudit(audits); latest != nil {
				audit.Firm = latest.Firm
			}

			if err := audit.Insert(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot insert audit: %w", err)
			}

			if err := coredata.UpsertSearchResource(
				ctx,
				conn,
				audit.ID,
				audit.OrganizationID,
				name,
				audit.SearchText(),
			); err != nil {
				return fmt.Errorf("cannot sync search: %w", err)
			}

			auditFramework := &coredata.AuditFramework{
				AuditID:        audit.ID,
				FrameworkID:    auditProgram.FrameworkID,
				OrganizationID: auditProgram.OrganizationID,
				CreatedAt:      now,
			}
			if err := auditFramework.Insert(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot link framework: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return audit, nil
}

// plannedAuditName names the planned audit after its program, role and
// year. The role keeps at most half of the audit name limit in bytes and the
// program name is shortened to the rest, so the whole name always fits.
func plannedAuditName(programName string, role *string, year int) string {
	yearSuffix := fmt.Sprintf(" %d", year)

	suffix := yearSuffix
	if role != nil {
		roleLimit := TitleMaxLength/2 - len(" - ") - len(yearSuffix)
		suffix = " - " + truncateUTF8(*role, roleLimit) + yearSuffix
	}

	return truncateUTF8(programName, TitleMaxLength-len(suffix)) + suffix
}

// truncateUTF8 shortens s to at most limit bytes without splitting a rune.
func truncateUTF8(s string, limit int) string {
	if len(s) <= limit {
		return s
	}

	cut := 0

	for i := range s {
		if i > limit {
			break
		}

		cut = i
	}

	return strings.TrimSpace(s[:cut])
}

func latestAudit(audits coredata.Audits) *coredata.Audit {
	var latest *coredata.Audit
	for _, audit := range audits {
		if latest == nil || audit.CreatedAt.After(latest.CreatedAt) {
			latest = audit
		}
	}

	return latest
}
