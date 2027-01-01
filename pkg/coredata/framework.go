// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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
	"go.gearno.de/x/ref"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/policy"
	"go.probo.inc/probo/pkg/page"
)

var (
	_ Searchable = (*Framework)(nil)
)

type (
	Framework struct {
		ID              gid.GID   `db:"id"`
		OrganizationID  gid.GID   `db:"organization_id"`
		ReferenceID     string    `db:"reference_id"`
		Name            string    `db:"name"`
		Description     *string   `db:"description"`
		LightLogoFileID *gid.GID  `db:"light_logo_file_id"`
		DarkLogoFileID  *gid.GID  `db:"dark_logo_file_id"`
		CreatedAt       time.Time `db:"created_at"`
		UpdatedAt       time.Time `db:"updated_at"`
	}

	Frameworks []*Framework
)

func (f *Framework) CursorKey(orderBy FrameworkOrderField) page.CursorKey {
	switch orderBy {
	case FrameworkOrderFieldCreatedAt:
		return page.NewCursorKey(f.ID, f.CreatedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (f Framework) SearchText() []string {
	return []string{f.Name, f.ReferenceID, ref.UnrefOrZero(f.Description)}
}

func (f *Framework) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	frameworkIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `
SELECT
    id,
    organization_id
FROM
    frameworks
WHERE
    id = ANY(@framework_ids::text[])
`

	args := pgx.StrictNamedArgs{
		"framework_ids": frameworkIDs,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query framework authorization attributes batch: %w", err)
	}
	defer rows.Close()

	attrsByID := make(policy.AttributesByID)

	for rows.Next() {
		var (
			frameworkID    gid.GID
			organizationID gid.GID
		)
		if err := rows.Scan(&frameworkID, &organizationID); err != nil {
			return nil, fmt.Errorf("cannot scan framework authorization attributes batch: %w", err)
		}

		attrsByID[frameworkID] = policy.Attributes{
			"organization_id": organizationID.String(),
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate framework authorization attributes batch: %w", err)
	}

	return attrsByID, nil
}

func (f *Frameworks) CountByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) (int, error) {
	q := `
SELECT
    COUNT(id)
FROM
    frameworks
WHERE
    %s
    AND organization_id = @organization_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot scan count: %w", err)
	}

	return count, nil
}

func (f *Frameworks) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[FrameworkOrderField],
) error {
	q := `
SELECT
    id,
    organization_id,
    reference_id,
    name,
    description,
    light_logo_file_id,
    dark_logo_file_id,
    created_at,
    updated_at
FROM
    frameworks
WHERE
    %s
    AND organization_id = @organization_id
    AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query frameworks: %w", err)
	}

	frameworks, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Framework])
	if err != nil {
		return fmt.Errorf("cannot collect frameworks: %w", err)
	}

	*f = frameworks

	return nil
}

func (f *Framework) LoadByReferenceID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	referenceID string,
) error {
	q := `
SELECT
    id,
    organization_id,
    reference_id,
    name,
    description,
    light_logo_file_id,
    dark_logo_file_id,
    created_at,
    updated_at
FROM
    frameworks
WHERE
    %s
    AND reference_id = @reference_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"reference_id": referenceID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query frameworks: %w", err)
	}

	framework, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Framework])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect framework: %w", err)
	}

	*f = framework

	return nil
}

func (f *Framework) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	frameworkID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    reference_id,
    name,
    description,
    light_logo_file_id,
    dark_logo_file_id,
    created_at,
    updated_at
FROM
    frameworks
WHERE
    %s
    AND id = @framework_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"framework_id": frameworkID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query frameworks: %w", err)
	}

	framework, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Framework])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect framework: %w", err)
	}

	*f = framework

	return nil
}

func (f *Frameworks) LoadByIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	frameworkIDs []gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    reference_id,
    name,
    description,
    light_logo_file_id,
    dark_logo_file_id,
    created_at,
    updated_at
FROM
    frameworks
WHERE
    %s
    AND id = ANY(@framework_ids)
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"framework_ids": frameworkIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query frameworks: %w", err)
	}

	frameworks, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Framework])
	if err != nil {
		return fmt.Errorf("cannot collect frameworks: %w", err)
	}

	*f = frameworks

	if len(frameworks) != len(gid.NewSet(frameworkIDs...)) {
		return ErrResourceNotFound
	}

	return nil
}

func (f Framework) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    frameworks (
        tenant_id,
        id,
        organization_id,
        reference_id,
        name,
        description,
        light_logo_file_id,
        dark_logo_file_id,
        created_at,
        updated_at
    )
VALUES (
    @tenant_id,
    @framework_id,
    @organization_id,
    @reference_id,
    @name,
    @description,
    @light_logo_file_id,
    @dark_logo_file_id,
    @created_at,
    @updated_at
);
`

	args := pgx.StrictNamedArgs{
		"tenant_id":          scope.GetTenantID(),
		"framework_id":       f.ID,
		"organization_id":    f.OrganizationID,
		"reference_id":       f.ReferenceID,
		"name":               f.Name,
		"description":        f.Description,
		"light_logo_file_id": f.LightLogoFileID,
		"dark_logo_file_id":  f.DarkLogoFileID,
		"created_at":         f.CreatedAt,
		"updated_at":         f.UpdatedAt,
	}

	_, err := execRecorded(ctx, conn, scope, "frameworks", q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "frameworks_org_ref_unique" {
				return ErrResourceAlreadyExists
			}
		}

		return err
	}

	return nil
}

func (f Framework) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	frameworkID gid.GID,
) error {
	q := `
DELETE
FROM
    frameworks
WHERE
    %s
    AND id = @framework_id;
`

	args := pgx.StrictNamedArgs{"framework_id": frameworkID}
	maps.Copy(args, scope.SQLArguments())
	q = fmt.Sprintf(q, scope.SQLFragment())

	_, err := execRecorded(ctx, conn, scope, "frameworks", q, args)

	return err
}

func (f *Framework) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE frameworks
SET
  name = @name,
  description = @description,
  updated_at = @updated_at
WHERE
  %s
  AND id = @framework_id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"framework_id": f.ID,
		"updated_at":   f.UpdatedAt,
		"name":         f.Name,
		"description":  f.Description,
	}

	maps.Copy(args, scope.SQLArguments())

	_, err := execRecorded(ctx, conn, scope, "frameworks", q, args)

	return err
}

func (f *Frameworks) LoadByAuditID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	auditID gid.GID,
	cursor *page.Cursor[FrameworkOrderField],
) error {
	q := `
WITH frameworks_by_audit AS (
	SELECT
		fw.id,
		fw.tenant_id,
		fw.organization_id,
		fw.reference_id,
		fw.name,
		fw.description,
		fw.light_logo_file_id,
		fw.dark_logo_file_id,
		fw.created_at,
		fw.updated_at
	FROM
		frameworks fw
	INNER JOIN
		audits_frameworks af ON fw.id = af.framework_id
	WHERE
		af.audit_id = @audit_id
)
SELECT
	id,
	organization_id,
	reference_id,
	name,
	description,
	light_logo_file_id,
	dark_logo_file_id,
	created_at,
	updated_at
FROM
	frameworks_by_audit
WHERE
	%s
	AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"audit_id": auditID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query frameworks: %w", err)
	}

	frameworks, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Framework])
	if err != nil {
		return fmt.Errorf("cannot collect frameworks: %w", err)
	}

	*f = frameworks

	return nil
}

func (f *Frameworks) CountByAuditID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	auditID gid.GID,
) (int, error) {
	q := `
WITH frameworks_by_audit AS (
	SELECT
		fw.id,
		fw.tenant_id
	FROM
		frameworks fw
	INNER JOIN
		audits_frameworks af ON fw.id = af.framework_id
	WHERE
		af.audit_id = @audit_id
)
SELECT
	COUNT(id)
FROM
	frameworks_by_audit
WHERE
	%s
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"audit_id": auditID}
	maps.Copy(args, scope.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot scan count: %w", err)
	}

	return count, nil
}
