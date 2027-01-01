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

const assetColumns = `
	id,
	name,
	display_name,
	organization_id,
	owner_profile_id,
	amount,
	asset_type,
	data_types_stored,
	kind,
	external_id,
	region,
	configuration,
	schema_version,
	last_seen_at,
	status,
	connector_id,
	connector_account_id,
	acknowledged_at,
	acknowledged_by_profile_id,
	created_at,
	updated_at
`

// Acknowledge records that a person has seen this discovered asset.
// A row that is already acknowledged stays as it is.
func (a *Asset) Acknowledge(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	acknowledgedAt time.Time,
	acknowledgedBy *gid.GID,
) error {
	q := `
UPDATE assets
SET
	acknowledged_at = @acknowledged_at,
	acknowledged_by_profile_id = @acknowledged_by_profile_id,
	updated_at = @acknowledged_at
WHERE
	%s
	AND id = @id
	AND acknowledged_at IS NULL
	AND connector_id IS NOT NULL
	AND kind IS NOT NULL
	AND external_id IS NOT NULL
RETURNING
` + assetColumns

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":                         a.ID,
		"acknowledged_at":            acknowledgedAt,
		"acknowledged_by_profile_id": acknowledgedBy,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot acknowledge asset: %w", err)
	}

	updated, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Asset])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect acknowledged asset: %w", err)
	}

	*a = updated

	return nil
}

// AcknowledgeUnacknowledgedDiscovered marks every active discovered row
// that still has no acknowledgement. Already acknowledged rows stay as
// they are. Deactivated rows stay unmarked.
func (assets *Assets) AcknowledgeUnacknowledgedDiscovered(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	organizationID gid.GID,
	acknowledgedAt time.Time,
	acknowledgedBy *gid.GID,
) error {
	q := `
UPDATE assets
SET
	acknowledged_at = @acknowledged_at,
	acknowledged_by_profile_id = @acknowledged_by_profile_id,
	updated_at = @acknowledged_at
WHERE
	%s
	AND organization_id = @organization_id
	AND status = @status
	AND acknowledged_at IS NULL
	AND connector_id IS NOT NULL
	AND kind IS NOT NULL
	AND external_id IS NOT NULL
RETURNING
` + assetColumns

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id":            organizationID,
		"status":                     AssetStatusActive,
		"acknowledged_at":            acknowledgedAt,
		"acknowledged_by_profile_id": acknowledgedBy,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot acknowledge discovered assets: %w", err)
	}

	updated, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Asset])
	if err != nil {
		return fmt.Errorf("cannot collect acknowledged assets: %w", err)
	}

	*assets = updated

	return nil
}

func (a *Asset) IsDiscovered() bool {
	return a.ConnectorID != nil && a.Kind != nil && a.ExternalID != nil
}
