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

package coredata

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

type (
	AgentEnrollment struct {
		ID             gid.GID   `db:"id"`
		OrganizationID gid.GID   `db:"organization_id"`
		DeviceID       gid.GID   `db:"device_id"`
		CreatedAt      time.Time `db:"created_at"`
		UpdatedAt      time.Time `db:"updated_at"`
		AgentEnrollmentStatus
	}

	AgentEnrollmentStatus struct {
		State        DeviceState `db:"state"`
		AgentVersion *string     `db:"agent_version"`
		EnrolledAt   *time.Time  `db:"enrolled_at"`
		LastSeenAt   *time.Time  `db:"last_seen_at"`
		RevokedAt    *time.Time  `db:"revoked_at"`
	}
)

func (a AgentEnrollment) Insert(ctx context.Context, conn pg.Tx, scope Scoper) error {
	q := `
INSERT INTO agent_enrollments (
    id, tenant_id, organization_id, device_id, state, created_at, updated_at
) VALUES (
    @id, @tenant_id, @organization_id, @device_id, @pending_state, @created_at, @updated_at
)`
	args := pgx.StrictNamedArgs{
		"id":              a.ID,
		"tenant_id":       scope.GetTenantID(),
		"organization_id": a.OrganizationID,
		"device_id":       a.DeviceID,
		"pending_state":   DeviceStatePending,
		"created_at":      a.CreatedAt,
		"updated_at":      a.UpdatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert agent enrollment: %w", err)
	}

	return nil
}

func (a *AgentEnrollment) LoadByAPIKeyHash(ctx context.Context, conn pg.Querier, hash []byte) error {
	q := `
SELECT id, organization_id, device_id, state, agent_version, enrolled_at,
    last_seen_at, revoked_at, created_at, updated_at
FROM agent_enrollments
WHERE api_key_hash = @hash AND revoked_at IS NULL
    AND EXISTS (SELECT 1 FROM devices WHERE id = agent_enrollments.device_id AND deleted_at IS NULL)
`

	rows, err := conn.Query(ctx, q, pgx.StrictNamedArgs{"hash": hash})
	if err != nil {
		return fmt.Errorf("cannot query agent enrollment: %w", err)
	}

	enrollment, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AgentEnrollment])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect agent enrollment: %w", err)
	}

	*a = enrollment

	return nil
}

func (a *AgentEnrollment) LoadDeviceIDByInvitationID(
	ctx context.Context,
	conn pg.Querier,
	invitationID gid.GID,
) (gid.GID, error) {
	q := `
SELECT device_id FROM agent_enrollments
WHERE tenant_id = @tenant_id AND invitation_device_id = @id AND state = @active_state
`
	args := pgx.StrictNamedArgs{
		"tenant_id":    invitationID.TenantID(),
		"id":           invitationID,
		"active_state": DeviceStateActive,
	}

	var id gid.GID
	if err := conn.QueryRow(ctx, q, args).Scan(&id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return gid.Nil, ErrResourceNotFound
		}

		return gid.Nil, fmt.Errorf("cannot resolve agent invitation: %w", err)
	}

	return id, nil
}

func (a AgentEnrollment) SetAPIKeyHash(ctx context.Context, conn pg.Tx, scope Scoper, hash []byte) error {
	q := fmt.Sprintf(`
UPDATE agent_enrollments
SET api_key_hash = @hash, updated_at = @now
WHERE %s AND id = @id AND device_id = @device_id
    AND state = @pending_state AND api_key_hash IS NULL
`, scope.SQLFragment())
	args := pgx.StrictNamedArgs{
		"id":            a.ID,
		"device_id":     a.DeviceID,
		"hash":          hash,
		"pending_state": DeviceStatePending,
		"now":           time.Now(),
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot set agent api key hash: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (a AgentEnrollment) RecordHeartbeat(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	deviceID gid.GID,
	hardwareUUID string,
	version string,
) error {
	q := fmt.Sprintf(`
UPDATE agent_enrollments
SET device_id = @device_id,
    invitation_device_id = CASE WHEN device_id != @device_id THEN device_id ELSE invitation_device_id END,
    state = @active_state,
    reported_hardware_uuid = COALESCE(reported_hardware_uuid, @hardware_uuid),
    agent_version = @version,
    enrolled_at = COALESCE(enrolled_at, @now),
    last_seen_at = @now,
    updated_at = @now
WHERE %s AND id = @id AND device_id = @previous_device_id
    AND api_key_hash IS NOT NULL AND revoked_at IS NULL
    AND (state = @pending_state OR device_id = @device_id)
`, scope.SQLFragment())
	args := pgx.StrictNamedArgs{
		"id":                 a.ID,
		"previous_device_id": a.DeviceID,
		"device_id":          deviceID,
		"hardware_uuid":      hardwareUUID,
		"version":            version,
		"active_state":       DeviceStateActive,
		"pending_state":      DeviceStatePending,
		"now":                time.Now(),
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "agent_enrollments_active_hardware_idx", "agent_enrollments_current_device_idx":
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot record agent heartbeat: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (a AgentEnrollment) Revoke(ctx context.Context, conn pg.Tx, scope Scoper) error {
	q := fmt.Sprintf(`
UPDATE agent_enrollments
SET state = @revoked_state, revoked_at = COALESCE(revoked_at, @now), updated_at = @now
WHERE %s AND id = @id AND device_id = @device_id
`, scope.SQLFragment())
	args := pgx.StrictNamedArgs{
		"id":            a.ID,
		"device_id":     a.DeviceID,
		"revoked_state": DeviceStateRevoked,
		"now":           time.Now(),
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot revoke agent enrollment: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}
