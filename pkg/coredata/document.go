// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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
	"go.probo.inc/probo/pkg/mail"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/timespan"
)

var (
	_ Searchable = (*Document)(nil)
)

type (
	Document struct {
		ID                    gid.GID                    `db:"id"`
		OrganizationID        gid.GID                    `db:"organization_id"`
		CurrentPublishedMajor *int                       `db:"current_published_major"`
		CurrentPublishedMinor *int                       `db:"current_published_minor"`
		WriteMode             DocumentWriteMode          `db:"write_mode"`
		Status                DocumentStatus             `db:"status"`
		Title                 string                     `db:"title"`
		Classification        DocumentClassification     `db:"classification"`
		DocumentType          DocumentType               `db:"document_type"`
		Orientation           DocumentVersionOrientation `db:"orientation"`
		Content               string                     `db:"content"`
		ReviewFrequency       *timespan.TimeSpan         `db:"review_frequency"`
		ReviewOwnerProfileID  *gid.GID                   `db:"review_owner_profile_id"`
		NextReviewDate        *time.Time                 `db:"next_review_date"`
		CreatedAt             time.Time                  `db:"created_at"`
		UpdatedAt             time.Time                  `db:"updated_at"`
		ArchivedAt            *time.Time                 `db:"archived_at"`
	}

	Documents []*Document
)

func (p Document) CursorKey(orderBy DocumentOrderField) page.CursorKey {
	switch orderBy {
	case DocumentOrderFieldCreatedAt:
		return page.NewCursorKey(p.ID, p.CreatedAt)
	case DocumentOrderFieldUpdatedAt:
		return page.NewCursorKey(p.ID, p.UpdatedAt)
	case DocumentOrderFieldTitle:
		return page.NewCursorKey(p.ID, p.Title)
	case DocumentOrderFieldDocumentType:
		return page.NewCursorKey(p.ID, p.DocumentType)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

// ReadOnly reports whether collaborators must not change the document.
func (d Document) ReadOnly() bool {
	return d.ArchivedAt != nil || d.WriteMode == DocumentWriteModeGenerated
}

func (p Document) SearchText() []string {
	return []string{p.Title}
}

// AuthorizationAttributes returns the authorization attributes for policy evaluation.
func (d *Document) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM documents WHERE id = ANY(@resource_ids::text[])`

	args := pgx.StrictNamedArgs{
		"resource_ids": resourceIDs,
	}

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

func (p *Document) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
) error {
	q := `
SELECT
    documents.id,
    documents.organization_id,
    documents.current_published_major,
    documents.current_published_minor,
    documents.write_mode,
    documents.status,
    documents.archived_at,
    documents.created_at,
    documents.updated_at,
    documents.review_frequency,
    documents.review_owner_profile_id,
    documents.next_review_date,
    documents.title,
    documents.classification,
    documents.document_type,
    documents.orientation,
    documents.content
FROM
    documents
WHERE
    %s
    AND documents.deleted_at IS NULL
    AND documents.id = @document_id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"document_id": documentID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query documents: %w", err)
	}

	document, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Document])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect document: %w", err)
	}

	*p = document

	return nil
}

func (p *Document) LoadByIDWithFilter(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
	filter *DocumentFilter,
) error {
	q := `
SELECT
    documents.id,
    documents.organization_id,
    documents.current_published_major,
    documents.current_published_minor,
    documents.write_mode,
    documents.status,
    documents.archived_at,
    documents.created_at,
    documents.updated_at,
    documents.review_frequency,
    documents.review_owner_profile_id,
    documents.next_review_date,
    documents.title,
    documents.classification,
    documents.document_type,
    documents.orientation,
    documents.content
FROM
    documents
WHERE
    %s
    AND documents.deleted_at IS NULL
    AND documents.id = @document_id
    AND %s
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.StrictNamedArgs{"document_id": documentID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query documents: %w", err)
	}

	document, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Document])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect document: %w", err)
	}

	*p = document

	return nil
}

func (p *Documents) LoadByIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentIDs []gid.GID,
) error {
	q := `
SELECT
    documents.id,
    documents.organization_id,
    documents.current_published_major,
    documents.current_published_minor,
    documents.write_mode,
    documents.status,
    documents.archived_at,
    documents.created_at,
    documents.updated_at,
    documents.review_frequency,
    documents.review_owner_profile_id,
    documents.next_review_date,
    documents.title,
    documents.classification,
    documents.document_type,
    documents.orientation,
    documents.content
FROM
    documents
WHERE
    %s
    AND documents.deleted_at IS NULL
    AND documents.id = ANY(@document_ids)
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"document_ids": documentIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query documents: %w", err)
	}

	documents, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Document])
	if err != nil {
		return fmt.Errorf("cannot collect documents: %w", err)
	}

	*p = documents

	if len(documents) != len(gid.NewSet(documentIDs...)) {
		return ErrResourceNotFound
	}

	return nil
}

func (p *Documents) CountByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	filter *DocumentFilter,
) (int, error) {
	q := `
SELECT
	COUNT(id)
FROM
    documents
WHERE
    %s
    AND deleted_at IS NULL
    AND organization_id = @organization_id
    AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.NamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot scan count: %w", err)
	}

	return count, nil
}

func (p *Documents) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[DocumentOrderField],
	filter *DocumentFilter,
) error {
	q := `
WITH base AS (
    SELECT
        documents.id,
        documents.organization_id,
        documents.current_published_major,
        documents.current_published_minor,
        documents.write_mode,
        documents.status,
        documents.archived_at,
        documents.created_at,
        documents.updated_at,
        documents.review_frequency,
        documents.review_owner_profile_id,
        documents.next_review_date,
        documents.title,
        documents.classification,
        documents.document_type,
        documents.orientation,
        documents.content
    FROM
        documents
    WHERE
        %s
        AND documents.deleted_at IS NULL
        AND documents.organization_id = @organization_id
        AND %s
)
SELECT * FROM base WHERE %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.NamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query documents: %w", err)
	}

	documents, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Document])
	if err != nil {
		return fmt.Errorf("cannot collect documents: %w", err)
	}

	*p = documents

	return nil
}

func (p *Documents) LoadPublishedByCompliancePortalID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	compliancePortalID gid.GID,
	organizationID gid.GID,
	cursor *page.Cursor[DocumentOrderField],
	filter *DocumentFilter,
) error {
	if filter == nil {
		filter = NewDocumentCompliancePortalFilter()
	}

	filter = filter.WithCompliancePortalID(compliancePortalID)

	return p.loadPublished(ctx, conn, scope, compliancePortalID, organizationID, cursor, filter)
}

func (p *Documents) loadPublished(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	compliancePortalID gid.GID,
	organizationID gid.GID,
	cursor *page.Cursor[DocumentOrderField],
	filter *DocumentFilter,
) error {
	q := `
WITH published_versions AS (
	SELECT
		dv.document_id,
		dv.title,
		dv.classification,
		dv.document_type,
		dv.orientation,
		dv.content
	FROM
		document_versions dv
		INNER JOIN documents d
			ON dv.document_id = d.id
			AND dv.major = d.current_published_major
			AND dv.minor = d.current_published_minor
			AND dv.status = @published_status
	WHERE
		d.deleted_at IS NULL
		AND d.organization_id = @organization_id
),
base AS (
	SELECT
		documents.id,
		documents.organization_id,
		documents.current_published_major,
		documents.current_published_minor,
		documents.write_mode,
		documents.status,
		documents.archived_at,
		documents.created_at,
		documents.updated_at,
		documents.review_frequency,
		documents.review_owner_profile_id,
		documents.next_review_date,
		pv.title,
		pv.classification,
		pv.document_type,
		pv.orientation,
		pv.content
	FROM
		documents
		INNER JOIN published_versions pv ON pv.document_id = documents.id
	WHERE
		%s
		AND documents.deleted_at IS NULL
		AND documents.organization_id = @organization_id
		AND %s
)
SELECT * FROM base WHERE %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.NamedArgs{
		"organization_id":  organizationID,
		"published_status": DocumentVersionStatusPublished,
	}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query published documents: %w", err)
	}

	documents, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Document])
	if err != nil {
		return fmt.Errorf("cannot collect published documents: %w", err)
	}

	*p = documents

	return nil
}

// LoadPublishedByID loads the document and replaces the live title,
// classification, type, orientation, and content with the published snapshot.
func (p *Document) LoadPublishedByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
) error {
	q := `
SELECT
	documents.id,
	documents.organization_id,
	documents.current_published_major,
	documents.current_published_minor,
	documents.write_mode,
	documents.status,
	documents.archived_at,
	documents.created_at,
	documents.updated_at,
	documents.review_frequency,
	documents.review_owner_profile_id,
	documents.next_review_date,
	dv.title,
	dv.classification,
	dv.document_type,
	dv.orientation,
	dv.content
FROM
	(
		SELECT
			id,
			tenant_id,
			organization_id,
			current_published_major,
			current_published_minor,
			write_mode,
			status,
			archived_at,
			created_at,
			updated_at,
			review_frequency,
			review_owner_profile_id,
			next_review_date
		FROM
			documents
		WHERE
			%s
			AND deleted_at IS NULL
			AND id = @document_id
	) documents
	INNER JOIN document_versions dv
		ON dv.document_id = documents.id
		AND dv.tenant_id = documents.tenant_id
		AND dv.major = documents.current_published_major
		AND dv.minor = documents.current_published_minor
		AND dv.status = @published_status
LIMIT 1
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"document_id":      documentID,
		"published_status": DocumentVersionStatusPublished,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query published document: %w", err)
	}

	document, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Document])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect published document: %w", err)
	}

	*p = document

	return nil
}

func (p Document) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    documents (
        tenant_id,
		id,
		organization_id,
		current_published_major,
		current_published_minor,
		write_mode,
		status,
		archived_at,
		title,
		classification,
		document_type,
		orientation,
		content,
		created_at,
		updated_at
    )
VALUES (
    @tenant_id,
    @document_id,
    @organization_id,
    @current_published_major,
    @current_published_minor,
    @write_mode,
    @status,
    @archived_at,
    @title,
    @classification,
    @document_type,
    @orientation,
    @content,
    @created_at,
    @updated_at
);
`

	classification := p.Classification
	if classification == "" {
		classification = DocumentClassificationConfidential
	}

	documentType := p.DocumentType
	if documentType == "" {
		documentType = DocumentTypeOther
	}

	orientation := p.Orientation
	if orientation == "" {
		orientation = DocumentVersionOrientationPortrait
	}

	args := pgx.StrictNamedArgs{
		"tenant_id":               scope.GetTenantID(),
		"document_id":             p.ID,
		"organization_id":         p.OrganizationID,
		"current_published_major": p.CurrentPublishedMajor,
		"current_published_minor": p.CurrentPublishedMinor,
		"write_mode":              p.WriteMode,
		"status":                  p.Status,
		"archived_at":             p.ArchivedAt,
		"title":                   p.Title,
		"classification":          classification,
		"document_type":           documentType,
		"orientation":             orientation,
		"content":                 p.Content,
		"created_at":              p.CreatedAt,
		"updated_at":              p.UpdatedAt,
	}
	_, err := conn.Exec(ctx, q, args)

	return err
}

func (p Document) SoftDelete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE documents SET deleted_at = @deleted_at WHERE %s AND id = @document_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"document_id": p.ID, "deleted_at": time.Now()}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)

	return err
}

func (p *Document) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE
	documents
SET
	current_published_major = @current_published_major,
	current_published_minor = @current_published_minor,
	status = @status,
	archived_at = @archived_at,
	title = @title,
	classification = @classification,
	document_type = @document_type,
	orientation = @orientation,
	updated_at = @updated_at
WHERE
	%s
	AND id = @document_id
	AND deleted_at IS NULL
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"document_id":             p.ID,
		"updated_at":              time.Now(),
		"current_published_major": p.CurrentPublishedMajor,
		"current_published_minor": p.CurrentPublishedMinor,
		"status":                  p.Status,
		"archived_at":             p.ArchivedAt,
		"title":                   p.Title,
		"classification":          p.Classification,
		"document_type":           p.DocumentType,
		"orientation":             p.Orientation,
	}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update document: %w", err)
	}

	return nil
}

// UpdateReviewCycle writes the review frequency, review owner and next
// review date, and leaves the rest of the row untouched. Update does not
// write them, so a save of a row read earlier cannot undo a review.
func (p *Document) UpdateReviewCycle(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE
	documents
SET
	review_frequency = @review_frequency,
	review_owner_profile_id = @review_owner_profile_id,
	next_review_date = @next_review_date,
	updated_at = @updated_at
WHERE
	%s
	AND id = @document_id
	AND deleted_at IS NULL
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"document_id":             p.ID,
		"review_frequency":        p.ReviewFrequency,
		"review_owner_profile_id": p.ReviewOwnerProfileID,
		"next_review_date":        p.NextReviewDate,
		"updated_at":              time.Now(),
	}
	maps.Copy(args, scope.SQLArguments())

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot update document review cycle: %w", err)
	}

	return nil
}

// UpdateNextReviewDate writes the next review date alone, for a review or a
// publication that moves it.
func (p *Document) UpdateNextReviewDate(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE
	documents
SET
	next_review_date = @next_review_date,
	updated_at = @updated_at
WHERE
	%s
	AND id = @document_id
	AND deleted_at IS NULL
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"document_id":      p.ID,
		"next_review_date": p.NextReviewDate,
		"updated_at":       time.Now(),
	}
	maps.Copy(args, scope.SQLArguments())

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot update document next review date: %w", err)
	}

	return nil
}

// UpdateContent writes the live projection and leaves metadata, publication
// pointers, and archived_at untouched. An archive that landed after the
// caller read the row stays archived.
func (p *Document) UpdateContent(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE
	documents
SET
	content = @content,
	updated_at = @updated_at
WHERE
	%s
	AND id = @document_id
	AND deleted_at IS NULL
	AND archived_at IS NULL
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"document_id": p.ID,
		"content":     p.Content,
		"updated_at":  time.Now(),
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update document content: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (p *Documents) CountByControlID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	controlID gid.GID,
	filter *DocumentFilter,
) (int, error) {
	q := `
WITH scoped_documents AS (
	SELECT *
	FROM documents
	WHERE %s
		AND deleted_at IS NULL
		AND %s
)
SELECT COUNT(scoped_documents.id)
FROM scoped_documents
INNER JOIN controls_documents cp ON scoped_documents.id = cp.document_id
WHERE cp.control_id = @control_id
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.NamedArgs{"control_id": controlID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot scan count: %w", err)
	}

	return count, nil
}

func (p *Documents) LoadByControlID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	controlID gid.GID,
	cursor *page.Cursor[DocumentOrderField],
	filter *DocumentFilter,
) error {
	q := `
WITH scoped_documents AS (
	SELECT *
	FROM documents
	WHERE %s
		AND deleted_at IS NULL
		AND %s
),
base AS (
	SELECT
		sd.id,
		sd.organization_id,
		sd.current_published_major,
		sd.current_published_minor,
		sd.write_mode,
		sd.status,
		sd.archived_at,
		sd.created_at,
		sd.updated_at,
		sd.review_frequency,
		sd.review_owner_profile_id,
		sd.next_review_date,
		sd.title,
		sd.classification,
		sd.document_type,
		sd.orientation,
		sd.content
	FROM scoped_documents sd
	INNER JOIN controls_documents cp ON sd.id = cp.document_id
	WHERE cp.control_id = @control_id
)
SELECT * FROM base WHERE %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.NamedArgs{"control_id": controlID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query documents: %w", err)
	}

	documents, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Document])
	if err != nil {
		return fmt.Errorf("cannot collect documents: %w", err)
	}

	*p = documents

	return nil
}

func (p *Documents) CountByRiskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	riskID gid.GID,
	filter *DocumentFilter,
) (int, error) {
	q := `
WITH scoped_documents AS (
	SELECT *
	FROM documents
	WHERE %s
		AND deleted_at IS NULL
		AND %s
)
SELECT COUNT(scoped_documents.id)
FROM scoped_documents
INNER JOIN risks_documents rp ON scoped_documents.id = rp.document_id
WHERE rp.risk_id = @risk_id
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.NamedArgs{"risk_id": riskID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot scan count: %w", err)
	}

	return count, nil
}

func (p *Documents) LoadByRiskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	riskID gid.GID,
	cursor *page.Cursor[DocumentOrderField],
	filter *DocumentFilter,
) error {
	q := `
WITH scoped_documents AS (
	SELECT *
	FROM documents
	WHERE %s
		AND deleted_at IS NULL
		AND %s
),
base AS (
	SELECT
		sd.id,
		sd.organization_id,
		sd.current_published_major,
		sd.current_published_minor,
		sd.write_mode,
		sd.status,
		sd.archived_at,
		sd.created_at,
		sd.updated_at,
		sd.review_frequency,
		sd.review_owner_profile_id,
		sd.next_review_date,
		sd.title,
		sd.classification,
		sd.document_type,
		sd.orientation,
		sd.content
	FROM scoped_documents sd
	INNER JOIN risks_documents rp ON sd.id = rp.document_id
	WHERE rp.risk_id = @risk_id
)
SELECT * FROM base WHERE %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.NamedArgs{"risk_id": riskID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query documents: %w", err)
	}

	documents, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Document])
	if err != nil {
		return fmt.Errorf("cannot collect documents: %w", err)
	}

	*p = documents

	return nil
}

func (p *Documents) CountByInternalControlID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	internalControlID gid.GID,
	filter *DocumentFilter,
) (int, error) {
	q := `
WITH scoped_documents AS (
	SELECT *
	FROM documents
	WHERE %s
		AND deleted_at IS NULL
		AND %s
)
SELECT COUNT(scoped_documents.id)
FROM scoped_documents
INNER JOIN internal_controls_documents md ON scoped_documents.id = md.document_id
WHERE md.internal_control_id = @internal_control_id
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.NamedArgs{"internal_control_id": internalControlID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot scan count: %w", err)
	}

	return count, nil
}

func (p *Documents) LoadByInternalControlID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	internalControlID gid.GID,
	cursor *page.Cursor[DocumentOrderField],
	filter *DocumentFilter,
) error {
	q := `
WITH scoped_documents AS (
	SELECT *
	FROM documents
	WHERE %s
		AND deleted_at IS NULL
		AND %s
),
base AS (
	SELECT
		sd.id,
		sd.organization_id,
		sd.current_published_major,
		sd.current_published_minor,
		sd.write_mode,
		sd.status,
		sd.archived_at,
		sd.created_at,
		sd.updated_at,
		sd.review_frequency,
		sd.review_owner_profile_id,
		sd.next_review_date,
		sd.title,
		sd.classification,
		sd.document_type,
		sd.orientation,
		sd.content
	FROM scoped_documents sd
	INNER JOIN internal_controls_documents md ON sd.id = md.document_id
	WHERE md.internal_control_id = @internal_control_id
)
SELECT * FROM base WHERE %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.NamedArgs{"internal_control_id": internalControlID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query documents: %w", err)
	}

	documents, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Document])
	if err != nil {
		return fmt.Errorf("cannot collect documents: %w", err)
	}

	*p = documents

	return nil
}

func (p *Documents) BulkSoftDelete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE documents SET deleted_at = @deleted_at WHERE %s AND id = ANY(@document_ids)
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	ids := make([]gid.GID, len(*p))
	for i, doc := range *p {
		ids[i] = doc.ID
	}

	args := pgx.StrictNamedArgs{
		"document_ids": ids,
		"deleted_at":   time.Now()}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)

	return err
}

func (p *Documents) BulkArchive(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
) error {
	q := `
UPDATE documents
SET status = 'ARCHIVED', archived_at = @archived_at, updated_at = @updated_at
WHERE %s AND id = ANY(@document_ids)
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	ids := make([]gid.GID, len(*p))
	for i, doc := range *p {
		ids[i] = doc.ID
	}

	now := time.Now()
	args := pgx.StrictNamedArgs{
		"document_ids": ids,
		"archived_at":  now,
		"updated_at":   now,
	}
	maps.Copy(args, scope.SQLArguments())

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot bulk archive documents: %w", err)
	}

	return nil
}

func (p *Documents) BulkUnarchive(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
) error {
	q := `
UPDATE documents SET status = 'ACTIVE', archived_at = NULL, updated_at = @updated_at WHERE %s AND id = ANY(@document_ids)
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	ids := make([]gid.GID, len(*p))
	for i, doc := range *p {
		ids[i] = doc.ID
	}

	args := pgx.StrictNamedArgs{
		"document_ids": ids,
		"updated_at":   time.Now(),
	}
	maps.Copy(args, scope.SQLArguments())

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot bulk unarchive documents: %w", err)
	}

	return nil
}

func (p *Document) IsLastSignableVersionSignedByUserEmail(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
	userEmail mail.Addr,
) (bool, error) {
	q := `
WITH max_signable_major AS (
	SELECT MAX(dv.major) AS major
	FROM document_versions dv
	INNER JOIN document_version_signatures dvs ON dvs.document_version_id = dv.id
	INNER JOIN iam_membership_profiles p ON dvs.signed_by_profile_id = p.id
	INNER JOIN identities i ON p.identity_id = i.id
	WHERE dv.document_id = @document_id
		AND i.email_address = @user_email::CITEXT
),
last_signable_version AS (
	SELECT
		d.id AS document_id,
		d.tenant_id,
		dv.major,
		dvs.state
	FROM documents d
	INNER JOIN document_versions dv ON dv.document_id = d.id
	INNER JOIN max_signable_major msm ON dv.major = msm.major
	INNER JOIN document_version_signatures dvs ON dvs.document_version_id = dv.id
	INNER JOIN iam_membership_profiles p ON dvs.signed_by_profile_id = p.id
	INNER JOIN identities i ON p.identity_id = i.id
	WHERE d.id = @document_id
		AND i.email_address = @user_email::CITEXT
)
SELECT EXISTS (
	SELECT 1
	FROM last_signable_version
	WHERE %s
		AND state = 'SIGNED'
) AS signed
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"document_id": documentID,
		"user_email":  userEmail,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return false, fmt.Errorf("cannot query document signed status: %w", err)
	}

	signed, err := pgx.CollectOneRow(rows, pgx.RowTo[bool])
	if err != nil {
		return false, fmt.Errorf("cannot collect signed status: %w", err)
	}

	return signed, nil
}

func (p *Document) GetViewerApprovalStateForLastVersion(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
	identityID gid.GID,
) (DocumentVersionApprovalDecisionState, error) {
	q := `
WITH viewer_decision AS (
	SELECT
		dvad.tenant_id,
		dvad.state,
		dv.major,
		dvaq.created_at AS quorum_created_at
	FROM documents d
	INNER JOIN document_versions dv ON dv.document_id = d.id
	INNER JOIN document_version_approval_quorums dvaq ON dvaq.version_id = dv.id
	INNER JOIN document_version_approval_decisions dvad ON dvad.quorum_id = dvaq.id
	INNER JOIN iam_membership_profiles p ON dvad.approver_id = p.id
	WHERE d.id = @document_id
		AND p.identity_id = @identity_id
)
SELECT state
FROM viewer_decision
WHERE %s
ORDER BY major DESC, quorum_created_at DESC
LIMIT 1
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"document_id": documentID,
		"identity_id": identityID,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return "", fmt.Errorf("cannot query document approval state: %w", err)
	}

	state, err := pgx.CollectOneRow(rows, pgx.RowTo[DocumentVersionApprovalDecisionState])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}

		return "", fmt.Errorf("cannot collect approval state: %w", err)
	}

	return state, nil
}
