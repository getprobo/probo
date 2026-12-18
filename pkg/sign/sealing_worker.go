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
	"strings"
	"time"

	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.gearno.de/kit/worker"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/hash"
)

const clickwrapSealVersion = 2

type sealingHandler struct {
	pg         *pg.Client
	logger     *log.Logger
	staleAfter time.Duration
}

func NewSealingWorker(
	pgClient *pg.Client,
	logger *log.Logger,
	opts ...worker.Option,
) *worker.Worker[coredata.ClickwrapAcceptance] {
	h := &sealingHandler{
		pg:         pgClient,
		logger:     logger,
		staleAfter: 5 * time.Minute,
	}

	return worker.New(
		"clickwrap-sealing-worker",
		h,
		logger,
		opts...,
	)
}

func (h *sealingHandler) Claim(ctx context.Context) (coredata.ClickwrapAcceptance, error) {
	var acceptance coredata.ClickwrapAcceptance

	err := h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := acceptance.LoadNextPendingSealForUpdate(ctx, tx, h.staleAfter); err != nil {
				return fmt.Errorf("cannot load next pending clickwrap seal: %w", err)
			}

			now := time.Now()
			acceptance.SealProcessingStartedAt = &now
			acceptance.SealAttemptCount++
			acceptance.SealLastAttemptedAt = &now
			acceptance.UpdatedAt = now

			if err := acceptance.Update(ctx, tx, coredata.NewScopeFromObjectID(acceptance.ID)); err != nil {
				return fmt.Errorf("cannot mark clickwrap acceptance as sealing: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return coredata.ClickwrapAcceptance{}, worker.ErrNoTask
		}

		return coredata.ClickwrapAcceptance{}, fmt.Errorf("cannot claim clickwrap acceptance for sealing: %w", err)
	}

	return acceptance, nil
}

func (h *sealingHandler) Process(ctx context.Context, acceptance coredata.ClickwrapAcceptance) error {
	if err := h.sealAndCommit(ctx, &acceptance); err != nil {
		if failErr := h.failSeal(ctx, &acceptance, err); failErr != nil {
			h.logger.ErrorCtx(ctx, "cannot record clickwrap seal failure", log.Error(failErr))
		}

		return fmt.Errorf("cannot seal clickwrap acceptance: %w", err)
	}

	return nil
}

func (h *sealingHandler) RecoverStale(ctx context.Context) error {
	err := h.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := coredata.ResetStaleClickwrapSeals(ctx, conn, h.staleAfter); err != nil {
				return fmt.Errorf("cannot reset stale clickwrap seals: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return fmt.Errorf("cannot recover stale clickwrap seals: %w", err)
	}

	return nil
}

func (h *sealingHandler) sealAndCommit(
	ctx context.Context,
	acceptance *coredata.ClickwrapAcceptance,
) error {
	seal, err := computeClickwrapSeal(acceptance)
	if err != nil {
		return fmt.Errorf("cannot compute clickwrap seal: %w", err)
	}

	now := time.Now()
	acceptance.Seal = &seal
	acceptance.SealVersion = clickwrapSealVersion
	acceptance.SealedAt = &now
	acceptance.SealProcessingStartedAt = nil
	acceptance.SealLastError = nil
	acceptance.UpdatedAt = now

	err = h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := acceptance.Update(ctx, tx, coredata.NewScopeFromObjectID(acceptance.ID)); err != nil {
				return fmt.Errorf("cannot update sealed clickwrap acceptance: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return fmt.Errorf("cannot commit clickwrap seal: %w", err)
	}

	return nil
}

func (h *sealingHandler) failSeal(
	ctx context.Context,
	acceptance *coredata.ClickwrapAcceptance,
	processingError error,
) error {
	msg := "Unable to seal the acceptance."
	acceptance.SealLastError = &msg
	acceptance.SealProcessingStartedAt = nil
	acceptance.UpdatedAt = time.Now()

	h.logger.ErrorCtx(
		ctx,
		"clickwrap sealing failed",
		log.Error(processingError),
		log.String("acceptance_id", acceptance.ID.String()),
	)

	err := h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := acceptance.Update(ctx, tx, coredata.NewScopeFromObjectID(acceptance.ID)); err != nil {
				return fmt.Errorf("cannot update failed clickwrap acceptance: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return fmt.Errorf("cannot record clickwrap seal failure: %w", err)
	}

	return nil
}

func computeClickwrapSeal(acceptance *coredata.ClickwrapAcceptance) (string, error) {
	fields := []string{
		acceptance.ID.String(),
		acceptance.OrganizationID.String(),
		acceptance.SigningConfigID.String(),
		acceptance.DocumentVersionID.String(),
		acceptance.SubjectID.String(),
		strings.ToLower(acceptance.AcceptedEmail),
		acceptance.ContentSha256,
		acceptance.ConsentText,
		acceptance.AcceptedAt.UTC().Truncate(time.Microsecond).Format(time.RFC3339Nano),
	}

	for i, field := range fields {
		if field == "" {
			return "", fmt.Errorf("seal field %d must not be empty", i)
		}

		if strings.Contains(field, "\n") {
			return "", fmt.Errorf("seal field %d must not contain newline", i)
		}
	}

	return hash.SHA256HexString(strings.Join(fields, "\n")), nil
}

func (s *Service) Run(ctx context.Context) error {
	worker := NewSealingWorker(s.pg, s.logger.Named("clickwrap-sealing-worker"))

	if err := worker.Run(ctx); err != nil {
		return fmt.Errorf("cannot run clickwrap sealing worker: %w", err)
	}

	return nil
}
