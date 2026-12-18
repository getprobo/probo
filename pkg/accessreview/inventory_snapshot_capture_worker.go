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

package accessreview

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.gearno.de/kit/worker"
	"go.probo.inc/probo/pkg/coredata"
)

const (
	staleInventorySnapshotCaptureMessage = "inventory snapshot capture timed out"

	staleInventorySnapshotCaptureRecoveryBatchSize = 100
)

type inventorySnapshotCaptureHandler struct {
	svc        *Service
	pg         *pg.Client
	logger     *log.Logger
	staleAfter time.Duration
}

func NewInventorySnapshotCaptureWorker(
	svc *Service,
	pgClient *pg.Client,
	logger *log.Logger,
	opts ...worker.Option,
) *worker.Worker[coredata.AccessInventorySnapshotCapture] {
	h := &inventorySnapshotCaptureHandler{
		svc:    svc,
		pg:     pgClient,
		logger: logger,
		// Capture runs in one REPEATABLE READ transaction and cannot renew
		// the lease mid-flight without a serialization conflict. Bound the
		// stale window to large-org capture time instead.
		staleAfter: 2 * time.Hour,
	}

	return worker.New(
		"inventory-snapshot-capture-worker",
		h,
		logger,
		opts...,
	)
}

func (h *inventorySnapshotCaptureHandler) Claim(
	ctx context.Context,
) (coredata.AccessInventorySnapshotCapture, error) {
	var capture coredata.AccessInventorySnapshotCapture

	if err := h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := capture.LoadNextQueuedForUpdateSkipLocked(ctx, tx); err != nil {
				return err
			}

			now := time.Now()
			scope := coredata.NewScopeFromObjectID(capture.ID)

			capture.Status = coredata.AccessInventorySnapshotCaptureStatusRunning
			capture.Error = nil
			capture.StartedAt = &now
			capture.CompletedAt = nil
			capture.UpdatedAt = now

			if err := capture.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot update snapshot capture status: %w", err)
			}

			return nil
		},
	); err != nil {
		if errors.Is(err, coredata.ErrNoAccessInventorySnapshotCaptureAvailable) {
			return coredata.AccessInventorySnapshotCapture{}, worker.ErrNoTask
		}

		return coredata.AccessInventorySnapshotCapture{}, fmt.Errorf(
			"cannot claim snapshot capture: %w",
			err,
		)
	}

	return capture, nil
}

func (h *inventorySnapshotCaptureHandler) Process(
	ctx context.Context,
	capture coredata.AccessInventorySnapshotCapture,
) error {
	return h.handle(ctx, &capture)
}

func (h *inventorySnapshotCaptureHandler) RecoverStale(ctx context.Context) error {
	now := time.Now()
	staleThreshold := now.Add(-h.staleAfter)

	return h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			var stale coredata.AccessInventorySnapshotCaptures
			if err := stale.LoadStaleRunningForUpdateSkipLocked(
				ctx,
				tx,
				staleThreshold,
				staleInventorySnapshotCaptureRecoveryBatchSize,
			); err != nil {
				return fmt.Errorf("cannot load stale snapshot captures: %w", err)
			}

			for _, capture := range stale {
				scope := coredata.NewScopeFromObjectID(capture.ID)
				message := staleInventorySnapshotCaptureMessage

				capture.Status = coredata.AccessInventorySnapshotCaptureStatusFailed
				capture.PrincipalsCapturedCount = 0
				capture.ResourcesCapturedCount = 0
				capture.GrantsCapturedCount = 0
				capture.Error = &message
				capture.CompletedAt = &now
				capture.UpdatedAt = now

				if err := capture.Update(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot fail stale snapshot capture %s: %w", capture.ID, err)
				}
			}

			if len(stale) > 0 {
				h.logger.InfoCtx(
					ctx,
					"swept stale inventory snapshot captures",
					log.Int("count", len(stale)),
				)
			}

			return nil
		},
	)
}

func (h *inventorySnapshotCaptureHandler) handle(
	ctx context.Context,
	capture *coredata.AccessInventorySnapshotCapture,
) error {
	scope := coredata.NewScopeFromObjectID(capture.ID)

	if err := h.svc.CaptureAccessInventorySnapshot(ctx, scope, capture); err != nil {
		if commitErr := h.commitFailedCapture(ctx, capture, err); commitErr != nil {
			return fmt.Errorf(
				"cannot capture inventory snapshot: %w, and cannot commit failed capture: %w",
				err,
				commitErr,
			)
		}

		return nil
	}

	return nil
}

func (h *inventorySnapshotCaptureHandler) commitFailedCapture(
	ctx context.Context,
	capture *coredata.AccessInventorySnapshotCapture,
	failureErr error,
) error {
	h.logger.WarnCtx(
		ctx,
		"inventory snapshot capture failed",
		log.String("snapshot_id", capture.SnapshotID.String()),
		log.String("capture_run_id", capture.ID.String()),
		log.Error(failureErr),
	)

	return h.failCapture(ctx, capture, snapshotCaptureFailureMessage)
}

func (h *inventorySnapshotCaptureHandler) failCapture(
	ctx context.Context,
	capture *coredata.AccessInventorySnapshotCapture,
	message string,
) error {
	now := time.Now()
	scope := coredata.NewScopeFromObjectID(capture.ID)

	return h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			current := &coredata.AccessInventorySnapshotCapture{}
			if err := current.LoadByID(ctx, tx, scope, capture.ID); err != nil {
				return fmt.Errorf("cannot load snapshot capture to fail: %w", err)
			}

			if current.Status.IsTerminal() {
				return nil
			}

			current.Status = coredata.AccessInventorySnapshotCaptureStatusFailed
			current.PrincipalsCapturedCount = 0
			current.ResourcesCapturedCount = 0
			current.GrantsCapturedCount = 0
			current.Error = &message
			current.CompletedAt = &now
			current.UpdatedAt = now

			if err := current.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot fail snapshot capture: %w", err)
			}

			*capture = *current

			return nil
		},
	)
}
