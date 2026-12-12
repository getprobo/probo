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

package connector_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.gearno.de/kit/worker"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/connector"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

func TestHealthProbe_RecordsVerdict(t *testing.T) {
	t.Parallel()

	code := "credential_rejected_401"
	refused := "credential_rejected_403"

	cases := []struct {
		name   string
		status coredata.ConnectorHealthStatus
		code   *string
	}{
		{
			name:   "connected",
			status: coredata.ConnectorHealthStatusConnected,
		},
		{
			name:   "disconnected",
			status: coredata.ConnectorHealthStatusDisconnected,
			code:   &code,
		},
		{
			name:   "not authorized",
			status: coredata.ConnectorHealthStatusNotAuthorized,
			code:   &refused,
		},
		{
			name:   "reconnect required",
			status: coredata.ConnectorHealthStatusReconnectRequired,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			seeded := seedHealthConnector(t)
			probeConnector(t, seeded, func(context.Context, coredata.Scoper, gid.GID) (coredata.ConnectorHealthStatus, *string, error) {
				return tc.status, tc.code, nil
			})

			run := loadLatestHealthProbe(t, seeded)
			events := loadHealthEvents(t, seeded)

			assert.Equal(t, coredata.ConnectorHealthProbeStatusSucceeded, run.Status)
			assert.Nil(t, run.Error)
			require.NotNil(t, run.CompletedAt)
			require.Len(t, events, 1)
			assert.Equal(t, tc.status, events[0].Status)
			assert.Equal(t, tc.code, events[0].FailureCode)
			assert.Equal(t, run.ID, events[0].ProbeID)
			assert.Equal(t, seeded.connector.ID, events[0].ConnectorID)
		})
	}
}

func TestHealthEvent_LatestVerdictIsNewest(t *testing.T) {
	t.Parallel()

	seeded := seedHealthConnector(t)
	probeConnector(t, seeded, func(context.Context, coredata.Scoper, gid.GID) (coredata.ConnectorHealthStatus, *string, error) {
		return coredata.ConnectorHealthStatusDisconnected, nil, nil
	})
	backdateHealthProbe(t, seeded, loadLatestHealthProbe(t, seeded).ID)
	probeConnector(t, seeded, func(context.Context, coredata.Scoper, gid.GID) (coredata.ConnectorHealthStatus, *string, error) {
		return coredata.ConnectorHealthStatusConnected, nil, nil
	})

	latest := coredata.ConnectorHealthEvent{}

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return latest.LoadLatestByConnectorID(ctx, conn, seeded.scope, seeded.connector.ID)
	}))

	assert.Equal(t, coredata.ConnectorHealthStatusConnected, latest.Status)
}

func TestHealthEvent_LatestByConnectorIDs(t *testing.T) {
	t.Parallel()

	seeded := seedHealthConnector(t)
	probeConnector(t, seeded, func(context.Context, coredata.Scoper, gid.GID) (coredata.ConnectorHealthStatus, *string, error) {
		return coredata.ConnectorHealthStatusDisconnected, nil, nil
	})
	backdateHealthProbe(t, seeded, loadLatestHealthProbe(t, seeded).ID)
	probeConnector(t, seeded, func(context.Context, coredata.Scoper, gid.GID) (coredata.ConnectorHealthStatus, *string, error) {
		return coredata.ConnectorHealthStatusConnected, nil, nil
	})

	var events coredata.ConnectorHealthEvents

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return events.LoadLatestByConnectorIDs(ctx, conn, seeded.scope, []gid.GID{
			seeded.connector.ID,
			gid.New(seeded.connector.ID.TenantID(), coredata.ConnectorEntityType),
		})
	}))

	require.Len(t, events, 1)
	assert.Equal(t, coredata.ConnectorHealthStatusConnected, events[0].Status)
	assert.Equal(t, seeded.connector.ID, events[0].ConnectorID)
}

func TestHealthEvent_NoVerdictYet(t *testing.T) {
	t.Parallel()

	seeded := seedHealthConnector(t)
	latest := coredata.ConnectorHealthEvent{}
	err := seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return latest.LoadLatestByConnectorID(ctx, conn, seeded.scope, seeded.connector.ID)
	})

	require.ErrorIs(t, err, coredata.ErrResourceNotFound)
}

func TestHealthProbe_RepeatedObservationWritesAnotherEvent(t *testing.T) {
	t.Parallel()

	seeded := seedHealthConnector(t)
	probe := func(context.Context, coredata.Scoper, gid.GID) (coredata.ConnectorHealthStatus, *string, error) {
		return coredata.ConnectorHealthStatusConnected, nil, nil
	}

	probeConnector(t, seeded, probe)
	first := loadLatestHealthProbe(t, seeded)
	backdateHealthProbe(t, seeded, first.ID)
	probeConnector(t, seeded, probe)

	events := loadHealthEvents(t, seeded)
	second := loadLatestHealthProbe(t, seeded)

	require.Len(t, events, 2)
	assert.Equal(t, coredata.ConnectorHealthStatusConnected, events[0].Status)
	assert.Equal(t, coredata.ConnectorHealthStatusConnected, events[1].Status)
	assert.Equal(t, first.ID, events[0].ProbeID)
	assert.Equal(t, second.ID, events[1].ProbeID)
	assert.NotEqual(t, first.ID, second.ID)
}

func TestHealthProbe_OperationalFailureWritesNoEvent(t *testing.T) {
	t.Parallel()

	seeded := seedHealthConnector(t)
	probeConnector(t, seeded, func(context.Context, coredata.Scoper, gid.GID) (coredata.ConnectorHealthStatus, *string, error) {
		return "", nil, errors.New("cannot dial")
	})

	run := loadLatestHealthProbe(t, seeded)

	assert.Equal(t, coredata.ConnectorHealthProbeStatusFailed, run.Status)
	require.NotNil(t, run.Error)
	assert.Equal(t, connector.HealthProbeFailureMessageForTest(), *run.Error)
	assert.Empty(t, loadHealthEvents(t, seeded))

	handler := connector.NewHealthProbeHandlerForTest(seeded.pg, func(context.Context, coredata.Scoper, gid.GID) (coredata.ConnectorHealthStatus, *string, error) {
		return coredata.ConnectorHealthStatusConnected, nil, nil
	})
	_, err := connector.ClaimHealthProbeForTest(handler, t.Context(), seeded.connector.ID)
	require.ErrorIs(t, err, worker.ErrNoTask)

	backdateHealthProbe(t, seeded, run.ID)
	probeConnector(t, seeded, func(context.Context, coredata.Scoper, gid.GID) (coredata.ConnectorHealthStatus, *string, error) {
		return coredata.ConnectorHealthStatusConnected, nil, nil
	})

	events := loadHealthEvents(t, seeded)
	require.Len(t, events, 1)
	assert.Equal(t, coredata.ConnectorHealthStatusConnected, events[0].Status)
}

func TestHealthProbe_StaleRunWritesNoEvent(t *testing.T) {
	t.Parallel()

	seeded := seedHealthConnector(t)
	handler := connector.NewHealthProbeHandlerForTest(seeded.pg, func(context.Context, coredata.Scoper, gid.GID) (coredata.ConnectorHealthStatus, *string, error) {
		return coredata.ConnectorHealthStatusConnected, nil, nil
	})

	claimed, err := connector.ClaimHealthProbeForTest(handler, t.Context(), seeded.connector.ID)
	require.NoError(t, err)
	backdateHealthProbe(t, seeded, claimed.ID)
	require.NoError(t, connector.RecoverStaleHealthProbesForTest(handler, t.Context()))

	stale := loadLatestHealthProbe(t, seeded)

	assert.Equal(t, coredata.ConnectorHealthProbeStatusFailed, stale.Status)
	require.NotNil(t, stale.Error)
	assert.Equal(t, connector.HealthProbeStaleMessageForTest(), *stale.Error)
	assert.Equal(t, 1, stale.AttemptNumber)
	assert.Empty(t, loadHealthEvents(t, seeded))

	finished, err := connector.ProbeConnectorForTest(handler, t.Context(), seeded.connector.ID)
	require.NoError(t, err)

	retried := loadHealthProbe(t, seeded, finished.ID)
	events := loadHealthEvents(t, seeded)

	assert.Equal(t, 2, retried.AttemptNumber)
	assert.Equal(t, coredata.ConnectorHealthProbeStatusSucceeded, retried.Status)
	require.Len(t, events, 1)
	assert.Equal(t, retried.ID, events[0].ProbeID)
	assert.Equal(t, coredata.ConnectorHealthStatusConnected, events[0].Status)
}

func TestHealthProbe_ConcurrentClaimsOneRunning(t *testing.T) {
	t.Parallel()

	seeded := seedHealthConnector(t)

	const claimers = 8

	var wg sync.WaitGroup

	start := make(chan struct{})
	claimed := make([]error, claimers)

	wg.Add(claimers)

	for i := range claimed {
		go func() {
			defer wg.Done()

			<-start

			handler := connector.NewHealthProbeHandlerForTest(
				seeded.pg,
				func(context.Context, coredata.Scoper, gid.GID) (coredata.ConnectorHealthStatus, *string, error) {
					return coredata.ConnectorHealthStatusConnected, nil, nil
				},
			)
			_, claimed[i] = connector.ClaimHealthProbeForTest(handler, t.Context(), seeded.connector.ID)
		}()
	}

	close(start)
	wg.Wait()

	successes := 0

	for _, err := range claimed {
		if err == nil {
			successes++

			continue
		}

		require.ErrorIs(t, err, worker.ErrNoTask)
	}

	require.Equal(t, 1, successes)

	var running int

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return conn.QueryRow(
			ctx,
			`SELECT COUNT(*)
FROM connector_health_probes
WHERE connector_id = $1
    AND status = 'RUNNING'`,
			seeded.connector.ID,
		).Scan(&running)
	}))
	require.Equal(t, 1, running)
}

type seededHealth struct {
	pg        *pg.Client
	scope     coredata.Scoper
	connector *coredata.Connector
}

func TestHealthProbe_WorkerCancelLeavesRunRunning(t *testing.T) {
	t.Parallel()

	seeded := seedHealthConnector(t)
	ctx, cancel := context.WithCancel(context.Background())
	handler := connector.NewHealthProbeHandlerForTest(
		seeded.pg,
		func(ctx context.Context, _ coredata.Scoper, _ gid.GID) (coredata.ConnectorHealthStatus, *string, error) {
			cancel()
			<-ctx.Done()

			return "", nil, ctx.Err()
		},
	)

	_, err := connector.ProbeConnectorForTest(handler, ctx, seeded.connector.ID)
	require.Error(t, err)

	run := loadLatestHealthProbe(t, seeded)
	assert.Equal(t, coredata.ConnectorHealthProbeStatusRunning, run.Status)
	assert.Empty(t, loadHealthEvents(t, seeded))
}

func seedHealthConnector(t *testing.T) seededHealth {
	t.Helper()

	pgClient := test.PGClient(t)
	tenantID := gid.NewTenantID()
	scope := coredata.NewScope(tenantID, gid.Nil)
	now := time.Now().UTC()
	organizationID := gid.New(tenantID, coredata.OrganizationEntityType)

	var key cipher.EncryptionKey

	cnnctr := &coredata.Connector{
		ID:             gid.New(tenantID, coredata.ConnectorEntityType),
		OrganizationID: organizationID,
		Provider:       coredata.ConnectorProviderBrex,
		Protocol:       coredata.ConnectorProtocolAPIKey,
		Name:           "Brex",
		Connection: &connectorprotocol.APIKeyConnection{
			APIKey: "test-key",
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	require.NoError(t, pgClient.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		org := &coredata.Organization{
			ID:        organizationID,
			TenantID:  tenantID,
			Name:      "Health probe test",
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := org.Insert(ctx, tx); err != nil {
			return err
		}

		return cnnctr.Insert(ctx, tx, scope, key)
	}))

	return seededHealth{
		pg:        pgClient,
		scope:     scope,
		connector: cnnctr,
	}
}

func probeConnector(
	t *testing.T,
	seeded seededHealth,
	probe connector.HealthProbeFunc,
) {
	t.Helper()

	handler := connector.NewHealthProbeHandlerForTest(seeded.pg, probe)
	_, err := connector.ProbeConnectorForTest(handler, t.Context(), seeded.connector.ID)
	require.NoError(t, err)
}

func backdateHealthProbe(t *testing.T, seeded seededHealth, id gid.GID) {
	t.Helper()

	require.NoError(t, connector.BackdateHealthProbeForTest(
		t.Context(),
		seeded.pg,
		id,
		time.Now().Add(-time.Hour-time.Minute),
	))
}

func loadLatestHealthProbe(t *testing.T, seeded seededHealth) coredata.ConnectorHealthProbe {
	t.Helper()

	probe := coredata.ConnectorHealthProbe{}

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return probe.LoadLatestByConnectorID(ctx, conn, seeded.scope, seeded.connector.ID)
	}))

	return probe
}

func loadHealthProbe(t *testing.T, seeded seededHealth, id gid.GID) coredata.ConnectorHealthProbe {
	t.Helper()

	probe := coredata.ConnectorHealthProbe{}

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return probe.LoadByID(ctx, conn, seeded.scope, id)
	}))

	return probe
}

func loadHealthEvents(t *testing.T, seeded seededHealth) coredata.ConnectorHealthEvents {
	t.Helper()

	var events coredata.ConnectorHealthEvents

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return events.LoadByConnectorID(
			ctx,
			conn,
			seeded.scope,
			seeded.connector.ID,
			page.NewCursor(
				50,
				nil,
				page.Head,
				page.OrderBy[coredata.ConnectorHealthEventOrderField]{
					Field:     coredata.ConnectorHealthEventOrderFieldObservedAt,
					Direction: page.OrderDirectionDesc,
				},
			),
		)
	}))

	slices.Reverse(events)

	return events
}
