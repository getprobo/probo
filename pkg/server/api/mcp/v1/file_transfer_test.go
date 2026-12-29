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
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/hash"
	"go.probo.inc/probo/pkg/filemanager"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/server/api/mcp/mcpfiles"
)

func validFileTransferArgs() uploadFileTransferArgs {
	return uploadFileTransferArgs{
		OrganizationID: gid.New(gid.NewTenantID(), coredata.OrganizationEntityType),
		File: mcpfiles.FileInput{
			ID:       "file-1",
			Name:     "report.pdf",
			MIMEType: "application/pdf",
			Size:     7,
			Digest: &mcpfiles.FileDigest{
				Algorithm: "sha-256",
				Value:     base64.RawURLEncoding.EncodeToString(hash.SHA256String("content")),
			},
		},
	}
}

func TestNewFileTransferRequest(t *testing.T) {
	t.Parallel()

	t.Run("accepts valid arguments", func(t *testing.T) {
		t.Parallel()

		args := validFileTransferArgs()
		transfer, err := newFileTransferRequest(args)
		require.NoError(t, err)
		assert.Equal(t, args.OrganizationID, transfer.OrganizationID)
		assert.Equal(t, "report.pdf", transfer.FileName)
		assert.Equal(t, hash.SHA256String("content"), transfer.SHA256Digest)
	})

	t.Run("infers a generic type from the file name", func(t *testing.T) {
		t.Parallel()

		args := validFileTransferArgs()
		args.File.MIMEType = "application/octet-stream"
		transfer, err := newFileTransferRequest(args)
		require.NoError(t, err)
		assert.Equal(t, "application/pdf", transfer.MimeType)
	})

	t.Run("counts file id characters rather than bytes", func(t *testing.T) {
		t.Parallel()

		args := validFileTransferArgs()
		args.File.ID = strings.Repeat("é", maxFileIDLength)
		_, err := newFileTransferRequest(args)
		assert.NoError(t, err)
	})

	rejected := []struct {
		name   string
		mutate func(*uploadFileTransferArgs)
		want   string
	}{
		{"empty file id", func(a *uploadFileTransferArgs) { a.File.ID = " " }, "file.id is required"},
		{"long file id", func(a *uploadFileTransferArgs) { a.File.ID = strings.Repeat("a", maxFileIDLength+1) }, "file.id is required"},
		{"long file name", func(a *uploadFileTransferArgs) { a.File.Name = strings.Repeat("a", 2000) + ".pdf" }, "file.name must be at most"},
		{"negative size", func(a *uploadFileTransferArgs) { a.File.Size = -1 }, "must not be negative"},
		{"empty file", func(a *uploadFileTransferArgs) { a.File.Size = 0 }, "can't be empty"},
		{"oversized file", func(a *uploadFileTransferArgs) { a.File.Size = 1 << 40 }, "exceeds maximum"},
		{"unsupported type", func(a *uploadFileTransferArgs) { a.File.Name = "run.exe" }, "not allowed"},
		{"unknown digest algorithm", func(a *uploadFileTransferArgs) { a.File.Digest.Algorithm = "md5" }, "unsupported digest algorithm"},
		{"malformed digest", func(a *uploadFileTransferArgs) { a.File.Digest.Value = "bad" }, "file.digest.value"},
	}
	for _, tt := range rejected {
		t.Run("rejects "+tt.name, func(t *testing.T) {
			t.Parallel()

			args := validFileTransferArgs()
			tt.mutate(&args)

			_, err := newFileTransferRequest(args)
			assert.ErrorContains(t, err, tt.want)
		})
	}
}

func TestFileTransferRequest_Fingerprint(t *testing.T) {
	t.Parallel()

	base, err := newFileTransferRequest(validFileTransferArgs())
	require.NoError(t, err)

	want, err := base.fingerprint()
	require.NoError(t, err)

	same, err := base.fingerprint()
	require.NoError(t, err)
	assert.Equal(t, want, same)

	mutations := map[string]func(*fileTransferRequest){
		"organization": func(r *fileTransferRequest) {
			r.OrganizationID = gid.New(gid.NewTenantID(), coredata.OrganizationEntityType)
		},
		"file id":   func(r *fileTransferRequest) { r.FileID = "file-2" },
		"file name": func(r *fileTransferRequest) { r.FileName = "other.pdf" },
		"mime type": func(r *fileTransferRequest) { r.MimeType = "text/plain" },
		"size":      func(r *fileTransferRequest) { r.FileSize++ },
		"digest":    func(r *fileTransferRequest) { r.SHA256Digest = nil },
	}
	for name, mutate := range mutations {
		t.Run("changes with the "+name, func(t *testing.T) {
			t.Parallel()

			changed := base
			mutate(&changed)

			got, err := changed.fingerprint()
			require.NoError(t, err)
			assert.NotEqual(t, want, got)
		})
	}
}

func TestFileTransferRequest_Verify(t *testing.T) {
	t.Parallel()

	transfer, err := newFileTransferRequest(validFileTransferArgs())
	require.NoError(t, err)

	assert.NoError(t, transfer.verify([]byte("content")))
	assert.ErrorContains(t, transfer.verify([]byte("short")), "does not match declared size")
	assert.ErrorContains(t, transfer.verify([]byte("CONTENT")), "digest mismatch")
}

func TestFileUploadHTTPError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		err  error
		want int
	}{
		{filemanager.ErrUploadNotFound, http.StatusNotFound},
		{filemanager.ErrUploadAlreadyReceived, http.StatusConflict},
		{filemanager.ErrUploadSizeMismatch, http.StatusBadRequest},
		{filemanager.ErrUploadDigestMismatch, http.StatusBadRequest},
		{fmt.Errorf("%w: connection reset", filemanager.ErrUploadBodyRead), http.StatusBadRequest},
		{errors.New("dial tcp 10.0.0.1: refused"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.err.Error(), func(t *testing.T) {
			t.Parallel()

			status, message := fileUploadHTTPError(tt.err)
			assert.Equal(t, tt.want, status)
			assert.NotContains(t, message, "10.0.0.1")
			assert.NotContains(t, message, "connection reset")
		})
	}
}

func TestMissingUploadCapabilityError(t *testing.T) {
	t.Parallel()

	var rpcErr *jsonrpc.Error
	require.ErrorAs(t, missingUploadCapabilityError(), &rpcErr)
	assert.Equal(t, int64(mcp.CodeMissingRequiredClientCapabilities), int64(rpcErr.Code))

	var data map[string]map[string]map[string]any
	require.NoError(t, json.Unmarshal(rpcErr.Data, &data))
	assert.Contains(t, data["requiredCapabilities"]["extensions"], mcpfiles.FilesExtensionID)
}
