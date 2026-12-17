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
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/policy"
)

type MDMCommand struct {
	ID                    gid.GID         `db:"id"`
	TenantID              gid.TenantID    `db:"tenant_id"`
	OrganizationID        gid.GID         `db:"organization_id"`
	DeviceID              gid.GID         `db:"device_id"`
	Kind                  MDMCommandKind  `db:"kind"`
	State                 MDMCommandState `db:"state"`
	CommandUUID           *string         `db:"command_uuid"`
	Message               *string         `db:"message"`
	EncryptedPIN          []byte          `db:"encrypted_pin"`
	ChallengeHash         []byte          `db:"challenge_hash"`
	ChallengeExpiresAt    *time.Time      `db:"challenge_expires_at"`
	ChallengeAttempts     int             `db:"challenge_attempts"`
	RequestedByIdentityID gid.GID         `db:"requested_by_identity_id"`
	CreatedAt             time.Time       `db:"created_at"`
	UpdatedAt             time.Time       `db:"updated_at"`
}

func (c *MDMCommand) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `
SELECT
    id,
    organization_id
FROM
    mdm_commands
WHERE
    id = ANY(@resource_ids::text[])
`

	rows, err := conn.Query(ctx, q, pgx.StrictNamedArgs{"resource_ids": resourceIDs})
	if err != nil {
		return nil, fmt.Errorf("cannot query MDM command authorization attributes: %w", err)
	}
	defer rows.Close()

	attrsByID := make(policy.AttributesByID, len(resourceIDs))

	for rows.Next() {
		var id, organizationID gid.GID

		if err := rows.Scan(&id, &organizationID); err != nil {
			return nil, fmt.Errorf("cannot scan MDM command authorization attributes: %w", err)
		}

		attrsByID[id] = policy.Attributes{
			"organization_id": organizationID.String(),
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate MDM command authorization attributes: %w", err)
	}

	return attrsByID, nil
}

func (c *MDMCommand) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	commandID gid.GID,
) error {
	return c.loadByID(ctx, conn, scope, commandID, false)
}

func (c *MDMCommand) LoadByIDForUpdate(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	commandID gid.GID,
) error {
	return c.loadByID(ctx, conn, scope, commandID, true)
}

func (c *MDMCommand) loadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	commandID gid.GID,
	forUpdate bool,
) error {
	lock := ""
	if forUpdate {
		lock = "FOR UPDATE"
	}

	q := fmt.Sprintf(`
SELECT
    id,
    tenant_id,
    organization_id,
    device_id,
    kind,
    state,
    command_uuid,
    message,
    encrypted_pin,
    challenge_hash,
    challenge_expires_at,
    challenge_attempts,
    requested_by_identity_id,
    created_at,
    updated_at
FROM
    mdm_commands
WHERE
    %s
    AND id = @command_id
LIMIT 1
%s
`, scope.SQLFragment(), lock)

	args := pgx.StrictNamedArgs{"command_id": commandID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query MDM command: %w", err)
	}

	command, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[MDMCommand])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect MDM command: %w", err)
	}

	*c = command

	return nil
}

func (c MDMCommand) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO mdm_commands (
    id,
    tenant_id,
    organization_id,
    device_id,
    kind,
    state,
    command_uuid,
    message,
    encrypted_pin,
    challenge_hash,
    challenge_expires_at,
    challenge_attempts,
    requested_by_identity_id,
    created_at,
    updated_at
) VALUES (
    @id,
    @tenant_id,
    @organization_id,
    @device_id,
    @kind,
    @state,
    @command_uuid,
    @message,
    @encrypted_pin,
    @challenge_hash,
    @challenge_expires_at,
    @challenge_attempts,
    @requested_by_identity_id,
    @created_at,
    @updated_at
)
`
	args := pgx.StrictNamedArgs{
		"id":                       c.ID,
		"tenant_id":                scope.GetTenantID(),
		"organization_id":          c.OrganizationID,
		"device_id":                c.DeviceID,
		"kind":                     c.Kind,
		"state":                    c.State,
		"command_uuid":             c.CommandUUID,
		"message":                  c.Message,
		"encrypted_pin":            c.EncryptedPIN,
		"challenge_hash":           c.ChallengeHash,
		"challenge_expires_at":     c.ChallengeExpiresAt,
		"challenge_attempts":       c.ChallengeAttempts,
		"requested_by_identity_id": c.RequestedByIdentityID,
		"created_at":               c.CreatedAt,
		"updated_at":               c.UpdatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert MDM command: %w", err)
	}

	return nil
}

func (c MDMCommand) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := fmt.Sprintf(`
UPDATE mdm_commands
SET
    state = @state,
    command_uuid = @command_uuid,
    encrypted_pin = @encrypted_pin,
    challenge_attempts = @challenge_attempts,
    updated_at = @updated_at
WHERE
    %s
    AND id = @id
    AND state = 'AWAITING_EMAIL'
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":                 c.ID,
		"state":              c.State,
		"command_uuid":       c.CommandUUID,
		"encrypted_pin":      c.EncryptedPIN,
		"challenge_attempts": c.ChallengeAttempts,
		"updated_at":         c.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update MDM command: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

// ExpireAwaitingChallenges marks confirmation codes that are past their
// deadline so a new request can be issued for the device.
func ExpireAwaitingChallenges(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	deviceID gid.GID,
	now time.Time,
) error {
	q := fmt.Sprintf(`
UPDATE mdm_commands
SET
    state = 'EXPIRED',
    updated_at = @now
WHERE
    %s
    AND device_id = @device_id
    AND state = 'AWAITING_EMAIL'
    AND challenge_expires_at IS NOT NULL
    AND challenge_expires_at <= @now
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"device_id": deviceID,
		"now":       now,
	}
	maps.Copy(args, scope.SQLArguments())

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot expire MDM confirmation: %w", err)
	}

	return nil
}

// CountAwaitingChallenges counts AWAITING_EMAIL rows, including expired
// ones. ExpireAwaitingChallenges must run first when the count should
// only include codes that are still usable.
func CountAwaitingChallenges(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	deviceID gid.GID,
) (int, error) {
	q := fmt.Sprintf(`
SELECT COUNT(*)
FROM mdm_commands
WHERE
    %s
    AND device_id = @device_id
    AND state = 'AWAITING_EMAIL'
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"device_id": deviceID}
	maps.Copy(args, scope.SQLArguments())

	var count int
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count MDM confirmations: %w", err)
	}

	return count, nil
}

// MoveOpenCommands points an unconfirmed or queued command at the device
// that now owns the serial. A placeholder is about to be removed.
func MoveOpenCommands(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	fromDeviceID gid.GID,
	toDeviceID gid.GID,
	now time.Time,
) error {
	q := fmt.Sprintf(`
UPDATE mdm_commands
SET
    device_id = @to_device_id,
    updated_at = @now
WHERE
    %s
    AND device_id = @from_device_id
    AND state IN ('AWAITING_EMAIL', 'QUEUED')
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"from_device_id": fromDeviceID,
		"to_device_id":   toDeviceID,
		"now":            now,
	}
	maps.Copy(args, scope.SQLArguments())

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot move MDM commands: %w", err)
	}

	return nil
}
