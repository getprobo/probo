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
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

type AuditProgramCalendarFeed struct {
	TokenHash      [sha256.Size]byte
	AuditProgramID gid.GID
	CreatedAt      time.Time
}

func (f *AuditProgramCalendarFeed) Insert(ctx context.Context, tx pg.Tx, scope Scoper) error {
	q := fmt.Sprintf(`
INSERT INTO audit_program_calendar_feeds (token_hash, audit_program_id, created_at)
SELECT @token_hash, id, @created_at
FROM audit_programs
WHERE %s AND id = @audit_program_id`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"token_hash":       f.TokenHash[:],
		"audit_program_id": f.AuditProgramID,
		"created_at":       f.CreatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := tx.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot insert audit program calendar feed: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

// LoadByTokenHash resolves a subscription before the tenant is known.
// The program comes only from the stored row, never from the subscriber.
func (f *AuditProgramCalendarFeed) LoadByTokenHash(ctx context.Context, conn pg.Querier, hash [sha256.Size]byte) error {
	const q = `
SELECT audit_program_id, created_at
FROM audit_program_calendar_feeds
WHERE token_hash = @token_hash`

	err := conn.QueryRow(ctx, q, pgx.StrictNamedArgs{"token_hash": hash[:]}).
		Scan(&f.AuditProgramID, &f.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrResourceNotFound
	}

	if err != nil {
		return fmt.Errorf("cannot load audit program calendar feed: %w", err)
	}

	f.TokenHash = hash

	return nil
}
