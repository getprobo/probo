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
	"go.probo.inc/probo/pkg/page"
)

type (
	// ConnectorHealthCheck is one scheduled check of a connector's
	// credential. A RUNNING row is the claim; the worker finishes it with
	// the verdict once the probe returns.
	ConnectorHealthCheck struct {
		ID             gid.GID                            `db:"id"`
		OrganizationID gid.GID                            `db:"organization_id"`
		ConnectorID    gid.GID                            `db:"connector_id"`
		Status         ConnectorHealthCheckStatus         `db:"status"`
		FailureReason  *ConnectorHealthCheckFailureReason `db:"failure_reason"`
		StartedAt      time.Time                          `db:"started_at"`
		CompletedAt    *time.Time                         `db:"completed_at"`
		CreatedAt      time.Time                          `db:"created_at"`
		UpdatedAt      time.Time                          `db:"updated_at"`
	}

	ConnectorHealthChecks []*ConnectorHealthCheck

	// ConnectorHealthSummary is what a connector's finished checks say about
	// it. Times are nil when no check reached that outcome.
	ConnectorHealthSummary struct {
		LastHealthyAt       *time.Time `db:"last_healthy_at"`
		LastFailedAt        *time.Time `db:"last_failed_at"`
		ConsecutiveFailures int        `db:"consecutive_failures"`
	}
)

func (c ConnectorHealthCheck) CursorKey(orderBy ConnectorHealthCheckOrderField) page.CursorKey {
	switch orderBy {
	case ConnectorHealthCheckOrderFieldStartedAt:
		return page.NewCursorKey(c.ID, c.StartedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (c *ConnectorHealthCheck) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM connector_health_checks WHERE id = ANY(@resource_ids::text[])`

	args := pgx.StrictNamedArgs{
		"resource_ids": resourceIDs,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query authorization attributes: %w", err)
	}

	defer rows.Close()

	attrsByID := make(policy.AttributesByID)

	for rows.Next() {
		var id, organizationID gid.GID

		if err := rows.Scan(&id, &organizationID); err != nil {
			return nil, fmt.Errorf("cannot scan authorization attributes: %w", err)
		}

		attrsByID[id] = policy.Attributes{
			"organization_id": organizationID.String(),
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate authorization attributes: %w", err)
	}

	return attrsByID, nil
}

func (c *ConnectorHealthCheck) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	id gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    connector_id,
    status,
    failure_reason,
    started_at,
    completed_at,
    created_at,
    updated_at
FROM
    connector_health_checks
WHERE
    %s
    AND id = @id
LIMIT 1;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": id}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query connector_health_checks: %w", err)
	}

	check, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[ConnectorHealthCheck])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect connector health check: %w", err)
	}

	*c = check

	return nil
}

// LoadLatestByConnectorID loads the connector's most recently started check,
// finished or not. It returns ErrResourceNotFound when the connector has
// never been checked.
func (c *ConnectorHealthCheck) LoadLatestByConnectorID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	connectorID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    connector_id,
    status,
    failure_reason,
    started_at,
    completed_at,
    created_at,
    updated_at
FROM
    connector_health_checks
WHERE
    %s
    AND connector_id = @connector_id
ORDER BY
    started_at DESC,
    id DESC
LIMIT 1;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"connector_id": connectorID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query latest connector health check: %w", err)
	}

	check, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[ConnectorHealthCheck])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect latest connector health check: %w", err)
	}

	*c = check

	return nil
}

func (c *ConnectorHealthCheck) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO connector_health_checks (
    id,
    tenant_id,
    organization_id,
    connector_id,
    status,
    failure_reason,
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
    @failure_reason,
    @started_at,
    @completed_at,
    @created_at,
    @updated_at
)
`

	args := pgx.StrictNamedArgs{
		"id":              c.ID,
		"tenant_id":       scope.GetTenantID(),
		"organization_id": c.OrganizationID,
		"connector_id":    c.ConnectorID,
		"status":          c.Status,
		"failure_reason":  c.FailureReason,
		"started_at":      c.StartedAt,
		"completed_at":    c.CompletedAt,
		"created_at":      c.CreatedAt,
		"updated_at":      c.UpdatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert connector health check: %w", err)
	}

	return nil
}

// Finish records the verdict on a running check. A check the stale sweep
// already removed is left alone and reported as ErrResourceNotFound.
func (c *ConnectorHealthCheck) Finish(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE connector_health_checks
SET
    status = @status,
    failure_reason = @failure_reason,
    completed_at = @completed_at,
    updated_at = @updated_at
WHERE
    %s
    AND id = @id
    AND status = @running_status
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":             c.ID,
		"status":         c.Status,
		"failure_reason": c.FailureReason,
		"completed_at":   c.CompletedAt,
		"updated_at":     c.UpdatedAt,
		"running_status": ConnectorHealthCheckStatusRunning,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot finish connector health check: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (checks *ConnectorHealthChecks) LoadByConnectorID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	connectorID gid.GID,
	cursor *page.Cursor[ConnectorHealthCheckOrderField],
) error {
	q := `
SELECT
    id,
    organization_id,
    connector_id,
    status,
    failure_reason,
    started_at,
    completed_at,
    created_at,
    updated_at
FROM
    connector_health_checks
WHERE
    %s
    AND connector_id = @connector_id
    AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"connector_id": connectorID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query connector_health_checks: %w", err)
	}

	result, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[ConnectorHealthCheck])
	if err != nil {
		return fmt.Errorf("cannot collect connector_health_checks: %w", err)
	}

	*checks = result

	return nil
}

func (checks *ConnectorHealthChecks) CountByConnectorID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	connectorID gid.GID,
) (int, error) {
	q := `
SELECT COUNT(id)
FROM connector_health_checks
WHERE
    %s
    AND connector_id = @connector_id;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"connector_id": connectorID}
	maps.Copy(args, scope.SQLArguments())

	var count int
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count connector_health_checks: %w", err)
	}

	return count, nil
}

// LoadByConnectorID summarises the connector's finished checks. Failures
// in a row are the failing checks that started after the last check that
// found the connector usable.
func (s *ConnectorHealthSummary) LoadByConnectorID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	connectorID gid.GID,
) error {
	q := `
WITH checks AS (
    SELECT
        status,
        started_at,
        completed_at
    FROM
        connector_health_checks
    WHERE
        %s
        AND connector_id = @connector_id
),
last_healthy AS (
    SELECT MAX(started_at) AS started_at, MAX(completed_at) AS completed_at
    FROM checks
    WHERE status = @connected_status
)
SELECT
    (SELECT completed_at FROM last_healthy) AS last_healthy_at,
    (
        SELECT MAX(completed_at)
        FROM checks
        WHERE status = ANY(@failing_statuses::connector_health_check_status[])
    ) AS last_failed_at,
    (
        SELECT COUNT(*)
        FROM checks
        WHERE
            status = ANY(@failing_statuses::connector_health_check_status[])
            AND started_at > COALESCE(
                (SELECT started_at FROM last_healthy),
                '-infinity'::timestamptz
            )
    )::integer AS consecutive_failures
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"connector_id":     connectorID,
		"connected_status": ConnectorHealthCheckStatusConnected,
		"failing_statuses": ConnectorHealthCheckFailingStatuses(),
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query connector health summary: %w", err)
	}

	summary, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[ConnectorHealthSummary])
	if err != nil {
		return fmt.Errorf("cannot collect connector health summary: %w", err)
	}

	*s = summary

	return nil
}

// DeleteConnectorHealthChecksStartedBefore drops the connector's checks
// older than cutoff, which keeps the history to the retention period.
func DeleteConnectorHealthChecksStartedBefore(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	connectorID gid.GID,
	cutoff time.Time,
) error {
	q := `
DELETE FROM connector_health_checks
WHERE
    %s
    AND connector_id = @connector_id
    AND started_at < @cutoff
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"connector_id": connectorID,
		"cutoff":       cutoff,
	}
	maps.Copy(args, scope.SQLArguments())

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot delete old connector health checks: %w", err)
	}

	return nil
}

// DeleteStaleRunningConnectorHealthChecks removes checks still running
// after staleBefore. A probe that never came back has no verdict to keep,
// and removing the claim lets the worker check the connector again.
// Cross-tenant: the recovery sweep covers every organization.
func DeleteStaleRunningConnectorHealthChecks(
	ctx context.Context,
	conn pg.Tx,
	staleBefore time.Time,
) (int64, error) {
	q := `
DELETE FROM connector_health_checks
WHERE
    status = @running_status
    AND started_at < @stale_before
`

	args := pgx.StrictNamedArgs{
		"running_status": ConnectorHealthCheckStatusRunning,
		"stale_before":   staleBefore,
	}

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return 0, fmt.Errorf("cannot delete stale connector health checks: %w", err)
	}

	return result.RowsAffected(), nil
}
