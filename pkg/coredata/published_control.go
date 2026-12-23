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
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

type (
	PublishedControl struct {
		ID                   gid.GID                              `db:"id"`
		LinkID               gid.GID                              `db:"link_id"`
		Name                 string                               `db:"name"`
		Category             string                               `db:"category"`
		ImplementationStatus *InternalControlImplementationStatus `db:"implementation_status"`
		PublicDescription    *string                              `db:"public_description"`
		CreatedAt            time.Time                            `db:"created_at"`
		UpdatedAt            time.Time                            `db:"updated_at"`
	}
	PublishedControls      []*PublishedControl
	PublishedControlFilter struct {
		Query    *string
		Category *string
	}
)

func (c PublishedControl) CursorKey(field InternalControlOrderField) page.CursorKey {
	return InternalControl{ID: c.ID, Name: c.Name, CreatedAt: c.CreatedAt}.CursorKey(field)
}

// Only expose approved portal text and explicitly enabled status.
// Use the same projection for direct lookups, pagination, search and counts.
func publishedControlsQuery(scope Scoper, portalID gid.GID, filter PublishedControlFilter) (string, pgx.StrictNamedArgs) {
	q := `
WITH published AS (
 SELECT c.id, p.id AS link_id, p.public_name AS name, p.public_category AS category,
        CASE WHEN p.show_status THEN c.implementation_status END AS implementation_status,
        p.public_description, p.created_at, p.updated_at
 FROM (SELECT * FROM cp_control_publications WHERE %s AND compliance_portal_id = @portal_id) p
 JOIN internal_controls c ON c.id = p.control_id AND c.organization_id = p.organization_id
 JOIN compliance_portals cp ON cp.id = p.compliance_portal_id AND cp.organization_id = p.organization_id
 WHERE (@category::text IS NULL OR p.public_category = @category)
 AND (@query::text IS NULL OR strpos(lower(concat_ws(' ', p.public_category, p.public_name, p.public_description)), lower(@query::text)) > 0)
)
`
	args := pgx.StrictNamedArgs{"portal_id": portalID, "category": filter.Category, "query": filter.Query}
	maps.Copy(args, scope.SQLArguments())
	return fmt.Sprintf(q, scope.SQLFragment()), args
}

func (c *PublishedControls) LoadByCompliancePortalID(ctx context.Context, conn pg.Querier, scope Scoper, portalID gid.GID, cursor *page.Cursor[InternalControlOrderField], filter PublishedControlFilter) error {
	q, args := publishedControlsQuery(scope, portalID, filter)
	q += "SELECT * FROM published WHERE " + cursor.SQLFragment()
	maps.Copy(args, cursor.SQLArguments())
	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query published controls: %w", err)
	}
	result, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[PublishedControl])
	if err != nil {
		return fmt.Errorf("cannot collect published controls: %w", err)
	}
	*c = result
	return nil
}

func (c *PublishedControl) LoadByCompliancePortalIDAndControlID(ctx context.Context, conn pg.Querier, scope Scoper, portalID, controlID gid.GID) error {
	q, args := publishedControlsQuery(scope, portalID, PublishedControlFilter{})
	args["control_id"] = controlID
	rows, err := conn.Query(ctx, q+"SELECT * FROM published WHERE id = @control_id", args)
	if err != nil {
		return fmt.Errorf("cannot query published control: %w", err)
	}
	result, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[PublishedControl])
	if err == pgx.ErrNoRows {
		return ErrResourceNotFound
	}
	if err != nil {
		return fmt.Errorf("cannot collect published control: %w", err)
	}
	*c = result
	return nil
}

func (c *PublishedControls) CountByCompliancePortalID(ctx context.Context, conn pg.Querier, scope Scoper, portalID gid.GID, filter PublishedControlFilter) (int, error) {
	q, args := publishedControlsQuery(scope, portalID, filter)
	var count int
	if err := conn.QueryRow(ctx, q+"SELECT COUNT(*) FROM published", args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count published controls: %w", err)
	}
	return count, nil
}

func (c *PublishedControls) LoadDistinctCompliancePortalCategoriesByCompliancePortalID(ctx context.Context, conn pg.Querier, scope Scoper, portalID gid.GID) ([]string, error) {
	q, args := publishedControlsQuery(scope, portalID, PublishedControlFilter{})
	rows, err := conn.Query(ctx, q+"SELECT DISTINCT category FROM published ORDER BY category", args)
	if err != nil {
		return nil, fmt.Errorf("cannot query published categories: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (c *PublishedControls) LoadLatestCompliancePortalUpdatedAtByCompliancePortalID(ctx context.Context, conn pg.Querier, scope Scoper, portalID gid.GID) (*time.Time, error) {
	q, args := publishedControlsQuery(scope, portalID, PublishedControlFilter{})
	var updatedAt *time.Time
	if err := conn.QueryRow(ctx, q+"SELECT MAX(updated_at) FROM published", args).Scan(&updatedAt); err != nil {
		return nil, fmt.Errorf("cannot load published control timestamp: %w", err)
	}
	return updatedAt, nil
}
