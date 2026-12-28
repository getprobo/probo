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
)

type (
	MitigationInternalControl struct {
		MitigationID      gid.GID      `db:"mitigation_id"`
		InternalControlID gid.GID      `db:"internal_control_id"`
		OrganizationID    gid.GID      `db:"organization_id"`
		TenantID          gid.TenantID `db:"tenant_id"`
		CreatedAt         time.Time    `db:"created_at"`
	}

	MitigationInternalControls []*MitigationInternalControl
)

func (tpm MitigationInternalControl) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    mitigations_internal_controls (
        mitigation_id,
        internal_control_id,
        organization_id,
        tenant_id,
        created_at
    )
VALUES (
    @mitigation_id,
    @internal_control_id,
    @organization_id,
    @tenant_id,
    @created_at
);
`

	args := pgx.StrictNamedArgs{
		"mitigation_id":       tpm.MitigationID,
		"internal_control_id": tpm.InternalControlID,
		"organization_id":     tpm.OrganizationID,
		"tenant_id":           scope.GetTenantID(),
		"created_at":          tpm.CreatedAt,
	}

	_, err := execRecorded(ctx, conn, scope, "mitigations_internal_controls", q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "mitigations_internal_controls_pkey" {
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot insert mitigation internalControl: %w", err)
	}

	return nil
}

func (tpm MitigationInternalControl) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	mitigationID gid.GID,
	internalControlID gid.GID,
) (bool, error) {
	q := `
DELETE
FROM
    mitigations_internal_controls
WHERE
    %s
    AND mitigation_id = @mitigation_id
    AND internal_control_id = @internal_control_id;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"mitigation_id":       mitigationID,
		"internal_control_id": internalControlID,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := execRecorded(ctx, conn, scope, "mitigations_internal_controls", q, args)
	if err != nil {
		return false, fmt.Errorf("cannot delete mitigation internalControl: %w", err)
	}

	return result.RowsAffected() > 0, nil
}

func (tpms *MitigationInternalControls) LoadByMitigationIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	mitigationIDs []gid.GID,
) error {
	if len(mitigationIDs) == 0 {
		*tpms = nil
		return nil
	}

	q := `
SELECT
    mitigation_id,
    internal_control_id,
    organization_id,
    tenant_id,
    created_at
FROM
    mitigations_internal_controls
WHERE
    %s
    AND mitigation_id = ANY(@mitigation_ids)
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"mitigation_ids": mitigationIDs,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query mitigation internalControls: %w", err)
	}

	results, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[MitigationInternalControl])
	if err != nil {
		return fmt.Errorf("cannot collect mitigation internalControls: %w", err)
	}

	*tpms = results

	return nil
}
