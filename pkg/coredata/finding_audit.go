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
)

type (
	FindingAudit struct {
		FindingID      gid.GID   `db:"finding_id"`
		AuditID        gid.GID   `db:"audit_id"`
		ReferenceID    string    `db:"reference_id"`
		OrganizationID gid.GID   `db:"organization_id"`
		CreatedAt      time.Time `db:"created_at"`
	}

	FindingAudits []*FindingAudit
)

func (fas *FindingAudits) LoadByFindingIDAndAuditIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	findingID gid.GID,
	auditIDs []gid.GID,
) error {
	if len(auditIDs) == 0 {
		*fas = FindingAudits{}
		return nil
	}

	q := `
SELECT
    finding_id,
    audit_id,
    reference_id,
    organization_id,
    created_at
FROM
    findings_audits
WHERE
    %s
    AND finding_id = @finding_id
    AND audit_id = ANY(@audit_ids);
`

	args := pgx.StrictNamedArgs{
		"finding_id": findingID,
		"audit_ids":  auditIDs,
	}
	maps.Copy(args, scope.SQLArguments())
	q = fmt.Sprintf(q, scope.SQLFragment())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query finding audits: %w", err)
	}

	findingAudits, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[FindingAudit])
	if err != nil {
		return fmt.Errorf("cannot collect finding audits: %w", err)
	}

	*fas = findingAudits

	return nil
}

func (fa *FindingAudit) Upsert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    findings_audits (
        finding_id,
        audit_id,
        reference_id,
        organization_id,
        tenant_id,
        created_at
    )
VALUES (
    @finding_id,
    @audit_id,
    @reference_id,
    @organization_id,
    @tenant_id,
    @created_at
)
ON CONFLICT (finding_id, audit_id) DO UPDATE
SET
    reference_id = EXCLUDED.reference_id
RETURNING
    finding_id,
    audit_id,
    reference_id,
    organization_id,
    created_at;
`

	args := pgx.StrictNamedArgs{
		"finding_id":      fa.FindingID,
		"audit_id":        fa.AuditID,
		"reference_id":    fa.ReferenceID,
		"organization_id": fa.OrganizationID,
		"tenant_id":       scope.GetTenantID(),
		"created_at":      fa.CreatedAt,
	}

	rows, err := queryRecorded(ctx, conn, scope, "findings_audits", q, args)
	if err != nil {
		return fmt.Errorf("cannot upsert finding audit: %w", err)
	}

	findingAudit, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[FindingAudit])
	if err != nil {
		return fmt.Errorf("cannot collect finding audit: %w", err)
	}

	*fa = findingAudit

	return nil
}

func (fa FindingAudit) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	findingID gid.GID,
	auditID gid.GID,
) error {
	q := `
DELETE
FROM
    findings_audits
WHERE
    %s
    AND finding_id = @finding_id
    AND audit_id = @audit_id;
`

	args := pgx.StrictNamedArgs{
		"finding_id": findingID,
		"audit_id":   auditID,
	}
	maps.Copy(args, scope.SQLArguments())
	q = fmt.Sprintf(q, scope.SQLFragment())

	_, err := execRecorded(ctx, conn, scope, "findings_audits", q, args)
	if err != nil {
		return fmt.Errorf("cannot delete finding audit: %w", err)
	}

	return nil
}
