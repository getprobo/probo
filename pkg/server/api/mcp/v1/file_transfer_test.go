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
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/server/api/authn"
	"go.probo.inc/probo/pkg/server/api/mcp/mcpx"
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
	digest := &mcpx.FileDigest{
		Algorithm: "sha-256",
		Value:     base64.RawURLEncoding.EncodeToString(sum[:]),
	}

	store := newFileTransferStore()
	token, err := store.create(&pendingFileUpload{
		identityID:     identityID,
		organizationID: orgID,
		fileID:         "file-1",
		fileName:       "hello.txt",
		mimeType:       "text/plain",
		expectedSize:   int64(len(payload)),
		expectedDigest: digest,
		expiresAt:      time.Now().Add(time.Minute),
	})
	require.NoError(t, err)
	require.NotEmpty(t, token)

	_, ok := store.get(token, otherIdentityID)
	assert.False(t, ok, "other identity must not see pending upload")

	err = store.storePayload(token, identityID, []byte("wrong"))
	assert.ErrorContains(t, err, "does not match declared size")

	err = store.storePayload(token, identityID, payload)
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
	store.markCompleted(token, out)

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

	store := newFileTransferStore()
	token, err := store.create(&pendingFileUpload{
		identityID:     identityID,
		organizationID: orgID,
		fileID:         "file-1",
		fileName:       "doc.pdf",
		mimeType:       "application/pdf",
		expectedSize:   int64(len(payload)),
		expiresAt:      time.Now().Add(time.Minute),
	})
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

func TestVerifyFileDigest(t *testing.T) {
	t.Parallel()

	payload := []byte("sample")
	sum := sha256.Sum256(payload)
	valid := base64.RawURLEncoding.EncodeToString(sum[:])

	assert.NoError(t, verifyFileDigest(payload, nil))
	assert.NoError(t, verifyFileDigest(payload, &mcpx.FileDigest{Algorithm: "sha-256", Value: valid}))
	assert.ErrorContains(t, verifyFileDigest(payload, &mcpx.FileDigest{Algorithm: "sha-256", Value: "bad"}), "digest mismatch")
	assert.ErrorContains(t, verifyFileDigest(payload, &mcpx.FileDigest{Algorithm: "md5", Value: valid}), "unsupported digest algorithm")
}
