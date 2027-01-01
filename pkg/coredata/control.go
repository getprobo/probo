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
	_ Searchable = (*Control)(nil)
)

type (
	Control struct {
		ID                          gid.GID              `db:"id"`
		OrganizationID              gid.GID              `db:"organization_id"`
		SectionTitle                string               `db:"section_title"`
		FrameworkID                 gid.GID              `db:"framework_id"`
		Name                        string               `db:"name"`
		Description                 *string              `db:"description"`
		BestPractice                bool                 `db:"best_practice"`
		NotImplementedJustification *string              `db:"not_implemented_justification"`
		MaturityLevel               ControlMaturityLevel `db:"maturity_level"`
		CreatedAt                   time.Time            `db:"created_at"`
		UpdatedAt                   time.Time            `db:"updated_at"`
	}

	Controls []*Control
)

func (c Control) CursorKey(orderBy ControlOrderField) page.CursorKey {
	switch orderBy {
	case ControlOrderFieldCreatedAt:
		return page.CursorKey{ID: c.ID, Value: c.CreatedAt}
	case ControlOrderFieldSectionTitle:
		return page.CursorKey{ID: c.ID, Value: c.SectionTitle}
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (c Control) SearchText() []string {
	return []string{c.SectionTitle, c.Name, ref.UnrefOrZero(c.Description)}
}

// AuthorizationAttributes returns the authorization attributes for policy evaluation.
func (c *Control) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM controls WHERE id = ANY(@resource_ids::text[])`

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

func (c *Controls) CountByDocumentID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
	filter *ControlFilter,
) (int, error) {
	q := `
WITH ctrl AS (
	SELECT
		c.id,
		c.tenant_id,
		c.search_vector
	FROM
		controls c
	INNER JOIN
		controls_documents cp ON c.id = cp.control_id
	WHERE
		cp.document_id = @document_id
)
SELECT
	COUNT(id)
FROM
	ctrl
WHERE %s
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.NamedArgs{"document_id": documentID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot scan count: %w", err)
	}

	return count, nil
}

func (c *Controls) LoadByDocumentID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
	cursor *page.Cursor[ControlOrderField],
	filter *ControlFilter,
) error {
	q := `
WITH ctrl AS (
	SELECT
		c.id,
		c.section_title,
		c.framework_id,
		c.organization_id,
		c.tenant_id,
		c.name,
		c.description,
		c.best_practice,
		c.not_implemented_justification,
		c.maturity_level,
		c.created_at,
		c.updated_at,
		c.search_vector
	FROM
		controls c
	INNER JOIN
		controls_documents cp ON c.id = cp.control_id
	WHERE
		cp.document_id = @document_id
)
SELECT
	id,
	section_title,
	framework_id,
	organization_id,
	name,
	description,
	best_practice,
	not_implemented_justification,
	maturity_level,
	created_at,
	updated_at
FROM
	ctrl
WHERE %s
	AND %s
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.NamedArgs{"document_id": documentID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query controls: %w", err)
	}

	controls, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Control])
	if err != nil {
		return fmt.Errorf("cannot collect controls: %w", err)
	}

	*c = controls

	return nil
}

func (c *Controls) CountByInternalControlID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	internalControlID gid.GID,
	filter *ControlFilter,
) (int, error) {
	q := `
WITH ctrl AS (
	SELECT
		c.id,
		c.tenant_id,
		c.search_vector
	FROM
		controls c
	INNER JOIN
		controls_internal_controls cm ON c.id = cm.control_id
	WHERE
		cm.internal_control_id = @internal_control_id
)
SELECT
	COUNT(id)
FROM
	ctrl
WHERE %s
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.NamedArgs{"internal_control_id": internalControlID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot scan count: %w", err)
	}

	return count, nil
}

func (c *Controls) LoadByInternalControlID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	internalControlID gid.GID,
	cursor *page.Cursor[ControlOrderField],
	filter *ControlFilter,
) error {
	q := `
WITH ctrl AS (
	SELECT
		c.id,
		c.section_title,
		c.framework_id,
		c.organization_id,
		c.tenant_id,
		c.name,
		c.description,
		c.best_practice,
		c.not_implemented_justification,
		c.maturity_level,
		c.created_at,
		c.updated_at,
		c.search_vector
	FROM
		controls c
	INNER JOIN
		controls_internal_controls cm ON c.id = cm.control_id
	WHERE
		cm.internal_control_id = @internal_control_id
)
SELECT
	id,
	section_title,
	framework_id,
	organization_id,
	name,
	description,
	best_practice,
	not_implemented_justification,
	maturity_level,
	created_at,
	updated_at
FROM
	ctrl
WHERE %s
	AND %s
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.NamedArgs{"internal_control_id": internalControlID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query controls: %w", err)
	}

	controls, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Control])
	if err != nil {
		return fmt.Errorf("cannot collect controls: %w", err)
	}

	*c = controls

	return nil
}

func (c *Controls) CountByRiskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	riskID gid.GID,
	filter *ControlFilter,
) (int, error) {
	q := `
WITH ctrl AS (
	SELECT DISTINCT
		c.id,
		c.tenant_id,
		c.search_vector
	FROM
		controls c
	LEFT JOIN
		controls_documents cp ON c.id = cp.control_id
	LEFT JOIN
		risks_documents rp ON cp.document_id = rp.document_id
	LEFT JOIN
		controls_internal_controls cm ON c.id = cm.control_id
	LEFT JOIN
		risks_internal_controls rm ON (rm.internal_control_id = cm.internal_control_id)
	WHERE
		rp.risk_id = @risk_id OR rm.risk_id = @risk_id
)
SELECT
	COUNT(id)
FROM
	ctrl
WHERE %s
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.NamedArgs{"risk_id": riskID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot scan count: %w", err)
	}

	return count, nil
}

func (c *Controls) LoadByRiskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	riskID gid.GID,
	cursor *page.Cursor[ControlOrderField],
	filter *ControlFilter,
) error {
	q := `
WITH ctrl AS (
	SELECT DISTINCT
		c.id,
		c.section_title,
		c.framework_id,
		c.organization_id,
		c.tenant_id,
		c.name,
		c.description,
		c.best_practice,
		c.not_implemented_justification,
		c.maturity_level,
		c.created_at,
		c.updated_at,
		c.search_vector
	FROM
		controls c
	LEFT JOIN
		controls_documents cp ON c.id = cp.control_id
	LEFT JOIN
		risks_documents rp ON cp.document_id = rp.document_id
	LEFT JOIN
		controls_internal_controls cm ON c.id = cm.control_id
	LEFT JOIN
		risks_internal_controls rm ON (rm.internal_control_id = cm.internal_control_id)
	WHERE
		rp.risk_id = @risk_id OR rm.risk_id = @risk_id
)
SELECT
	id,
	section_title,
	framework_id,
	organization_id,
	name,
	description,
	best_practice,
	not_implemented_justification,
	maturity_level,
	created_at,
	updated_at
FROM
	ctrl
WHERE %s
	AND %s
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.NamedArgs{"risk_id": riskID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query controls: %w", err)
	}

	controls, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Control])
	if err != nil {
		return fmt.Errorf("cannot collect controls: %w", err)
	}

	*c = controls

	return nil
}

func (c *Controls) CountByFrameworkID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	frameworkID gid.GID,
	filter *ControlFilter,
) (int, error) {
	q := `
SELECT
	COUNT(id)
FROM
	controls
WHERE %s
	AND framework_id = @framework_id
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.NamedArgs{"framework_id": frameworkID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot scan count: %w", err)
	}

	return count, nil
}

func (c *Controls) LoadByFrameworkID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	frameworkID gid.GID,
	cursor *page.Cursor[ControlOrderField],
	filter *ControlFilter,
) error {
	q := `
SELECT
    id,
    section_title,
    framework_id,
    organization_id,
    name,
    description,
	best_practice,
	not_implemented_justification,
	maturity_level,
    created_at,
    updated_at
FROM
    controls
WHERE
    %s
    AND framework_id = @framework_id
	AND %s
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.NamedArgs{"framework_id": frameworkID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query controls: %w", err)
	}

	controls, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Control])
	if err != nil {
		return fmt.Errorf("cannot collect controls: %w", err)
	}

	*c = controls

	return nil
}

func (c *Controls) CountByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	filter *ControlFilter,
) (int, error) {
	q := `
WITH ctrl AS (
	SELECT
		c.id,
		c.tenant_id,
		c.search_vector
	FROM
		controls c
	INNER JOIN
		frameworks f ON c.framework_id = f.id
	WHERE
		f.organization_id = @organization_id
)
SELECT
	COUNT(id)
FROM
	ctrl
WHERE %s
    AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot scan count: %w", err)
	}

	return count, nil
}

func (c *Controls) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[ControlOrderField],
	filter *ControlFilter,
) error {
	q := `
WITH ctrl AS (
	SELECT
		c.id,
		c.section_title,
		c.framework_id,
		c.organization_id,
		c.tenant_id,
		c.name,
		c.description,
		c.best_practice,
		c.not_implemented_justification,
		c.maturity_level,
		c.created_at,
		c.updated_at,
		c.search_vector
	FROM
		controls c
	INNER JOIN
		frameworks f ON c.framework_id = f.id
	WHERE
		f.organization_id = @organization_id
)
SELECT
	id,
	section_title,
	framework_id,
	organization_id,
	name,
	description,
	best_practice,
	not_implemented_justification,
	maturity_level,
	created_at,
	updated_at
FROM
	ctrl
WHERE %s
    AND %s
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.NamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query controls: %w", err)
	}

	controls, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Control])
	if err != nil {
		return fmt.Errorf("cannot collect controls: %w", err)
	}

	*c = controls

	return nil
}

func (c *Control) LoadByFrameworkIDAndSectionTitle(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	frameworkID gid.GID,
	sectionTitle string,
) error {
	q := `
SELECT
    id,
    section_title,
    framework_id,
    organization_id,
    name,
    description,
    best_practice,
    not_implemented_justification,
    maturity_level,
    created_at,
    updated_at
FROM
    controls
WHERE
    %s
    AND framework_id = @framework_id
    AND section_title = @section_title
LIMIT 1;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"framework_id": frameworkID, "section_title": sectionTitle}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query controls: %w", err)
	}

	control, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Control])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect control: %w", err)
	}

	*c = control

	return nil
}

func (c *Control) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	controlID gid.GID,
) error {
	q := `
SELECT
    id,
    section_title,
    framework_id,
    organization_id,
    name,
    description,
    best_practice,
    not_implemented_justification,
    maturity_level,
    created_at,
    updated_at
FROM
    controls
WHERE
    %s
    AND id = @control_id
LIMIT 1;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"control_id": controlID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query controls: %w", err)
	}

	control, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Control])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect control: %w", err)
	}

	*c = control

	return nil
}

func (c *Controls) LoadByIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	controlIDs []gid.GID,
) error {
	q := `
SELECT
    id,
    section_title,
    framework_id,
    organization_id,
    name,
    description,
    best_practice,
    not_implemented_justification,
    maturity_level,
    created_at,
    updated_at
FROM
    controls
WHERE
    %s
    AND id = ANY(@control_ids)
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"control_ids": controlIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query controls: %w", err)
	}

	controls, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Control])
	if err != nil {
		return fmt.Errorf("cannot collect controls: %w", err)
	}

	*c = controls

	if len(controls) != len(gid.NewSet(controlIDs...)) {
		return ErrResourceNotFound
	}

	return nil
}

func (c Control) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    controls (
        tenant_id,
        id,
        organization_id,
        framework_id,
        section_title,
        name,
        description,
        best_practice,
        not_implemented_justification,
        maturity_level,
        created_at,
        updated_at
    )
VALUES (
    @tenant_id,
    @control_id,
    @organization_id,
    @framework_id,
    @section_title,
    @name,
    @description,
	@best_practice,
	@not_implemented_justification,
	@maturity_level,
    @created_at,
    @updated_at
);
`

	args := pgx.StrictNamedArgs{
		"tenant_id":                     scope.GetTenantID(),
		"control_id":                    c.ID,
		"organization_id":               c.OrganizationID,
		"framework_id":                  c.FrameworkID,
		"section_title":                 c.SectionTitle,
		"name":                          c.Name,
		"description":                   c.Description,
		"best_practice":                 c.BestPractice,
		"not_implemented_justification": c.NotImplementedJustification,
		"maturity_level":                c.MaturityLevel,
		"created_at":                    c.CreatedAt,
		"updated_at":                    c.UpdatedAt,
	}

	_, err := execRecorded(ctx, conn, scope, "controls", q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "controls_framework_ref_unique" {
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot insert control: %w", err)
	}

	return nil
}

func (c Control) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
DELETE
FROM
    controls
WHERE
    %s
    AND id = @control_id;
`

	args := pgx.StrictNamedArgs{"control_id": c.ID}
	maps.Copy(args, scope.SQLArguments())
	q = fmt.Sprintf(q, scope.SQLFragment())

	_, err := execRecorded(ctx, conn, scope, "controls", q, args)

	return err
}

func (c *Control) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE controls SET
    name = @name,
    description = @description,
    section_title = @section_title,
	best_practice = @best_practice,
	not_implemented_justification = @not_implemented_justification,
	maturity_level = @maturity_level,
    updated_at = @updated_at
WHERE %s
    AND id = @control_id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"control_id":                    c.ID,
		"name":                          c.Name,
		"description":                   c.Description,
		"section_title":                 c.SectionTitle,
		"best_practice":                 c.BestPractice,
		"not_implemented_justification": c.NotImplementedJustification,
		"maturity_level":                c.MaturityLevel,
		"updated_at":                    c.UpdatedAt,
	}

	maps.Copy(args, scope.SQLArguments())

	_, err := execRecorded(ctx, conn, scope, "controls", q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "controls_framework_ref_unique" {
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot update control: %w", err)
	}

	return nil
}

func (c *Controls) LoadByAuditID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	auditID gid.GID,
	cursor *page.Cursor[ControlOrderField],
	filter *ControlFilter,
) error {
	q := `
WITH ctrl AS (
	SELECT
		c.id,
		c.section_title,
		c.framework_id,
		c.organization_id,
		c.tenant_id,
		c.name,
		c.description,
		c.best_practice,
		c.not_implemented_justification,
		c.maturity_level,
		c.created_at,
		c.updated_at,
		c.search_vector
	FROM
		controls c
	INNER JOIN
		controls_audits ca ON c.id = ca.control_id
	WHERE
		ca.audit_id = @audit_id
)
SELECT
	id,
	section_title,
	framework_id,
	organization_id,
	name,
	description,
	best_practice,
	not_implemented_justification,
	maturity_level,
	created_at,
	updated_at
FROM
	ctrl
WHERE %s
	AND %s
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.NamedArgs{"audit_id": auditID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query controls: %w", err)
	}

	controls, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Control])
	if err != nil {
		return fmt.Errorf("cannot collect controls: %w", err)
	}

	*c = controls

	return nil
}

func (c *Controls) CountByStatementOfApplicabilityID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	statementOfApplicabilityID gid.GID,
	filter *ControlFilter,
) (int, error) {
	q := `
WITH ctrl AS (
	SELECT
		c.id,
		c.tenant_id,
		c.search_vector
	FROM
		controls c
	INNER JOIN
		applicability_statements soac ON c.id = soac.control_id
	WHERE
		soac.statement_of_applicability_id = @statement_of_applicability_id
)
SELECT
	COUNT(id)
FROM
	ctrl
WHERE %s
    AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.NamedArgs{"statement_of_applicability_id": statementOfApplicabilityID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot scan count: %w", err)
	}

	return count, nil
}

func (c *Controls) LoadIDsByFrameworkID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	frameworkID gid.GID,
) ([]gid.GID, error) {
	q := `
SELECT
	id
FROM
	controls
WHERE
	%s
	AND framework_id = @framework_id
ORDER BY
	id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"framework_id": frameworkID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query control ids: %w", err)
	}

	ids, err := pgx.CollectRows(rows, pgx.RowTo[gid.GID])
	if err != nil {
		return nil, fmt.Errorf("cannot collect control ids: %w", err)
	}

	return ids, nil
}
