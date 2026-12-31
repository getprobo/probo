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
	AccessInventorySnapshotGrant struct {
		ID                      gid.GID                      `db:"id"`
		OrganizationID          gid.GID                      `db:"organization_id"`
		SnapshotID              gid.GID                      `db:"snapshot_id"`
		SourceGrantID           gid.GID                      `db:"source_grant_id"`
		AccessReviewSourceID    gid.GID                      `db:"access_review_source_id"`
		PrincipalID             gid.GID                      `db:"principal_id"`
		ResourceID              gid.GID                      `db:"resource_id"`
		PrincipalKey            string                       `db:"principal_key"`
		ResourceKey             string                       `db:"resource_key"`
		EntitlementKey          string                       `db:"entitlement_key"`
		EntitlementDisplayName  string                       `db:"entitlement_display_name"`
		Presence                AccessInventoryGrantPresence `db:"presence"`
		ConsecutiveMissingSyncs int                          `db:"consecutive_missing_syncs"`
		FirstSeenAt             time.Time                    `db:"first_seen_at"`
		LastSeenAt              time.Time                    `db:"last_seen_at"`
		ProviderChangedAt       *time.Time                   `db:"provider_changed_at"`
		CaptureRunID            *gid.GID                     `db:"capture_run_id"`
		CreatedAt               time.Time                    `db:"created_at"`
	}

	AccessInventorySnapshotGrants []*AccessInventorySnapshotGrant
)

func (g AccessInventorySnapshotGrant) CursorKey(
	orderBy AccessInventorySnapshotGrantOrderField,
) page.CursorKey {
	switch orderBy {
	case AccessInventorySnapshotGrantOrderFieldCreatedAt:
		return page.NewCursorKey(g.ID, g.CreatedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (g *AccessInventorySnapshotGrant) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM access_inventory_snapshot_grants WHERE id = ANY(@resource_ids::text[])`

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

func (g *AccessInventorySnapshotGrant) LoadByID(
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
    source_grant_id,
    access_review_source_id,
    principal_id,
    resource_id,
    principal_key,
    resource_key,
    entitlement_key,
    entitlement_display_name,
    presence,
    consecutive_missing_syncs,
    first_seen_at,
    last_seen_at,
    provider_changed_at,
    capture_run_id,
    created_at
FROM
    access_inventory_snapshot_grants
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
		return fmt.Errorf("cannot query access_inventory_snapshot_grants: %w", err)
	}

	grant, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AccessInventorySnapshotGrant])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect access inventory snapshot grant: %w", err)
	}

	*g = grant

	return nil
}

func (gs *AccessInventorySnapshotGrants) LoadBySnapshotID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	snapshotID gid.GID,
	cursor *page.Cursor[AccessInventorySnapshotGrantOrderField],
) error {
	q := `
SELECT
    id,
    organization_id,
    snapshot_id,
    source_grant_id,
    access_review_source_id,
    principal_id,
    resource_id,
    principal_key,
    resource_key,
    entitlement_key,
    entitlement_display_name,
    presence,
    consecutive_missing_syncs,
    first_seen_at,
    last_seen_at,
    provider_changed_at,
    capture_run_id,
    created_at
FROM
    access_inventory_snapshot_grants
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
		return fmt.Errorf("cannot query access_inventory_snapshot_grants: %w", err)
	}

	grants, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[AccessInventorySnapshotGrant])
	if err != nil {
		return fmt.Errorf("cannot collect access_inventory_snapshot_grants: %w", err)
	}

	*gs = grants

	return nil
}

func (g *AccessInventorySnapshotGrant) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO access_inventory_snapshot_grants (
    id,
    tenant_id,
    organization_id,
    snapshot_id,
    source_grant_id,
    access_review_source_id,
    principal_id,
    resource_id,
    principal_key,
    resource_key,
    entitlement_key,
    entitlement_display_name,
    presence,
    consecutive_missing_syncs,
    first_seen_at,
    last_seen_at,
    provider_changed_at,
    capture_run_id,
    created_at
) VALUES (
    @id,
    @tenant_id,
    @organization_id,
    @snapshot_id,
    @source_grant_id,
    @access_review_source_id,
    @principal_id,
    @resource_id,
    @principal_key,
    @resource_key,
    @entitlement_key,
    @entitlement_display_name,
    @presence,
    @consecutive_missing_syncs,
    @first_seen_at,
    @last_seen_at,
    @provider_changed_at,
    @capture_run_id,
    @created_at
)
`

	args := pgx.StrictNamedArgs{
		"id":                        g.ID,
		"tenant_id":                 scope.GetTenantID(),
		"organization_id":           g.OrganizationID,
		"snapshot_id":               g.SnapshotID,
		"source_grant_id":           g.SourceGrantID,
		"access_review_source_id":   g.AccessReviewSourceID,
		"principal_id":              g.PrincipalID,
		"resource_id":               g.ResourceID,
		"principal_key":             g.PrincipalKey,
		"resource_key":              g.ResourceKey,
		"entitlement_key":           g.EntitlementKey,
		"entitlement_display_name":  g.EntitlementDisplayName,
		"presence":                  g.Presence,
		"consecutive_missing_syncs": g.ConsecutiveMissingSyncs,
		"first_seen_at":             g.FirstSeenAt,
		"last_seen_at":              g.LastSeenAt,
		"provider_changed_at":       g.ProviderChangedAt,
		"capture_run_id":            g.CaptureRunID,
		"created_at":                g.CreatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert access inventory snapshot grant: %w", err)
	}

	return nil
}

func (gs AccessInventorySnapshotGrants) BulkInsert(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
) error {
	if len(gs) == 0 {
		return nil
	}

	rows := make([][]any, 0, len(gs))
	for _, g := range gs {
		rows = append(
			rows,
			[]any{
				g.ID,
				scope.GetTenantID(),
				g.OrganizationID,
				g.SnapshotID,
				g.SourceGrantID,
				g.AccessReviewSourceID,
				g.PrincipalID,
				g.ResourceID,
				g.PrincipalKey,
				g.ResourceKey,
				g.EntitlementKey,
				g.EntitlementDisplayName,
				g.Presence,
				g.ConsecutiveMissingSyncs,
				g.FirstSeenAt,
				g.LastSeenAt,
				g.ProviderChangedAt,
				g.CaptureRunID,
				g.CreatedAt,
			},
		)
	}

	_, err := conn.CopyFrom(
		ctx,
		pgx.Identifier{"access_inventory_snapshot_grants"},
		[]string{
			"id",
			"tenant_id",
			"organization_id",
			"snapshot_id",
			"source_grant_id",
			"access_review_source_id",
			"principal_id",
			"resource_id",
			"principal_key",
			"resource_key",
			"entitlement_key",
			"entitlement_display_name",
			"presence",
			"consecutive_missing_syncs",
			"first_seen_at",
			"last_seen_at",
			"provider_changed_at",
			"capture_run_id",
			"created_at",
		},
		pgx.CopyFromRows(rows),
	)
	if err != nil {
		return fmt.Errorf("cannot bulk insert access inventory snapshot grants: %w", err)
	}

	return nil
}
