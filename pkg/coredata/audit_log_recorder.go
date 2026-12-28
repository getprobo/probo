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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

// The execRecorded, queryRecorded, and queryRowRecorded functions stand in for
// the pg.Querier methods on a write to a table in auditLogTables. When the
// scope comes from an audited authorization, the statement also returns the
// row before and after the write, and the columns that differ are inserted as
// an AuditLogChange on the same connection. Any other scope runs the statement
// unchanged. They take a transaction so that the write and its changes commit
// together.
//
// Rows removed by a foreign key cascade are not returned by the statement, so
// only the row that was deleted directly is recorded.

const (
	auditLogReturningAliases = "WITH (OLD AS audit_old, NEW AS audit_new)"
	auditLogReturningColumns = "to_jsonb(audit_old) - @audit_ignored::text[] AS audit_before, " +
		"to_jsonb(audit_new) - @audit_ignored::text[] AS audit_after, " +
		"COALESCE(audit_new.%[1]s, audit_old.%[1]s)::text AS audit_resource_id"
	auditLogReturningCount = 3
)

var returningKeyword = regexp.MustCompile(`(?i)\bRETURNING\b`)

type (
	recordableArgs interface {
		pgx.NamedArgs | pgx.StrictNamedArgs
	}

	// recordedRows replays rows that were read into memory, so that the
	// connection is free to insert the changes before the caller scans them.
	recordedRows struct {
		conn    *pgx.Conn
		fields  []pgconn.FieldDescription
		values  [][][]byte
		tag     pgconn.CommandTag
		current int
		err     error
	}

	recordedRow struct {
		rows pgx.Rows
		err  error
	}
)

func execRecorded[A recordableArgs](
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	table string,
	q string,
	args A,
) (pgconn.CommandTag, error) {
	if !scope.IsAudited() {
		return conn.Exec(ctx, q, args)
	}

	rows, err := queryRecorded(ctx, conn, scope, table, q, args)
	if err != nil {
		return pgconn.CommandTag{}, err
	}

	return rows.CommandTag(), nil
}

func queryRowRecorded[A recordableArgs](
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	table string,
	q string,
	args A,
) pgx.Row {
	if !scope.IsAudited() {
		return conn.QueryRow(ctx, q, args)
	}

	rows, err := queryRecorded(ctx, conn, scope, table, q, args)

	return &recordedRow{rows: rows, err: err}
}

func queryRecorded[A recordableArgs](
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	table string,
	q string,
	args A,
) (pgx.Rows, error) {
	if !scope.IsAudited() {
		return conn.Query(ctx, q, args)
	}

	config, ok := auditLogTables[table]
	if !ok {
		return nil, fmt.Errorf("cannot record audit log change: table %q is not registered", table)
	}

	recordedArgs := maps.Clone(args)
	if recordedArgs == nil {
		recordedArgs = A{}
	}

	recordedArgs["audit_ignored"] = append(slices.Clone(auditLogCommonIgnored), config.Ignored...)

	rows, err := conn.Query(ctx, withAuditLogReturning(q, config.ResourceColumn), recordedArgs)
	if err != nil {
		return nil, err
	}

	recorded, changes, err := readRecordedRows(rows, scope, config)
	if err != nil {
		return nil, err
	}

	if err := changes.insert(ctx, conn, scope); err != nil {
		return nil, err
	}

	return recorded, nil
}

// withAuditLogReturning adds the audit columns to the statement's own
// RETURNING clause, or adds the clause when it has none.
func withAuditLogReturning(q string, resourceColumn string) string {
	q = strings.TrimRight(q, "; \t\r\n")
	columns := fmt.Sprintf(auditLogReturningColumns, resourceColumn)

	at := topLevelReturning(q)
	if at == nil {
		return q + "\nRETURNING " + auditLogReturningAliases + " " + columns
	}

	return q[:at[1]] + " " + auditLogReturningAliases + q[at[1]:] + ", " + columns
}

// topLevelReturning locates the RETURNING keyword of the statement itself,
// skipping the ones inside a CTE.
func topLevelReturning(q string) []int {
	matches := returningKeyword.FindAllStringIndex(q, -1)

	for _, match := range slices.Backward(matches) {
		prefix := q[:match[0]]
		if strings.Count(prefix, "(") == strings.Count(prefix, ")") {
			return match
		}
	}

	return nil
}

func readRecordedRows(
	rows pgx.Rows,
	scope Scoper,
	config auditLogTable,
) (*recordedRows, AuditLogChanges, error) {
	defer rows.Close()

	recorded := &recordedRows{conn: rows.Conn(), current: -1}
	now := time.Now()

	var changes AuditLogChanges

	for rows.Next() {
		fields := rows.FieldDescriptions()
		own := len(fields) - auditLogReturningCount
		values := make([][]byte, len(fields))

		for i, value := range rows.RawValues() {
			values[i] = bytes.Clone(value)
		}

		var (
			before, after map[string]json.RawMessage
			resourceID    gid.GID
		)

		if err := pgx.ScanRow(
			rows.Conn().TypeMap(),
			fields[own:],
			values[own:],
			&before,
			&after,
			&resourceID,
		); err != nil {
			return nil, nil, fmt.Errorf("cannot scan audit log change: %w", err)
		}

		recorded.fields = slices.Clone(fields[:own])
		recorded.values = append(recorded.values, values[:own])

		change, err := diffAuditLogChange(config, before, after)
		if err != nil {
			return nil, nil, err
		}

		if change == nil {
			continue
		}

		change.ID = gid.New(scope.GetTenantID(), AuditLogChangeEntityType)
		change.AuditLogEntryID = scope.AuditLogEntryID(
			append([]gid.GID{resourceID}, referencedResourceIDs(config, before, after)...)...,
		)
		change.ResourceID = resourceID
		change.CreatedAt = now
		changes = append(changes, change)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	recorded.tag = rows.CommandTag()

	return recorded, changes, nil
}

// diffAuditLogChange keeps the recorded columns that differ. It returns nil
// when none does.
func diffAuditLogChange(
	config auditLogTable,
	before map[string]json.RawMessage,
	after map[string]json.RawMessage,
) (*AuditLogChange, error) {
	change := &AuditLogChange{
		ChangeType:   AuditLogChangeTypeUpdated,
		ResourceType: config.ResourceType,
	}

	switch {
	case before == nil:
		change.ChangeType = AuditLogChangeTypeCreated
	case after == nil:
		change.ChangeType = AuditLogChangeTypeDeleted
	}

	changedBefore := make(map[string]json.RawMessage)
	changedAfter := make(map[string]json.RawMessage)

	for _, column := range config.Recorded {
		if bytes.Equal(before[column], after[column]) ||
			(isJSONNull(before[column]) && isJSONNull(after[column])) {
			continue
		}

		changedBefore[column] = before[column]
		changedAfter[column] = after[column]
	}

	if change.ChangeType == AuditLogChangeTypeUpdated && len(changedAfter) == 0 {
		return nil, nil
	}

	var err error

	if before != nil {
		if change.Before, err = json.Marshal(changedBefore); err != nil {
			return nil, fmt.Errorf("cannot marshal audit log change: %w", err)
		}
	}

	if after != nil {
		if change.After, err = json.Marshal(changedAfter); err != nil {
			return nil, fmt.Errorf("cannot marshal audit log change: %w", err)
		}
	}

	return change, nil
}

// referencedResourceIDs returns the resources the row points to, in the order
// the table records them.
func referencedResourceIDs(
	config auditLogTable,
	before map[string]json.RawMessage,
	after map[string]json.RawMessage,
) []gid.GID {
	var ids []gid.GID

	for _, column := range config.Recorded {
		for _, values := range []map[string]json.RawMessage{after, before} {
			var id gid.GID
			if isJSONNull(values[column]) || json.Unmarshal(values[column], &id) != nil {
				continue
			}

			ids = append(ids, id)
		}
	}

	return ids
}

func isJSONNull(value json.RawMessage) bool {
	return len(value) == 0 || string(value) == "null"
}

func (r *recordedRows) Close()                                       {}
func (r *recordedRows) Err() error                                   { return r.err }
func (r *recordedRows) CommandTag() pgconn.CommandTag                { return r.tag }
func (r *recordedRows) FieldDescriptions() []pgconn.FieldDescription { return r.fields }
func (r *recordedRows) RawValues() [][]byte                          { return r.values[r.current] }
func (r *recordedRows) Conn() *pgx.Conn                              { return r.conn }
func (r *recordedRows) TypeMap() *pgtype.Map                         { return r.conn.TypeMap() }

func (r *recordedRows) Next() bool {
	if r.err != nil || r.current+1 >= len(r.values) {
		return false
	}

	r.current++

	return true
}

func (r *recordedRows) Scan(dest ...any) error {
	if len(dest) == 1 {
		if scanner, ok := dest[0].(pgx.RowScanner); ok {
			return scanner.ScanRow(r)
		}
	}

	if err := pgx.ScanRow(r.conn.TypeMap(), r.fields, r.RawValues(), dest...); err != nil {
		r.err = err

		return err
	}

	return nil
}

func (r *recordedRows) Values() ([]any, error) {
	return nil, errors.New("cannot read values of recorded rows: use Scan")
}

func (r *recordedRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}

	if !r.rows.Next() {
		return pgx.ErrNoRows
	}

	return r.rows.Scan(dest...)
}
