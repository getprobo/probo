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
	AuditReportFile struct {
		AuditID        gid.GID   `db:"audit_id"`
		FileID         gid.GID   `db:"file_id"`
		OrganizationID gid.GID   `db:"organization_id"`
		CreatedAt      time.Time `db:"created_at"`
	}

	AuditReportFiles []*AuditReportFile
)

func (arf *AuditReportFile) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    audits_report_files (
        audit_id,
        file_id,
        organization_id,
        tenant_id,
        created_at
    )
VALUES (
    @audit_id,
    @file_id,
    @organization_id,
    @tenant_id,
    @created_at
);
`

	args := pgx.StrictNamedArgs{
		"audit_id":        arf.AuditID,
		"file_id":         arf.FileID,
		"organization_id": arf.OrganizationID,
		"tenant_id":       scope.GetTenantID(),
		"created_at":      arf.CreatedAt,
	}

	_, err := execRecorded(ctx, conn, scope, "audits_report_files", q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "audits_report_files_pkey", "audits_report_files_file_id_key":
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot insert audit report file: %w", err)
	}

	return nil
}

func (arf *AuditReportFile) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
DELETE FROM
    audits_report_files
WHERE
    %s
    AND audit_id = @audit_id
    AND file_id = @file_id;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"audit_id": arf.AuditID,
		"file_id":  arf.FileID,
	}
	maps.Copy(args, scope.SQLArguments())

	_, err := execRecorded(ctx, conn, scope, "audits_report_files", q, args)
	if err != nil {
		return fmt.Errorf("cannot delete audit report file: %w", err)
	}

	return nil
}

func (arf *AuditReportFile) LoadByAuditIDAndFileID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	auditID gid.GID,
	fileID gid.GID,
) error {
	q := `
SELECT
    audit_id,
    file_id,
    organization_id,
    created_at
FROM
    audits_report_files
WHERE
    %s
    AND audit_id = @audit_id
    AND file_id = @file_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"audit_id": auditID,
		"file_id":  fileID,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query audit report file: %w", err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AuditReportFile])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect audit report file: %w", err)
	}

	*arf = row

	return nil
}

func (arfs *AuditReportFiles) LoadByAuditID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	auditID gid.GID,
) error {
	return arfs.LoadByAuditIDs(ctx, conn, scope, []gid.GID{auditID})
}

func (arfs *AuditReportFiles) LoadByAuditIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	auditIDs []gid.GID,
) error {
	if len(auditIDs) == 0 {
		*arfs = AuditReportFiles{}
		return nil
	}

	q := `
SELECT
    audit_id,
    file_id,
    organization_id,
    created_at
FROM
    audits_report_files
WHERE
    %s
    AND audit_id = ANY(@audit_ids)
ORDER BY
    audit_id,
    created_at,
    file_id;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"audit_ids": auditIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query audit report files: %w", err)
	}

	links, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[AuditReportFile])
	if err != nil {
		return fmt.Errorf("cannot collect audit report files: %w", err)
	}

	*arfs = links

	return nil
}
