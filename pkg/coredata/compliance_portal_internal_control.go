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
	CompliancePortalInternalControl struct {
		ID                 gid.GID   `db:"id"`
		OrganizationID     gid.GID   `db:"organization_id"`
		CompliancePortalID gid.GID   `db:"compliance_portal_id"`
		InternalControlID  gid.GID   `db:"internal_control_id"`
		CreatedAt          time.Time `db:"created_at"`
		UpdatedAt          time.Time `db:"updated_at"`
	}

	CompliancePortalInternalControls []*CompliancePortalInternalControl
)

func (cpic *CompliancePortalInternalControl) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM cp_internal_controls WHERE id = ANY(@resource_ids::text[])`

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

func (cpic *CompliancePortalInternalControl) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO cp_internal_controls (
	id,
	tenant_id,
	organization_id,
	compliance_portal_id,
	internal_control_id,
	created_at,
	updated_at
) VALUES (
	@id,
	@tenant_id,
	@organization_id,
	@compliance_portal_id,
	@internal_control_id,
	@created_at,
	@updated_at
)
ON CONFLICT (compliance_portal_id, internal_control_id) DO NOTHING
`

	args := pgx.StrictNamedArgs{
		"id":                   cpic.ID,
		"tenant_id":            scope.GetTenantID(),
		"organization_id":      cpic.OrganizationID,
		"compliance_portal_id": cpic.CompliancePortalID,
		"internal_control_id":  cpic.InternalControlID,
		"created_at":           cpic.CreatedAt,
		"updated_at":           cpic.UpdatedAt,
	}

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot insert compliance portal internal control: %w", err)
	}

	return nil
}

func BulkInsertCompliancePortalInternalControls(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	organizationID gid.GID,
	compliancePortalID gid.GID,
	internalControlIDs []gid.GID,
	now time.Time,
) error {
	if len(internalControlIDs) == 0 {
		return nil
	}

	ids := make([]gid.GID, len(internalControlIDs))
	for i := range internalControlIDs {
		ids[i] = gid.New(scope.GetTenantID(), CompliancePortalInternalControlEntityType)
	}

	q := `
INSERT INTO cp_internal_controls (
	id,
	tenant_id,
	organization_id,
	compliance_portal_id,
	internal_control_id,
	created_at,
	updated_at
)
SELECT
	u.id,
	@tenant_id,
	@organization_id,
	@compliance_portal_id,
	u.internal_control_id,
	@created_at,
	@updated_at
FROM
	unnest(@ids::text[], @internal_control_ids::text[]) AS u(id, internal_control_id)
ON CONFLICT (compliance_portal_id, internal_control_id) DO NOTHING
`

	args := pgx.StrictNamedArgs{
		"ids":                  ids,
		"tenant_id":            scope.GetTenantID(),
		"organization_id":      organizationID,
		"compliance_portal_id": compliancePortalID,
		"internal_control_ids": internalControlIDs,
		"created_at":           now,
		"updated_at":           now,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot bulk insert compliance portal internal controls: %w", err)
	}

	return nil
}

func DeleteCompliancePortalInternalControlByID(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	id gid.GID,
) error {
	q := `
DELETE FROM cp_internal_controls
WHERE
	%s
	AND id = @id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": id}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot delete compliance portal internal control: %w", err)
	}

	return nil
}

func (cpic *CompliancePortalInternalControl) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	internalControlLinkID gid.GID,
) error {
	q := `
SELECT
	id,
	organization_id,
	compliance_portal_id,
	internal_control_id,
	created_at,
	updated_at
FROM
	cp_internal_controls
WHERE
	%s
	AND id = @internal_control_link_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"internal_control_link_id": internalControlLinkID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query compliance portal internal control: %w", err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[CompliancePortalInternalControl])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect compliance portal internal control: %w", err)
	}

	*cpic = row

	return nil
}

func (cpic *CompliancePortalInternalControl) LoadByCompliancePortalIDAndInternalControlID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	compliancePortalID gid.GID,
	internalControlID gid.GID,
) error {
	q := `
SELECT
	id,
	organization_id,
	compliance_portal_id,
	internal_control_id,
	created_at,
	updated_at
FROM
	cp_internal_controls
WHERE
	%s
	AND compliance_portal_id = @compliance_portal_id
	AND internal_control_id = @internal_control_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"compliance_portal_id": compliancePortalID,
		"internal_control_id":  internalControlID,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query compliance portal internal control: %w", err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[CompliancePortalInternalControl])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect compliance portal internal control: %w", err)
	}

	*cpic = row

	return nil
}

// LoadCompliancePortalInternalControlsByCompliancePortalIDAndInternalControlIDs
// loads portal internal-control link rows for a bounded set of internal-control IDs.
func LoadCompliancePortalInternalControlsByCompliancePortalIDAndInternalControlIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	compliancePortalID gid.GID,
	internalControlIDs []gid.GID,
) (map[gid.GID]*CompliancePortalInternalControl, error) {
	if len(internalControlIDs) == 0 {
		return map[gid.GID]*CompliancePortalInternalControl{}, nil
	}

	q := `
SELECT
	id,
	organization_id,
	compliance_portal_id,
	internal_control_id,
	created_at,
	updated_at
FROM
	cp_internal_controls
WHERE
	%s
	AND compliance_portal_id = @compliance_portal_id
	AND internal_control_id = ANY(@internal_control_ids::text[]);
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"compliance_portal_id": compliancePortalID,
		"internal_control_ids": internalControlIDs,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query compliance portal internal controls: %w", err)
	}
	defer rows.Close()

	rowsByInternalControlID := map[gid.GID]*CompliancePortalInternalControl{}

	for rows.Next() {
		row, err := pgx.RowToStructByName[CompliancePortalInternalControl](rows)
		if err != nil {
			return nil, fmt.Errorf("cannot scan compliance portal internal control: %w", err)
		}

		rowsByInternalControlID[row.InternalControlID] = &row
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot collect compliance portal internal controls: %w", err)
	}

	return rowsByInternalControlID, nil
}
