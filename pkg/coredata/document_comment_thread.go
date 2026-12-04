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

type (
	DocumentCommentThread struct {
		ID                  gid.GID    `db:"id"`
		OrganizationID      gid.GID    `db:"organization_id"`
		DocumentID          gid.GID    `db:"document_id"`
		SuggestionID        *gid.GID   `db:"suggestion_id"`
		AnchorStart         []byte     `db:"anchor_start"`
		AnchorEnd           []byte     `db:"anchor_end"`
		AnchorQuote         string     `db:"anchor_quote"`
		ResolvedAt          *time.Time `db:"resolved_at"`
		ResolvedByProfileID *gid.GID   `db:"resolved_by_profile_id"`
		AuthorProfileID     *gid.GID   `db:"author_profile_id"`
		CreatedAt           time.Time  `db:"created_at"`
		UpdatedAt           time.Time  `db:"updated_at"`
	}

	DocumentCommentThreads []*DocumentCommentThread
)

func (t DocumentCommentThread) CursorKey(orderBy DocumentCommentThreadOrderField) page.CursorKey {
	switch orderBy {
	case DocumentCommentThreadOrderFieldCreatedAt:
		return page.NewCursorKey(t.ID, t.CreatedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

// AuthorizationAttributes returns the authorization attributes for policy
// evaluation. author_profile_id is the member who started the thread;
// pending_approver_profile_ids lists, comma-separated, the profiles with a
// pending approval decision on a version of the thread's document.
func (t *DocumentCommentThread) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `
SELECT
    id,
    organization_id,
    document_id,
    author_profile_id
FROM
    document_comment_threads
WHERE
    id = ANY(@resource_ids)
`

	rows, err := conn.Query(ctx, q, pgx.StrictNamedArgs{"resource_ids": resourceIDs})
	if err != nil {
		return nil, fmt.Errorf("cannot query comment thread authorization attributes: %w", err)
	}

	defer rows.Close()

	attrsByID := make(policy.AttributesByID, len(resourceIDs))
	documentIDByThread := make(map[gid.GID]gid.GID, len(resourceIDs))

	for rows.Next() {
		var (
			id, organizationID, documentID gid.GID
			authorProfileID                *gid.GID
		)

		if err := rows.Scan(&id, &organizationID, &documentID, &authorProfileID); err != nil {
			return nil, fmt.Errorf("cannot scan comment thread authorization attributes: %w", err)
		}

		attrs := policy.Attributes{
			"organization_id":   organizationID.String(),
			"author_profile_id": "",
		}
		if authorProfileID != nil {
			attrs["author_profile_id"] = authorProfileID.String()
		}

		attrsByID[id] = attrs
		documentIDByThread[id] = documentID
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate comment thread authorization attributes: %w", err)
	}

	if err := applyDocumentPendingApproversAttribute(ctx, conn, attrsByID, documentIDByThread); err != nil {
		return nil, err
	}

	return attrsByID, nil
}

// LoadDocumentIDsByThreadIDs maps comment thread IDs to their document IDs.
// It is unscoped: authorization reads it before the tenant is known.
func LoadDocumentIDsByThreadIDs(
	ctx context.Context,
	conn pg.Querier,
	threadIDs []gid.GID,
) (map[gid.GID]gid.GID, error) {
	documentIDByThread := make(map[gid.GID]gid.GID, len(threadIDs))
	if len(threadIDs) == 0 {
		return documentIDByThread, nil
	}

	q := `SELECT id, document_id FROM document_comment_threads WHERE id = ANY(@thread_ids)`

	rows, err := conn.Query(ctx, q, pgx.StrictNamedArgs{"thread_ids": threadIDs})
	if err != nil {
		return nil, fmt.Errorf("cannot query comment thread documents: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var threadID, documentID gid.GID

		if err := rows.Scan(&threadID, &documentID); err != nil {
			return nil, fmt.Errorf("cannot scan comment thread document: %w", err)
		}

		documentIDByThread[threadID] = documentID
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate comment thread documents: %w", err)
	}

	return documentIDByThread, nil
}

func (t *DocumentCommentThread) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	threadID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    document_id,
    suggestion_id,
    anchor_start,
    anchor_end,
    anchor_quote,
    resolved_at,
    resolved_by_profile_id,
    author_profile_id,
    created_at,
    updated_at
FROM
    document_comment_threads
WHERE
    %s
    AND id = @thread_id
LIMIT 1
`

	return t.collectByID(ctx, conn, scope, threadID, q)
}

// LoadByIDForUpdate is LoadByID under FOR UPDATE so a reply insert and a
// concurrent resolve serialize on the same thread row.
func (t *DocumentCommentThread) LoadByIDForUpdate(
	ctx context.Context,
	tx pg.Tx,
	scope Scoper,
	threadID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    document_id,
    suggestion_id,
    anchor_start,
    anchor_end,
    anchor_quote,
    resolved_at,
    resolved_by_profile_id,
    author_profile_id,
    created_at,
    updated_at
FROM
    document_comment_threads
WHERE
    %s
    AND id = @thread_id
LIMIT 1
FOR UPDATE
`

	return t.collectByID(ctx, tx, scope, threadID, q)
}

func (t *DocumentCommentThread) collectByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	threadID gid.GID,
	q string,
) error {
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"thread_id": threadID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query document comment thread: %w", err)
	}

	thread, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DocumentCommentThread])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect document comment thread: %w", err)
	}

	*t = thread

	return nil
}

// LoadOpenBySuggestionIDForUpdate locks the open thread a suggestion owns, so
// a comment and a concurrent decision serialize on it.
func (t *DocumentCommentThread) LoadOpenBySuggestionIDForUpdate(
	ctx context.Context,
	tx pg.Tx,
	scope Scoper,
	suggestionID gid.GID,
) error {
	return t.loadOpenBySuggestionID(ctx, tx, scope, suggestionID, "FOR UPDATE")
}

func (t *DocumentCommentThread) LoadOpenBySuggestionID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	suggestionID gid.GID,
) error {
	return t.loadOpenBySuggestionID(ctx, conn, scope, suggestionID, "")
}

func (t *DocumentCommentThread) loadOpenBySuggestionID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	suggestionID gid.GID,
	lock string,
) error {
	q := `
SELECT
    id,
    organization_id,
    document_id,
    suggestion_id,
    anchor_start,
    anchor_end,
    anchor_quote,
    resolved_at,
    resolved_by_profile_id,
    author_profile_id,
    created_at,
    updated_at
FROM
    document_comment_threads
WHERE
    %s
    AND suggestion_id = @suggestion_id
    AND resolved_at IS NULL
LIMIT 1
%s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), lock)

	args := pgx.StrictNamedArgs{"suggestion_id": suggestionID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query open suggestion comment thread: %w", err)
	}

	thread, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DocumentCommentThread])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect open suggestion comment thread: %w", err)
	}

	*t = thread

	return nil
}

// LoadBySuggestionIDs loads the thread each suggestion owns. A suggestion
// commented on before every suggestion owned a thread may have several; the
// open one, else the latest, wins.
func (t *DocumentCommentThreads) LoadBySuggestionIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	suggestionIDs []gid.GID,
) error {
	if len(suggestionIDs) == 0 {
		*t = nil
		return nil
	}

	q := `
SELECT DISTINCT ON (suggestion_id)
    id,
    organization_id,
    document_id,
    suggestion_id,
    anchor_start,
    anchor_end,
    anchor_quote,
    resolved_at,
    resolved_by_profile_id,
    author_profile_id,
    created_at,
    updated_at
FROM
    document_comment_threads
WHERE
    %s
    AND suggestion_id = ANY(@suggestion_ids)
ORDER BY
    suggestion_id,
    resolved_at IS NULL DESC,
    created_at DESC,
    id DESC
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"suggestion_ids": suggestionIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query suggestion comment threads: %w", err)
	}

	threads, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[DocumentCommentThread])
	if err != nil {
		return fmt.Errorf("cannot collect suggestion comment threads: %w", err)
	}

	*t = threads

	return nil
}

// ResolveSuggestionThreads resolves the open thread of each given suggestion
// with no resolver, as when the suggestion is rejected automatically.
func ResolveSuggestionThreads(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	suggestionIDs []gid.GID,
	now time.Time,
) error {
	if len(suggestionIDs) == 0 {
		return nil
	}

	q := `
UPDATE
    document_comment_threads
SET
    resolved_at = @now,
    resolved_by_profile_id = NULL,
    updated_at = @now
WHERE
    %s
    AND suggestion_id = ANY(@suggestion_ids)
    AND resolved_at IS NULL
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"suggestion_ids": suggestionIDs,
		"now":            now,
	}
	maps.Copy(args, scope.SQLArguments())

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot resolve suggestion comment threads: %w", err)
	}

	return nil
}

// ReopenSuggestionThreads reopens the latest thread of each given suggestion
// that has no open one. A suggestion keeps at most one open thread.
func ReopenSuggestionThreads(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	suggestionIDs []gid.GID,
	now time.Time,
) error {
	if len(suggestionIDs) == 0 {
		return nil
	}

	q := `
UPDATE
    document_comment_threads
SET
    resolved_at = NULL,
    resolved_by_profile_id = NULL,
    updated_at = @now
WHERE
    id IN (
        SELECT DISTINCT ON (suggestion_id)
            id
        FROM
            document_comment_threads
        WHERE
            %s
            AND suggestion_id = ANY(@suggestion_ids)
            AND NOT EXISTS (
                SELECT
                    1
                FROM
                    document_comment_threads open_thread
                WHERE
                    open_thread.suggestion_id = document_comment_threads.suggestion_id
                    AND open_thread.resolved_at IS NULL
            )
        ORDER BY
            suggestion_id,
            created_at DESC,
            id DESC
    )
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"suggestion_ids": suggestionIDs,
		"now":            now,
	}
	maps.Copy(args, scope.SQLArguments())

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot reopen suggestion comment threads: %w", err)
	}

	return nil
}

func (t *DocumentCommentThreads) LoadByDocumentID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
	cursor *page.Cursor[DocumentCommentThreadOrderField],
	filter *DocumentCommentThreadFilter,
) error {
	if filter == nil {
		filter = NewDocumentCommentThreadFilter(nil, nil)
	}

	q := `
SELECT
    id,
    organization_id,
    document_id,
    suggestion_id,
    anchor_start,
    anchor_end,
    anchor_quote,
    resolved_at,
    resolved_by_profile_id,
    author_profile_id,
    created_at,
    updated_at
FROM
    document_comment_threads
WHERE
    %s
    AND document_id = @document_id
    AND %s
    AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"document_id": documentID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query document comment threads: %w", err)
	}

	threads, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[DocumentCommentThread])
	if err != nil {
		return fmt.Errorf("cannot collect document comment threads: %w", err)
	}

	*t = threads

	return nil
}

func (t *DocumentCommentThreads) CountByDocumentID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
	filter *DocumentCommentThreadFilter,
) (int, error) {
	if filter == nil {
		filter = NewDocumentCommentThreadFilter(nil, nil)
	}

	q := `
SELECT
    COUNT(id)
FROM
    document_comment_threads
WHERE
    %s
    AND document_id = @document_id
    AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.StrictNamedArgs{"document_id": documentID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	var count int

	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count document comment threads: %w", err)
	}

	return count, nil
}

func (t DocumentCommentThread) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    document_comment_threads (
        tenant_id,
        id,
        organization_id,
        document_id,
        suggestion_id,
        anchor_start,
        anchor_end,
        anchor_quote,
        resolved_at,
        resolved_by_profile_id,
        author_profile_id,
        created_at,
        updated_at
    )
VALUES (
    @tenant_id,
    @thread_id,
    @organization_id,
    @document_id,
    @suggestion_id,
    @anchor_start,
    @anchor_end,
    @anchor_quote,
    @resolved_at,
    @resolved_by_profile_id,
    @author_profile_id,
    @created_at,
    @updated_at
)
`

	args := pgx.StrictNamedArgs{
		"tenant_id":              scope.GetTenantID(),
		"thread_id":              t.ID,
		"organization_id":        t.OrganizationID,
		"document_id":            t.DocumentID,
		"suggestion_id":          t.SuggestionID,
		"anchor_start":           t.AnchorStart,
		"anchor_end":             t.AnchorEnd,
		"anchor_quote":           t.AnchorQuote,
		"resolved_at":            t.ResolvedAt,
		"resolved_by_profile_id": t.ResolvedByProfileID,
		"author_profile_id":      t.AuthorProfileID,
		"created_at":             t.CreatedAt,
		"updated_at":             t.UpdatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "document_comment_threads_open_suggestion_key" {
			return ErrResourceAlreadyExists
		}

		return fmt.Errorf("cannot insert document comment thread: %w", err)
	}

	return nil
}

func (t DocumentCommentThread) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
DELETE FROM
    document_comment_threads
WHERE
    %s
    AND id = @thread_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"thread_id": t.ID}
	maps.Copy(args, scope.SQLArguments())

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot delete document comment thread: %w", err)
	}

	return nil
}

func (t DocumentCommentThread) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE
    document_comment_threads
SET
    anchor_start = @anchor_start,
    anchor_end = @anchor_end,
    anchor_quote = @anchor_quote,
    resolved_at = @resolved_at,
    resolved_by_profile_id = @resolved_by_profile_id,
    updated_at = @updated_at
WHERE
    %s
    AND id = @thread_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"thread_id":              t.ID,
		"anchor_start":           t.AnchorStart,
		"anchor_end":             t.AnchorEnd,
		"anchor_quote":           t.AnchorQuote,
		"resolved_at":            t.ResolvedAt,
		"resolved_by_profile_id": t.ResolvedByProfileID,
		"updated_at":             t.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "document_comment_threads_open_suggestion_key" {
			return ErrResourceAlreadyExists
		}

		return fmt.Errorf("cannot update document comment thread: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}
