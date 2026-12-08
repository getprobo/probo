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
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/server/api/authn"
	"go.probo.inc/probo/pkg/server/api/mcp/mcpfiles"
	"go.probo.inc/probo/pkg/server/api/mcp/v1/types"
	"go.probo.inc/probo/pkg/validator"
)

const (
	uploadFileTransferToolName = "uploadFileTransfer"
	mcpFilesMaxInlineBytes     = 1 << 20
	mcpFilesUploadTTL          = 15 * time.Minute
	maxFileIDLength            = 128
)

var (
	errUploadNotFound     = errors.New("upload state not found or expired")
	errUploadNotReady     = errors.New("file has not been uploaded to target yet")
	errUploadInProgress   = errors.New("upload finalization already in progress")
	errUploadArgsMismatch = errors.New("retry arguments do not match original upload request")
)

type (
	uploadFileTransferArgs struct {
		OrganizationID gid.GID            `json:"organization_id"`
		File           mcpfiles.FileInput `json:"file"`
	}

	pendingFileUpload struct {
		token          string
		identityID     gid.GID
		organizationID gid.GID
		fileID         string
		fileName       string
		mimeType       string
		expectedSize   int64
		expectedDigest *mcpfiles.FileDigest
		expiresAt      time.Time
		uploaded       bool
		finalizing     bool
		payload        []byte
		completed      *types.UploadFileOutput
	}

	fileTransferStore struct {
		mu      sync.Mutex
		uploads map[string]*pendingFileUpload
	}

	fileTransferDeps struct {
		authorize func(ctx context.Context, orgID gid.GID) (*coredata.Scope, error)
		saveFile  func(ctx context.Context, scope *coredata.Scope, orgID gid.GID, fileName, mimeType string, payload []byte) (types.UploadFileOutput, error)
		logError  func(ctx context.Context, msg string, err error)
		allowOOB  bool
	}
)

func newFileTransferStore() *fileTransferStore {
	return &fileTransferStore{
		uploads: make(map[string]*pendingFileUpload),
	}
}

func (s *fileTransferStore) create(entry *pendingFileUpload) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("cannot generate upload token: %w", err)
	}

	token := base64.RawURLEncoding.EncodeToString(buf)
	entry.token = token

	s.mu.Lock()
	defer s.mu.Unlock()

	s.pruneLocked(time.Now())
	s.uploads[token] = entry

	return token, nil
}

func (s *fileTransferStore) get(token string, identityID gid.GID) (*pendingFileUpload, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pruneLocked(time.Now())

	entry, ok := s.uploads[token]
	if !ok || entry.identityID != identityID {
		return nil, false
	}

	cp := *entry

	return &cp, true
}

func (s *fileTransferStore) storePayload(token string, identityID gid.GID, payload []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pruneLocked(time.Now())

	entry, ok := s.uploads[token]
	if !ok || entry.identityID != identityID {
		return fmt.Errorf("upload target not found or expired")
	}

	if entry.finalizing || entry.completed != nil {
		return fmt.Errorf("upload target has already been consumed")
	}

	if entry.expectedSize > 0 && int64(len(payload)) != entry.expectedSize {
		return fmt.Errorf("uploaded size %d does not match declared size %d", len(payload), entry.expectedSize)
	}

	if err := verifyFileDigest(payload, entry.expectedDigest); err != nil {
		return err
	}

	entry.payload = payload
	entry.uploaded = true

	return nil
}

func (s *fileTransferStore) claimForFinalization(
	token string,
	identityID gid.GID,
	orgID gid.GID,
	fileID string,
	fileName string,
	mimeType string,
	size int64,
	digest *mcpfiles.FileDigest,
) (entry *pendingFileUpload, completed *types.UploadFileOutput, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pruneLocked(time.Now())

	stored, ok := s.uploads[token]
	if !ok || stored.identityID != identityID {
		return nil, nil, errUploadNotFound
	}

	if !matchesPendingUpload(stored, orgID, fileID, fileName, mimeType, size, digest) {
		return nil, nil, errUploadArgsMismatch
	}

	if stored.completed != nil {
		out := *stored.completed

		return nil, &out, nil
	}

	if stored.finalizing {
		return nil, nil, errUploadInProgress
	}

	if !stored.uploaded {
		return nil, nil, errUploadNotReady
	}

	stored.finalizing = true
	cp := *stored

	return &cp, nil, nil
}

func (s *fileTransferStore) releaseFinalization(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if entry, ok := s.uploads[token]; ok && entry.completed == nil {
		entry.finalizing = false
	}
}

func (s *fileTransferStore) markCompleted(token string, out types.UploadFileOutput) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if entry, ok := s.uploads[token]; ok {
		entry.finalizing = false
		entry.payload = nil
		entry.completed = &out
	}
}

func (s *fileTransferStore) pruneLocked(now time.Time) {
	for k, v := range s.uploads {
		if now.After(v.expiresAt) {
			delete(s.uploads, k)
		}
	}
}

func matchesPendingUpload(
	entry *pendingFileUpload,
	orgID gid.GID,
	fileID string,
	fileName string,
	mimeType string,
	size int64,
	digest *mcpfiles.FileDigest,
) bool {
	if entry.organizationID != orgID ||
		entry.fileID != fileID ||
		entry.fileName != fileName ||
		entry.mimeType != mimeType ||
		entry.expectedSize != size {
		return false
	}

	return equalFileDigest(entry.expectedDigest, digest)
}

func equalFileDigest(a, b *mcpfiles.FileDigest) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}

	return a.Algorithm == b.Algorithm && a.Value == b.Value
}

func registerFileTransferTool(
	srv *mcp.Server,
	r *Resolver,
	store *fileTransferStore,
	allowOOB bool,
) {
	deps := fileTransferDeps{
		authorize: func(ctx context.Context, orgID gid.GID) (*coredata.Scope, error) {
			return r.Authorize(ctx, orgID, probo.ActionFileUpload)
		},
		saveFile: r.saveUploadedFile,
		logError: func(ctx context.Context, msg string, err error) {
			r.logger.ErrorCtx(ctx, msg, log.Error(err))
		},
		allowOOB: allowOOB,
	}

	maxSize := int64(mcpFilesMaxInlineBytes)
	if allowOOB {
		maxSize = probo.AttachmentMaxFileSize()
	}

	tool := &mcp.Tool{
		Name:        uploadFileTransferToolName,
		Description: "Upload a file to an organization using the io.modelcontextprotocol/files extension.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"organization_id": map[string]any{
					"type":        "string",
					"description": "The ID of the organization to upload the file to.",
				},
				"file": mcpfiles.FileInputJSONSchema(nil, maxSize),
			},
			"required": []string{"organization_id", "file"},
		},
	}

	srv.AddTool(tool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return handleUploadFileTransfer(ctx, req, store, deps)
	})
}

func handleUploadFileTransfer(
	ctx context.Context,
	req *mcp.CallToolRequest,
	store *fileTransferStore,
	deps fileTransferDeps,
) (*mcp.CallToolResult, error) {
	identity := authn.IdentityFromContext(ctx)
	if identity == nil {
		return toolErrorResult("missing identity"), nil
	}

	var args uploadFileTransferArgs
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return toolErrorResult(fmt.Sprintf("invalid arguments: %s", err.Error())), nil
	}

	fileID := strings.TrimSpace(args.File.ID)
	if fileID == "" || utf8.RuneCountInString(fileID) > maxFileIDLength {
		return toolErrorResult("file.id is required and must be 1 to 128 characters"), nil
	}

	maxSize := probo.AttachmentMaxFileSize()
	if args.File.Size < 0 || args.File.Size > maxSize {
		return toolErrorResult(fmt.Sprintf("file size exceeds maximum allowed size of %d bytes", maxSize)), nil
	}

	fileName := strings.TrimSpace(args.File.Name)
	if fileName == "" {
		fileName = "file"
	}

	mimeType := strings.TrimSpace(args.File.MIMEType)
	if mimeType == "" || mimeType == "application/octet-stream" {
		if inferred, ok := probo.ContentTypeForAttachment(fileName); ok {
			mimeType = inferred
		}
	}

	if mimeType == "" {
		return toolErrorResult(fmt.Sprintf("cannot infer mime_type for %q: file extension is missing or not supported", fileName)), nil
	}

	// Retry after out-of-band upload.
	if req.Params.RequestState != "" {
		entry, completed, err := store.claimForFinalization(
			req.Params.RequestState,
			identity.ID,
			args.OrganizationID,
			fileID,
			fileName,
			mimeType,
			args.File.Size,
			args.File.Digest,
		)
		if err != nil {
			return toolErrorResult(err.Error()), nil
		}

		if completed != nil {
			return uploadOutputResult(*completed)
		}

		scope, err := deps.authorize(ctx, entry.organizationID)
		if err != nil {
			store.releaseFinalization(req.Params.RequestState)

			return toolErrorResult(err.Error()), nil
		}

		out, err := deps.saveFile(ctx, scope, entry.organizationID, entry.fileName, entry.mimeType, entry.payload)
		if err != nil {
			store.releaseFinalization(req.Params.RequestState)

			return toolErrorResult(err.Error()), nil
		}

		store.markCompleted(req.Params.RequestState, out)

		return uploadOutputResult(out)
	}

	scope, err := deps.authorize(ctx, args.OrganizationID)
	if err != nil {
		return toolErrorResult(err.Error()), nil
	}

	// Inline upload or zero-byte file.
	if args.File.Data != nil || args.File.Size == 0 {
		var payload []byte

		if args.File.Data != nil && *args.File.Data != "" {
			payload, err = decodeFileContent(*args.File.Data, mcpFilesMaxInlineBytes)
			if err != nil {
				return toolErrorResult(err.Error()), nil
			}
		}

		if int64(len(payload)) != args.File.Size {
			return toolErrorResult(fmt.Sprintf("decoded size %d does not match declared size %d", len(payload), args.File.Size)), nil
		}

		if err := verifyFileDigest(payload, args.File.Digest); err != nil {
			return toolErrorResult(err.Error()), nil
		}

		out, err := deps.saveFile(ctx, scope, args.OrganizationID, fileName, mimeType, payload)
		if err != nil {
			return toolErrorResult(err.Error()), nil
		}

		return uploadOutputResult(out)
	}

	if !deps.allowOOB || !mcpfiles.ParseFilesClientCapabilities(req).Upload {
		return toolErrorResult("out-of-band upload is not enabled for this request; send file data inline or use uploadFile"), nil
	}

	expiresAt := time.Now().Add(mcpFilesUploadTTL)

	token, err := store.create(&pendingFileUpload{
		identityID:     identity.ID,
		organizationID: args.OrganizationID,
		fileID:         fileID,
		fileName:       fileName,
		mimeType:       mimeType,
		expectedSize:   args.File.Size,
		expectedDigest: args.File.Digest,
		expiresAt:      expiresAt,
	})
	if err != nil {
		deps.logError(ctx, "cannot create pending file upload", err)

		return toolErrorResult("internal error"), nil
	}

	return nil, &mcpfiles.UploadRequiredError{
		Result: &mcpfiles.UploadRequiredResult{
			ResultType: mcpfiles.ResultTypeUploadRequired,
			Uploads: []mcpfiles.UploadTarget{
				{
					FileID: fileID,
					Path:   "uploads/" + token,
					Method: http.MethodPut,
					Headers: map[string]string{
						"Content-Type": mimeType,
					},
					Credentials: mcpfiles.CredentialsInclude,
					ExpiresAt:   expiresAt.UTC().Format(time.RFC3339),
				},
			},
			RequestState: token,
		},
	}
}

func (r *Resolver) saveUploadedFile(
	ctx context.Context,
	scope *coredata.Scope,
	organizationID gid.GID,
	fileName string,
	mimeType string,
	payload []byte,
) (types.UploadFileOutput, error) {
	file, err := r.proboSvc.Files.UploadFile(
		ctx,
		scope,
		probo.AttachmentUpload{
			OrganizationID: organizationID,
			File: &probo.FileUpload{
				Content:     bytes.NewReader(payload),
				Filename:    fileName,
				Size:        int64(len(payload)),
				ContentType: mimeType,
			},
		},
	)
	if err != nil {
		if validationErrors, ok := errors.AsType[validator.ValidationErrors](err); ok {
			return types.UploadFileOutput{}, fmt.Errorf("%s", validationErrors.Error())
		}

		r.logger.ErrorCtx(ctx, "cannot upload file", log.Error(err))

		return types.UploadFileOutput{}, fmt.Errorf("internal error")
	}

	return types.UploadFileOutput{
		ID:       file.ID,
		FileName: file.FileName,
		MimeType: file.MimeType,
		Size:     int(file.FileSize),
	}, nil
}

func handleFileUploadHTTP(store *fileTransferStore) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		identity := authn.IdentityFromContext(req.Context())
		if identity == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)

			return
		}

		token := chi.URLParam(req, "token")
		if token == "" {
			http.Error(w, "missing upload token", http.StatusBadRequest)

			return
		}

		maxSize := probo.AttachmentMaxFileSize()

		payload, err := io.ReadAll(io.LimitReader(req.Body, maxSize+1))
		if err != nil {
			http.Error(w, "cannot read request body", http.StatusBadRequest)

			return
		}

		if int64(len(payload)) > maxSize {
			http.Error(w, "file size exceeds maximum allowed size", http.StatusRequestEntityTooLarge)

			return
		}

		if err := store.storePayload(token, identity.ID, payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)

			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func verifyFileDigest(payload []byte, digest *mcpfiles.FileDigest) error {
	if digest == nil {
		return nil
	}

	if digest.Algorithm != "sha-256" {
		return fmt.Errorf("unsupported digest algorithm %q", digest.Algorithm)
	}

	sum := sha256.Sum256(payload)
	got := base64.RawURLEncoding.EncodeToString(sum[:])

	if got != digest.Value {
		return fmt.Errorf("file digest mismatch")
	}

	return nil
}

func toolErrorResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: msg}},
		IsError: true,
	}
}

func uploadOutputResult(out types.UploadFileOutput) (*mcp.CallToolResult, error) {
	raw, err := json.Marshal(out)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal upload output: %w", err)
	}

	return &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: string(raw)}},
		StructuredContent: out,
	}, nil
}
