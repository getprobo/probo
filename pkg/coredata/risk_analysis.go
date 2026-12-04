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
	"go.gearno.de/x/ref"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/policy"
	"go.probo.inc/probo/pkg/page"
)

var (
	_ Searchable = (*RiskAnalysis)(nil)
)

type (
	RiskAnalysis struct {
		ID               gid.GID     `db:"id"`
		OrganizationID   gid.GID     `db:"organization_id"`
		Name             string      `db:"name"`
		Description      *string     `db:"description"`
		PeriodStart      *time.Time  `db:"period_start"`
		PeriodEnd        *time.Time  `db:"period_end"`
		MatrixRows       int         `db:"matrix_rows"`
		MatrixCols       int         `db:"matrix_cols"`
		ScoreLevels      ScoreLevels `db:"score_levels"`
		ScenarioRequired bool        `db:"scenario_required"`
		DocumentID       *gid.GID    `db:"document_id"`
		CreatedAt        time.Time   `db:"created_at"`
		UpdatedAt        time.Time   `db:"updated_at"`
	}

	RiskAnalyses []*RiskAnalysis
)

func (ra *RiskAnalysis) CursorKey(orderBy RiskAnalysisOrderField) page.CursorKey {
	switch orderBy {
	case RiskAnalysisOrderFieldCreatedAt:
		return page.CursorKey{ID: ra.ID, Value: ra.CreatedAt}
	case RiskAnalysisOrderFieldName:
		return page.CursorKey{ID: ra.ID, Value: ra.Name}
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (ra RiskAnalysis) SearchText() []string {
	return []string{ra.Name, ref.UnrefOrZero(ra.Description)}
}

func (ra *RiskAnalysis) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM risk_analyses WHERE id = ANY(@resource_ids)`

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

func (ra *RiskAnalyses) CountByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) (int, error) {
	q := `
SELECT COUNT(id)
FROM risk_analyses
WHERE %s
	AND organization_id = @organization_id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.NamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())

	var count int
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count risk assessments: %w", err)
	}

	return count, nil
}

func (ra *RiskAnalyses) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[RiskAnalysisOrderField],
) error {
	q := `
SELECT
	id,
	organization_id,
	name,
	description,
	period_start,
	period_end,
	matrix_rows,
	matrix_cols,
	score_levels,
	scenario_required,
	document_id,
	created_at,
	updated_at
FROM risk_analyses
WHERE %s
	AND organization_id = @organization_id
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.NamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query risk assessments: %w", err)
	}

	results, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[RiskAnalysis])
	if err != nil {
		return fmt.Errorf("cannot collect risk assessments: %w", err)
	}

	*ra = results

	return nil
}

func (ra *RiskAnalysis) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	id gid.GID,
) error {
	q := `
SELECT
	id,
	organization_id,
	name,
	description,
	period_start,
	period_end,
	matrix_rows,
	matrix_cols,
	score_levels,
	scenario_required,
	document_id,
	created_at,
	updated_at
FROM risk_analyses
WHERE %s
	AND id = @id
LIMIT 1;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": id}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query risk assessment: %w", err)
	}

	result, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[RiskAnalysis])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect risk assessment: %w", err)
	}

	*ra = result

	return nil
}

func (ra *RiskAnalyses) LoadByIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	riskAnalysisIDs []gid.GID,
) error {
	q := `
SELECT
	id,
	organization_id,
	name,
	description,
	period_start,
	period_end,
	matrix_rows,
	matrix_cols,
	score_levels,
	scenario_required,
	document_id,
	created_at,
	updated_at
FROM risk_analyses
WHERE %s
	AND id = ANY(@risk_analysis_ids)
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"risk_analysis_ids": riskAnalysisIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query risk analyses: %w", err)
	}

	analyses, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[RiskAnalysis])
	if err != nil {
		return fmt.Errorf("cannot collect risk analyses: %w", err)
	}

	*ra = analyses

	if len(analyses) != len(gid.NewSet(riskAnalysisIDs...)) {
		return ErrResourceNotFound
	}

	return nil
}

func (ra *RiskAnalysis) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO risk_analyses (
	id,
	tenant_id,
	organization_id,
	name,
	description,
	period_start,
	period_end,
	matrix_rows,
	matrix_cols,
	score_levels,
	scenario_required,
	document_id,
	created_at,
	updated_at
)
VALUES (
	@id,
	@tenant_id,
	@organization_id,
	@name,
	@description,
	@period_start,
	@period_end,
	@matrix_rows,
	@matrix_cols,
	@score_levels,
	@scenario_required,
	@document_id,
	@created_at,
	@updated_at
)
`

	args := pgx.StrictNamedArgs{
		"id":                ra.ID,
		"tenant_id":         scope.GetTenantID(),
		"organization_id":   ra.OrganizationID,
		"name":              ra.Name,
		"description":       ra.Description,
		"period_start":      ra.PeriodStart,
		"period_end":        ra.PeriodEnd,
		"matrix_rows":       ra.MatrixRows,
		"matrix_cols":       ra.MatrixCols,
		"score_levels":      ra.ScoreLevels,
		"scenario_required": ra.ScenarioRequired,
		"document_id":       ra.DocumentID,
		"created_at":        ra.CreatedAt,
		"updated_at":        ra.UpdatedAt,
	}

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			if pgErr.ConstraintName == "risk_analyses_document_id_key" {
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot insert risk assessment: %w", err)
	}

	return nil
}

func (ra *RiskAnalysis) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE risk_analyses
SET
	name = @name,
	description = @description,
	period_start = @period_start,
	period_end = @period_end,
	matrix_rows = @matrix_rows,
	matrix_cols = @matrix_cols,
	score_levels = @score_levels,
	scenario_required = @scenario_required,
	document_id = @document_id,
	updated_at = @updated_at
WHERE %s
	AND id = @id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":                ra.ID,
		"name":              ra.Name,
		"description":       ra.Description,
		"period_start":      ra.PeriodStart,
		"period_end":        ra.PeriodEnd,
		"matrix_rows":       ra.MatrixRows,
		"matrix_cols":       ra.MatrixCols,
		"score_levels":      ra.ScoreLevels,
		"scenario_required": ra.ScenarioRequired,
		"document_id":       ra.DocumentID,
		"updated_at":        ra.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			if pgErr.ConstraintName == "risk_analyses_document_id_key" {
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot update risk assessment: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (ra *RiskAnalysis) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	id gid.GID,
) error {
	q := `
DELETE FROM risk_analyses
WHERE
	%s
	AND id = @id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": id}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)

	return err
}

func (ra RiskAnalysis) ClearDocumentIDByDocumentIDs(
	ctx context.Context,
	conn pg.Tx,
	documentIDs []gid.GID,
) error {
	ids := make([]string, len(documentIDs))
	for i, id := range documentIDs {
		ids[i] = id.String()
	}

	_, err := conn.Exec(
		ctx,
		`
UPDATE
	risk_analyses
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
		return fmt.Errorf("cannot clear risk analysis document references: %w", err)
	}

	return nil
}
