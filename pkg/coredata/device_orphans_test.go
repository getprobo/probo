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

package coredata_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func TestDevice_DeleteOrphans(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	tenantID := gid.NewTenantID()
	scope := coredata.NewScope(tenantID, gid.Nil)
	organizationID := gid.New(tenantID, coredata.OrganizationEntityType)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		org := coredata.Organization{
			ID:        organizationID,
			TenantID:  tenantID,
			Name:      "Orphan Devices GC Org",
			CreatedAt: now,
			UpdatedAt: now,
		}
		require.NoError(t, org.Insert(ctx, tx))

		create := func(invitation bool) coredata.Device {
			t.Helper()

			device := coredata.Device{
				ID:                gid.New(tenantID, coredata.DeviceEntityType),
				OrganizationID:    organizationID,
				IsAgentInvitation: invitation,
				CreatedAt:         now,
				UpdatedAt:         now,
			}
			require.NoError(t, device.Insert(ctx, tx, scope))

			return device
		}

		invite := func(device coredata.Device, expiresAt time.Time) {
			t.Helper()

			enrollment := insertTestEnrollment(t, ctx, tx, scope, device)
			token := coredata.DeviceEnrollmentToken{
				ID:                gid.New(tenantID, coredata.DeviceEnrollmentTokenEntityType),
				DeviceID:          device.ID,
				AgentEnrollmentID: enrollment.ID,
				HashedValue:       device.ID[:],
				ExpiresAt:         expiresAt,
				CreatedAt:         now,
			}
			require.NoError(t, token.Insert(ctx, tx, scope))
		}

		inventory := create(false)
		durable := create(false)
		expired := create(true)
		valid := create(true)

		invite(durable, now.Add(-time.Hour))
		invite(expired, now.Add(-time.Hour))
		invite(valid, now.Add(time.Hour))

		// Legacy exchange requires a NULL key until the token is consumed.
		var canExchange bool
		require.NoError(t, tx.QueryRow(ctx, `SELECT api_key_hash IS NULL FROM devices WHERE id = $1`, durable.ID).Scan(&canExchange))
		require.True(t, canExchange)

		exchanged := create(true)
		pending := insertTestEnrollment(t, ctx, tx, scope, exchanged)
		require.NoError(t, pending.SetAPIKeyHash(ctx, tx, scope, exchanged.ID[:]))

		revoked := create(true)
		agent := insertTestEnrollment(t, ctx, tx, scope, revoked)
		require.NoError(t, agent.Revoke(ctx, tx, scope))
		require.NoError(t, revoked.SoftDelete(ctx, tx, scope))

		history := create(true)
		past := insertTestEnrollment(t, ctx, tx, scope, history)
		require.NoError(t, past.Revoke(ctx, tx, scope))
		require.NoError(t, history.SoftDelete(ctx, tx, scope))
		posture := coredata.DevicePosture{
			ID:                gid.New(tenantID, coredata.DevicePostureEntityType),
			OrganizationID:    organizationID,
			DeviceID:          history.ID,
			AgentEnrollmentID: past.ID,
			CorrelationID:     gid.New(tenantID, coredata.DevicePostureReportEntityType),
			CheckKey:          "DISK_ENCRYPTION",
			Status:            coredata.DevicePostureStatusPass,
			Version:           coredata.DevicePostureVersionV1,
			AgentVersion:      "0.1",
			ObservedAt:        now,
			CreatedAt:         now,
		}
		require.NoError(t, posture.Insert(ctx, tx, scope))

		var token coredata.DeviceEnrollmentToken

		deleted, err := token.DeleteExpired(ctx, tx, scope, now)
		require.NoError(t, err)
		require.Equal(t, int64(2), deleted)

		// A previous-release GC worker still checks only the old device columns.
		collected, err := tx.Exec(ctx, `
DELETE FROM devices WHERE id IN ($1, $2)
    AND state IN ('PENDING', 'REVOKED') AND api_key_hash IS NULL
    AND NOT EXISTS (SELECT 1 FROM device_enrollment_tokens WHERE device_id = devices.id)
    AND NOT EXISTS (SELECT 1 FROM device_postures WHERE device_id = devices.id)`, inventory.ID, durable.ID)
		require.NoError(t, err)
		require.Zero(t, collected.RowsAffected())

		var device coredata.Device

		_, err = device.DeleteOrphans(ctx, tx, now)
		require.NoError(t, err)
		require.NoError(t, device.LoadByID(ctx, tx, scope, inventory.ID))
		require.Nil(t, device.AgentEnrollmentID)
		require.NoError(t, device.LoadByID(ctx, tx, scope, durable.ID))
		require.Equal(t, coredata.DeviceStateRevoked, device.State)
		require.NoError(t, device.LoadByID(ctx, tx, scope, valid.ID))
		require.NoError(t, device.LoadByID(ctx, tx, scope, exchanged.ID))
		require.ErrorIs(t, device.LoadByID(ctx, tx, scope, expired.ID), coredata.ErrResourceNotFound)

		var remaining []string
		require.NoError(t, tx.QueryRow(
			ctx,
			`SELECT array_agg(id) FROM devices WHERE organization_id = $1 AND deleted_at IS NOT NULL`,
			organizationID,
		).Scan(&remaining))
		require.Equal(t, []string{history.ID.String()}, remaining)

		_, err = tx.Exec(ctx, `DELETE FROM organizations WHERE id = $1`, organizationID)

		return err
	}))
}
