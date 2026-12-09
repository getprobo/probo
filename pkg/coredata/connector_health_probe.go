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
)

type ConnectorHealthProbe struct {
	ID             gid.GID                    `db:"id"`
	TenantID       gid.TenantID               `db:"tenant_id"`
	OrganizationID gid.GID                    `db:"organization_id"`
	ConnectorID    gid.GID                    `db:"connector_id"`
	Status         ConnectorHealthProbeStatus `db:"status"`
	Error          *string                    `db:"error"`
	AttemptNumber  int                        `db:"attempt_number"`
	StartedAt      time.Time                  `db:"started_at"`
	CompletedAt    *time.Time                 `db:"completed_at"`
	CreatedAt      time.Time                  `db:"created_at"`
	UpdatedAt      time.Time                  `db:"updated_at"`
}

func (p *ConnectorHealthProbe) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO connector_health_probes (
    id,
    tenant_id,
    organization_id,
    connector_id,
    status,
    error,
    attempt_number,
    started_at,
    completed_at,
    created_at,
    updated_at
) VALUES (
    @id,
    @tenant_id,
    @organization_id,
    @connector_id,
    @status,
    @error,
    @attempt_number,
    @started_at,
    @completed_at,
    @created_at,
    @updated_at
)
`

	args := pgx.StrictNamedArgs{
		"id":              p.ID,
		"tenant_id":       scope.GetTenantID(),
		"organization_id": p.OrganizationID,
		"connector_id":    p.ConnectorID,
		"status":          p.Status,
		"error":           p.Error,
		"attempt_number":  p.AttemptNumber,
		"started_at":      p.StartedAt,
		"completed_at":    p.CompletedAt,
		"created_at":      p.CreatedAt,
		"updated_at":      p.UpdatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert connector health probe: %w", err)
	}

	return nil
}

func (p *ConnectorHealthProbe) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	id gid.GID,
) error {
	row, err := queryConnectorHealthProbe(
		ctx,
		conn,
		scope,
		"AND id = @id",
		pgx.StrictNamedArgs{"id": id},
		"cannot query connector health probe",
		"cannot collect connector health probe",
	)
	if err != nil {
		return err
	}

	*p = row

	return nil
}

func (p *ConnectorHealthProbe) LoadLatestByConnectorID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	connectorID gid.GID,
) error {
	row, err := queryConnectorHealthProbe(
		ctx,
		conn,
		scope,
		"AND connector_id = @connector_id ORDER BY created_at DESC",
		pgx.StrictNamedArgs{"connector_id": connectorID},
		"cannot query latest connector health probe",
		"cannot collect latest connector health probe",
	)
	if err != nil {
		return err
	}

	*p = row

	return nil
}

// LoadRunningByConnectorID loads the probe that is still running for the
// connector. A connector has at most one.
func (p *ConnectorHealthProbe) LoadRunningByConnectorID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	connectorID gid.GID,
) error {
	row, err := queryConnectorHealthProbe(
		ctx,
		conn,
		scope,
		"AND connector_id = @connector_id AND status = @status::connector_health_probe_status",
		pgx.StrictNamedArgs{
			"connector_id": connectorID,
			"status":       ConnectorHealthProbeStatusRunning,
		},
		"cannot query running connector health probe",
		"cannot collect running connector health probe",
	)
	if err != nil {
		return err
	}

	*p = row

	return nil
}

// FinishIfRunning records the outcome when the probe is still running.
// A stale sweep may have failed it already; false leaves that row alone.
func (p *ConnectorHealthProbe) FinishIfRunning(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	status ConnectorHealthProbeStatus,
	probeErr *string,
	completedAt time.Time,
) (bool, error) {
	q := `
UPDATE connector_health_probes
SET
    status = @status,
    error = @error,
    completed_at = @completed_at,
    updated_at = @updated_at
WHERE
    %s
    AND id = @id
    AND status = @running_status::connector_health_probe_status
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":             p.ID,
		"status":         status,
		"running_status": ConnectorHealthProbeStatusRunning,
		"error":          probeErr,
		"completed_at":   completedAt,
		"updated_at":     completedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	tag, err := conn.Exec(ctx, q, args)
	if err != nil {
		return false, fmt.Errorf("cannot finish connector health probe: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return false, nil
	}

	p.Status = status
	p.Error = probeErr
	p.CompletedAt = &completedAt
	p.UpdatedAt = completedAt

	return true, nil
}

// FailStaleConnectorHealthProbes fails running probes that started at or
// before staleBefore. onlyConnector limits the sweep to one connector.
func FailStaleConnectorHealthProbes(
	ctx context.Context,
	conn pg.Tx,
	staleBefore time.Time,
	message string,
	onlyConnector *gid.GID,
) ([]ConnectorHealthProbe, error) {
	now := time.Now()
	args := pgx.StrictNamedArgs{
		"failed_status":  ConnectorHealthProbeStatusFailed,
		"running_status": ConnectorHealthProbeStatusRunning,
		"error":          message,
		"completed_at":   now,
		"updated_at":     now,
		"stale_before":   staleBefore,
		"connector_id":   onlyConnector,
	}

	q := `
UPDATE connector_health_probes
SET
    status = @failed_status::connector_health_probe_status,
    error = @error,
    completed_at = @completed_at,
    updated_at = @updated_at
WHERE
    status = @running_status::connector_health_probe_status
    AND started_at <= @stale_before
    AND (
        @connector_id::text IS NULL
        OR connector_id = @connector_id
    )
RETURNING
    id,
    tenant_id,
    organization_id,
    connector_id,
    status,
    error,
    attempt_number,
    started_at,
    completed_at,
    created_at,
    updated_at
`

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query stale connector health probes: %w", err)
	}

	probes, err := pgx.CollectRows(rows, pgx.RowToStructByName[ConnectorHealthProbe])
	if err != nil {
		return nil, fmt.Errorf("cannot collect stale connector health probes: %w", err)
	}

	return probes, nil
}

// LoadNextDueForHealthProbeForUpdateSkipLocked locks the next connector
// whose latest finished health probe is at least dueBefore old, or that has
// no probe yet. A recent stale failure below maxStaleAttempts is due
// immediately. The caller inserts the RUNNING probe in this same
// transaction, so the row lock is held until that insert commits and a
// second claim skips the row. NOT EXISTS does not see a probe committed
// after this statement's snapshot, so the caller checks again for a running
// probe before inserting. onlyConnector restricts the claim to one connector.
func (c *Connector) LoadNextDueForHealthProbeForUpdateSkipLocked(
	ctx context.Context,
	conn pg.Tx,
	dueBefore time.Time,
	staleError string,
	maxStaleAttempts int,
	onlyConnector *gid.GID,
) error {
	args := pgx.StrictNamedArgs{
		"only_connector_id":  onlyConnector,
		"due_before":         dueBefore,
		"stale_error":        staleError,
		"max_stale_attempts": maxStaleAttempts,
		"running_status":     ConnectorHealthProbeStatusRunning,
		"succeeded_status":   ConnectorHealthProbeStatusSucceeded,
		"failed_status":      ConnectorHealthProbeStatusFailed,
	}

	q := `
SELECT
    c.id,
    c.organization_id,
    c.provider,
    c.protocol,
    c.name,
    c.settings,
    c.encrypted_connection,
    c.created_at,
    c.updated_at
FROM
    connectors c
WHERE
    (
        @only_connector_id::text IS NULL
        OR c.id = @only_connector_id
    )
    AND NOT EXISTS (
        SELECT 1
        FROM connector_health_probes running
        WHERE running.connector_id = c.id
            AND running.status = @running_status::connector_health_probe_status
    )
    AND NOT EXISTS (
        SELECT 1
        FROM connector_health_probes latest
        WHERE latest.connector_id = c.id
            AND latest.created_at = (
                SELECT MAX(created_at)
                FROM connector_health_probes
                WHERE connector_id = c.id
            )
            AND latest.status IN (
                @succeeded_status::connector_health_probe_status,
                @failed_status::connector_health_probe_status
            )
            AND latest.completed_at > @due_before
            AND NOT (
                latest.status = @failed_status::connector_health_probe_status
                AND latest.error = @stale_error
                AND latest.attempt_number < @max_stale_attempts
            )
    )
ORDER BY
    c.created_at ASC,
    c.id ASC
LIMIT 1
FOR UPDATE OF c SKIP LOCKED
`

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query connectors due for health probe: %w", err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Connector])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect connector due for health probe: %w", err)
	}

	*c = row

	return nil
}

func queryConnectorHealthProbe(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	where string,
	args pgx.StrictNamedArgs,
	queryErr string,
	collectErr string,
) (ConnectorHealthProbe, error) {
	q := `
SELECT
    id,
    tenant_id,
    organization_id,
    connector_id,
    status,
    error,
    attempt_number,
    started_at,
    completed_at,
    created_at,
    updated_at
FROM
    connector_health_probes
WHERE
    %s
    %s
LIMIT 1
`
	q = fmt.Sprintf(q, scope.SQLFragment(), where)
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return ConnectorHealthProbe{}, fmt.Errorf("%s: %w", queryErr, err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[ConnectorHealthProbe])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ConnectorHealthProbe{}, ErrResourceNotFound
		}

		return ConnectorHealthProbe{}, fmt.Errorf("%s: %w", collectErr, err)
	}

	return row, nil
}
