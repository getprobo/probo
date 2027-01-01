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
	"go.probo.inc/probo/pkg/iam/policy"
	"go.probo.inc/probo/pkg/page"
)

var (
	_ Searchable = (*StatementOfApplicability)(nil)
)

type (
	StatementOfApplicability struct {
		ID             gid.GID   `db:"id"`
		OrganizationID gid.GID   `db:"organization_id"`
		Name           string    `db:"name"`
		DocumentID     *gid.GID  `db:"document_id"`
		CreatedAt      time.Time `db:"created_at"`
		UpdatedAt      time.Time `db:"updated_at"`
	}

	StatementsOfApplicability []*StatementOfApplicability
)

func (s StatementOfApplicability) CursorKey(orderBy StatementOfApplicabilityOrderField) page.CursorKey {
	switch orderBy {
	case StatementOfApplicabilityOrderFieldCreatedAt:
		return page.NewCursorKey(s.ID, s.CreatedAt)
	case StatementOfApplicabilityOrderFieldName:
		return page.NewCursorKey(s.ID, s.Name)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (s StatementOfApplicability) SearchText() []string {
	return []string{s.Name}
}

func (s *StatementOfApplicability) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM statements_of_applicability WHERE id = ANY(@resource_ids::text[])`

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

func (s *StatementOfApplicability) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	statementOfApplicabilityID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    name,
    document_id,
    created_at,
    updated_at
FROM
    statements_of_applicability
WHERE
    %s
    AND id = @statement_of_applicability_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"statement_of_applicability_id": statementOfApplicabilityID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query statements_of_applicability: %w", err)
	}

	statementOfApplicability, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[StatementOfApplicability])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect statement_of_applicability: %w", err)
	}

	*s = statementOfApplicability

	return nil
}

func (s *StatementsOfApplicability) LoadByIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	statementOfApplicabilityIDs []gid.GID,
) error {
	if len(statementOfApplicabilityIDs) == 0 {
		*s = nil
		return nil
	}

	q := `
SELECT
	id,
	organization_id,
	name,
	document_id,
	created_at,
	updated_at
FROM
	statements_of_applicability
WHERE
	%s
	AND id = ANY(@statement_of_applicability_ids)
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"statement_of_applicability_ids": statementOfApplicabilityIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query statements of applicability: %w", err)
	}

	items, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[StatementOfApplicability])
	if err != nil {
		return fmt.Errorf("cannot collect statements of applicability: %w", err)
	}

	*s = items

	if len(items) != len(gid.NewSet(statementOfApplicabilityIDs...)) {
		return ErrResourceNotFound
	}

	return nil
}

func (s *StatementsOfApplicability) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[StatementOfApplicabilityOrderField],
) error {
	q := `
SELECT
    id,
    organization_id,
    name,
    document_id,
    created_at,
    updated_at
FROM
    statements_of_applicability
WHERE
    %s
    AND organization_id = @organization_id
    AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.NamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query statements_of_applicability: %w", err)
	}

	statementsOfApplicability, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[StatementOfApplicability])
	if err != nil {
		return fmt.Errorf("cannot collect statements_of_applicability: %w", err)
	}

	*s = statementsOfApplicability

	return nil
}

func (s *StatementsOfApplicability) CountByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) (int, error) {
	q := `
SELECT
    COUNT(*)
FROM
    statements_of_applicability
WHERE
    %s
    AND organization_id = @organization_id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
	}
	maps.Copy(args, scope.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count statements_of_applicability: %w", err)
	}

	return count, nil
}

func (s *StatementOfApplicability) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    statements_of_applicability (
        tenant_id,
        id,
        organization_id,
        name,
        document_id,
        created_at,
        updated_at
    )
VALUES (
    @tenant_id,
    @statement_of_applicability_id,
    @organization_id,
    @name,
    @document_id,
    @created_at,
    @updated_at
);
`

	args := pgx.StrictNamedArgs{
		"tenant_id":                     scope.GetTenantID(),
		"statement_of_applicability_id": s.ID,
		"organization_id":               s.OrganizationID,
		"name":                          s.Name,
		"document_id":                   s.DocumentID,
		"created_at":                    s.CreatedAt,
		"updated_at":                    s.UpdatedAt,
	}

	_, err := execRecorded(ctx, conn, scope, "statements_of_applicability", q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "statements_of_applicability_document_id_key",
				"states_of_applicability_name_organization_id_uniq":
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot insert statement_of_applicability: %w", err)
	}

	return nil
}

func (s *StatementOfApplicability) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE statements_of_applicability
SET
    name = @name,
    document_id = @document_id,
    updated_at = @updated_at
WHERE
    %s
    AND id = @statement_of_applicability_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"statement_of_applicability_id": s.ID,
		"name":                          s.Name,
		"document_id":                   s.DocumentID,
		"updated_at":                    s.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := execRecorded(ctx, conn, scope, "statements_of_applicability", q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "statements_of_applicability_document_id_key",
				"states_of_applicability_name_organization_id_uniq":
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot update statement_of_applicability: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (s *StatementOfApplicability) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
DELETE FROM statements_of_applicability
WHERE
    %s
    AND id = @statement_of_applicability_id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"statement_of_applicability_id": s.ID,
	}
	maps.Copy(args, scope.SQLArguments())

	_, err := execRecorded(ctx, conn, scope, "statements_of_applicability", q, args)
	if err != nil {
		return fmt.Errorf("cannot delete statement_of_applicability: %w", err)
	}

	return nil
}

func (s StatementOfApplicability) ClearDocumentIDByDocumentIDs(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	documentIDs []gid.GID,
) error {
	ids := make([]string, len(documentIDs))
	for i, id := range documentIDs {
		ids[i] = id.String()
	}

	_, err := execRecorded(
		ctx,
		conn,
		scope,
		"statements_of_applicability",
		`
UPDATE
	statements_of_applicability
SET
	document_id = NULL,
	updated_at = @now
WHERE
	document_id = ANY(@ids)
`,
		pgx.NamedArgs{
			"ids": ids,
			"now": time.Now(),
		},
	)
	if err != nil {
		return fmt.Errorf("cannot clear statement of applicability document references: %w", err)
	}

	return nil
}

func (c *StatementsOfApplicability) DeleteByOrganizationID(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	organizationID gid.GID,
) error {
	q := `
DELETE FROM statements_of_applicability
WHERE
	%s
	AND organization_id = @organization_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot delete statements of applicability: %w", err)
	}

	return nil
}
