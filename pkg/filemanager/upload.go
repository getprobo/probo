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

package filemanager

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"time"

	"go.gearno.de/crypto/uuid"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/hash"
	"go.probo.inc/probo/pkg/crypto/rand"
	"go.probo.inc/probo/pkg/gid"
)

const (
	uploadTokenBytes       = 32
	expiredUploadBatchSize = 100
)

var (
	// ErrUploadNotFound covers unknown and expired tokens, and tokens presented
	// by an identity other than the one that created the upload.
	ErrUploadNotFound        = errors.New("file upload not found or expired")
	ErrUploadRequestMismatch = errors.New("request does not match the original file upload request")
	ErrUploadNotReceived     = errors.New("file has not been uploaded yet")
	ErrUploadAlreadyReceived = errors.New("file has already been uploaded")
	ErrUploadSizeMismatch    = errors.New("uploaded size does not match the declared size")
	ErrUploadDigestMismatch  = errors.New("uploaded content does not match the declared digest")
	ErrUploadBodyRead        = errors.New("cannot read uploaded content")
)

type (
	// CreateUploadRequest declares a file whose bytes arrive separately, after
	// the request that asked for them. The caller validates the name, type
	// and size against its own rules before calling CreateUpload.
	CreateUploadRequest struct {
		OrganizationID gid.GID
		IdentityID     gid.GID
		FileName       string
		MimeType       string
		FileSize       int64
		SHA256Digest   []byte
		// RequestFingerprint identifies the caller's request.
		// CompleteUpload rejects a different one.
		RequestFingerprint []byte
		ExpiresAt          time.Time
	}

	// OpenedUpload holds the verified metadata and stored bytes of a received
	// upload. The caller must close Body when done.
	OpenedUpload struct {
		OrganizationID gid.GID
		FileName       string
		MimeType       string
		FileSize       int64
		Body           io.ReadCloser
	}

	uploadBodyReader struct {
		r   io.Reader
		n   int64
		err error
	}
)

// CreateUpload records a pending upload and returns its single-use token. Only
// the token's hash is stored. ReceiveUpload then stores the bytes sent with
// that token, and CompleteUpload turns them into a coredata.File. State lives in
// Postgres and object storage, so any probod instance can serve each step.
func (s *Service) CreateUpload(
	ctx context.Context,
	scope coredata.Scoper,
	req CreateUploadRequest,
) (string, error) {
	token := rand.MustHexString(uploadTokenBytes)
	now := time.Now()

	upload := &coredata.FileUpload{
		OrganizationID:     req.OrganizationID,
		IdentityID:         req.IdentityID,
		HashedToken:        hash.SHA256String(token),
		RequestFingerprint: req.RequestFingerprint,
		Status:             coredata.FileUploadStatusPending,
		FileName:           req.FileName,
		MimeType:           req.MimeType,
		FileSize:           req.FileSize,
		SHA256Digest:       req.SHA256Digest,
		BucketName:         s.bucket,
		ExpiresAt:          req.ExpiresAt,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, req.OrganizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			if err := upload.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert file upload: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return "", err
	}

	return token, nil
}

// ReceiveUpload stores the bytes of a pending upload. It reads at most one byte
// more than the declared size.
func (s *Service) ReceiveUpload(
	ctx context.Context,
	token string,
	identityID gid.GID,
	body io.Reader,
) error {
	hashedToken := hash.SHA256String(token)

	// The token is the only thing the client presents, so the tenant is
	// unknown until the upload is loaded.
	noScope := coredata.NewNoScope()
	upload := &coredata.FileUpload{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := upload.LoadByHashedToken(ctx, conn, noScope, hashedToken); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrUploadNotFound
				}

				return fmt.Errorf("cannot load file upload: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return err
	}

	if err := checkUploadReceivable(upload, identityID); err != nil {
		return err
	}

	// Each attempt writes its own object. A shared key would let a slow
	// duplicate request overwrite bytes that were already verified.
	object := uploadedFile(upload, uuid.MustNewV7().String())

	if err := s.storeUpload(ctx, upload, object, body); err != nil {
		s.deleteUnreferencedObject(ctx, object)

		return err
	}

	err = s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			locked := &coredata.FileUpload{}
			if err := locked.LoadByHashedTokenForUpdate(ctx, tx, noScope, hashedToken); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrUploadNotFound
				}

				return fmt.Errorf("cannot lock file upload: %w", err)
			}

			if err := checkUploadReceivable(locked, identityID); err != nil {
				return err
			}

			locked.Status = coredata.FileUploadStatusReceived
			locked.FileKey = &object.FileKey
			locked.UpdatedAt = time.Now()

			if err := locked.Update(ctx, tx, noScope); err != nil {
				return fmt.Errorf("cannot mark file upload as received: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		s.deleteUnreferencedObject(ctx, object)

		return err
	}

	return nil
}

// CompleteUpload turns a received upload into a file. The file row and the
// upload status commit together, so repeating the call returns the same file.
func (s *Service) CompleteUpload(
	ctx context.Context,
	scope coredata.Scoper,
	token string,
	identityID gid.GID,
	requestFingerprint []byte,
) (*coredata.File, error) {
	var file *coredata.File

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			upload := &coredata.FileUpload{}
			if err := upload.LoadByHashedTokenForUpdate(ctx, tx, scope, hash.SHA256String(token)); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrUploadNotFound
				}

				return fmt.Errorf("cannot load file upload: %w", err)
			}

			now := time.Now()

			if upload.IdentityID != identityID || !now.Before(upload.ExpiresAt) {
				return ErrUploadNotFound
			}

			if !bytes.Equal(upload.RequestFingerprint, requestFingerprint) {
				return ErrUploadRequestMismatch
			}

			if upload.FileID != nil {
				file = &coredata.File{}
				if err := file.LoadByID(ctx, tx, scope, *upload.FileID); err != nil {
					return fmt.Errorf("cannot load completed file: %w", err)
				}

				return nil
			}

			if upload.FileKey == nil {
				return ErrUploadNotReceived
			}

			file = uploadedFile(upload, *upload.FileKey)
			file.ID = gid.New(scope.GetTenantID(), coredata.FileEntityType)
			file.Visibility = coredata.FileVisibilityPrivate
			file.CreatedAt = now
			file.UpdatedAt = now

			if err := file.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert file: %w", err)
			}

			upload.Status = coredata.FileUploadStatusCompleted
			upload.FileID = &file.ID
			upload.UpdatedAt = now

			if err := upload.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot complete file upload: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return file, nil
}

// OpenUpload validates a received upload and opens its stored bytes for
// reading. Call ConsumeUpload once the bytes have been processed.
func (s *Service) OpenUpload(
	ctx context.Context,
	scope coredata.Scoper,
	token string,
	identityID gid.GID,
	requestFingerprint []byte,
) (*OpenedUpload, error) {
	upload := &coredata.FileUpload{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := upload.LoadByHashedToken(ctx, conn, scope, hash.SHA256String(token)); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrUploadNotFound
				}

				return fmt.Errorf("cannot load file upload: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	if upload.IdentityID != identityID || !time.Now().Before(upload.ExpiresAt) {
		return nil, ErrUploadNotFound
	}

	if !bytes.Equal(upload.RequestFingerprint, requestFingerprint) {
		return nil, ErrUploadRequestMismatch
	}

	if upload.FileKey == nil {
		return nil, ErrUploadNotReceived
	}

	object, err := s.OpenFile(ctx, uploadedFile(upload, *upload.FileKey), FileConditions{})
	if err != nil {
		return nil, fmt.Errorf("cannot open uploaded file: %w", err)
	}

	return &OpenedUpload{
		OrganizationID: upload.OrganizationID,
		FileName:       upload.FileName,
		MimeType:       upload.MimeType,
		FileSize:       upload.FileSize,
		Body:           object.Body,
	}, nil
}

// ConsumeUpload deletes a staged upload and its stored object after the caller
// has processed it.
func (s *Service) ConsumeUpload(
	ctx context.Context,
	scope coredata.Scoper,
	token string,
) error {
	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			upload := &coredata.FileUpload{}
			if err := upload.LoadByHashedTokenForUpdate(ctx, tx, scope, hash.SHA256String(token)); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return nil
				}

				return fmt.Errorf("cannot load file upload: %w", err)
			}

			if upload.FileKey != nil && upload.FileID == nil {
				if err := s.DeleteFile(ctx, uploadedFile(upload, *upload.FileKey)); err != nil {
					return fmt.Errorf("cannot delete staged upload content: %w", err)
				}
			}

			if err := upload.Delete(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot delete file upload: %w", err)
			}

			return nil
		},
	)
}

// DeleteExpiredUploads removes uploads that expired before the given time, along
// with the stored bytes of those that never completed. It returns how many
// uploads it removed.
func (s *Service) DeleteExpiredUploads(ctx context.Context, before time.Time) (int, error) {
	noScope := coredata.NewNoScope()
	deleted := 0

	for {
		var uploads coredata.FileUploads

		err := s.pg.WithConn(
			ctx,
			func(ctx context.Context, conn pg.Querier) error {
				if err := uploads.LoadExpired(ctx, conn, noScope, before, expiredUploadBatchSize); err != nil {
					return fmt.Errorf("cannot load expired file uploads: %w", err)
				}

				return nil
			},
		)
		if err != nil {
			return deleted, err
		}

		for _, candidate := range uploads {
			removed, err := s.deleteExpiredUpload(ctx, noScope, candidate.HashedToken, before)
			if err != nil {
				return deleted, err
			}

			if removed {
				deleted++
			}
		}

		if len(uploads) < expiredUploadBatchSize {
			return deleted, nil
		}
	}
}

// deleteExpiredUpload removes one expired upload. The row is locked and re-read
// inside the transaction, so an upload that a concurrent ReceiveUpload or
// CompleteUpload finalised after the batch snapshot is handled from its current
// state, not the snapshot's.
func (s *Service) deleteExpiredUpload(
	ctx context.Context,
	scope coredata.Scoper,
	hashedToken []byte,
	before time.Time,
) (bool, error) {
	deleted := false

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			upload := &coredata.FileUpload{}

			if err := upload.LoadByHashedTokenForUpdate(ctx, tx, scope, hashedToken); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return nil
				}

				return fmt.Errorf("cannot load expired file upload: %w", err)
			}

			if !upload.ExpiresAt.Before(before) {
				return nil
			}

			// The object goes while the row is locked: if this fails, the
			// transaction rolls back and the next run retries. A completed
			// upload's object belongs to its file.
			if upload.FileKey != nil && upload.FileID == nil {
				if err := s.DeleteFile(ctx, uploadedFile(upload, *upload.FileKey)); err != nil {
					return fmt.Errorf("cannot delete expired upload content: %w", err)
				}
			}

			if err := upload.Delete(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot delete expired file upload: %w", err)
			}

			deleted = true

			return nil
		},
	)
	if err != nil {
		return false, err
	}

	return deleted, nil
}

func (s *Service) storeUpload(
	ctx context.Context,
	upload *coredata.FileUpload,
	object *coredata.File,
	body io.Reader,
) error {
	digest := sha256.New()
	reader := &uploadBodyReader{r: io.LimitReader(body, upload.FileSize+1)}

	_, err := s.PutFile(
		ctx,
		object,
		io.TeeReader(reader, digest),
		map[string]string{
			"type":            "file",
			"organization-id": upload.OrganizationID.String(),
		},
	)
	if err != nil {
		if reader.err != nil {
			return fmt.Errorf("%w: %w", ErrUploadBodyRead, reader.err)
		}

		return fmt.Errorf("cannot store uploaded content: %w", err)
	}

	if reader.n != upload.FileSize {
		return ErrUploadSizeMismatch
	}

	if upload.SHA256Digest != nil && !bytes.Equal(digest.Sum(nil), upload.SHA256Digest) {
		return ErrUploadDigestMismatch
	}

	return nil
}

// deleteUnreferencedObject runs even when the request was cancelled, since no row
// points at the object for the garbage collector to find.
func (s *Service) deleteUnreferencedObject(ctx context.Context, object *coredata.File) {
	ctx = context.WithoutCancel(ctx)

	if err := s.DeleteFile(ctx, object); err != nil {
		s.logger.ErrorCtx(ctx, "cannot delete unreferenced object", log.Error(err))
	}
}

func (r *uploadBodyReader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	r.n += int64(n)

	if err != nil && !errors.Is(err, io.EOF) {
		r.err = err
	}

	return n, err
}

func uploadedFile(upload *coredata.FileUpload, key string) *coredata.File {
	return &coredata.File{
		OrganizationID: upload.OrganizationID,
		BucketName:     upload.BucketName,
		MimeType:       upload.MimeType,
		FileName:       upload.FileName,
		FileKey:        key,
		FileSize:       upload.FileSize,
	}
}

func checkUploadReceivable(upload *coredata.FileUpload, identityID gid.GID) error {
	if upload.IdentityID != identityID || !time.Now().Before(upload.ExpiresAt) {
		return ErrUploadNotFound
	}

	if upload.Status != coredata.FileUploadStatusPending {
		return ErrUploadAlreadyReceived
	}

	return nil
}
