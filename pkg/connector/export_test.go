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
	"fmt"
	"io"
	"time"

	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func NewHealthProbeHandlerForTest(
	pgClient *pg.Client,
	probe HealthProbeFunc,
) *healthProbeHandler {
	return newHealthProbeHandler(
		pgClient,
		probe,
		log.NewLogger(log.WithOutput(io.Discard)),
	)
}

func ProbeConnectorForTest(
	h *healthProbeHandler,
	ctx context.Context,
	connectorID gid.GID,
) (coredata.ConnectorHealthProbe, error) {
	h.onlyConnector = &connectorID

	probe, err := h.Claim(ctx)
	if err != nil {
		return coredata.ConnectorHealthProbe{}, err
	}

	if err := h.Process(ctx, probe); err != nil {
		return probe, err
	}

	return probe, nil
}

func ClaimHealthProbeForTest(
	h *healthProbeHandler,
	ctx context.Context,
	connectorID gid.GID,
) (coredata.ConnectorHealthProbe, error) {
	h.onlyConnector = &connectorID

	return h.Claim(ctx)
}

func RecoverStaleHealthProbesForTest(h *healthProbeHandler, ctx context.Context) error {
	return h.RecoverStale(ctx)
}

func HealthProbeFailureMessageForTest() string {
	return healthProbeFailureMessage
}

func HealthProbeStaleMessageForTest() string {
	return healthProbeStaleMessage
}

func BackdateHealthProbeForTest(
	ctx context.Context,
	pgClient *pg.Client,
	id gid.GID,
	at time.Time,
) error {
	return pgClient.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(
			ctx,
			`UPDATE connector_health_probes
SET started_at = $1,
    completed_at = CASE WHEN completed_at IS NULL THEN completed_at ELSE $1 END,
    updated_at = $1
WHERE id = $2`,
			at,
			id,
		)
		if err != nil {
			return fmt.Errorf("cannot backdate connector health probe: %w", err)
		}

		return nil
	})
}
