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
	AccessInventorySnapshotResource struct {
		ID                   gid.GID   `db:"id"`
		OrganizationID       gid.GID   `db:"organization_id"`
		SnapshotID           gid.GID   `db:"snapshot_id"`
		SourceResourceID     gid.GID   `db:"source_resource_id"`
		AccessReviewSourceID gid.GID   `db:"access_review_source_id"`
		ResourceKey          string    `db:"resource_key"`
		DisplayName          string    `db:"display_name"`
		Kind                 string    `db:"kind"`
		FirstSeenAt          time.Time `db:"first_seen_at"`
		LastSeenAt           time.Time `db:"last_seen_at"`
		CaptureRunID         *gid.GID  `db:"capture_run_id"`
		CreatedAt            time.Time `db:"created_at"`
	}

	AccessInventorySnapshotResources []*AccessInventorySnapshotResource
)

func (r AccessInventorySnapshotResource) CursorKey(
	orderBy AccessInventorySnapshotResourceOrderField,
) page.CursorKey {
	switch orderBy {
	case AccessInventorySnapshotResourceOrderFieldCreatedAt:
		return page.NewCursorKey(r.ID, r.CreatedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (r *AccessInventorySnapshotResource) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM access_inventory_snapshot_resources WHERE id = ANY(@resource_ids::text[])`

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

func (r *AccessInventorySnapshotResource) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	id gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    snapshot_id,
    source_resource_id,
    access_review_source_id,
    resource_key,
    display_name,
    kind,
    first_seen_at,
    last_seen_at,
    capture_run_id,
    created_at
FROM
    access_inventory_snapshot_resources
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
		return fmt.Errorf("cannot query access_inventory_snapshot_resources: %w", err)
	}

	resource, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AccessInventorySnapshotResource])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect access inventory snapshot resource: %w", err)
	}

	*r = resource

	return nil
}

func (rs *AccessInventorySnapshotResources) LoadBySnapshotID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	snapshotID gid.GID,
	cursor *page.Cursor[AccessInventorySnapshotResourceOrderField],
) error {
	q := `
SELECT
    id,
    organization_id,
    snapshot_id,
    source_resource_id,
    access_review_source_id,
    resource_key,
    display_name,
    kind,
    first_seen_at,
    last_seen_at,
    capture_run_id,
    created_at
FROM
    access_inventory_snapshot_resources
WHERE
    %s
    AND snapshot_id = @snapshot_id
    AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"snapshot_id": snapshotID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query access_inventory_snapshot_resources: %w", err)
	}

	resources, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[AccessInventorySnapshotResource])
	if err != nil {
		return fmt.Errorf("cannot collect access_inventory_snapshot_resources: %w", err)
	}

	*rs = resources

	return nil
}

func (r *AccessInventorySnapshotResource) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO access_inventory_snapshot_resources (
    id,
    tenant_id,
    organization_id,
    snapshot_id,
    source_resource_id,
    access_review_source_id,
    resource_key,
    display_name,
    kind,
    first_seen_at,
    last_seen_at,
    capture_run_id,
    created_at
) VALUES (
    @id,
    @tenant_id,
    @organization_id,
    @snapshot_id,
    @source_resource_id,
    @access_review_source_id,
    @resource_key,
    @display_name,
    @kind,
    @first_seen_at,
    @last_seen_at,
    @capture_run_id,
    @created_at
)
`

	args := pgx.StrictNamedArgs{
		"id":                      r.ID,
		"tenant_id":               scope.GetTenantID(),
		"organization_id":         r.OrganizationID,
		"snapshot_id":             r.SnapshotID,
		"source_resource_id":      r.SourceResourceID,
		"access_review_source_id": r.AccessReviewSourceID,
		"resource_key":            r.ResourceKey,
		"display_name":            r.DisplayName,
		"kind":                    r.Kind,
		"first_seen_at":           r.FirstSeenAt,
		"last_seen_at":            r.LastSeenAt,
		"capture_run_id":          r.CaptureRunID,
		"created_at":              r.CreatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert access inventory snapshot resource: %w", err)
	}

	return nil
}

func (rs AccessInventorySnapshotResources) BulkInsert(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
) error {
	if len(rs) == 0 {
		return nil
	}

	rows := make([][]any, 0, len(rs))
	for _, r := range rs {
		rows = append(
			rows,
			[]any{
				r.ID,
				scope.GetTenantID(),
				r.OrganizationID,
				r.SnapshotID,
				r.SourceResourceID,
				r.AccessReviewSourceID,
				r.ResourceKey,
				r.DisplayName,
				r.Kind,
				r.FirstSeenAt,
				r.LastSeenAt,
				r.CaptureRunID,
				r.CreatedAt,
			},
		)
	}

	_, err := conn.CopyFrom(
		ctx,
		pgx.Identifier{"access_inventory_snapshot_resources"},
		[]string{
			"id",
			"tenant_id",
			"organization_id",
			"snapshot_id",
			"source_resource_id",
			"access_review_source_id",
			"resource_key",
			"display_name",
			"kind",
			"first_seen_at",
			"last_seen_at",
			"capture_run_id",
			"created_at",
		},
		pgx.CopyFromRows(rows),
	)
	if err != nil {
		return fmt.Errorf("cannot bulk insert access inventory snapshot resources: %w", err)
	}

	return nil
}
