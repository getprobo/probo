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
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func TestReconnect_ProbesRightAway(t *testing.T) {
	t.Parallel()

	svc, scope, organizationID, status := newProbedConnectorEnv(t)
	created := createProbedConnector(t, svc, scope, organizationID, coredata.ConnectorProtocolOAuth2)

	*status = coredata.ConnectorHealthStatusConnected

	reconnect(t, svc, scope, organizationID, created.ID)

	assert.Equal(t, coredata.ConnectorHealthStatusConnected, latestHealthStatus(t, svc, scope, created.ID))
}

func TestUpdateAPIKey_ProbesRightAway(t *testing.T) {
	t.Parallel()

	svc, scope, organizationID, status := newProbedConnectorEnv(t)
	created := createProbedConnector(t, svc, scope, organizationID, coredata.ConnectorProtocolAPIKey)

	*status = coredata.ConnectorHealthStatusConnected
	_, err := svc.UpdateAPIKey(
		t.Context(),
		scope,
		UpdateAPIKeyConnectorRequest{
			ConnectorID: created.ID,
			Connection:  &connectorprotocol.APIKeyConnection{APIKey: "bxt_new-key"},
		},
	)
	require.NoError(t, err)

	assert.Equal(t, coredata.ConnectorHealthStatusConnected, latestHealthStatus(t, svc, scope, created.ID))
}

// A probe that started on the old credentials must not store its verdict
// after the reconnect.
func TestReconnect_SupersedesRunningProbe(t *testing.T) {
	t.Parallel()

	svc, scope, organizationID, status := newProbedConnectorEnv(t)
	created := createProbedConnector(t, svc, scope, organizationID, coredata.ConnectorProtocolOAuth2)

	hourly := newHealthProbeHandler(svc.pg, svc.healthProbe, svc.logger)
	hourly.onlyConnector = &created.ID
	hourly.interval = 0

	running, err := hourly.Claim(t.Context())
	require.NoError(t, err)

	*status = coredata.ConnectorHealthStatusConnected

	reconnect(t, svc, scope, organizationID, created.ID)

	*status = coredata.ConnectorHealthStatusDisconnected

	require.NoError(t, hourly.Process(t.Context(), running))

	assert.Equal(t, coredata.ConnectorHealthStatusConnected, latestHealthStatus(t, svc, scope, created.ID))
}

// A superseded probe inserts its event before it rolls back. That
// uncommitted insert must not hide the connector from the immediate claim.
func TestProbeConnectorNow_ClaimsDespiteUncommittedEvent(t *testing.T) {
	t.Parallel()

	svc, scope, organizationID, status := newProbedConnectorEnv(t)
	created := createProbedConnector(t, svc, scope, organizationID, coredata.ConnectorProtocolAPIKey)

	*status = coredata.ConnectorHealthStatusConnected
	errRollback := errors.New("rollback")

	err := svc.pg.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		event := &coredata.ConnectorHealthEvent{
			ID:             gid.New(created.ID.TenantID(), coredata.ConnectorHealthEventEntityType),
			OrganizationID: organizationID,
			ConnectorID:    created.ID,
			ObservedAt:     time.Now(),
			ProbeID:        gid.New(created.ID.TenantID(), coredata.ConnectorHealthProbeEntityType),
			Status:         coredata.ConnectorHealthStatusDisconnected,
		}
		require.NoError(t, event.Insert(ctx, tx, scope))

		svc.probeConnectorNow(t.Context(), created.ID)

		return errRollback
	})
	require.ErrorIs(t, err, errRollback)

	assert.Equal(t, coredata.ConnectorHealthStatusConnected, latestHealthStatus(t, svc, scope, created.ID))
}

// When a write on the connector makes the immediate claim skip it, the
// superseded probe must leave the connector due for the hourly worker.
func TestProbeConnectorNow_SkippedClaimLeavesConnectorDue(t *testing.T) {
	t.Parallel()

	svc, scope, organizationID, status := newProbedConnectorEnv(t)
	created := createProbedConnector(t, svc, scope, organizationID, coredata.ConnectorProtocolAPIKey)

	running := newHealthProbeHandler(svc.pg, svc.healthProbe, svc.logger)
	running.onlyConnector = &created.ID
	running.interval = 0

	_, err := running.Claim(t.Context())
	require.NoError(t, err)

	*status = coredata.ConnectorHealthStatusConnected
	errRollback := errors.New("rollback")

	err = svc.pg.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		_, err := tx.Exec(ctx, "UPDATE connectors SET name = name WHERE id = $1", created.ID)
		require.NoError(t, err)

		svc.probeConnectorNow(t.Context(), created.ID)

		return errRollback
	})
	require.ErrorIs(t, err, errRollback)
	require.Equal(t, coredata.ConnectorHealthStatusDisconnected, latestHealthStatus(t, svc, scope, created.ID))

	hourly := newHealthProbeHandler(svc.pg, svc.healthProbe, svc.logger)
	hourly.onlyConnector = &created.ID

	probe, err := hourly.Claim(t.Context())
	require.NoError(t, err)
	require.NoError(t, hourly.Process(t.Context(), probe))

	assert.Equal(t, coredata.ConnectorHealthStatusConnected, latestHealthStatus(t, svc, scope, created.ID))
}

// A verdict stamped by a server whose clock runs ahead must not keep the
// immediate probe from running.
func TestProbeConnectorNow_ToleratesClockSkew(t *testing.T) {
	t.Parallel()

	svc, scope, organizationID, status := newProbedConnectorEnv(t)
	created := createProbedConnector(t, svc, scope, organizationID, coredata.ConnectorProtocolAPIKey)

	require.NoError(t, svc.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(
			ctx,
			"UPDATE connector_health_probes SET completed_at = $2 WHERE connector_id = $1",
			created.ID,
			time.Now().Add(time.Minute),
		)

		return err
	}))

	*status = coredata.ConnectorHealthStatusConnected

	svc.probeConnectorNow(t.Context(), created.ID)

	assert.Equal(t, coredata.ConnectorHealthStatusConnected, latestHealthStatus(t, svc, scope, created.ID))
}

// newProbedConnectorEnv returns a service whose probe reports *status.
func newProbedConnectorEnv(t *testing.T) (*Service, coredata.Scoper, gid.GID, *coredata.ConnectorHealthStatus) {
	t.Helper()

	svc, scope, organizationID := newConnectorCreateEnv(t)
	svc.logger = log.NewLogger(log.WithOutput(io.Discard))

	status := coredata.ConnectorHealthStatusDisconnected
	svc.healthProbe = func(
		context.Context,
		coredata.Scoper,
		gid.GID,
	) (coredata.ConnectorHealthStatus, *string, error) {
		return status, nil, nil
	}

	return svc, scope, organizationID, &status
}

func createProbedConnector(
	t *testing.T,
	svc *Service,
	scope coredata.Scoper,
	organizationID gid.GID,
	protocol coredata.ConnectorProtocol,
) *coredata.Connector {
	t.Helper()

	var connection connectorprotocol.Connection = &connectorprotocol.APIKeyConnection{APIKey: "bxt_old-key"}
	if protocol == coredata.ConnectorProtocolOAuth2 {
		connection = &connectorprotocol.OAuth2Connection{AccessToken: "old-token", TokenType: "Bearer"}
	}

	created, err := svc.Create(
		t.Context(),
		scope,
		CreateConnectorRequest{
			OrganizationID: organizationID,
			Name:           "Test",
			Provider:       coredata.ConnectorProviderBrex,
			Protocol:       protocol,
			Connection:     connection,
		},
	)
	require.NoError(t, err)
	require.Equal(t, coredata.ConnectorHealthStatusDisconnected, latestHealthStatus(t, svc, scope, created.ID))

	return created
}

func reconnect(t *testing.T, svc *Service, scope coredata.Scoper, organizationID gid.GID, connectorID gid.GID) {
	t.Helper()

	_, err := svc.Reconnect(
		t.Context(),
		scope,
		ReconnectConnectorRequest{
			ConnectorID:    connectorID,
			OrganizationID: organizationID,
			Provider:       coredata.ConnectorProviderBrex,
			Connection:     &connectorprotocol.OAuth2Connection{AccessToken: "new-token", TokenType: "Bearer"},
		},
	)
	require.NoError(t, err)
}

func latestHealthStatus(
	t *testing.T,
	svc *Service,
	scope coredata.Scoper,
	connectorID gid.GID,
) coredata.ConnectorHealthStatus {
	t.Helper()

	event := &coredata.ConnectorHealthEvent{}

	require.NoError(t, svc.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return event.LoadLatestByConnectorID(ctx, conn, scope, connectorID)
	}))

	return event.Status
}
