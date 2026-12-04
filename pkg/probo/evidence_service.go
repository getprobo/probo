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

package probo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.gearno.de/crypto/uuid"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/filevalidation"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/validator"
)

type (
	EvidenceService struct {
		svc           *Service
		fileValidator *filevalidation.FileValidator
	}

	UploadInternalControlEvidenceRequest struct {
		InternalControlID gid.GID
		URL               *string
		File              FileUpload
	}

	UpdateEvidenceRequest struct {
		ID          gid.GID
		PeriodStart **time.Time
		PeriodEnd   **time.Time
		ValidUntil  **time.Time
	}
)

func (umer *UploadInternalControlEvidenceRequest) Validate() error {
	v := validator.New()

	v.Check(umer.InternalControlID, "internal_control_id", validator.Required(), validator.GID(coredata.InternalControlEntityType))
	v.Check(umer.URL, "url", validator.URL())
	v.Check(umer.File, "file", validator.Required())
	v.Check(umer.File.Size, "file.size", validator.Min(1))

	return v.Error()
}

func (uer *UpdateEvidenceRequest) Validate() error {
	v := validator.New()

	v.Check(uer.ID, "id", validator.Required(), validator.GID(coredata.EvidenceEntityType))

	return v.Error()
}

func (s EvidenceService) Get(
	ctx context.Context, scope coredata.Scoper,
	evidenceID gid.GID,
) (*coredata.Evidence, error) {
	evidence := &coredata.Evidence{}

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := evidence.LoadByID(ctx, conn, scope, evidenceID); err != nil {
				return fmt.Errorf("cannot load evidence %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load evidence: %w", err)
	}

	return evidence, nil
}

func (s EvidenceService) GetByIDs(
	ctx context.Context,
	scope coredata.Scoper,
	evidenceIDs ...gid.GID,
) (coredata.Evidences, error) {
	var evidences coredata.Evidences

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := evidences.LoadByIDs(ctx, conn, scope, evidenceIDs); err != nil &&
				!errors.Is(err, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load evidences by ids: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return evidences, nil
}

func (s EvidenceService) UploadInternalControlEvidence(
	ctx context.Context, scope coredata.Scoper,
	req UploadInternalControlEvidenceRequest,
) (*coredata.Evidence, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	now := time.Now()
	evidenceID := gid.New(scope.GetTenantID(), coredata.EvidenceEntityType)

	referenceID, err := uuid.NewV4()
	if err != nil {
		return nil, fmt.Errorf("cannot generate reference id: %w", err)
	}

	evidence := &coredata.Evidence{
		ID:                evidenceID,
		InternalControlID: req.InternalControlID,
		State:             coredata.EvidenceStateFulfilled,
		ReferenceID:       "custom-evidence-" + referenceID.String(),
		Type:              coredata.EvidenceTypeFile,
		DescriptionStatus: coredata.EvidenceDescriptionStatusPending,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	err = s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			internalControl := &coredata.InternalControl{}

			var (
				file *coredata.File
				err  error
			)

			if err := internalControl.LoadByID(ctx, conn, scope, req.InternalControlID); err != nil {
				return fmt.Errorf("cannot load internal control %q: %w", req.InternalControlID, err)
			}

			file, err = s.svc.Files.UploadAndSaveFile(
				ctx,
				scope,
				s.fileValidator,
				map[string]string{
					"type":            "evidence",
					"evidence-id":     evidenceID.String(),
					"organization-id": internalControl.OrganizationID.String(),
				},
				&req.File)
			if err != nil {
				if validationErrors, ok := fileUploadValidationErrors(err); ok {
					return validationErrors
				}

				return fmt.Errorf("cannot upload or file: %w", err)
			}

			evidence.OrganizationID = internalControl.OrganizationID
			evidence.EvidenceFileId = &file.ID
			evidence.InternalControlID = req.InternalControlID
			evidence.ValidUntil = coredata.NextInternalControlDue(now, internalControl.EvidenceCadence)

			if err := evidence.Insert(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot insert evidence: %w", err)
			}

			if err := coredata.UpsertSearchResource(
				ctx,
				conn,
				evidence.ID,
				evidence.OrganizationID,
				evidence.ReferenceID,
				evidence.SearchText(),
			); err != nil {
				return fmt.Errorf("cannot sync search: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		// TODO try do delete file from s3 if it's a file type
		return nil, err
	}

	return evidence, nil
}

func fileUploadValidationErrors(err error) (validator.ValidationErrors, bool) {
	fileErr, ok := errors.AsType[*filevalidation.Error](err)
	if !ok {
		return nil, false
	}

	return validator.ValidationErrors{
		{
			Field:   "file",
			Code:    fileErr.Code(),
			Message: fileErr.Error(),
		},
	}, true
}

func (s EvidenceService) CountForInternalControlID(
	ctx context.Context, scope coredata.Scoper,
	internalControlID gid.GID,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			evidences := coredata.Evidences{}

			count, err = evidences.CountByInternalControlID(ctx, conn, scope, internalControlID)
			if err != nil {
				return fmt.Errorf("cannot count evidences: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s EvidenceService) ListForInternalControlID(
	ctx context.Context, scope coredata.Scoper,
	internalControlID gid.GID,
	cursor *page.Cursor[coredata.EvidenceOrderField],
) (*page.Page[*coredata.Evidence, coredata.EvidenceOrderField], error) {
	var evidences coredata.Evidences

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return evidences.LoadByInternalControlID(
				ctx,
				conn,
				scope,
				internalControlID,
				cursor,
			)
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(evidences, cursor), nil
}

func (s EvidenceService) CountForTaskID(
	ctx context.Context, scope coredata.Scoper,
	taskID gid.GID,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			evidences := coredata.Evidences{}

			count, err = evidences.CountByTaskID(ctx, conn, scope, taskID)
			if err != nil {
				return fmt.Errorf("cannot count evidences: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s EvidenceService) ListForTaskID(
	ctx context.Context, scope coredata.Scoper,
	taskID gid.GID,
	cursor *page.Cursor[coredata.EvidenceOrderField],
) (*page.Page[*coredata.Evidence, coredata.EvidenceOrderField], error) {
	var evidences coredata.Evidences

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return evidences.LoadByTaskID(
				ctx,
				conn,
				scope,
				taskID,
				cursor,
			)
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(evidences, cursor), nil
}

func (s EvidenceService) Update(
	ctx context.Context,
	scope coredata.Scoper,
	req UpdateEvidenceRequest,
) (*coredata.Evidence, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	evidence := &coredata.Evidence{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := coredata.LockID(ctx, tx, scope, "evidences", req.ID); err != nil {
				return fmt.Errorf("cannot lock evidence: %w", err)
			}

			if err := evidence.LoadByID(ctx, tx, scope, req.ID); err != nil {
				return fmt.Errorf("cannot load evidence: %w", err)
			}

			if req.PeriodStart != nil {
				evidence.PeriodStart = *req.PeriodStart
			}

			if req.PeriodEnd != nil {
				evidence.PeriodEnd = *req.PeriodEnd
			}

			if req.ValidUntil != nil {
				evidence.ValidUntil = *req.ValidUntil
			}

			v := validator.New()
			v.Check(evidence.PeriodEnd, "period_end", validator.AfterOrEqual(evidence.PeriodStart))

			if err := v.Error(); err != nil {
				return fmt.Errorf("invalid period: %w", err)
			}

			evidence.UpdatedAt = time.Now()

			if err := evidence.UpdateValidity(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot update evidence validity: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot update evidence: %w", err)
	}

	return evidence, nil
}

func (s *EvidenceService) Delete(
	ctx context.Context, scope coredata.Scoper,
	evidenceID gid.GID,
) error {
	evidence := &coredata.Evidence{ID: evidenceID}

	return s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := coredata.LockID(ctx, tx, scope, "evidences", evidence.ID); err != nil {
				return err
			}

			if err := evidence.Delete(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot delete evidence: %w", err)
			}

			if err := coredata.DeleteSearchResource(ctx, tx, evidence.ID); err != nil {
				return fmt.Errorf("cannot sync search: %w", err)
			}

			return nil
		},
	)
}
