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

package itam

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/hash"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/mail"
)

func newEnrollmentOrg(t *testing.T, svc *Service, tenantID gid.TenantID) CreateDeviceRequest {
	t.Helper()

	org := coredata.Organization{
		ID:        gid.New(tenantID, coredata.OrganizationEntityType),
		TenantID:  tenantID,
		Name:      "Agent enrollment",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	email, err := mail.ParseAddr(org.ID.String() + "@example.com")
	require.NoError(t, err)

	identity := coredata.Identity{
		ID:           gid.New(gid.NilTenant, coredata.IdentityEntityType),
		EmailAddress: email,
		FullName:     "Device owner",
		CreatedAt:    org.CreatedAt,
		UpdatedAt:    org.UpdatedAt,
	}
	profile := coredata.MembershipProfile{
		ID:             gid.New(tenantID, coredata.MembershipProfileEntityType),
		IdentityID:     identity.ID,
		OrganizationID: org.ID,
		Source:         coredata.ProfileSourceManual,
		State:          coredata.ProfileStateActive,
		FullName:       identity.FullName,
		CreatedAt:      org.CreatedAt,
		UpdatedAt:      org.UpdatedAt,
	}

	require.NoError(t, svc.pg.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		require.NoError(t, org.Insert(ctx, tx))
		require.NoError(t, identity.Insert(ctx, tx))

		return profile.Insert(ctx, tx)
	}))
	t.Cleanup(func() {
		require.NoError(t, svc.pg.WithTx(context.Background(), func(ctx context.Context, tx pg.Tx) error {
			_, err := tx.Exec(ctx, `DELETE FROM devices WHERE organization_id = $1`, org.ID)
			require.NoError(t, err)
			_, err = tx.Exec(ctx, `DELETE FROM organizations WHERE id = $1`, org.ID)
			require.NoError(t, err)

			return identity.Delete(ctx, tx)
		}))
	})

	return CreateDeviceRequest{OrganizationID: org.ID, OwnerID: &profile.ID}
}

// Wait for the backends queued on a lock, including waiters behind other waiters.
func requireWaiting(t *testing.T, svc *Service, holder int32, want int) {
	t.Helper()

	require.Eventually(t, func() bool {
		var waiting int

		err := svc.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
			return conn.QueryRow(ctx, `
WITH RECURSIVE blocked(pid) AS (
    SELECT pid FROM pg_stat_activity WHERE $1 = ANY(pg_blocking_pids(pid))
    UNION
    SELECT a.pid FROM pg_stat_activity a JOIN blocked b ON b.pid = ANY(pg_blocking_pids(a.pid))
)
SELECT count(*) FROM blocked`, holder).Scan(&waiting)
		})

		return err == nil && waiting == want
	}, 10*time.Second, 20*time.Millisecond)
}

func concurrentActivation(
	t *testing.T,
	svc *Service,
	scope coredata.Scoper,
	invitationID gid.GID,
	enrollmentID gid.GID,
	req RecordHeartbeatRequest,
) *coredata.Device {
	t.Helper()

	type result struct {
		device *coredata.Device
		err    error
	}

	results := make(chan result, 2)
	ctx := t.Context()
	require.NoError(t, svc.pg.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		var holder int32
		if err := tx.QueryRow(ctx, `SELECT pg_backend_pid() FROM devices WHERE id = $1 FOR UPDATE`, invitationID).Scan(&holder); err != nil {
			return err
		}

		for range 2 {
			go func() {
				device, err := svc.RecordHeartbeat(t.Context(), scope, enrollmentID, req)
				results <- result{device, err}
			}()
		}

		// Both heartbeats must see the invitation before the first can transfer
		// it. PostgreSQL queues the second waiter behind the first.
		requireWaiting(t, svc, holder, 2)

		return nil
	}))

	first, second := <-results, <-results
	require.NoError(t, first.err)
	require.NoError(t, second.err)
	require.Equal(t, first.device.ID, second.device.ID)
	require.Equal(t, first.device.EnrolledAt, second.device.EnrolledAt)

	return first.device
}

func TestAgentEnrollment(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	svc := &Service{pg: test.PGClient(t), enrollmentTokenValidity: time.Hour}
	tenantID := gid.NewTenantID()
	scope := coredata.NewScope(tenantID, gid.Nil)
	owned := newEnrollmentOrg(t, svc, tenantID)

	invite := func(req CreateDeviceRequest) (gid.GID, gid.GID, string) {
		t.Helper()

		invitation, err := svc.CreateDevice(ctx, scope, req)
		require.NoError(t, err)
		key, err := svc.ExchangeEnrollmentToken(ctx, invitation.EnrollmentToken)
		require.NoError(t, err)
		_, err = svc.ExchangeEnrollmentToken(ctx, invitation.EnrollmentToken)
		require.ErrorIs(t, err, ErrEnrollmentTokenAlreadyUsed)
		agent, err := svc.AuthenticateDevice(ctx, key)
		require.NoError(t, err)

		return invitation.Device.ID, agent.ID, key
	}

	req := RecordHeartbeatRequest{
		HardwareUUID: "hardware",
		SerialNumber: new("serial"),
		Hostname:     "example",
		Platform:     coredata.DevicePlatformLinux,
		OSVersion:    "1",
		AgentVersion: "1.0",
	}

	record := func(agentID gid.GID) error {
		t.Helper()

		return svc.RecordPostures(ctx, scope, agentID, "", []RecordPostureResult{
			{
				CorrelationID: gid.New(tenantID, coredata.DevicePostureReportEntityType),
				CheckKey:      "SCREEN_LOCK",
				Status:        coredata.DevicePostureStatusPass,
			},
		})
	}

	// Old probod authenticates by hash, then writes by device ID in a separate
	// transaction. Until those writers drain, a stale request must not be able
	// to reach a new installation through a recycled device ID.
	legacy := req
	legacy.HardwareUUID = "during-rollout"
	original, oldAgent, oldKey := invite(owned)
	_, err := svc.RecordHeartbeat(ctx, scope, oldAgent, legacy)
	require.NoError(t, err)

	var authenticated gid.GID

	require.NoError(t, svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		return conn.QueryRow(ctx, `
SELECT id FROM devices WHERE api_key_hash = $1 AND state != 'REVOKED' AND deleted_at IS NULL`,
			hash.SHA256String(oldKey)).Scan(&authenticated)
	}))
	require.Equal(t, original, authenticated)
	_, err = svc.RevokeDevices(ctx, scope, []gid.GID{original})
	require.NoError(t, err)

	fresh, replacement, replacementKey := invite(owned)
	mixed, err := svc.RecordHeartbeat(ctx, scope, replacement, legacy)
	require.NoError(t, err)
	require.Equal(t, fresh, mixed.ID)
	require.NoError(t, svc.pg.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		result, err := tx.Exec(ctx, `
UPDATE devices SET agent_version = 'stale' WHERE id = $1 AND state = 'ACTIVE'`, authenticated)
		require.NoError(t, err)
		require.Zero(t, result.RowsAffected())

		_, err = tx.Exec(ctx, `
UPDATE devices SET state = 'REVOKED', revoked_at = COALESCE(revoked_at, now()) WHERE id = $1`, authenticated)

		return err
	}))
	current, err := svc.AuthenticateDevice(ctx, replacementKey)
	require.NoError(t, err)
	require.Equal(t, replacement, current.ID)
	require.Equal(t, legacy.AgentVersion, *current.AgentVersion)

	require.NoError(t, svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(ctx, `UPDATE organizations SET agent_device_reuse_enabled = TRUE WHERE id = $1`, owned.OrganizationID)

		return err
	}))

	deviceID, first, key := invite(owned)
	require.ErrorIs(t, record(first), ErrDeviceRevoked)
	device, err := svc.RecordHeartbeat(ctx, scope, first, req)
	require.NoError(t, err)
	require.Equal(t, deviceID, device.ID)
	require.NotNil(t, device.LastSeenAt)
	require.NoError(t, record(first))
	require.NoError(t, svc.RecordPostures(ctx, scope, first, "", []RecordPostureResult{
		{
			CorrelationID: gid.New(tenantID, coredata.DevicePostureReportEntityType),
			CheckKey:      "DISK_ENCRYPTION",
			Status:        coredata.DevicePostureStatusFail,
		},
	}))

	checkCurrent := func(checks, warnings int) {
		t.Helper()

		latest, err := svc.GetLatestPostures(ctx, scope, deviceID)
		require.NoError(t, err)
		assert.Len(t, latest, checks)

		filter := coredata.NewDeviceFilter(nil, nil, nil, nil, new(true))
		count, err := svc.CountForOrganizationID(ctx, scope, owned.OrganizationID, filter)
		require.NoError(t, err)
		assert.Equal(t, warnings, count)
	}
	checkCurrent(2, 1)

	_, duplicate, duplicateKey := invite(owned)
	_, err = svc.RecordHeartbeat(ctx, scope, duplicate, req)
	require.ErrorIs(t, err, ErrDeviceHardwareConflict)
	_, err = svc.AuthenticateDevice(ctx, duplicateKey)
	require.ErrorIs(t, err, coredata.ErrResourceNotFound)

	_, err = svc.RevokeDevices(ctx, scope, []gid.GID{deviceID})
	require.NoError(t, err)
	checkCurrent(0, 0)

	_, err = svc.AuthenticateDevice(ctx, key)
	require.ErrorIs(t, err, coredata.ErrResourceNotFound)

	invitationID, second, nextKey := invite(owned)
	require.NotEqual(t, first, second)

	req.AgentVersion = "2.0"
	reinstalled := concurrentActivation(t, svc, scope, invitationID, second, req)
	require.Equal(t, deviceID, reinstalled.ID)
	checkCurrent(0, 0)
	require.NoError(t, record(second))
	checkCurrent(1, 0)

	previous, err := svc.GetPostureHistory(ctx, scope, deviceID, "DISK_ENCRYPTION", 10)
	require.NoError(t, err)
	require.Len(t, previous, 1)
	assert.Equal(t, first, previous[0].AgentEnrollmentID)
	assert.Equal(t, coredata.DevicePostureStatusFail, previous[0].Status)

	require.ErrorIs(t, record(first), ErrDeviceRevoked)
	require.ErrorIs(t, svc.UnenrollDevice(ctx, scope, first), ErrDeviceRevoked)
	_, err = svc.RecordHeartbeat(ctx, scope, first, req)
	require.ErrorIs(t, err, ErrDeviceRevoked)

	// Even if a legacy writer survives the drain, it cannot revoke the new
	// agent or attribute its last in-flight report to that installation.
	err = svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(ctx, `UPDATE devices SET state = 'REVOKED', revoked_at = now() WHERE id = $1`, deviceID)

		return err
	})
	require.ErrorContains(t, err, "legacy agent write after device reuse")
	err = svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(ctx, `
INSERT INTO device_postures (
    id, tenant_id, organization_id, device_id, check_key, status, observed_at, created_at,
    correlation_id, version, agent_version
) VALUES ($1, $2, $3, $4, 'SCREEN_LOCK', 'PASS', now(), now(), $5, 'v1', '1.0')`,
			gid.New(tenantID, coredata.DevicePostureEntityType), tenantID, owned.OrganizationID, deviceID,
			gid.New(tenantID, coredata.DevicePostureReportEntityType))

		return err
	})
	require.ErrorContains(t, err, "agent_enrollment_id")

	agent, err := svc.AuthenticateDevice(ctx, nextKey)
	require.NoError(t, err)
	require.Equal(t, second, agent.ID)
	assert.Equal(t, deviceID, agent.DeviceID)

	_, err = svc.AuthenticateDevice(ctx, key)
	assert.ErrorIs(t, err, coredata.ErrResourceNotFound)

	req.AgentVersion = "2.1"
	device, err = svc.RecordHeartbeat(ctx, scope, second, req)
	require.NoError(t, err)
	require.Equal(t, "2.1", *device.AgentVersion)
	require.Equal(t, reinstalled.EnrolledAt, device.EnrolledAt)

	resolved, err := svc.ResolveDeviceID(ctx, invitationID)
	require.NoError(t, err)
	assert.Equal(t, deviceID, resolved)

	history, err := svc.GetPostureHistory(ctx, scope, deviceID, "SCREEN_LOCK", 10)
	require.NoError(t, err)
	require.Len(t, history, 2)
	assert.Equal(t, second, history[0].AgentEnrollmentID)
	assert.Equal(t, first, history[1].AgentEnrollmentID)
	assert.Equal(t, "2.0", history[0].AgentVersion)
	assert.Equal(t, "1.0", history[1].AgentVersion)

	require.NoError(t, svc.UnenrollDevice(ctx, scope, second))
	_, err = svc.AuthenticateDevice(ctx, nextKey)
	require.ErrorIs(t, err, coredata.ErrResourceNotFound)

	resolved, err = svc.ResolveDeviceID(ctx, invitationID)
	require.NoError(t, err)
	assert.Equal(t, invitationID, resolved)

	// Batch revocation must lock invitations before durable devices, just like
	// activation. Otherwise a batch can hold the target while waiting on us.
	pendingID, _, _ := invite(owned)
	done := make(chan error, 1)
	lockErr := svc.pg.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		var holder int32
		if err := tx.QueryRow(ctx, `SELECT pg_backend_pid() FROM devices WHERE id = $1 FOR UPDATE`, pendingID).Scan(&holder); err != nil {
			return err
		}

		go func() {
			_, err := svc.RevokeDevices(t.Context(), scope, []gid.GID{deviceID, pendingID})
			done <- err
		}()

		requireWaiting(t, svc, holder, 1)

		_, err := tx.Exec(ctx, `SELECT id FROM devices WHERE id = $1 FOR UPDATE NOWAIT`, deviceID)

		return err
	})
	require.NoError(t, lockErr)
	require.NoError(t, <-done)

	otherID, otherAgent, _ := invite(newEnrollmentOrg(t, svc, tenantID))
	other, err := svc.RecordHeartbeat(ctx, scope, otherAgent, req)
	require.NoError(t, err)
	require.Equal(t, otherID, other.ID)

	different := req
	different.HardwareUUID = "different-hardware"
	otherID, otherAgent, _ = invite(owned)
	other, err = svc.RecordHeartbeat(ctx, scope, otherAgent, different)
	require.NoError(t, err)
	require.Equal(t, otherID, other.ID)

	_, err = svc.DeleteDevices(ctx, scope, []gid.GID{deviceID})
	require.NoError(t, err)

	afterDeleteID, afterDeleteAgent, _ := invite(owned)
	afterDelete, err := svc.RecordHeartbeat(ctx, scope, afterDeleteAgent, req)
	require.NoError(t, err)
	require.Equal(t, afterDeleteID, afterDelete.ID)

	req.HardwareUUID = "unassigned"

	for range 2 {
		id, agent, _ := invite(CreateDeviceRequest{OrganizationID: owned.OrganizationID})
		unassigned, err := svc.RecordHeartbeat(ctx, scope, agent, req)
		require.NoError(t, err)
		assert.Equal(t, id, unassigned.ID)
		require.NoError(t, svc.UnenrollDevice(ctx, scope, agent))
	}
}
