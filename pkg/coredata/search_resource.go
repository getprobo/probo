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
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

// searchResourceBatchSize matches the discovered-asset upsert batch.
const searchResourceBatchSize = 500

// SearchResourceRow is one palette index row. Body is joined the same way
// as a single upsert.
type SearchResourceRow struct {
	ID             gid.GID
	OrganizationID gid.GID
	Title          string
	Body           []string
}

// UpsertSearchResource writes the palette index row for a live resource.
// tag_vector is left untouched when the row already exists.
func UpsertSearchResource(
	ctx context.Context,
	conn pg.Querier,
	id gid.GID,
	organizationID gid.GID,
	title string,
	body []string,
) error {
	return UpsertSearchResources(
		ctx,
		conn,
		[]SearchResourceRow{{
			ID:             id,
			OrganizationID: organizationID,
			Title:          title,
			Body:           body,
		}},
	)
}

// UpsertSearchResources writes index rows in batches. tag_vector is left
// untouched when a row already exists. A repeated resource id keeps the
// last row, so one statement does not update the same row twice.
func UpsertSearchResources(
	ctx context.Context,
	conn pg.Querier,
	rows []SearchResourceRow,
) error {
	deduped := dedupeSearchResources(rows)
	if len(deduped) == 0 {
		return nil
	}

	for start := 0; start < len(deduped); start += searchResourceBatchSize {
		end := min(start+searchResourceBatchSize, len(deduped))
		if err := upsertSearchResourceBatch(ctx, conn, deduped[start:end]); err != nil {
			return err
		}
	}

	return nil
}

func dedupeSearchResources(rows []SearchResourceRow) []SearchResourceRow {
	indexByID := make(map[string]int, len(rows))
	deduped := make([]SearchResourceRow, 0, len(rows))

	for _, row := range rows {
		key := row.ID.String()
		if index, exists := indexByID[key]; exists {
			deduped[index] = row

			continue
		}

		indexByID[key] = len(deduped)
		deduped = append(deduped, row)
	}

	return deduped
}

func upsertSearchResourceBatch(
	ctx context.Context,
	conn pg.Querier,
	rows []SearchResourceRow,
) error {
	resourceIDs := make([]string, len(rows))
	tenantIDs := make([]string, len(rows))
	organizationIDs := make([]string, len(rows))
	titles := make([]string, len(rows))
	bodies := make([]string, len(rows))

	for i, row := range rows {
		resourceIDs[i] = row.ID.String()
		tenantIDs[i] = row.ID.TenantID().String()
		organizationIDs[i] = row.OrganizationID.String()
		titles[i] = row.Title
		bodies[i] = strings.Join(row.Body, " ")
	}

	q := `
INSERT INTO search_resources (
	resource_id,
	tenant_id,
	organization_id,
	entity_type,
	title,
	body_vector,
	tag_vector
)
SELECT
	resource_id,
	tenant_id,
	organization_id,
	extract_entity_type(parse_gid(resource_id)),
	COALESCE(NULLIF(BTRIM(title), ''), resource_id),
	to_tsvector('simple', translate(COALESCE(body, '') || ' ' || resource_id, '-+', '  ')),
	''::tsvector
FROM unnest(
	@resource_ids::text[],
	@tenant_ids::text[],
	@organization_ids::text[],
	@titles::text[],
	@bodies::text[]
) AS incoming(resource_id, tenant_id, organization_id, title, body)
ON CONFLICT (resource_id) DO UPDATE SET
	tenant_id = EXCLUDED.tenant_id,
	organization_id = EXCLUDED.organization_id,
	entity_type = EXCLUDED.entity_type,
	title = EXCLUDED.title,
	body_vector = EXCLUDED.body_vector
`

	args := pgx.StrictNamedArgs{
		"resource_ids":     resourceIDs,
		"tenant_ids":       tenantIDs,
		"organization_ids": organizationIDs,
		"titles":           titles,
		"bodies":           bodies,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot upsert search resources: %w", err)
	}

	return nil
}

// searchResourceAdvisoryLock is the one advisory lock for a search resource.
// Deletion, index cleanup, and tag attach and detach all take this key.
func searchResourceAdvisoryLock() string {
	return `pg_advisory_xact_lock(hashtext('search-resource:' || @resource_id::text))`
}

// LockSearchResource serializes tag attachment with index cleanup for one resource.
func LockSearchResource(
	ctx context.Context,
	conn pg.Querier,
	id gid.GID,
) error {
	q := "SELECT " + searchResourceAdvisoryLock()

	if _, err := conn.Exec(ctx, q, pgx.StrictNamedArgs{"resource_id": id}); err != nil {
		return fmt.Errorf("cannot lock search resource: %w", err)
	}

	return nil
}

// SearchResourceExists reports whether the live index still has this resource.
func SearchResourceExists(
	ctx context.Context,
	conn pg.Querier,
	id gid.GID,
) (bool, error) {
	q := `SELECT 1 FROM search_resources WHERE resource_id = @resource_id`

	var one int

	err := conn.QueryRow(ctx, q, pgx.StrictNamedArgs{"resource_id": id}).Scan(&one)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}

		return false, fmt.Errorf("cannot check search resource: %w", err)
	}

	return true, nil
}

// LockSearchResourceIfIndexed takes searchResourceAdvisoryLock and reports
// whether the index row is still there. The lock and the check are one
// statement. The lock is taken even when the row is already gone, so a
// delete of the same resource waits.
func LockSearchResourceIfIndexed(
	ctx context.Context,
	conn pg.Querier,
	id gid.GID,
) (bool, error) {
	q := `
SELECT EXISTS (
	SELECT 1
	FROM search_resources
	WHERE resource_id = @resource_id
)
FROM (
	SELECT ` + searchResourceAdvisoryLock() + `
) AS locked
`

	var exists bool

	err := conn.QueryRow(ctx, q, pgx.StrictNamedArgs{"resource_id": id}).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("cannot lock search resource: %w", err)
	}

	return exists, nil
}

// DeleteSearchResource removes the index row and the resource's tag assignments.
// A soft hide, such as deactivating an asset, must use DeleteSearchIndex so
// the assignments stay readable on the deactivated record.
func DeleteSearchResource(
	ctx context.Context,
	conn pg.Querier,
	id gid.GID,
) error {
	q := `
WITH deleted_index AS (
	DELETE FROM search_resources
	WHERE resource_id = @resource_id
)
DELETE FROM tag_assignments
WHERE resource_id = @resource_id
`

	if err := LockSearchResource(ctx, conn, id); err != nil {
		return err
	}

	if _, err := conn.Exec(ctx, q, pgx.StrictNamedArgs{"resource_id": id}); err != nil {
		return fmt.Errorf("cannot delete search resource: %w", err)
	}

	return nil
}

// DeleteSearchIndex removes the palette index row and leaves tag assignments.
func DeleteSearchIndex(
	ctx context.Context,
	conn pg.Querier,
	id gid.GID,
) error {
	q := `
DELETE FROM search_resources
WHERE resource_id = @resource_id
`

	if err := LockSearchResource(ctx, conn, id); err != nil {
		return err
	}

	if _, err := conn.Exec(ctx, q, pgx.StrictNamedArgs{"resource_id": id}); err != nil {
		return fmt.Errorf("cannot delete search index: %w", err)
	}

	return nil
}

// LockSearchResources takes advisory locks in id order. Bulk callers share
// this order so two transactions cannot deadlock. One statement cannot
// promise that order, so each lock is its own query.
func LockSearchResources(
	ctx context.Context,
	conn pg.Querier,
	ids []gid.GID,
) error {
	if len(ids) == 0 {
		return nil
	}

	sorted := slices.Clone(ids)
	slices.SortFunc(sorted, func(a, b gid.GID) int {
		return bytes.Compare(a[:], b[:])
	})

	for _, id := range sorted {
		if err := LockSearchResource(ctx, conn, id); err != nil {
			return err
		}
	}

	return nil
}

// DeleteSearchResources removes index rows and tag assignments for many resources.
func DeleteSearchResources(
	ctx context.Context,
	conn pg.Querier,
	ids []gid.GID,
) error {
	if len(ids) == 0 {
		return nil
	}

	if err := LockSearchResources(ctx, conn, ids); err != nil {
		return err
	}

	q := `
WITH deleted_index AS (
	DELETE FROM search_resources
	WHERE resource_id = ANY(@resource_ids::text[])
)
DELETE FROM tag_assignments
WHERE resource_id = ANY(@resource_ids::text[])
`

	if _, err := conn.Exec(ctx, q, pgx.StrictNamedArgs{"resource_ids": ids}); err != nil {
		return fmt.Errorf("cannot delete search resources: %w", err)
	}

	return nil
}

// RefreshSearchTagVector recomputes tag_vector from current assignments.
// It does nothing when the resource is not indexed.
func RefreshSearchTagVector(
	ctx context.Context,
	conn pg.Querier,
	resourceID gid.GID,
) error {
	q := `
UPDATE search_resources
SET tag_vector = COALESCE(
	(
		SELECT to_tsvector(
			'simple',
			translate(string_agg(t.name, ' '), '-+', '  ')
		)
		FROM tag_assignments ta
		INNER JOIN tags t ON t.id = ta.tag_id
		WHERE ta.resource_id = @resource_id
	),
	''::tsvector
)
WHERE resource_id = @resource_id
`

	if _, err := conn.Exec(ctx, q, pgx.StrictNamedArgs{"resource_id": resourceID}); err != nil {
		return fmt.Errorf("cannot refresh search tag vector: %w", err)
	}

	return nil
}

// RefreshSearchTagVectors recomputes tag_vector for each indexed resource.
func RefreshSearchTagVectors(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) error {
	if len(resourceIDs) == 0 {
		return nil
	}

	q := `
UPDATE search_resources AS sr
SET tag_vector = COALESCE(
	(
		SELECT to_tsvector(
			'simple',
			translate(string_agg(t.name, ' '), '-+', '  ')
		)
		FROM tag_assignments ta
		INNER JOIN tags t ON t.id = ta.tag_id
		WHERE ta.resource_id = sr.resource_id
	),
	''::tsvector
)
WHERE sr.resource_id = ANY(@resource_ids::text[])
`

	if _, err := conn.Exec(ctx, q, pgx.StrictNamedArgs{"resource_ids": resourceIDs}); err != nil {
		return fmt.Errorf("cannot refresh search tag vectors: %w", err)
	}

	return nil
}

// LockID locks one scoped row until the transaction ends.
func LockID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	table string,
	id gid.GID,
) error {
	switch table {
	case "risks", "third_parties", "evidences", "business_functions", "tags",
		"risk_analyses":
	default:
		return fmt.Errorf("cannot lock table %s", table)
	}

	q := fmt.Sprintf(
		`SELECT id FROM %s WHERE %s AND id = @id FOR UPDATE`,
		table,
		scope.SQLFragment(),
	)

	args := pgx.StrictNamedArgs{"id": id}
	maps.Copy(args, scope.SQLArguments())

	var locked gid.GID
	if err := conn.QueryRow(ctx, q, args).Scan(&locked); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot lock %s: %w", table, err)
	}

	return nil
}

type Searchable interface {
	SearchText() []string
}
