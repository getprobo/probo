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

package connector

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
	healthProbeFailureMessage = "We couldn't check this connector."
	healthProbeStaleMessage   = "The connector health probe stopped before it finished."

	healthProbeInterval         = time.Hour
	healthProbeStaleAfter       = 2 * time.Minute
	healthProbeTimeout          = 15 * time.Second
	maxStaleHealthProbes        = 3
	maxHealthProbeClaimAttempts = 8
)

var (
	errProbeNotRunning      = errors.New("connector health probe is no longer running")
	errHealthProbeClaimLost = errors.New("connector health probe was claimed by another worker")
)

type (
	// HealthProbeFunc classifies one connector. A nil error is a verdict and
	// is stored. A non-nil error fails the run and stores no event.
	HealthProbeFunc func(
		ctx context.Context,
		scope coredata.Scoper,
		connectorID gid.GID,
	) (coredata.ConnectorHealthStatus, *string, error)

	healthProbeHandler struct {
		pg                 *pg.Client
		probe              HealthProbeFunc
		logger             *log.Logger
		interval           time.Duration
		staleAfter         time.Duration
		onlyConnector      *gid.GID
		detachFailureWrite bool
	}
)

func NewHealthProbeWorker(
	pgClient *pg.Client,
	probe HealthProbeFunc,
	logger *log.Logger,
	opts ...worker.Option,
) *worker.Worker[coredata.ConnectorHealthProbe] {
	return worker.New(
		"connector-health-probe-worker",
		newHealthProbeHandler(pgClient, probe, logger),
		logger,
		opts...,
	)
}

func newHealthProbeHandler(
	pgClient *pg.Client,
	probe HealthProbeFunc,
	logger *log.Logger,
) *healthProbeHandler {
	if probe == nil {
		panic("connector health probe worker requires a probe function")
	}

	return &healthProbeHandler{
		pg:         pgClient,
		probe:      probe,
		logger:     logger,
		interval:   healthProbeInterval,
		staleAfter: healthProbeStaleAfter,
	}
}

// probeConnectorNow runs the worker's claim and probe for one connector
// after its credentials are set: create, install, reconnect and API key
// replacement. A verdict is stored. An operational failure, including the
// 15s timeout, fails the run and writes no event. Either way the caller
// keeps the connector.
func (s *Service) probeConnectorNow(ctx context.Context, connectorID gid.GID) {
	if s.healthProbe == nil {
		return
	}

	// A probe still running may have read the old credentials; failing
	// it drops its verdict. As a stale failure below the retry cap, it
	// also leaves the connector due for the worker if the claim below
	// skips it. The margins here and on interval cover clock skew
	// between servers.
	err := s.pg.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		_, err := coredata.FailStaleConnectorHealthProbes(
			ctx,
			tx,
			time.Now().Add(healthProbeStaleAfter),
			healthProbeStaleMessage,
			&connectorID,
		)

		return err
	})
	if err != nil {
		s.logger.ErrorCtx(
			ctx,
			"cannot supersede running connector health probe",
			log.String("connector_id", connectorID.String()),
			log.Error(err),
		)

		return
	}

	handler := newHealthProbeHandler(s.pg, s.healthProbe, s.logger)
	handler.onlyConnector = &connectorID
	// New credentials must replace the verdict they were set to fix.
	handler.interval = -healthProbeStaleAfter

	// The probe keeps the caller's deadline, including the install
	// claim's 30s bound. A cancel during the probe must still mark the
	// run failed, so only that write ignores cancellation. The hourly
	// worker leaves this unset.
	handler.detachFailureWrite = true

	probe, err := handler.Claim(ctx)
	if err != nil {
		if errors.Is(err, worker.ErrNoTask) {
			return
		}

		s.logger.ErrorCtx(
			ctx,
			"cannot claim connector health probe",
			log.String("connector_id", connectorID.String()),
			log.Error(err),
		)

		return
	}

	if err := handler.Process(ctx, probe); err != nil {
		s.logger.ErrorCtx(
			ctx,
			"cannot record connector health probe",
			log.String("connector_id", connectorID.String()),
			log.Error(err),
		)
	}
}

func (h *healthProbeHandler) Claim(ctx context.Context) (coredata.ConnectorHealthProbe, error) {
	for range maxHealthProbeClaimAttempts {
		probe, err := h.claimOnce(ctx)
		if errors.Is(err, errHealthProbeClaimLost) {
			continue
		}

		return probe, err
	}

	// Other workers are draining the same connectors; leave them to it.
	h.logger.WarnCtx(ctx, "connector health probe claims lost to other workers")

	return coredata.ConnectorHealthProbe{}, worker.ErrNoTask
}

func (h *healthProbeHandler) claimOnce(ctx context.Context) (coredata.ConnectorHealthProbe, error) {
	var probe coredata.ConnectorHealthProbe

	dueBefore := time.Now().Add(-h.interval)

	err := h.pg.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		connectorRow := &coredata.Connector{}
		if err := connectorRow.LoadNextDueForHealthProbeForUpdateSkipLocked(
			ctx,
			tx,
			dueBefore,
			healthProbeStaleMessage,
			maxStaleHealthProbes,
			h.onlyConnector,
		); err != nil {
			return err
		}

		var err error

		probe, err = h.claimLocked(ctx, tx, connectorRow.ID, dueBefore)

		return err
	})
	if err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return coredata.ConnectorHealthProbe{}, worker.ErrNoTask
		}

		return coredata.ConnectorHealthProbe{}, fmt.Errorf("cannot claim connector health probe: %w", err)
	}

	return probe, nil
}

// claimLocked inserts the RUNNING probe for a connector this transaction
// has locked, once a fresh read confirms that it is still due.
func (h *healthProbeHandler) claimLocked(
	ctx context.Context,
	tx pg.Tx,
	connectorID gid.GID,
	dueBefore time.Time,
) (coredata.ConnectorHealthProbe, error) {
	connectorRow := &coredata.Connector{}

	err := connectorRow.LoadNextDueForHealthProbeForUpdateSkipLocked(
		ctx,
		tx,
		dueBefore,
		healthProbeStaleMessage,
		maxStaleHealthProbes,
		&connectorID,
	)
	if errors.Is(err, coredata.ErrResourceNotFound) {
		return coredata.ConnectorHealthProbe{}, errHealthProbeClaimLost
	}

	if err != nil {
		return coredata.ConnectorHealthProbe{}, fmt.Errorf("cannot recheck connector due for health probe: %w", err)
	}

	attempt, err := h.nextAttempt(ctx, tx, connectorRow)
	if err != nil {
		return coredata.ConnectorHealthProbe{}, fmt.Errorf("cannot load next health probe attempt: %w", err)
	}

	now := time.Now()
	probe := coredata.ConnectorHealthProbe{
		ID:             gid.New(connectorRow.ID.TenantID(), coredata.ConnectorHealthProbeEntityType),
		OrganizationID: connectorRow.OrganizationID,
		ConnectorID:    connectorRow.ID,
		Status:         coredata.ConnectorHealthProbeStatusRunning,
		AttemptNumber:  attempt,
		StartedAt:      now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := probe.Insert(ctx, tx, coredata.NewScopeFromObjectID(connectorRow.ID)); err != nil {
		return coredata.ConnectorHealthProbe{}, fmt.Errorf("cannot insert running health probe: %w", err)
	}

	return probe, nil
}

func (h *healthProbeHandler) nextAttempt(
	ctx context.Context,
	tx pg.Tx,
	connectorRow *coredata.Connector,
) (int, error) {
	latest := &coredata.ConnectorHealthProbe{}

	err := latest.LoadLatestByConnectorID(
		ctx,
		tx,
		coredata.NewScopeFromObjectID(connectorRow.ID),
		connectorRow.ID,
	)
	if errors.Is(err, coredata.ErrResourceNotFound) {
		return 1, nil
	}

	if err != nil {
		return 0, fmt.Errorf("cannot load latest connector health probe: %w", err)
	}

	if latest.Status == coredata.ConnectorHealthProbeStatusFailed &&
		latest.Error != nil &&
		*latest.Error == healthProbeStaleMessage {
		return latest.AttemptNumber + 1, nil
	}

	return 1, nil
}

func (h *healthProbeHandler) Process(ctx context.Context, probe coredata.ConnectorHealthProbe) error {
	scope := coredata.NewScopeFromObjectID(probe.ID)

	err := h.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		row := &coredata.Connector{}

		return row.LoadMetadataByID(ctx, conn, scope, probe.ConnectorID)
	})
	if err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return nil
		}

		return fmt.Errorf("cannot load connector %s: %w", probe.ConnectorID, err)
	}

	if err := h.probeConnector(ctx, &probe); err != nil {
		if errors.Is(err, errProbeNotRunning) {
			return nil
		}

		return err
	}

	return nil
}

func (h *healthProbeHandler) probeConnector(
	ctx context.Context,
	probe *coredata.ConnectorHealthProbe,
) error {
	probeCtx, cancel := context.WithTimeout(ctx, healthProbeTimeout)
	defer cancel()

	scope := coredata.NewScopeFromObjectID(probe.ConnectorID)

	status, failureCode, err := h.probe(probeCtx, scope, probe.ConnectorID)
	if errors.Is(err, coredata.ErrResourceNotFound) {
		return nil
	}

	if err != nil {
		if failErr := h.failProbe(h.failureWriteContext(ctx), probe, err); failErr != nil {
			return fmt.Errorf("cannot record connector health probe failure: %w", failErr)
		}

		return nil
	}

	if !status.IsValid() {
		if failErr := h.failProbe(h.failureWriteContext(ctx), probe, fmt.Errorf("probe returned status %q", status)); failErr != nil {
			return fmt.Errorf("cannot record connector health probe failure: %w", failErr)
		}

		return nil
	}

	failureCode = blankFailureCode(failureCode)

	return h.storeVerdict(ctx, probe, status, failureCode)
}

// failureWriteContext is the caller's context for the hourly worker.
// The immediate probe detaches cancellation so a canceled caller still
// records FAILED. The probe timeout stays on the caller context.
func (h *healthProbeHandler) failureWriteContext(ctx context.Context) context.Context {
	if !h.detachFailureWrite {
		return ctx
	}

	return context.WithoutCancel(ctx)
}

func (h *healthProbeHandler) storeVerdict(
	ctx context.Context,
	probe *coredata.ConnectorHealthProbe,
	status coredata.ConnectorHealthStatus,
	failureCode *string,
) error {
	err := h.pg.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		now := time.Now()
		scope := coredata.NewScopeFromObjectID(probe.ConnectorID)
		event := &coredata.ConnectorHealthEvent{
			ID:             gid.New(probe.ConnectorID.TenantID(), coredata.ConnectorHealthEventEntityType),
			OrganizationID: probe.OrganizationID,
			ConnectorID:    probe.ConnectorID,
			ObservedAt:     now,
			ProbeID:        probe.ID,
			Status:         status,
			FailureCode:    failureCode,
		}

		if err := event.Insert(ctx, tx, scope); err != nil {
			return err
		}

		updated, err := probe.FinishIfRunning(
			ctx,
			tx,
			scope,
			coredata.ConnectorHealthProbeStatusSucceeded,
			nil,
			now,
		)
		if err != nil {
			return err
		}

		if !updated {
			return errProbeNotRunning
		}

		return nil
	})
	if err != nil {
		return err
	}

	fields := []log.Attr{
		log.String("connector_id", probe.ConnectorID.String()),
		log.String("probe_id", probe.ID.String()),
		log.String("status", status.String()),
	}
	if failureCode != nil {
		fields = append(fields, log.String("failure_code", *failureCode))
	}

	h.logger.InfoCtx(ctx, "probed connector health", fields...)

	return nil
}

func (h *healthProbeHandler) failProbe(
	ctx context.Context,
	probe *coredata.ConnectorHealthProbe,
	cause error,
) error {
	h.logger.ErrorCtx(
		ctx,
		"cannot probe connector health",
		log.String("connector_id", probe.ConnectorID.String()),
		log.String("probe_id", probe.ID.String()),
		log.Error(cause),
	)

	message := healthProbeFailureMessage
	now := time.Now()

	return h.pg.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		updated, err := probe.FinishIfRunning(
			ctx,
			tx,
			coredata.NewScopeFromObjectID(probe.ConnectorID),
			coredata.ConnectorHealthProbeStatusFailed,
			&message,
			now,
		)
		if err != nil {
			return err
		}

		if !updated {
			return errProbeNotRunning
		}

		return nil
	})
}

func (h *healthProbeHandler) RecoverStale(ctx context.Context) error {
	return h.pg.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		probes, err := coredata.FailStaleConnectorHealthProbes(
			ctx,
			tx,
			time.Now().Add(-h.staleAfter),
			healthProbeStaleMessage,
			h.onlyConnector,
		)
		if err != nil {
			return err
		}

		if len(probes) == 0 {
			return nil
		}

		h.logger.InfoCtx(ctx, "swept stale connector health probes", log.Int("count", len(probes)))

		return nil
	})
}

func blankFailureCode(code *string) *string {
	if code == nil || *code == "" {
		return nil
	}

	return code
}
