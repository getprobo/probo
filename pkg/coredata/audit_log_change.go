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
	"encoding/json"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

type (
	// AuditLogChange is one resource written by an audited action. Before and
	// After hold only the columns that changed. Before is null on create and
	// After is null on delete.
	AuditLogChange struct {
		ID              gid.GID            `db:"id"`
		AuditLogEntryID gid.GID            `db:"audit_log_entry_id"`
		ChangeType      AuditLogChangeType `db:"change_type"`
		ResourceType    string             `db:"resource_type"`
		ResourceID      gid.GID            `db:"resource_id"`
		Before          json.RawMessage    `db:"before"`
		After           json.RawMessage    `db:"after"`
		CreatedAt       time.Time          `db:"created_at"`
	}

	AuditLogChanges []*AuditLogChange
)

// LoadByAuditLogEntryID loads the changes of one entry in the order they were
// written.
func (c *AuditLogChanges) LoadByAuditLogEntryID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	auditLogEntryID gid.GID,
) error {
	q := `
SELECT
	id,
	audit_log_entry_id,
	change_type,
	resource_type,
	resource_id,
	before,
	after,
	created_at
FROM
	audit_log_changes
WHERE
	%s
	AND audit_log_entry_id = @audit_log_entry_id
ORDER BY
	created_at,
	id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"audit_log_entry_id": auditLogEntryID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query audit log changes: %w", err)
	}

	changes, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[AuditLogChange])
	if err != nil {
		return fmt.Errorf("cannot collect audit log changes: %w", err)
	}

	*c = changes

	return nil
}

func (c AuditLogChanges) insert(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
) error {
	if len(c) == 0 {
		return nil
	}

	rows := make([][]any, 0, len(c))
	for _, change := range c {
		rows = append(
			rows,
			[]any{
				change.ID,
				scope.GetTenantID(),
				change.AuditLogEntryID,
				change.ChangeType.String(),
				change.ResourceType,
				change.ResourceID,
				change.Before,
				change.After,
				change.CreatedAt,
			},
		)
	}

	_, err := conn.CopyFrom(
		ctx,
		pgx.Identifier{"audit_log_changes"},
		[]string{
			"id",
			"tenant_id",
			"audit_log_entry_id",
			"change_type",
			"resource_type",
			"resource_id",
			"before",
			"after",
			"created_at",
		},
		pgx.CopyFromRows(rows),
	)
	if err != nil {
		return fmt.Errorf("cannot insert audit log changes: %w", err)
	}

	return nil
}
