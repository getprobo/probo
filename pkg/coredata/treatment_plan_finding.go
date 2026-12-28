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

type TreatmentPlanFinding struct {
	TreatmentPlanID gid.GID      `db:"treatment_plan_id"`
	FindingID       gid.GID      `db:"finding_id"`
	OrganizationID  gid.GID      `db:"organization_id"`
	TenantID        gid.TenantID `db:"tenant_id"`
	CreatedAt       time.Time    `db:"created_at"`
}

func (m TreatmentPlanFinding) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    treatment_plans_findings (
        treatment_plan_id,
        finding_id,
        organization_id,
        tenant_id,
        created_at
    )
VALUES (
    @treatment_plan_id,
    @finding_id,
    @organization_id,
    @tenant_id,
    @created_at
);
`

	args := pgx.StrictNamedArgs{
		"treatment_plan_id": m.TreatmentPlanID,
		"finding_id":        m.FindingID,
		"organization_id":   m.OrganizationID,
		"tenant_id":         scope.GetTenantID(),
		"created_at":        m.CreatedAt,
	}

	_, err := execRecorded(ctx, conn, scope, "treatment_plans_findings", q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "treatment_plans_findings_pkey" {
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot insert treatment plan finding: %w", err)
	}

	return nil
}

func (m TreatmentPlanFinding) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	treatmentPlanID gid.GID,
	findingID gid.GID,
) error {
	q := `
DELETE
FROM
    treatment_plans_findings
WHERE
    %s
    AND treatment_plan_id = @treatment_plan_id
    AND finding_id = @finding_id;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"treatment_plan_id": treatmentPlanID,
		"finding_id":        findingID,
	}
	maps.Copy(args, scope.SQLArguments())

	if _, err := execRecorded(ctx, conn, scope, "treatment_plans_findings", q, args); err != nil {
		return fmt.Errorf("cannot delete treatment plan finding: %w", err)
	}

	return nil
}
