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
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

// Every immediate probe runs through probeConnectorNow. A canceled caller still
// marks that run failed. The hourly worker does not, and is covered by
// TestHealthProbe_WorkerCancelLeavesRunRunning.
func TestCreate_CanceledCallerMarksProbeFailed(t *testing.T) {
	t.Parallel()

	svc, scope, organizationID := newConnectorCreateEnv(t)
	svc.logger = log.NewLogger(log.WithOutput(io.Discard))

	parent, cancel := context.WithCancel(context.Background())
	svc.healthProbe = func(
		ctx context.Context,
		_ coredata.Scoper,
		_ gid.GID,
	) (coredata.ConnectorHealthStatus, *string, error) {
		cancel()
		<-ctx.Done()

		return "", nil, ctx.Err()
	}

	created, err := svc.Create(
		parent,
		scope,
		CreateConnectorRequest{
			OrganizationID: organizationID,
			Name:           "Test",
			Provider:       coredata.ConnectorProviderBrex,
			Protocol:       coredata.ConnectorProtocolAPIKey,
			Connection:     &connectorprotocol.APIKeyConnection{APIKey: "bxt_test-key"},
		},
	)
	require.NoError(t, err)

	event := &coredata.ConnectorHealthEvent{}
	err = svc.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return event.LoadLatestByConnectorID(ctx, conn, scope, created.ID)
	})
	require.ErrorIs(t, err, coredata.ErrResourceNotFound)

	probe := &coredata.ConnectorHealthProbe{}

	require.NoError(t, svc.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return probe.LoadLatestByConnectorID(ctx, conn, scope, created.ID)
	}))
	assert.Equal(t, coredata.ConnectorHealthProbeStatusFailed, probe.Status)
	require.NotNil(t, probe.Error)
	assert.Equal(t, healthProbeFailureMessage, *probe.Error)
}
