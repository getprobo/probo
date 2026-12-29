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

package mcp_v1

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/server/api/authn"
	"go.probo.inc/probo/pkg/server/api/mcp/mcpfiles"
	"go.probo.inc/probo/pkg/server/api/mcp/v1/types"
)

func TestFileTransferStore(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()
	identityID := gid.New(tenantID, coredata.IdentityEntityType)
	otherIdentityID := gid.New(tenantID, coredata.IdentityEntityType)
	orgID := gid.New(tenantID, coredata.OrganizationEntityType)

	payload := []byte("hello world")
	sum := sha256.Sum256(payload)
	digest := &mcpfiles.FileDigest{
		Algorithm: "sha-256",
		Value:     base64.RawURLEncoding.EncodeToString(sum[:]),
	}

	store := newMemoryFileTransferStore()
	token, err := store.create(
		context.Background(),
		&pendingFileUpload{
			identityID:     identityID,
			organizationID: orgID,
			fileID:         "file-1",
			fileName:       "hello.txt",
			mimeType:       "text/plain",
			expectedSize:   int64(len(payload)),
			expectedDigest: digest,
			expiresAt:      time.Now().Add(time.Minute),
		},
	)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	_, ok := store.get(token, otherIdentityID)
	assert.False(t, ok, "other identity must not see pending upload")

	err = store.storePayload(context.Background(), token, identityID, []byte("wrong"))
	assert.ErrorContains(t, err, "does not match declared size")

	// Same-size incorrect payload must fail digest enforcement.
	err = store.storePayload(context.Background(), token, identityID, []byte("HELLO WORLD"))
	assert.ErrorContains(t, err, "digest mismatch")

	err = store.storePayload(context.Background(), token, identityID, payload)
	require.NoError(t, err)

	entry, ok := store.get(token, identityID)
	require.True(t, ok)
	assert.True(t, entry.uploaded)
	assert.Equal(t, payload, entry.payload)

	out := types.UploadFileOutput{
		ID:       gid.New(tenantID, coredata.FileEntityType),
		FileName: "hello.txt",
		MimeType: "text/plain",
		Size:     len(payload),
	}
	store.markCompleted(context.Background(), token, "", out)

	entry, ok = store.get(token, identityID)
	require.True(t, ok)
	require.NotNil(t, entry.completed)
	assert.Equal(t, out.ID, entry.completed.ID)
	assert.Nil(t, entry.payload)
}

func TestHandleFileUploadHTTP(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()
	identityID := gid.New(tenantID, coredata.IdentityEntityType)
	orgID := gid.New(tenantID, coredata.OrganizationEntityType)
	payload := []byte("pdf-bytes")

	store := newMemoryFileTransferStore()
	token, err := store.create(
		context.Background(),
		&pendingFileUpload{
			identityID:     identityID,
			organizationID: orgID,
			fileID:         "file-1",
			fileName:       "doc.pdf",
			mimeType:       "application/pdf",
			expectedSize:   int64(len(payload)),
			expiresAt:      time.Now().Add(time.Minute),
		},
	)
	require.NoError(t, err)

	r := chi.NewMux()
	r.Put("/uploads/{token}", handleFileUploadHTTP(store))

	t.Run("missing identity returns 401", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequest(http.MethodPut, "/uploads/"+token, bytes.NewReader(payload))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("valid upload returns 204", func(t *testing.T) {
		t.Parallel()

		ctx := authn.ContextWithIdentity(
			context.Background(),
			&coredata.Identity{ID: identityID},
		)
		req := httptest.NewRequest(http.MethodPut, "/uploads/"+token, bytes.NewReader(payload)).WithContext(ctx)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusNoContent, rec.Code)

		entry, ok := store.get(token, identityID)
		require.True(t, ok)
		assert.True(t, entry.uploaded)
		assert.Equal(t, payload, entry.payload)
	})
}

func TestHandleUploadFileTransfer(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()
	identityID := gid.New(tenantID, coredata.IdentityEntityType)
	orgID := gid.New(tenantID, coredata.OrganizationEntityType)
	otherOrgID := gid.New(tenantID, coredata.OrganizationEntityType)

	authedCtx := authn.ContextWithIdentity(
		context.Background(),
		&coredata.Identity{ID: identityID},
	)

	makeDeps := func(allowOOB bool, saveFn func(ctx context.Context, scope *coredata.Scope, orgID gid.GID, fileName, mimeType string, payload []byte) (types.UploadFileOutput, error)) fileTransferDeps {
		return fileTransferDeps{
			authorize: func(ctx context.Context, oid gid.GID) (*coredata.Scope, error) {
				return coredata.NewScopeFromObjectID(oid), nil
			},
			saveFile: saveFn,
			logError: func(ctx context.Context, msg string, err error) {},
			allowOOB: allowOOB,
		}
	}

	makeArgs := func(t *testing.T, args uploadFileTransferArgs) json.RawMessage {
		t.Helper()

		raw, err := json.Marshal(args)
		require.NoError(t, err)

		return raw
	}

	uploadCapMeta := mcp.Meta{
		mcpfiles.ClientCapabilitiesMetaKey: map[string]any{
			"extensions": map[string]any{
				mcpfiles.FilesExtensionID: map[string]any{
					"upload": map[string]any{},
				},
			},
		},
	}

	t.Run("inline base64 upload succeeds with digest", func(t *testing.T) {
		t.Parallel()

		payload := []byte("inline content")
		encoded := base64.StdEncoding.EncodeToString(payload)
		sum := sha256.Sum256(payload)
		digest := &mcpfiles.FileDigest{
			Algorithm: "sha-256",
			Value:     base64.RawURLEncoding.EncodeToString(sum[:]),
		}

		var gotPayload []byte

		deps := makeDeps(false, func(_ context.Context, _ *coredata.Scope, _ gid.GID, fileName, mimeType string, data []byte) (types.UploadFileOutput, error) {
			gotPayload = data

			return types.UploadFileOutput{
				ID:       gid.New(tenantID, coredata.FileEntityType),
				FileName: fileName,
				MimeType: mimeType,
				Size:     len(data),
			}, nil
		})

		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				Name: uploadFileTransferToolName,
				Arguments: makeArgs(t, uploadFileTransferArgs{
					OrganizationID: orgID,
					File: mcpfiles.FileInput{
						ID:       "file-1",
						Name:     "note.txt",
						MIMEType: "text/plain",
						Size:     int64(len(payload)),
						Digest:   digest,
						Data:     &encoded,
					},
				}),
			},
		}

		res, err := handleUploadFileTransfer(authedCtx, req, newMemoryFileTransferStore(), deps)
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.False(t, res.IsError)
		assert.Equal(t, payload, gotPayload)
	})

	t.Run("zero byte upload succeeds without data", func(t *testing.T) {
		t.Parallel()

		deps := makeDeps(false, func(_ context.Context, _ *coredata.Scope, _ gid.GID, fileName, mimeType string, data []byte) (types.UploadFileOutput, error) {
			return types.UploadFileOutput{
				ID:       gid.New(tenantID, coredata.FileEntityType),
				FileName: fileName,
				MimeType: mimeType,
				Size:     len(data),
			}, nil
		})

		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				Name: uploadFileTransferToolName,
				Arguments: makeArgs(t, uploadFileTransferArgs{
					OrganizationID: orgID,
					File: mcpfiles.FileInput{
						ID:       "empty-1",
						Name:     "empty.txt",
						MIMEType: "text/plain",
						Size:     0,
					},
				}),
			},
		}

		res, err := handleUploadFileTransfer(authedCtx, req, newMemoryFileTransferStore(), deps)
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.False(t, res.IsError)
	})

	t.Run("rejects empty file id", func(t *testing.T) {
		t.Parallel()

		deps := makeDeps(true, nil)
		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				Name: uploadFileTransferToolName,
				Meta: uploadCapMeta,
				Arguments: makeArgs(t, uploadFileTransferArgs{
					OrganizationID: orgID,
					File: mcpfiles.FileInput{
						ID:       "",
						Name:     "doc.pdf",
						MIMEType: "application/pdf",
						Size:     10,
					},
				}),
			},
		}

		res, err := handleUploadFileTransfer(authedCtx, req, newMemoryFileTransferStore(), deps)
		require.NoError(t, err)
		assert.True(t, res.IsError)
	})

	t.Run("rejects out-of-band when client omits upload capability", func(t *testing.T) {
		t.Parallel()

		deps := makeDeps(true, nil)
		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				Name: uploadFileTransferToolName,
				Arguments: makeArgs(t, uploadFileTransferArgs{
					OrganizationID: orgID,
					File: mcpfiles.FileInput{
						ID:       "file-1",
						Name:     "doc.pdf",
						MIMEType: "application/pdf",
						Size:     10,
					},
				}),
			},
		}

		res, err := handleUploadFileTransfer(authedCtx, req, newMemoryFileTransferStore(), deps)
		require.NoError(t, err)
		assert.True(t, res.IsError)
	})

	t.Run("out-of-band upload flow enforces argument binding and atomic finalization", func(t *testing.T) {
		t.Parallel()

		store := newMemoryFileTransferStore()
		payload := []byte("large-file-payload")
		sum := sha256.Sum256(payload)
		digest := &mcpfiles.FileDigest{
			Algorithm: "sha-256",
			Value:     base64.RawURLEncoding.EncodeToString(sum[:]),
		}

		var saveCalls atomic.Int32

		blockSave := make(chan struct{})
		saveStarted := make(chan struct{})

		deps := makeDeps(true, func(_ context.Context, _ *coredata.Scope, _ gid.GID, fileName, mimeType string, data []byte) (types.UploadFileOutput, error) {
			saveCalls.Add(1)
			close(saveStarted)
			<-blockSave

			return types.UploadFileOutput{
				ID:       gid.New(tenantID, coredata.FileEntityType),
				FileName: fileName,
				MimeType: mimeType,
				Size:     len(data),
			}, nil
		})

		origArgs := uploadFileTransferArgs{
			OrganizationID: orgID,
			File: mcpfiles.FileInput{
				ID:       "file-oob",
				Name:     "report.pdf",
				MIMEType: "application/pdf",
				Size:     int64(len(payload)),
				Digest:   digest,
			},
		}

		initialReq := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				Name:      uploadFileTransferToolName,
				Meta:      uploadCapMeta,
				Arguments: makeArgs(t, origArgs),
			},
		}

		uploadRes, err := handleUploadFileTransfer(authedCtx, initialReq, store, deps)
		require.NoError(t, err)
		require.NotNil(t, uploadRes)
		assert.Empty(t, uploadRes.Content)
		assert.Empty(t, uploadRes.InputRequests)

		token := uploadRes.RequestState
		require.NotEmpty(t, token)

		meta, ok := uploadRes.Meta[mcpfiles.FilesExtensionID].(mcpfiles.UploadRequestMeta)
		require.True(t, ok)
		require.Len(t, meta.Uploads, 1)
		assert.Equal(t, "file-oob", meta.Uploads[0].FileID)
		assert.Equal(t, "/uploads/"+token, meta.Uploads[0].Path)

		require.NoError(t, store.storePayload(context.Background(), token, identityID, payload))

		// Retry with a different organization_id must be rejected.
		tamperedArgs := origArgs
		tamperedArgs.OrganizationID = otherOrgID
		tamperedReq := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				Name:         uploadFileTransferToolName,
				Meta:         uploadCapMeta,
				Arguments:    makeArgs(t, tamperedArgs),
				RequestState: token,
			},
		}

		tamperedRes, err := handleUploadFileTransfer(authedCtx, tamperedReq, store, deps)
		require.NoError(t, err)
		assert.True(t, tamperedRes.IsError)

		// Concurrent retries: only one should call saveFile.
		retryReq := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				Name:         uploadFileTransferToolName,
				Meta:         uploadCapMeta,
				Arguments:    makeArgs(t, origArgs),
				RequestState: token,
			},
		}

		var wg sync.WaitGroup

		wg.Add(1)

		var (
			firstRes *mcp.CallToolResult
			firstErr error
		)

		go func() {
			defer wg.Done()

			firstRes, firstErr = handleUploadFileTransfer(authedCtx, retryReq, store, deps)
		}()

		<-saveStarted

		secondRes, secondErr := handleUploadFileTransfer(authedCtx, retryReq, store, deps)
		require.NoError(t, secondErr)
		assert.True(t, secondRes.IsError)

		close(blockSave)
		wg.Wait()

		require.NoError(t, firstErr)
		assert.False(t, firstRes.IsError)
		assert.Equal(t, int32(1), saveCalls.Load())

		// Subsequent retry after completion returns cached result without calling saveFile again.
		idempotentRes, err := handleUploadFileTransfer(authedCtx, retryReq, store, deps)
		require.NoError(t, err)
		assert.False(t, idempotentRes.IsError)
		assert.Equal(t, int32(1), saveCalls.Load())
	})
}

func TestVerifyFileDigest(t *testing.T) {
	t.Parallel()

	payload := []byte("sample")
	sum := sha256.Sum256(payload)
	valid := base64.RawURLEncoding.EncodeToString(sum[:])

	assert.NoError(t, verifyFileDigest(payload, nil))
	assert.NoError(t, verifyFileDigest(payload, &mcpfiles.FileDigest{Algorithm: "sha-256", Value: valid}))
	assert.ErrorContains(t, verifyFileDigest(payload, &mcpfiles.FileDigest{Algorithm: "sha-256", Value: "bad"}), "digest mismatch")
	assert.ErrorContains(t, verifyFileDigest(payload, &mcpfiles.FileDigest{Algorithm: "md5", Value: valid}), "unsupported digest algorithm")
}
