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

package sign

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

// SubjectStatusResult is the subject-status view returned by the public API.
type SubjectStatusResult struct {
	SubjectID           string
	ExternalUserID      string
	Status              AcceptanceStatus
	AcceptedVersionID   *gid.GID
	AcceptedAt          *time.Time
	CurrentVersionID    *gid.GID
	CurrentVersionMajor int
	CurrentVersionMinor int
}

// GetSubjectStatusByExternalUser loads the subject and computes acceptance status.
func (s *Service) GetSubjectStatusByExternalUser(
	ctx context.Context,
	cfg *coredata.Agreement,
	externalUserID string,
) (*SubjectStatusResult, error) {
	scope := coredata.NewScopeFromObjectID(cfg.OrganizationID)

	var (
		subject coredata.AgreementSubject
		status  *SubjectStatus
	)

	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		if err := subject.LoadByExternalUserID(ctx, conn, scope, cfg.OrganizationID, externalUserID); err != nil {
			if errors.Is(err, coredata.ErrResourceNotFound) {
				return ErrSubjectNotFound
			}

			return fmt.Errorf("cannot load subject: %w", err)
		}

		var err error

		status, err = s.computeSubjectStatus(ctx, conn, scope, cfg, &subject)
		if err != nil {
			return fmt.Errorf("cannot compute subject status: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get subject status: %w", err)
	}

	return subjectStatusResult(externalUserID, &subject, status), nil
}

// BatchGetSubjectStatuses authenticates key against each agreement and returns statuses.
func (s *Service) BatchGetSubjectStatuses(
	ctx context.Context,
	key string,
	externalUserID string,
	agreementIDs []gid.GID,
) (map[string]*SubjectStatusResult, error) {
	results := make(map[string]*SubjectStatusResult, len(agreementIDs))

	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		for _, cfgID := range agreementIDs {
			cfgScope := coredata.NewScopeFromObjectID(cfgID)

			var cfg coredata.Agreement
			if err := cfg.LoadByID(ctx, conn, cfgScope, cfgID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrAgreementNotFound
				}

				return fmt.Errorf("cannot load agreement: %w", err)
			}

			if err := s.authenticateAgreementKeyConn(ctx, conn, key, &cfg); err != nil {
				return fmt.Errorf("cannot authenticate agreement key: %w", err)
			}

			scope := coredata.NewScopeFromObjectID(cfg.OrganizationID)

			var subject coredata.AgreementSubject
			if err := subject.LoadByExternalUserID(ctx, conn, scope, cfg.OrganizationID, externalUserID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					results[cfgID.String()] = &SubjectStatusResult{
						ExternalUserID: externalUserID,
						Status:         AcceptanceStatusRequired,
					}

					continue
				}

				return fmt.Errorf("cannot load subject: %w", err)
			}

			status, err := s.computeSubjectStatus(ctx, conn, scope, &cfg, &subject)
			if err != nil {
				return fmt.Errorf("cannot compute status: %w", err)
			}

			results[cfgID.String()] = subjectStatusResult(externalUserID, &subject, status)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get batch subject statuses: %w", err)
	}

	return results, nil
}

func subjectStatusResult(
	externalUserID string,
	subject *coredata.AgreementSubject,
	status *SubjectStatus,
) *SubjectStatusResult {
	result := &SubjectStatusResult{
		SubjectID:           subject.ID.String(),
		ExternalUserID:      externalUserID,
		Status:              status.Status,
		AcceptedVersionID:   status.AcceptedVersionID,
		AcceptedAt:          status.AcceptedAt,
		CurrentVersionID:    status.CurrentVersionID,
		CurrentVersionMajor: status.CurrentVersionMajor,
		CurrentVersionMinor: status.CurrentVersionMinor,
	}

	return result
}
