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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

// A probe another worker commits after the lock statement's snapshot,
// running or finished, must stop the claim.
func TestClaimLocked_ProbeCommittedAfterLockSnapshot(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name   string
		status coredata.ConnectorHealthProbeStatus
	}{
		{name: "running", status: coredata.ConnectorHealthProbeStatusRunning},
		{name: "finished", status: coredata.ConnectorHealthProbeStatusSucceeded},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			svc, scope, organizationID, _ := newProbedConnectorEnv(t)
			created := createProbedConnector(t, svc, scope, organizationID, coredata.ConnectorProtocolAPIKey)

			previous := &coredata.ConnectorHealthProbe{}

			require.NoError(t, svc.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
				return previous.LoadLatestByConnectorID(ctx, conn, scope, created.ID)
			}))
			require.NoError(t, BackdateHealthProbeForTest(t.Context(), svc.pg, previous.ID, time.Now().Add(-2*time.Hour)))

			handler := newHealthProbeHandler(svc.pg, svc.healthProbe, svc.logger)
			dueBefore := time.Now().Add(-handler.interval)
			errRollback := errors.New("rollback")

			err := svc.pg.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
				locked := &coredata.Connector{}
				require.NoError(t, locked.LoadNextDueForHealthProbeForUpdateSkipLocked(
					ctx,
					tx,
					dueBefore,
					healthProbeStaleMessage,
					maxStaleHealthProbes,
					&created.ID,
				))

				now := time.Now()

				other := &coredata.ConnectorHealthProbe{
					ID:             gid.New(created.ID.TenantID(), coredata.ConnectorHealthProbeEntityType),
					OrganizationID: organizationID,
					ConnectorID:    created.ID,
					Status:         tt.status,
					AttemptNumber:  1,
					StartedAt:      now,
					CreatedAt:      now,
					UpdatedAt:      now,
				}
				if tt.status != coredata.ConnectorHealthProbeStatusRunning {
					other.CompletedAt = &now
				}

				require.NoError(t, svc.pg.WithTx(t.Context(), func(ctx context.Context, otherTx pg.Tx) error {
					return other.Insert(ctx, otherTx, scope)
				}))

				_, err := handler.claimLocked(ctx, tx, created.ID, dueBefore)
				assert.ErrorIs(t, err, errHealthProbeClaimLost)

				return errRollback
			})
			require.ErrorIs(t, err, errRollback)
		})
	}
}
