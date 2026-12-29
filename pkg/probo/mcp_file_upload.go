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

package probo

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jackc/pgx/v5"
	"go.gearno.de/crypto/uuid"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

const (
	mcpUploadStatusPending    = "pending"
	mcpUploadStatusUploaded   = "uploaded"
	mcpUploadStatusFinalizing = "finalizing"
	mcpUploadStatusCompleted  = "completed"
)

var (
	ErrMCPUploadNotFound     = errors.New("upload state not found or expired")
	ErrMCPUploadNotReady     = errors.New("file has not been uploaded to target yet")
	ErrMCPUploadInProgress   = errors.New("upload finalization already in progress")
	ErrMCPUploadArgsMismatch = errors.New("retry arguments do not match original upload request")
	ErrMCPUploadConsumed     = errors.New("upload target has already been consumed")
)

type (
	MCPUploadCreateRequest struct {
		IdentityID      gid.GID
		OrganizationID  gid.GID
		FileID          string
		FileName        string
		MIMEType        string
		ExpectedSize    int64
		DigestAlgorithm *string
		DigestValue     *string
		ExpiresAt       time.Time
	}

	MCPUploadRecord struct {
		Token             string
		IdentityID        gid.GID
		OrganizationID    gid.GID
		FileID            string
		FileName          string
		MIMEType          string
		ExpectedSize      int64
		DigestAlgorithm   *string
		DigestValue       *string
		StagingKey        string
		Status            string
		CompletedFileID   *gid.GID
		CompletedFileName *string
		CompletedMIMEType *string
		CompletedFileSize *int64
		ExpiresAt         time.Time
	}

	MCPUploadCompleted struct {
		ID       gid.GID
		FileName string
		MIMEType string
		Size     int
	}
)

func (s FileService) CreateMCPUpload(
	ctx context.Context,
	req MCPUploadCreateRequest,
) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("cannot generate upload token: %w", err)
	}

	token := base64.RawURLEncoding.EncodeToString(buf)

	keyUUID, err := uuid.NewV7()
	if err != nil {
		return "", fmt.Errorf("cannot generate staging key: %w", err)
	}

	stagingKey := "mcp-uploads/" + keyUUID.String()
	now := time.Now()

	err = s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			_, err := conn.Exec(
				ctx,
				`DELETE FROM mcp_file_uploads WHERE expires_at < @now`,
				pgx.NamedArgs{"now": now},
			)
			if err != nil {
				return fmt.Errorf("cannot prune expired mcp uploads: %w", err)
			}

			q := `
INSERT INTO mcp_file_uploads (
	token,
	identity_id,
	organization_id,
	file_id,
	file_name,
	mime_type,
	expected_size,
	expected_digest_algorithm,
	expected_digest_value,
	staging_key,
	status,
	expires_at,
	created_at,
	updated_at
) VALUES (
	@token,
	@identity_id,
	@organization_id,
	@file_id,
	@file_name,
	@mime_type,
	@expected_size,
	@expected_digest_algorithm,
	@expected_digest_value,
	@staging_key,
	@status,
	@expires_at,
	@created_at,
	@updated_at
)`

			_, err = conn.Exec(
				ctx,
				q,
				pgx.NamedArgs{
					"token":                     token,
					"identity_id":               req.IdentityID,
					"organization_id":           req.OrganizationID,
					"file_id":                   req.FileID,
					"file_name":                 req.FileName,
					"mime_type":                 req.MIMEType,
					"expected_size":             req.ExpectedSize,
					"expected_digest_algorithm": req.DigestAlgorithm,
					"expected_digest_value":     req.DigestValue,
					"staging_key":               stagingKey,
					"status":                    mcpUploadStatusPending,
					"expires_at":                req.ExpiresAt,
					"created_at":                now,
					"updated_at":                now,
				},
			)
			if err != nil {
				return fmt.Errorf("cannot insert mcp upload: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s FileService) StageMCPUploadPayload(
	ctx context.Context,
	token string,
	identityID gid.GID,
	payload []byte,
	verifyDigest func(payload []byte, alg, val *string) error,
) error {
	var record MCPUploadRecord

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return loadMCPUpload(ctx, conn, token, identityID, false, &record)
		},
	)
	if err != nil {
		return err
	}

	if record.Status != mcpUploadStatusPending {
		return ErrMCPUploadConsumed
	}

	if record.ExpectedSize > 0 && int64(len(payload)) != record.ExpectedSize {
		return fmt.Errorf("uploaded size %d does not match declared size %d", len(payload), record.ExpectedSize)
	}

	if err := verifyDigest(payload, record.DigestAlgorithm, record.DigestValue); err != nil {
		return err
	}

	_, err = s.svc.s3.PutObject(
		ctx,
		&s3.PutObjectInput{
			Bucket:      &s.svc.bucket,
			Key:         &record.StagingKey,
			Body:        bytes.NewReader(payload),
			ContentType: &record.MIMEType,
		},
	)
	if err != nil {
		return fmt.Errorf("cannot stage mcp upload in S3: %w", err)
	}

	return s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			tag, err := conn.Exec(
				ctx,
				`UPDATE mcp_file_uploads
				 SET status = @status, updated_at = @now
				 WHERE token = @token
				   AND identity_id = @identity_id
				   AND status = @pending
				   AND expires_at > @now`,
				pgx.NamedArgs{
					"status":      mcpUploadStatusUploaded,
					"now":         time.Now(),
					"token":       token,
					"identity_id": identityID,
					"pending":     mcpUploadStatusPending,
				},
			)
			if err != nil {
				return fmt.Errorf("cannot mark mcp upload staged: %w", err)
			}

			if tag.RowsAffected() == 0 {
				return ErrMCPUploadConsumed
			}

			return nil
		},
	)
}

func (s FileService) ClaimMCPUploadForFinalization(
	ctx context.Context,
	token string,
	identityID gid.GID,
	orgID gid.GID,
	fileID string,
	fileName string,
	mimeType string,
	size int64,
	digestAlg *string,
	digestVal *string,
) (record *MCPUploadRecord, completed *MCPUploadCompleted, payload []byte, err error) {
	var claimed MCPUploadRecord

	err = s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			if err := loadMCPUpload(ctx, conn, token, identityID, true, &claimed); err != nil {
				return err
			}

			if !mcpUploadMatches(&claimed, orgID, fileID, fileName, mimeType, size, digestAlg, digestVal) {
				return ErrMCPUploadArgsMismatch
			}

			if claimed.Status == mcpUploadStatusCompleted &&
				claimed.CompletedFileID != nil &&
				claimed.CompletedFileName != nil &&
				claimed.CompletedMIMEType != nil &&
				claimed.CompletedFileSize != nil {
				completed = &MCPUploadCompleted{
					ID:       *claimed.CompletedFileID,
					FileName: *claimed.CompletedFileName,
					MIMEType: *claimed.CompletedMIMEType,
					Size:     int(*claimed.CompletedFileSize),
				}

				return nil
			}

			if claimed.Status == mcpUploadStatusFinalizing {
				return ErrMCPUploadInProgress
			}

			if claimed.Status != mcpUploadStatusUploaded {
				return ErrMCPUploadNotReady
			}

			_, err := conn.Exec(
				ctx,
				`UPDATE mcp_file_uploads SET status = @status, updated_at = @now WHERE token = @token`,
				pgx.NamedArgs{
					"status": mcpUploadStatusFinalizing,
					"now":    time.Now(),
					"token":  token,
				},
			)
			if err != nil {
				return fmt.Errorf("cannot claim mcp upload: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, nil, err
	}

	if completed != nil {
		return nil, completed, nil, nil
	}

	obj, err := s.svc.s3.GetObject(
		ctx,
		&s3.GetObjectInput{
			Bucket: &s.svc.bucket,
			Key:    &claimed.StagingKey,
		},
	)
	if err != nil {
		_ = s.ReleaseMCPUploadFinalization(ctx, token)

		return nil, nil, nil, fmt.Errorf("cannot read staged mcp upload from S3: %w", err)
	}

	defer func() { _ = obj.Body.Close() }()

	data, err := io.ReadAll(io.LimitReader(obj.Body, AttachmentMaxFileSize()+1))
	if err != nil {
		_ = s.ReleaseMCPUploadFinalization(ctx, token)

		return nil, nil, nil, fmt.Errorf("cannot read staged mcp upload body: %w", err)
	}

	return &claimed, nil, data, nil
}

func (s FileService) ReleaseMCPUploadFinalization(ctx context.Context, token string) error {
	return s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			_, err := conn.Exec(
				ctx,
				`UPDATE mcp_file_uploads
				 SET status = @uploaded, updated_at = @now
				 WHERE token = @token AND status = @finalizing`,
				pgx.NamedArgs{
					"uploaded":   mcpUploadStatusUploaded,
					"finalizing": mcpUploadStatusFinalizing,
					"now":        time.Now(),
					"token":      token,
				},
			)
			if err != nil {
				return fmt.Errorf("cannot release mcp upload finalization: %w", err)
			}

			return nil
		},
	)
}

func (s FileService) MarkMCPUploadCompleted(
	ctx context.Context,
	token string,
	stagingKey string,
	out MCPUploadCompleted,
) error {
	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			_, err := conn.Exec(
				ctx,
				`UPDATE mcp_file_uploads
				 SET status = @completed,
				     completed_file_id = @file_id,
				     completed_file_name = @file_name,
				     completed_mime_type = @mime_type,
				     completed_file_size = @file_size,
				     updated_at = @now
				 WHERE token = @token`,
				pgx.NamedArgs{
					"completed": mcpUploadStatusCompleted,
					"file_id":   out.ID,
					"file_name": out.FileName,
					"mime_type": out.MIMEType,
					"file_size": int64(out.Size),
					"now":       time.Now(),
					"token":     token,
				},
			)
			if err != nil {
				return fmt.Errorf("cannot mark mcp upload completed: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return err
	}

	if stagingKey != "" {
		_, _ = s.svc.s3.DeleteObject(
			ctx,
			&s3.DeleteObjectInput{
				Bucket: &s.svc.bucket,
				Key:    &stagingKey,
			},
		)
	}

	return nil
}

func loadMCPUpload(
	ctx context.Context,
	conn pg.Querier,
	token string,
	identityID gid.GID,
	forUpdate bool,
	dest *MCPUploadRecord,
) error {
	q := `
SELECT
	token,
	identity_id,
	organization_id,
	file_id,
	file_name,
	mime_type,
	expected_size,
	expected_digest_algorithm,
	expected_digest_value,
	staging_key,
	status,
	completed_file_id,
	completed_file_name,
	completed_mime_type,
	completed_file_size,
	expires_at
FROM mcp_file_uploads
WHERE token = @token
  AND identity_id = @identity_id
  AND expires_at > @now`
	if forUpdate {
		q += ` FOR UPDATE`
	}

	err := conn.QueryRow(
		ctx,
		q,
		pgx.NamedArgs{
			"token":       token,
			"identity_id": identityID,
			"now":         time.Now(),
		},
	).Scan(
		&dest.Token,
		&dest.IdentityID,
		&dest.OrganizationID,
		&dest.FileID,
		&dest.FileName,
		&dest.MIMEType,
		&dest.ExpectedSize,
		&dest.DigestAlgorithm,
		&dest.DigestValue,
		&dest.StagingKey,
		&dest.Status,
		&dest.CompletedFileID,
		&dest.CompletedFileName,
		&dest.CompletedMIMEType,
		&dest.CompletedFileSize,
		&dest.ExpiresAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMCPUploadNotFound
		}

		return fmt.Errorf("cannot load mcp upload: %w", err)
	}

	return nil
}

func mcpUploadMatches(
	entry *MCPUploadRecord,
	orgID gid.GID,
	fileID string,
	fileName string,
	mimeType string,
	size int64,
	digestAlg *string,
	digestVal *string,
) bool {
	if entry.OrganizationID != orgID ||
		entry.FileID != fileID ||
		entry.FileName != fileName ||
		entry.MIMEType != mimeType ||
		entry.ExpectedSize != size {
		return false
	}

	return equalStringPtr(entry.DigestAlgorithm, digestAlg) && equalStringPtr(entry.DigestValue, digestVal)
}

func equalStringPtr(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}

	return *a == *b
}
