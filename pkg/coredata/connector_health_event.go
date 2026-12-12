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
	ConnectorHealthEvent struct {
		ID             gid.GID               `db:"id"`
		OrganizationID gid.GID               `db:"organization_id"`
		ConnectorID    gid.GID               `db:"connector_id"`
		ObservedAt     time.Time             `db:"observed_at"`
		ProbeID        gid.GID               `db:"probe_id"`
		Status         ConnectorHealthStatus `db:"status"`
		FailureCode    *string               `db:"failure_code"`
	}

	ConnectorHealthEvents []*ConnectorHealthEvent
)

func (e ConnectorHealthEvent) CursorKey(orderBy ConnectorHealthEventOrderField) page.CursorKey {
	switch orderBy {
	case ConnectorHealthEventOrderFieldObservedAt:
		return page.NewCursorKey(e.ID, e.ObservedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (e *ConnectorHealthEvent) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `
SELECT
    id,
    organization_id
FROM
    connector_health_events
WHERE
    id = ANY(@resource_ids)
`

	args := pgx.StrictNamedArgs{"resource_ids": resourceIDs}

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

func (e *ConnectorHealthEvent) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	eventID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    connector_id,
    observed_at,
    probe_id,
    status,
    failure_code
FROM
    connector_health_events
WHERE
    %s
    AND id = @event_id
LIMIT 1
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"event_id": eventID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query connector health events: %w", err)
	}

	event, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[ConnectorHealthEvent])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect connector health event: %w", err)
	}

	*e = event

	return nil
}

// LoadLatestByConnectorID loads the newest verdict for a connector.
// ErrResourceNotFound means no probe has recorded one yet.
func (e *ConnectorHealthEvent) LoadLatestByConnectorID(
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
    observed_at,
    probe_id,
    status,
    failure_code
FROM
    connector_health_events
WHERE
    %s
    AND connector_id = @connector_id
ORDER BY observed_at DESC, id DESC
LIMIT 1
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"connector_id": connectorID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query latest connector health event: %w", err)
	}

	event, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[ConnectorHealthEvent])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect latest connector health event: %w", err)
	}

	*e = event

	return nil
}

// LoadLatestByConnectorIDs loads the newest verdict for each connector.
// Connectors with no verdict are absent from the result. Each lookup stops
// at one row, using the (connector_id, observed_at) index.
func (es *ConnectorHealthEvents) LoadLatestByConnectorIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	connectorIDs []gid.GID,
) error {
	if len(connectorIDs) == 0 {
		*es = nil

		return nil
	}

	q := `
SELECT
    latest.id,
    latest.organization_id,
    latest.connector_id,
    latest.observed_at,
    latest.probe_id,
    latest.status,
    latest.failure_code
FROM
    unnest(@connector_ids::text[]) AS requested(connector_id)
CROSS JOIN LATERAL (
    SELECT
        id,
        organization_id,
        connector_id,
        observed_at,
        probe_id,
        status,
        failure_code
    FROM
        connector_health_events
    WHERE
        %s
        AND connector_id = requested.connector_id
    ORDER BY
        observed_at DESC,
        id DESC
    LIMIT 1
) AS latest
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"connector_ids": connectorIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query latest connector health events: %w", err)
	}

	events, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[ConnectorHealthEvent])
	if err != nil {
		return fmt.Errorf("cannot collect latest connector health events: %w", err)
	}

	*es = events

	return nil
}

func (e *ConnectorHealthEvents) LoadByConnectorID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	connectorID gid.GID,
	cursor *page.Cursor[ConnectorHealthEventOrderField],
) error {
	q := `
SELECT
    id,
    organization_id,
    connector_id,
    observed_at,
    probe_id,
    status,
    failure_code
FROM
    connector_health_events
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
		return fmt.Errorf("cannot query connector health events: %w", err)
	}

	events, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[ConnectorHealthEvent])
	if err != nil {
		return fmt.Errorf("cannot collect connector health events: %w", err)
	}

	*e = events

	return nil
}

func (e *ConnectorHealthEvents) CountByConnectorID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	connectorID gid.GID,
) (int, error) {
	q := `
SELECT
    COUNT(id)
FROM
    connector_health_events
WHERE
    %s
    AND connector_id = @connector_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"connector_id": connectorID}
	maps.Copy(args, scope.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count connector health events: %w", err)
	}

	return count, nil
}

func (e *ConnectorHealthEvent) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO connector_health_events (
    id,
    tenant_id,
    organization_id,
    connector_id,
    observed_at,
    probe_id,
    status,
    failure_code
) VALUES (
    @id,
    @tenant_id,
    @organization_id,
    @connector_id,
    @observed_at,
    @probe_id,
    @status,
    @failure_code
)
`

	args := pgx.StrictNamedArgs{
		"id":              e.ID,
		"tenant_id":       scope.GetTenantID(),
		"organization_id": e.OrganizationID,
		"connector_id":    e.ConnectorID,
		"observed_at":     e.ObservedAt,
		"probe_id":        e.ProbeID,
		"status":          e.Status,
		"failure_code":    e.FailureCode,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert connector health event: %w", err)
	}

	return nil
}
