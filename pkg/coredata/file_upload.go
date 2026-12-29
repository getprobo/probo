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
)

type (
	// FileUpload is a file whose bytes arrive separately from the request
	// that asked for them. FileKey is set once the bytes are stored, and
	// FileID once the upload has become a File.
	FileUpload struct {
		ID                 gid.GID          `db:"id"`
		OrganizationID     gid.GID          `db:"organization_id"`
		IdentityID         gid.GID          `db:"identity_id"`
		HashedToken        []byte           `db:"hashed_token"`
		RequestFingerprint []byte           `db:"request_fingerprint"`
		Status             FileUploadStatus `db:"status"`
		FileName           string           `db:"file_name"`
		MimeType           string           `db:"mime_type"`
		FileSize           int64            `db:"file_size"`
		SHA256Digest       []byte           `db:"sha256_digest"`
		BucketName         string           `db:"bucket_name"`
		FileKey            *string          `db:"file_key"`
		FileID             *gid.GID         `db:"file_id"`
		ExpiresAt          time.Time        `db:"expires_at"`
		CreatedAt          time.Time        `db:"created_at"`
		UpdatedAt          time.Time        `db:"updated_at"`
	}

	FileUploads []*FileUpload
)

// AuthorizationAttributes returns the authorization attributes for policy evaluation.
func (u *FileUpload) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM file_uploads WHERE id = ANY(@resource_ids::text[])`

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

func (u *FileUpload) LoadByHashedToken(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	hashedToken []byte,
) error {
	q := `
SELECT
    id,
    organization_id,
    identity_id,
    hashed_token,
    request_fingerprint,
    status,
    file_name,
    mime_type,
    file_size,
    sha256_digest,
    bucket_name,
    file_key,
    file_id,
    expires_at,
    created_at,
    updated_at
FROM
    file_uploads
WHERE
    %s
    AND hashed_token = @hashed_token
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"hashed_token": hashedToken}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query file upload: %w", err)
	}

	upload, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[FileUpload])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect file upload: %w", err)
	}

	*u = upload

	return nil
}

func (u *FileUpload) LoadByHashedTokenForUpdate(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	hashedToken []byte,
) error {
	q := `
SELECT
    id,
    organization_id,
    identity_id,
    hashed_token,
    request_fingerprint,
    status,
    file_name,
    mime_type,
    file_size,
    sha256_digest,
    bucket_name,
    file_key,
    file_id,
    expires_at,
    created_at,
    updated_at
FROM
    file_uploads
WHERE
    %s
    AND hashed_token = @hashed_token
LIMIT 1
FOR UPDATE;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"hashed_token": hashedToken}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query file upload: %w", err)
	}

	upload, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[FileUpload])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect file upload: %w", err)
	}

	*u = upload

	return nil
}

// LoadByIDForUpdate loads an upload by ID and locks its row until the
// transaction ends.
func (u *FileUpload) LoadByIDForUpdate(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	uploadID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    identity_id,
    hashed_token,
    request_fingerprint,
    status,
    file_name,
    mime_type,
    file_size,
    sha256_digest,
    bucket_name,
    file_key,
    file_id,
    expires_at,
    created_at,
    updated_at
FROM
    file_uploads
WHERE
    %s
    AND id = @upload_id
LIMIT 1
FOR UPDATE;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"upload_id": uploadID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query file upload: %w", err)
	}

	upload, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[FileUpload])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect file upload: %w", err)
	}

	*u = upload

	return nil
}

// LoadExpired loads up to limit uploads that expired before the given time,
// oldest first.
func (u *FileUploads) LoadExpired(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	before time.Time,
	limit int,
) error {
	q := `
SELECT
    id,
    organization_id,
    identity_id,
    hashed_token,
    request_fingerprint,
    status,
    file_name,
    mime_type,
    file_size,
    sha256_digest,
    bucket_name,
    file_key,
    file_id,
    expires_at,
    created_at,
    updated_at
FROM
    file_uploads
WHERE
    %s
    AND expires_at < @before
ORDER BY
    expires_at ASC
LIMIT @limit;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"before": before,
		"limit":  limit,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query expired file uploads: %w", err)
	}

	uploads, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[FileUpload])
	if err != nil {
		return fmt.Errorf("cannot collect expired file uploads: %w", err)
	}

	*u = uploads

	return nil
}

func (u *FileUpload) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO file_uploads (
    id,
    tenant_id,
    organization_id,
    identity_id,
    hashed_token,
    request_fingerprint,
    status,
    file_name,
    mime_type,
    file_size,
    sha256_digest,
    bucket_name,
    file_key,
    file_id,
    expires_at,
    created_at,
    updated_at
) VALUES (
    @id,
    @tenant_id,
    @organization_id,
    @identity_id,
    @hashed_token,
    @request_fingerprint,
    @status,
    @file_name,
    @mime_type,
    @file_size,
    @sha256_digest,
    @bucket_name,
    @file_key,
    @file_id,
    @expires_at,
    @created_at,
    @updated_at
)
`

	args := pgx.StrictNamedArgs{
		"id":                  u.ID,
		"tenant_id":           scope.GetTenantID(),
		"organization_id":     u.OrganizationID,
		"identity_id":         u.IdentityID,
		"hashed_token":        u.HashedToken,
		"request_fingerprint": u.RequestFingerprint,
		"status":              u.Status,
		"file_name":           u.FileName,
		"mime_type":           u.MimeType,
		"file_size":           u.FileSize,
		"sha256_digest":       u.SHA256Digest,
		"bucket_name":         u.BucketName,
		"file_key":            u.FileKey,
		"file_id":             u.FileID,
		"expires_at":          u.ExpiresAt,
		"created_at":          u.CreatedAt,
		"updated_at":          u.UpdatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert file upload: %w", err)
	}

	return nil
}

func (u *FileUpload) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE file_uploads
SET
    status = @status,
    file_key = @file_key,
    file_id = @file_id,
    updated_at = @updated_at
WHERE
    %s
    AND id = @id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":         u.ID,
		"status":     u.Status,
		"file_key":   u.FileKey,
		"file_id":    u.FileID,
		"updated_at": u.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update file upload: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (u *FileUpload) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
DELETE FROM file_uploads
WHERE
    %s
    AND id = @id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": u.ID}
	maps.Copy(args, scope.SQLArguments())

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot delete file upload: %w", err)
	}

	return nil
}
