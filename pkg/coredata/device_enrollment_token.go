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

type DeviceEnrollmentToken struct {
	ID                gid.GID      `db:"id"`
	TenantID          gid.TenantID `db:"tenant_id"`
	DeviceID          gid.GID      `db:"device_id"`
	AgentEnrollmentID gid.GID      `db:"agent_enrollment_id"`
	HashedValue       []byte       `db:"hashed_value"`
	ExpiresAt         time.Time    `db:"expires_at"`
	CreatedAt         time.Time    `db:"created_at"`
}

func (t *DeviceEnrollmentToken) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO device_enrollment_tokens (
    id,
    tenant_id,
    device_id,
    agent_enrollment_id,
    hashed_value,
    expires_at,
    created_at
) VALUES (
    @id,
    @tenant_id,
    @device_id,
    @agent_enrollment_id,
    @hashed_value,
    @expires_at,
    @created_at
)
`

	args := pgx.StrictNamedArgs{
		"id":                  t.ID,
		"tenant_id":           scope.GetTenantID(),
		"device_id":           t.DeviceID,
		"agent_enrollment_id": t.AgentEnrollmentID,
		"hashed_value":        t.HashedValue,
		"expires_at":          t.ExpiresAt,
		"created_at":          t.CreatedAt,
	}

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "device_enrollment_tokens_hashed_value_unique" {
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot insert device_enrollment_token: %w", err)
	}

	return nil
}

func (t *DeviceEnrollmentToken) LoadByHashedValueForUpdate(
	ctx context.Context,
	conn pg.Tx,
	hashedValue []byte,
) error {
	q := `
SELECT
    id,
    tenant_id,
    device_id,
    agent_enrollment_id,
    hashed_value,
    expires_at,
    created_at
FROM
    device_enrollment_tokens
WHERE
    hashed_value = @hashed_value
LIMIT 1
FOR UPDATE;
`

	args := pgx.StrictNamedArgs{"hashed_value": hashedValue}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query device_enrollment_tokens: %w", err)
	}

	token, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DeviceEnrollmentToken])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect device_enrollment_token: %w", err)
	}

	*t = token

	return nil
}

func (t *DeviceEnrollmentToken) DeleteExpired(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	now time.Time,
) (int64, error) {
	q := fmt.Sprintf(`
WITH expired AS (
    DELETE FROM device_enrollment_tokens
    WHERE %s AND expires_at < @now
    RETURNING agent_enrollment_id
), revoked AS (
    UPDATE agent_enrollments a
    SET state = 'REVOKED', revoked_at = @now, updated_at = @now
    WHERE a.id IN (SELECT agent_enrollment_id FROM expired)
        AND a.state = 'PENDING' AND a.api_key_hash IS NULL
        AND NOT EXISTS (
            SELECT 1 FROM device_enrollment_tokens t
            WHERE t.agent_enrollment_id = a.id AND t.expires_at >= @now
        )
)
SELECT count(*) FROM expired
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"now": now}
	maps.Copy(args, scope.SQLArguments())

	var count int64
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot expire agent invitations: %w", err)
	}

	return count, nil
}

func (t *DeviceEnrollmentToken) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
DELETE FROM device_enrollment_tokens
WHERE
    %s
    AND id = @id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": t.ID}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot delete device_enrollment_token: %w", err)
	}

	return nil
}

func (t *DeviceEnrollmentToken) DeleteByDeviceID(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	deviceID gid.GID,
) error {
	q := `
DELETE FROM device_enrollment_tokens
WHERE
    %s
    AND device_id = @device_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"device_id": deviceID}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot delete device_enrollment_tokens by device: %w", err)
	}

	return nil
}
