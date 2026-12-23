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
)

type (
	CompliancePortalControl struct {
		PublicName         string    `db:"public_name"`
		PublicCategory     string    `db:"public_category"`
		ShowStatus         bool      `db:"show_status"`
		PublicDescription  *string   `db:"public_description"`
		ID                 gid.GID   `db:"id"`
		OrganizationID     gid.GID   `db:"organization_id"`
		CompliancePortalID gid.GID   `db:"compliance_portal_id"`
		ControlID          gid.GID   `db:"control_id"`
		CreatedAt          time.Time `db:"created_at"`
		UpdatedAt          time.Time `db:"updated_at"`
	}

	CompliancePortalControls []*CompliancePortalControl
)

func (cpic *CompliancePortalControl) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM cp_control_publications WHERE id = ANY(@resource_ids::text[])`

	args := pgx.StrictNamedArgs{"resource_ids": resourceIDs}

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

func (cpic *CompliancePortalControl) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO cp_control_publications (
	id,
	tenant_id,
	organization_id,
	compliance_portal_id,
	control_id,
	public_name,
	public_category,
	show_status,
	public_description,
	created_at,
	updated_at
) VALUES (
	@id,
	@tenant_id,
	@organization_id,
	@compliance_portal_id,
	@control_id,
	@public_name,
	@public_category,
	@show_status,
	NULLIF(@public_description::text, ''),
	@created_at,
	@updated_at
)
ON CONFLICT (compliance_portal_id, control_id) DO UPDATE SET
	public_name = EXCLUDED.public_name,
    public_category = EXCLUDED.public_category,
    show_status = EXCLUDED.show_status,
    public_description = CASE WHEN @public_description::text IS NULL THEN cp_control_publications.public_description ELSE EXCLUDED.public_description END,
	updated_at = EXCLUDED.updated_at
WHERE cp_control_publications.public_name IS DISTINCT FROM EXCLUDED.public_name
    OR cp_control_publications.public_category IS DISTINCT FROM EXCLUDED.public_category
    OR cp_control_publications.show_status IS DISTINCT FROM EXCLUDED.show_status
    OR (@public_description::text IS NOT NULL AND cp_control_publications.public_description IS DISTINCT FROM EXCLUDED.public_description)
`

	args := pgx.StrictNamedArgs{
		"id":                   cpic.ID,
		"public_name":          cpic.PublicName,
		"public_category":      cpic.PublicCategory,
		"show_status":          cpic.ShowStatus,
		"public_description":   cpic.PublicDescription,
		"tenant_id":            scope.GetTenantID(),
		"organization_id":      cpic.OrganizationID,
		"compliance_portal_id": cpic.CompliancePortalID,
		"control_id":           cpic.ControlID,
		"created_at":           cpic.CreatedAt,
		"updated_at":           cpic.UpdatedAt,
	}

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot insert compliance portal security practice: %w", err)
	}

	return nil
}

func DeleteCompliancePortalControlByID(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	id gid.GID,
) error {
	q := `
DELETE FROM cp_control_publications
WHERE
	%s
	AND id = @id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": id}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot delete compliance portal security practice: %w", err)
	}

	return nil
}

func (cpic *CompliancePortalControl) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	controlLinkID gid.GID,
) error {
	q := `
SELECT
	id,
	public_name,
	public_category,
	show_status,
	public_description,
	organization_id,
	compliance_portal_id,
	control_id,
	created_at,
	updated_at
FROM
	cp_control_publications
WHERE
	%s
	AND id = @control_link_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"control_link_id": controlLinkID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query compliance portal security practice: %w", err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[CompliancePortalControl])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect compliance portal security practice: %w", err)
	}

	*cpic = row

	return nil
}

func (cpic *CompliancePortalControl) LoadByCompliancePortalIDAndControlID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	compliancePortalID gid.GID,
	controlID gid.GID,
) error {
	q := `
SELECT
	id,
	public_name,
	public_category,
	show_status,
	public_description,
	organization_id,
	compliance_portal_id,
	control_id,
	created_at,
	updated_at
FROM
	cp_control_publications
WHERE
	%s
	AND compliance_portal_id = @compliance_portal_id
	AND control_id = @control_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"compliance_portal_id": compliancePortalID,
		"control_id":           controlID,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query compliance portal security practice: %w", err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[CompliancePortalControl])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect compliance portal security practice: %w", err)
	}

	*cpic = row

	return nil
}

// LoadCompliancePortalControlsByCompliancePortalIDAndControlIDs
// loads portal control link rows for a bounded set of control IDs.
func LoadCompliancePortalControlsByCompliancePortalIDAndControlIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	compliancePortalID gid.GID,
	controlIDs []gid.GID,
) (map[gid.GID]*CompliancePortalControl, error) {
	if len(controlIDs) == 0 {
		return map[gid.GID]*CompliancePortalControl{}, nil
	}

	q := `
SELECT
	id,
	public_name,
	public_category,
	show_status,
	public_description,
	organization_id,
	compliance_portal_id,
	control_id,
	created_at,
	updated_at
FROM
	cp_control_publications
WHERE
	%s
	AND compliance_portal_id = @compliance_portal_id
	AND control_id = ANY(@control_ids::text[]);
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"compliance_portal_id": compliancePortalID,
		"control_ids":          controlIDs,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query compliance portal security practices: %w", err)
	}
	defer rows.Close()

	rowsByControlID := map[gid.GID]*CompliancePortalControl{}

	for rows.Next() {
		row, err := pgx.RowToStructByName[CompliancePortalControl](rows)
		if err != nil {
			return nil, fmt.Errorf("cannot scan compliance portal security practice: %w", err)
		}

		rowsByControlID[row.ControlID] = &row
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot collect compliance portal security practices: %w", err)
	}

	return rowsByControlID, nil
}
