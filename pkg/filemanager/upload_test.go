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

package filemanager_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/hash"
	"go.probo.inc/probo/pkg/filemanager"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/mail"
)

const uploadContent = "file content"

// objectStore records which keys exist. The service computes size and digest
// itself, so the stored bytes do not matter here.
type objectStore struct {
	mu   sync.Mutex
	keys map[string]struct{}
}

func (o *objectStore) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body)

	o.mu.Lock()
	defer o.mu.Unlock()

	switch r.Method {
	case http.MethodHead:
		w.Header().Set("Content-Length", "0")
	case http.MethodPut:
		o.keys[r.URL.Path] = struct{}{}
	case http.MethodDelete:
		delete(o.keys, r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}
}

func (o *objectStore) len() int {
	o.mu.Lock()
	defer o.mu.Unlock()

	return len(o.keys)
}

type uploadFixture struct {
	pg             *pg.Client
	service        *filemanager.Service
	objects        *objectStore
	scope          *coredata.Scope
	organizationID gid.GID
	identityID     gid.GID
}

func newUploadFixture(t *testing.T) *uploadFixture {
	t.Helper()

	objects := &objectStore{keys: map[string]struct{}{}}
	server := httptest.NewServer(objects)
	t.Cleanup(server.Close)

	s3Client := s3.NewFromConfig(
		aws.Config{
			Region:      "us-east-1",
			Credentials: credentials.NewStaticCredentialsProvider("access-key", "secret-key", ""),
		},
		func(o *s3.Options) {
			o.BaseEndpoint = aws.String(server.URL)
			o.UsePathStyle = true
		},
	)

	pgClient := test.PGClient(t)
	logger := log.NewLogger(log.WithOutput(io.Discard))
	tenantID := gid.NewTenantID()
	now := time.Now()

	f := &uploadFixture{
		pg:             pgClient,
		service:        filemanager.NewService(pgClient, nil, s3Client, "uploads", logger),
		objects:        objects,
		scope:          coredata.NewScope(tenantID, gid.Nil),
		organizationID: gid.New(tenantID, coredata.OrganizationEntityType),
		identityID:     gid.New(gid.NilTenant, coredata.IdentityEntityType),
	}

	email, err := mail.ParseAddr(strings.ToLower(hash.SHA256HexString(f.identityID.String())[:24]) + "@example.com")
	require.NoError(t, err)

	require.NoError(
		t,
		pgClient.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				organization := &coredata.Organization{
					ID:        f.organizationID,
					TenantID:  tenantID,
					Name:      "File uploads",
					CreatedAt: now,
					UpdatedAt: now,
				}
				if err := organization.Insert(ctx, tx); err != nil {
					return fmt.Errorf("cannot insert organization: %w", err)
				}

				identity := &coredata.Identity{
					ID:           f.identityID,
					EmailAddress: email,
					FullName:     "File Uploader",
					CreatedAt:    now,
					UpdatedAt:    now,
				}

				if err := identity.Insert(ctx, tx); err != nil {
					return fmt.Errorf("cannot insert identity: %w", err)
				}

				return nil
			},
		),
	)

	return f
}

func (f *uploadFixture) create(t *testing.T, expiresAt time.Time) string {
	t.Helper()

	token, err := f.service.CreateUpload(
		t.Context(),
		f.scope,
		filemanager.CreateUploadRequest{
			OrganizationID:     f.organizationID,
			IdentityID:         f.identityID,
			FileName:           "notes.txt",
			MimeType:           "text/plain",
			FileSize:           int64(len(uploadContent)),
			SHA256Digest:       hash.SHA256String(uploadContent),
			RequestFingerprint: []byte("request"),
			ExpiresAt:          expiresAt,
		},
	)
	require.NoError(t, err)

	return token
}

func (f *uploadFixture) receive(t *testing.T, token string) error {
	t.Helper()

	return f.service.ReceiveUpload(t.Context(), token, f.identityID, strings.NewReader(uploadContent))
}

func (f *uploadFixture) complete(t *testing.T, token string) (*coredata.File, error) {
	t.Helper()

	return f.service.CompleteUpload(t.Context(), f.scope, token, f.identityID, []byte("request"))
}

// expire moves an upload's expiry into the past.
func (f *uploadFixture) expire(t *testing.T, token string, expiresAt time.Time) {
	t.Helper()

	require.NoError(
		t,
		f.pg.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				if _, err := conn.Exec(
					ctx,
					"UPDATE file_uploads SET expires_at = $1 WHERE hashed_token = $2",
					expiresAt,
					hash.SHA256String(token),
				); err != nil {
					return fmt.Errorf("cannot expire file upload: %w", err)
				}

				return nil
			},
		),
	)
}

func (f *uploadFixture) exists(t *testing.T, token string) bool {
	t.Helper()

	err := f.pg.WithConn(
		t.Context(),
		func(ctx context.Context, conn pg.Querier) error {
			upload := &coredata.FileUpload{}
			if err := upload.LoadByHashedToken(ctx, conn, f.scope, hash.SHA256String(token)); err != nil {
				return fmt.Errorf("cannot load file upload: %w", err)
			}

			return nil
		},
	)
	if errors.Is(err, coredata.ErrResourceNotFound) {
		return false
	}

	require.NoError(t, err)

	return true
}

func TestService_CompleteUploadIsIdempotentUnderConcurrency(t *testing.T) {
	t.Parallel()

	f := newUploadFixture(t)
	token := f.create(t, time.Now().Add(time.Hour))
	require.NoError(t, f.receive(t, token))

	const callers = 10

	var (
		wg    sync.WaitGroup
		files [callers]*coredata.File
		errs  [callers]error
	)

	for i := range callers {
		wg.Go(
			func() {
				files[i], errs[i] = f.complete(t, token)
			},
		)
	}

	wg.Wait()

	for i := range callers {
		require.NoError(t, errs[i])
		assert.Equal(t, files[0].ID, files[i].ID)
	}

	assert.Equal(t, "notes.txt", files[0].FileName)
	assert.Equal(t, int64(len(uploadContent)), files[0].FileSize)
}

func TestService_ReceiveUploadKeepsOneObjectUnderConcurrency(t *testing.T) {
	t.Parallel()

	f := newUploadFixture(t)
	token := f.create(t, time.Now().Add(time.Hour))

	const callers = 5

	var (
		wg   sync.WaitGroup
		errs [callers]error
	)

	for i := range callers {
		wg.Go(func() { errs[i] = f.receive(t, token) })
	}

	wg.Wait()

	succeeded := 0

	for _, err := range errs {
		if err == nil {
			succeeded++

			continue
		}

		assert.ErrorIs(t, err, filemanager.ErrUploadAlreadyReceived)
	}

	assert.Equal(t, 1, succeeded)
	assert.Equal(t, 1, f.objects.len())
}

func TestService_ReceiveUploadRejectsBadContent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body io.Reader
		want error
	}{
		{"short content", strings.NewReader("short"), filemanager.ErrUploadSizeMismatch},
		{"long content", strings.NewReader(uploadContent + uploadContent), filemanager.ErrUploadSizeMismatch},
		{"altered content", strings.NewReader(strings.ToUpper(uploadContent)), filemanager.ErrUploadDigestMismatch},
		{"interrupted content", iotest.ErrReader(errors.New("connection reset")), filemanager.ErrUploadBodyRead},
	}
	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				f := newUploadFixture(t)
				token := f.create(t, time.Now().Add(time.Hour))

				err := f.service.ReceiveUpload(t.Context(), token, f.identityID, tt.body)
				require.ErrorIs(t, err, tt.want)
				assert.Zero(t, f.objects.len())

				assert.NoError(t, f.receive(t, token), "a rejected attempt must not consume the token")
			},
		)
	}
}

func TestService_CompleteUploadRejects(t *testing.T) {
	t.Parallel()

	f := newUploadFixture(t)
	other := newUploadFixture(t)
	token := f.create(t, time.Now().Add(time.Hour))

	_, err := f.complete(t, token)
	require.ErrorIs(t, err, filemanager.ErrUploadNotReceived)

	require.ErrorIs(
		t,
		f.service.ReceiveUpload(t.Context(), token, other.identityID, strings.NewReader(uploadContent)),
		filemanager.ErrUploadNotFound,
	)
	require.NoError(t, f.receive(t, token))

	_, err = f.service.CompleteUpload(t.Context(), other.scope, token, f.identityID, []byte("request"))
	assert.ErrorIs(t, err, filemanager.ErrUploadNotFound, "another tenant")

	_, err = f.service.CompleteUpload(t.Context(), f.scope, token, other.identityID, []byte("request"))
	assert.ErrorIs(t, err, filemanager.ErrUploadNotFound, "another identity")

	_, err = f.service.CompleteUpload(t.Context(), f.scope, token, f.identityID, []byte("other request"))
	assert.ErrorIs(t, err, filemanager.ErrUploadRequestMismatch)

	f.expire(t, token, time.Now().Add(-time.Second))

	_, err = f.complete(t, token)
	assert.ErrorIs(t, err, filemanager.ErrUploadNotFound, "expired")
}

func TestService_DeleteExpiredUploads(t *testing.T) {
	t.Parallel()

	f := newUploadFixture(t)

	// Far in the past, so the sweep cannot touch uploads of other tests.
	longAgo := time.Now().Add(-1000 * time.Hour)

	pending := f.create(t, time.Now().Add(time.Hour))
	received := f.create(t, time.Now().Add(time.Hour))
	completed := f.create(t, time.Now().Add(time.Hour))
	active := f.create(t, time.Now().Add(time.Hour))

	require.NoError(t, f.receive(t, received))
	require.NoError(t, f.receive(t, completed))
	require.NoError(t, f.receive(t, active))

	file, err := f.complete(t, completed)
	require.NoError(t, err)
	require.Equal(t, 3, f.objects.len())

	for _, token := range []string{pending, received, completed} {
		f.expire(t, token, longAgo)
	}

	_, err = f.service.DeleteExpiredUploads(t.Context(), longAgo.Add(time.Hour))
	require.NoError(t, err)

	assert.False(t, f.exists(t, pending))
	assert.False(t, f.exists(t, received))
	assert.False(t, f.exists(t, completed))
	assert.True(t, f.exists(t, active))
	assert.Equal(t, 2, f.objects.len(), "only the abandoned object goes away")

	require.NoError(
		t,
		f.pg.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				if err := (&coredata.File{}).LoadActiveByID(ctx, conn, f.scope, file.ID); err != nil {
					return fmt.Errorf("cannot load file: %w", err)
				}

				return nil
			},
		),
	)
}

func TestService_DeleteExpiredUploadsWaitsForRowLock(t *testing.T) {
	t.Parallel()

	f := newUploadFixture(t)
	token := f.create(t, time.Now().Add(time.Hour))
	require.NoError(t, f.receive(t, token))

	// Far in the past, so the sweep cannot touch uploads of other tests.
	longAgo := time.Now().Add(-1000 * time.Hour)
	f.expire(t, token, longAgo)

	// Hold the upload's row lock, as a concurrent CompleteUpload would. The lock
	// transaction runs on a cancellable context so a failure cannot leave
	// this goroutine, or the test, blocked forever.
	lockCtx, stopLock := context.WithCancel(context.Background())
	defer stopLock()

	locked := make(chan struct{})
	lockDone := make(chan error, 1)

	go func() {
		// WithoutCancel: cancelling lockCtx releases the lock from inside
		// the callback; it must not abort the commit that follows.
		lockDone <- f.pg.WithTx(
			context.WithoutCancel(lockCtx),
			func(ctx context.Context, tx pg.Tx) error {
				upload := &coredata.FileUpload{}
				if err := upload.LoadByHashedTokenForUpdate(ctx, tx, coredata.NewNoScope(), hash.SHA256String(token)); err != nil {
					return fmt.Errorf("cannot lock file upload: %w", err)
				}

				close(locked)
				<-lockCtx.Done()

				return nil
			},
		)
	}()

	select {
	case <-locked:
	case err := <-lockDone:
		t.Fatalf("cannot lock upload row: %v", err)
	}

	gcDone := make(chan error, 1)

	go func() {
		_, err := f.service.DeleteExpiredUploads(context.Background(), longAgo.Add(time.Hour))
		gcDone <- err
	}()

	select {
	case err := <-gcDone:
		t.Fatalf("DeleteExpiredUploads finished while the row was locked: %v", err)
	case <-time.After(300 * time.Millisecond):
	}

	stopLock()
	require.NoError(t, <-lockDone)
	require.NoError(t, <-gcDone)

	assert.False(t, f.exists(t, token))
	assert.Zero(t, f.objects.len(), "the staged object must be gone with the row")
}

func TestService_SaveFile(t *testing.T) {
	t.Parallel()

	f := newUploadFixture(t)
	req := filemanager.SaveFileRequest{
		OrganizationID: f.organizationID,
		FileName:       "notes.txt",
		MimeType:       "text/plain",
		Content:        strings.NewReader(uploadContent),
	}

	file, err := f.service.SaveFile(t.Context(), f.scope, req)
	require.NoError(t, err)
	assert.Equal(t, "uploads", file.BucketName)
	assert.Equal(t, 1, f.objects.len())

	require.NoError(
		t,
		f.pg.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				if err := (&coredata.File{}).LoadActiveByID(ctx, conn, f.scope, file.ID); err != nil {
					return fmt.Errorf("cannot load file: %w", err)
				}

				return nil
			},
		),
	)

	req.Content = iotest.ErrReader(errors.New("connection reset"))
	_, err = f.service.SaveFile(t.Context(), f.scope, req)
	require.Error(t, err)
	assert.Equal(t, 1, f.objects.len(), "a failed save must not leave an object behind")

	other := newUploadFixture(t)
	req.Content = strings.NewReader(uploadContent)
	_, err = f.service.SaveFile(t.Context(), other.scope, req)
	require.ErrorIs(t, err, coredata.ErrResourceNotFound)
	assert.Equal(t, 1, f.objects.len(), "a cross-tenant organization must be rejected before S3 upload")

	_, err = f.service.CreateUpload(
		t.Context(),
		other.scope,
		filemanager.CreateUploadRequest{
			OrganizationID:     f.organizationID,
			IdentityID:         f.identityID,
			FileName:           "notes.txt",
			MimeType:           "text/plain",
			FileSize:           int64(len(uploadContent)),
			RequestFingerprint: []byte("request"),
			ExpiresAt:          time.Now().Add(time.Hour),
		},
	)
	require.ErrorIs(t, err, coredata.ErrResourceNotFound)
}

func TestService_OpenAndConsumeUpload(t *testing.T) {
	t.Parallel()

	f := newUploadFixture(t)
	token := f.create(t, time.Now().Add(time.Hour))

	_, err := f.service.OpenUpload(t.Context(), f.scope, token, f.identityID, []byte("request"))
	require.ErrorIs(t, err, filemanager.ErrUploadNotReceived)

	require.NoError(t, f.receive(t, token))

	_, err = f.service.OpenUpload(t.Context(), f.scope, token, f.identityID, []byte("wrong"))
	require.ErrorIs(t, err, filemanager.ErrUploadRequestMismatch)

	opened, err := f.service.OpenUpload(t.Context(), f.scope, token, f.identityID, []byte("request"))
	require.NoError(t, err)
	assert.Equal(t, "notes.txt", opened.FileName)
	assert.Equal(t, "text/plain", opened.MimeType)
	assert.Equal(t, int64(len(uploadContent)), opened.FileSize)
	require.NoError(t, opened.Body.Close())

	require.NoError(t, f.service.ConsumeUpload(t.Context(), f.scope, token))
	assert.False(t, f.exists(t, token))
	assert.Zero(t, f.objects.len())
}
