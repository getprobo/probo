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
	"go.probo.inc/probo/pkg/page"
)

type (
	TagAssignment struct {
		ID             gid.GID   `db:"id"`
		OrganizationID gid.GID   `db:"organization_id"`
		ResourceID     gid.GID   `db:"resource_id"`
		TagID          gid.GID   `db:"tag_id"`
		CreatedAt      time.Time `db:"created_at"`
	}

	TagAssignments []*TagAssignment

	TagAssignmentRemoval struct {
		ResourceID gid.GID `db:"resource_id"`
		Name       string  `db:"name"`
	}
)

func (a TagAssignment) CursorKey(orderBy TagAssignmentOrderField) page.CursorKey {
	switch orderBy {
	case TagAssignmentOrderFieldCreatedAt:
		return page.NewCursorKey(a.ID, a.CreatedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (a *TagAssignment) LoadByResourceIDAndTagID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	resourceID gid.GID,
	tagID gid.GID,
) error {
	q := `
SELECT
	id,
	organization_id,
	resource_id,
	tag_id,
	created_at
FROM
	tag_assignments
WHERE
	%s
	AND resource_id = @resource_id
	AND tag_id = @tag_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"resource_id": resourceID,
		"tag_id":      tagID,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query tag assignment: %w", err)
	}

	assignment, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[TagAssignment])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect tag assignment: %w", err)
	}

	*a = assignment

	return nil
}

func (a *TagAssignment) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO tag_assignments (
	id,
	tenant_id,
	organization_id,
	resource_id,
	tag_id,
	created_at
)
VALUES (
	@id,
	@tenant_id,
	@organization_id,
	@resource_id,
	@tag_id,
	@created_at
)
`

	args := pgx.StrictNamedArgs{
		"id":              a.ID,
		"tenant_id":       scope.GetTenantID(),
		"organization_id": a.OrganizationID,
		"resource_id":     a.ResourceID,
		"tag_id":          a.TagID,
		"created_at":      a.CreatedAt,
	}

	_, err := execRecorded(ctx, conn, scope, "tag_assignments", q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "tag_assignments_resource_id_tag_id_key" {
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot insert tag assignment: %w", err)
	}

	return nil
}

// DeleteByResourceIDAndTagID removes the assignment. It returns
// ErrResourceNotFound when the tag was not attached.
func (a *TagAssignment) DeleteByResourceIDAndTagID(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	resourceID gid.GID,
	tagID gid.GID,
) error {
	q := `
DELETE FROM tag_assignments
WHERE
	%s
	AND resource_id = @resource_id
	AND tag_id = @tag_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"resource_id": resourceID,
		"tag_id":      tagID,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := execRecorded(ctx, conn, scope, "tag_assignments", q, args)
	if err != nil {
		return fmt.Errorf("cannot delete tag assignment: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

// InsertNew links each assignment. A pair that already exists is left as it
// is and is absent from the returned rows.
func (as TagAssignments) InsertNew(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) (TagAssignments, error) {
	if len(as) == 0 {
		return nil, nil
	}

	ids := make([]string, len(as))
	organizationIDs := make([]string, len(as))
	resourceIDs := make([]string, len(as))
	tagIDs := make([]string, len(as))
	createdAts := make([]time.Time, len(as))

	for i, assignment := range as {
		ids[i] = assignment.ID.String()
		organizationIDs[i] = assignment.OrganizationID.String()
		resourceIDs[i] = assignment.ResourceID.String()
		tagIDs[i] = assignment.TagID.String()
		createdAts[i] = assignment.CreatedAt
	}

	q := `
INSERT INTO tag_assignments (
	id,
	tenant_id,
	organization_id,
	resource_id,
	tag_id,
	created_at
)
SELECT
	id,
	@tenant_id,
	organization_id,
	resource_id,
	tag_id,
	created_at
FROM unnest(
	@ids::text[],
	@organization_ids::text[],
	@resource_ids::text[],
	@tag_ids::text[],
	@created_ats::timestamptz[]
) AS incoming(id, organization_id, resource_id, tag_id, created_at)
ON CONFLICT (resource_id, tag_id) DO NOTHING
RETURNING
	id,
	organization_id,
	resource_id,
	tag_id,
	created_at
`

	args := pgx.StrictNamedArgs{
		"tenant_id":        scope.GetTenantID(),
		"ids":              ids,
		"organization_ids": organizationIDs,
		"resource_ids":     resourceIDs,
		"tag_ids":          tagIDs,
		"created_ats":      createdAts,
	}

	rows, err := queryRecorded(ctx, conn, scope, "tag_assignments", q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot insert tag assignments: %w", err)
	}

	inserted, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[TagAssignment])
	if err != nil {
		return nil, fmt.Errorf("cannot collect inserted tag assignments: %w", err)
	}

	return inserted, nil
}

// DeleteTagAssignmentsByPrefixExcept removes assignments on these resources
// whose tag names start with namePrefix, except the desired pairs.
// desiredResourceIDs and desiredNames are parallel and may be empty, which
// removes every assignment with that prefix on the resources. Names that do
// not start with the prefix stay. The returned rows are the assignments that
// were removed.
func DeleteTagAssignmentsByPrefixExcept(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	organizationID gid.GID,
	resourceIDs []gid.GID,
	namePrefix string,
	desiredResourceIDs []string,
	desiredNames []string,
) ([]TagAssignmentRemoval, error) {
	if len(resourceIDs) == 0 {
		return nil, nil
	}

	if namePrefix == "" {
		return nil, fmt.Errorf("tag name prefix is required")
	}

	if desiredResourceIDs == nil {
		desiredResourceIDs = []string{}
	}

	if desiredNames == nil {
		desiredNames = []string{}
	}

	q := `
DELETE FROM tag_assignments
WHERE
	%s
	AND resource_id = ANY(@resource_ids::text[])
	AND tag_id IN (
		SELECT tags.id
		FROM tags
		WHERE tags.organization_id = @organization_id
		AND tags.name LIKE @name_prefix ESCAPE '\'
		AND NOT EXISTS (
			SELECT 1
			FROM unnest(
				@desired_resource_ids::text[],
				@desired_names::text[]
			) AS desired(resource_id, name)
			WHERE desired.resource_id = tag_assignments.resource_id
			AND desired.name = tags.name
		)
	)
RETURNING
	resource_id,
	(
		SELECT tags.name
		FROM tags
		WHERE tags.id = tag_assignments.tag_id
	) AS name
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id":      organizationID,
		"resource_ids":         resourceIDs,
		"name_prefix":          escapeLikePattern(namePrefix) + "%",
		"desired_resource_ids": desiredResourceIDs,
		"desired_names":        desiredNames,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := queryRecorded(ctx, conn, scope, "tag_assignments", q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot delete prefixed tag assignments: %w", err)
	}

	removed, err := pgx.CollectRows(rows, pgx.RowToStructByName[TagAssignmentRemoval])
	if err != nil {
		return nil, fmt.Errorf("cannot collect removed prefixed tags: %w", err)
	}

	return removed, nil
}

func (as *TagAssignments) LoadByTagID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	tagID gid.GID,
	cursor *page.Cursor[TagAssignmentOrderField],
) error {
	q := `
SELECT
	id,
	organization_id,
	resource_id,
	tag_id,
	created_at
FROM
	tag_assignments
WHERE
	%s
	AND tag_id = @tag_id
	AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"tag_id": tagID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query tag assignments: %w", err)
	}

	assignments, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[TagAssignment])
	if err != nil {
		return fmt.Errorf("cannot collect tag assignments: %w", err)
	}

	*as = assignments

	return nil
}

func (as *TagAssignments) CountByTagID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	tagID gid.GID,
) (int, error) {
	q := `
SELECT
	COUNT(*)
FROM
	tag_assignments
WHERE
	%s
	AND tag_id = @tag_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"tag_id": tagID}
	maps.Copy(args, scope.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count tag assignments: %w", err)
	}

	return count, nil
}

func (as *TagAssignments) LoadByResourceIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	resourceIDs []gid.GID,
) error {
	if len(resourceIDs) == 0 {
		*as = nil

		return nil
	}

	q := `
SELECT
	id,
	organization_id,
	resource_id,
	tag_id,
	created_at
FROM
	tag_assignments
WHERE
	%s
	AND resource_id = ANY(@resource_ids::text[])
ORDER BY
	created_at ASC
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"resource_ids": resourceIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query tag assignments: %w", err)
	}

	assignments, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[TagAssignment])
	if err != nil {
		return fmt.Errorf("cannot collect tag assignments: %w", err)
	}

	*as = assignments

	return nil
}

func LoadResourceIDsByTagID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	tagID gid.GID,
) ([]gid.GID, error) {
	q := `
SELECT
	resource_id
FROM
	tag_assignments
WHERE
	%s
	AND tag_id = @tag_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"tag_id": tagID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query tag assignment resources: %w", err)
	}

	ids, err := pgx.CollectRows(rows, pgx.RowTo[gid.GID])
	if err != nil {
		return nil, fmt.Errorf("cannot collect tag assignment resources: %w", err)
	}

	return ids, nil
}
