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
	"go.probo.inc/probo/pkg/gid"
)

const (
	// ConnectorHealthCheckInterval is how long a connector waits between
	// two scheduled checks, and after it is connected before the first.
	ConnectorHealthCheckInterval = 6 * time.Hour

	// connectorHealthCheckRetention keeps a check for 13 months, so the
	// history covers a yearly audit period.
	connectorHealthCheckRetention = 395 * 24 * time.Hour

	connectorHealthCheckTimeout    = time.Minute
	connectorHealthCheckStaleAfter = 15 * time.Minute
)

type connectorHealthCheckHandler struct {
	svc        *Service
	pg         *pg.Client
	logger     *log.Logger
	interval   time.Duration
	retention  time.Duration
	timeout    time.Duration
	staleAfter time.Duration
}

// NewConnectorHealthCheckWorker checks every connector's credential once per
// ConnectorHealthCheckInterval with the probe behind connectionStatus, and
// records each verdict.
func NewConnectorHealthCheckWorker(
	svc *Service,
	pgClient *pg.Client,
	logger *log.Logger,
	opts ...worker.Option,
) *worker.Worker[coredata.ConnectorHealthCheck] {
	h := &connectorHealthCheckHandler{
		svc:        svc,
		pg:         pgClient,
		logger:     logger,
		interval:   ConnectorHealthCheckInterval,
		retention:  connectorHealthCheckRetention,
		timeout:    connectorHealthCheckTimeout,
		staleAfter: connectorHealthCheckStaleAfter,
	}

	return worker.New(
		"connector-health-check-worker",
		h,
		logger,
		opts...,
	)
}

func (h *connectorHealthCheckHandler) Claim(ctx context.Context) (coredata.ConnectorHealthCheck, error) {
	var check coredata.ConnectorHealthCheck

	err := h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			connector := &coredata.Connector{}

			now := time.Now()
			if err := connector.LoadNextDueForHealthCheckForUpdateSkipLocked(
				ctx,
				tx,
				now.Add(-h.interval),
			); err != nil {
				return err
			}

			check = coredata.ConnectorHealthCheck{
				ID:             gid.New(connector.ID.TenantID(), coredata.ConnectorHealthCheckEntityType),
				OrganizationID: connector.OrganizationID,
				ConnectorID:    connector.ID,
				Status:         coredata.ConnectorHealthCheckStatusRunning,
				StartedAt:      now,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return check.Insert(ctx, tx, coredata.NewScopeFromObjectID(connector.ID))
		},
	)
	if err != nil {
		if errors.Is(err, coredata.ErrNoConnectorDueForHealthCheck) {
			return coredata.ConnectorHealthCheck{}, worker.ErrNoTask
		}

		return coredata.ConnectorHealthCheck{}, fmt.Errorf("cannot claim connector health check: %w", err)
	}

	return check, nil
}

func (h *connectorHealthCheckHandler) Process(ctx context.Context, check coredata.ConnectorHealthCheck) error {
	scope := coredata.NewScopeFromObjectID(check.ConnectorID)

	probeCtx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()

	status, reason, err := h.svc.CheckConnectorHealth(probeCtx, scope, check.ConnectorID)
	if err != nil {
		// The connector was deleted while it was checked; the cascade took
		// the check with it.
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return nil
		}

		return fmt.Errorf("cannot check connector health: %w", err)
	}

	return h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			now := time.Now()

			check.Status = status
			check.FailureReason = reason
			check.CompletedAt = &now
			check.UpdatedAt = now

			if err := check.Finish(ctx, tx, scope); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return nil
				}

				return fmt.Errorf("cannot record connector health check: %w", err)
			}

			if err := coredata.DeleteConnectorHealthChecksStartedBefore(
				ctx,
				tx,
				scope,
				check.ConnectorID,
				now.Add(-h.retention),
			); err != nil {
				return fmt.Errorf("cannot prune connector health checks: %w", err)
			}

			return nil
		},
	)
}

func (h *connectorHealthCheckHandler) RecoverStale(ctx context.Context) error {
	return h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			count, err := coredata.DeleteStaleRunningConnectorHealthChecks(
				ctx,
				tx,
				time.Now().Add(-h.staleAfter),
			)
			if err != nil {
				return err
			}

			if count > 0 {
				h.logger.InfoCtx(ctx, "removed stale connector health checks", log.Int64("count", count))
			}

			return nil
		},
	)
}
