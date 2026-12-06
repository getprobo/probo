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
	"go.probo.inc/probo/pkg/page"
)

type (
	// DocumentReview records one periodic review of a document: who
	// confirmed which published version, when, with what outcome, and the
	// next review date it set. A publication records a review too, with no
	// reviewer.
	DocumentReview struct {
		ID                gid.GID               `db:"id"`
		OrganizationID    gid.GID               `db:"organization_id"`
		DocumentID        gid.GID               `db:"document_id"`
		DocumentVersionID *gid.GID              `db:"document_version_id"`
		ReviewerProfileID *gid.GID              `db:"reviewer_profile_id"`
		Outcome           DocumentReviewOutcome `db:"outcome"`
		Comment           *string               `db:"comment"`
		ReviewedAt        time.Time             `db:"reviewed_at"`
		NextReviewDate    *time.Time            `db:"next_review_date"`
		CreatedAt         time.Time             `db:"created_at"`
		UpdatedAt         time.Time             `db:"updated_at"`
	}

	DocumentReviews []*DocumentReview
)

func (r DocumentReview) CursorKey(orderBy DocumentReviewOrderField) page.CursorKey {
	switch orderBy {
	case DocumentReviewOrderFieldReviewedAt:
		return page.NewCursorKey(r.ID, r.ReviewedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (r *DocumentReview) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM document_reviews WHERE id = ANY(@resource_ids::text[])`

	args := pgx.StrictNamedArgs{
		"resource_ids": resourceIDs,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query document review authorization attributes: %w", err)
	}

	defer rows.Close()

	attrsByID := make(policy.AttributesByID)

	for rows.Next() {
		var id, organizationID gid.GID

		if err := rows.Scan(&id, &organizationID); err != nil {
			return nil, fmt.Errorf("cannot scan document review authorization attributes: %w", err)
		}

		attrsByID[id] = policy.Attributes{
			"organization_id": organizationID.String(),
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate document review authorization attributes: %w", err)
	}

	return attrsByID, nil
}

func (r *DocumentReview) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	reviewID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    document_id,
    document_version_id,
    reviewer_profile_id,
    outcome,
    comment,
    reviewed_at,
    next_review_date,
    created_at,
    updated_at
FROM
    document_reviews
WHERE
    %s
    AND id = @review_id
LIMIT 1
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"review_id": reviewID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query document review: %w", err)
	}

	review, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DocumentReview])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect document review: %w", err)
	}

	*r = review

	return nil
}

func (r *DocumentReview) LoadLatestByDocumentID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    document_id,
    document_version_id,
    reviewer_profile_id,
    outcome,
    comment,
    reviewed_at,
    next_review_date,
    created_at,
    updated_at
FROM
    document_reviews
WHERE
    %s
    AND document_id = @document_id
ORDER BY
    reviewed_at DESC,
    id DESC
LIMIT 1
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"document_id": documentID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query latest document review: %w", err)
	}

	review, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DocumentReview])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect latest document review: %w", err)
	}

	*r = review

	return nil
}

func (rs *DocumentReviews) LoadByDocumentID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
	cursor *page.Cursor[DocumentReviewOrderField],
) error {
	q := `
SELECT
    id,
    organization_id,
    document_id,
    document_version_id,
    reviewer_profile_id,
    outcome,
    comment,
    reviewed_at,
    next_review_date,
    created_at,
    updated_at
FROM
    document_reviews
WHERE
    %s
    AND document_id = @document_id
    AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"document_id": documentID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query document reviews: %w", err)
	}

	reviews, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[DocumentReview])
	if err != nil {
		return fmt.Errorf("cannot collect document reviews: %w", err)
	}

	*rs = reviews

	return nil
}

func (rs *DocumentReviews) CountByDocumentID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
) (int, error) {
	q := `
SELECT
    COUNT(id)
FROM
    document_reviews
WHERE
    %s
    AND document_id = @document_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"document_id": documentID}
	maps.Copy(args, scope.SQLArguments())

	var count int

	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count document reviews: %w", err)
	}

	return count, nil
}

func (r *DocumentReview) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    document_reviews (
        id,
        tenant_id,
        organization_id,
        document_id,
        document_version_id,
        reviewer_profile_id,
        outcome,
        comment,
        reviewed_at,
        next_review_date,
        created_at,
        updated_at
    )
VALUES (
    @id,
    @tenant_id,
    @organization_id,
    @document_id,
    @document_version_id,
    @reviewer_profile_id,
    @outcome,
    @comment,
    @reviewed_at,
    @next_review_date,
    @created_at,
    @updated_at
)
`

	args := pgx.StrictNamedArgs{
		"id":                  r.ID,
		"tenant_id":           scope.GetTenantID(),
		"organization_id":     r.OrganizationID,
		"document_id":         r.DocumentID,
		"document_version_id": r.DocumentVersionID,
		"reviewer_profile_id": r.ReviewerProfileID,
		"outcome":             r.Outcome,
		"comment":             r.Comment,
		"reviewed_at":         r.ReviewedAt,
		"next_review_date":    r.NextReviewDate,
		"created_at":          r.CreatedAt,
		"updated_at":          r.UpdatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert document review: %w", err)
	}

	return nil
}
