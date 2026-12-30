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
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.gearno.de/kit/log"
	mcpgenmcp "go.probo.inc/mcpgen/mcp"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/hash"
	"go.probo.inc/probo/pkg/filemanager"
	"go.probo.inc/probo/pkg/filevalidation"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/server/api/authn"
	"go.probo.inc/probo/pkg/server/api/mcp/mcpfiles"
	"go.probo.inc/probo/pkg/server/api/mcp/mcpx"
	"go.probo.inc/probo/pkg/server/api/mcp/v1/types"
	"go.probo.inc/probo/pkg/server/jsonx"
)

const (
	uploadFileTransferToolName = "uploadFileTransfer"
	mcpFilesMaxInlineBytes     = 1 << 20
	mcpFilesUploadTTL          = 30 * time.Minute
	maxFileIDLength            = 128
)

var fileTransferValidator = filevalidation.NewAttachmentValidator()

type (
	uploadFileTransferArgs struct {
		OrganizationID gid.GID            `json:"organization_id"`
		File           mcpfiles.FileInput `json:"file"`
	}

	// fileTransferRequest is a validated tool call without its inline data.
	// A retry after an out-of-band upload must carry the same values.
	fileTransferRequest struct {
		OrganizationID gid.GID
		FileID         string
		FileName       string
		MimeType       string
		FileSize       int64
		SHA256Digest   []byte
	}
)

func registerFileTransferTool(srv *mcp.Server, r *Resolver, recoverFunc mcpgenmcp.RecoverFunc) {
	mcp.AddTool(
		srv,
		&mcp.Tool{
			Name:        uploadFileTransferToolName,
			Title:       "Upload File Transfer",
			Description: "Upload a file to an organization using the io.modelcontextprotocol/files extension.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"organization_id": map[string]any{
						"type":        "string",
						"description": "The ID of the organization to upload the file to.",
					},
					"file": mcpfiles.FileInputJSONSchema(nil, fileTransferValidator.MaxFileSize),
				},
				"required": []string{"organization_id", "file"},
			},
			OutputSchema: types.UploadFileToolOutputSchema,
			Annotations: &mcp.ToolAnnotations{
				Title:           "Upload File Transfer",
				ReadOnlyHint:    false,
				DestructiveHint: new(false),
				IdempotentHint:  false,
				OpenWorldHint:   new(false),
			},
		},
		func(
			ctx context.Context,
			req *mcp.CallToolRequest,
			input *uploadFileTransferArgs,
		) (result *mcp.CallToolResult, output types.UploadFileOutput, err error) {
			defer func() {
				if r := recover(); r != nil {
					err = recoverFunc(ctx, r)
				}
			}()

			return r.uploadFileTransfer(ctx, req, input)
		},
	)

	registerFileTransferTools(srv, r, recoverFunc)
}

func (r *Resolver) uploadFileTransfer(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *uploadFileTransferArgs,
) (*mcp.CallToolResult, types.UploadFileOutput, error) {
	identity := authn.IdentityFromContext(ctx)

	transfer, err := newFileTransferRequest(*input)
	if err != nil {
		return nil, types.UploadFileOutput{}, err
	}

	scope, err := r.Authorize(ctx, transfer.OrganizationID, probo.ActionFileUpload)
	if err != nil {
		return nil, types.UploadFileOutput{}, err
	}

	if req.Params.RequestState != "" {
		return r.completeFileTransfer(ctx, scope, identity.ID, req.Params.RequestState, transfer)
	}

	if input.File.Data != nil {
		return r.saveInlineFile(ctx, scope, transfer, *input.File.Data)
	}

	if !mcpfiles.ParseFilesClientCapabilities(req).Upload {
		return nil, types.UploadFileOutput{}, missingUploadCapabilityError()
	}

	return r.requestFileUpload(ctx, scope, identity.ID, transfer)
}

func (r *Resolver) requestFileUpload(
	ctx context.Context,
	scope *coredata.Scope,
	identityID gid.GID,
	transfer fileTransferRequest,
) (*mcp.CallToolResult, types.UploadFileOutput, error) {
	fingerprint, err := transfer.fingerprint()
	if err != nil {
		return nil, types.UploadFileOutput{}, mcpx.MapError(ctx, r.logger, "cannot fingerprint file transfer request", err)
	}

	expiresAt := time.Now().Add(mcpFilesUploadTTL)

	token, err := r.fileManager.CreateUpload(
		ctx,
		scope,
		filemanager.CreateUploadRequest{
			OrganizationID:     transfer.OrganizationID,
			IdentityID:         identityID,
			FileName:           transfer.FileName,
			MimeType:           transfer.MimeType,
			FileSize:           transfer.FileSize,
			SHA256Digest:       transfer.SHA256Digest,
			RequestFingerprint: fingerprint,
			ExpiresAt:          expiresAt,
		},
	)
	if err != nil {
		return nil, types.UploadFileOutput{}, mcpx.MapError(ctx, r.logger, "cannot create file upload", err)
	}

	uploadURL := (&url.URL{Path: "/uploads"}).JoinPath(token)

	result := mcpfiles.NewUploadRequestResult(
		token,
		mcpfiles.UploadTarget{
			FileID: transfer.FileID,
			Path:   uploadURL.String(),
			Method: http.MethodPut,
			Headers: map[string]string{
				"Content-Type": "application/octet-stream",
			},
			Credentials: mcpfiles.CredentialsInclude,
			ExpiresAt:   expiresAt.UTC().Format(time.RFC3339),
		},
	)

	return result, types.UploadFileOutput{}, nil
}

func (r *Resolver) completeFileTransfer(
	ctx context.Context,
	scope *coredata.Scope,
	identityID gid.GID,
	requestState string,
	transfer fileTransferRequest,
) (*mcp.CallToolResult, types.UploadFileOutput, error) {
	fingerprint, err := transfer.fingerprint()
	if err != nil {
		return nil, types.UploadFileOutput{}, mcpx.MapError(ctx, r.logger, "cannot fingerprint file transfer request", err)
	}

	file, err := r.fileManager.CompleteUpload(ctx, scope, requestState, identityID, fingerprint)
	if err != nil {
		switch {
		case errors.Is(err, filemanager.ErrUploadNotFound):
			return nil, types.UploadFileOutput{}, invalidRequestStateError(filemanager.ErrUploadNotFound)
		case errors.Is(err, filemanager.ErrUploadRequestMismatch):
			return nil, types.UploadFileOutput{}, invalidRequestStateError(filemanager.ErrUploadRequestMismatch)
		case errors.Is(err, filemanager.ErrUploadNotReceived):
			return nil, types.UploadFileOutput{}, filemanager.ErrUploadNotReceived
		}

		return nil, types.UploadFileOutput{}, mcpx.MapError(ctx, r.logger, "cannot complete file upload", err)
	}

	return nil, newUploadFileOutput(file), nil
}

func (r *Resolver) saveInlineFile(
	ctx context.Context,
	scope *coredata.Scope,
	transfer fileTransferRequest,
	data string,
) (*mcp.CallToolResult, types.UploadFileOutput, error) {
	payload, err := decodeFileContent(data, mcpFilesMaxInlineBytes)
	if err != nil {
		return nil, types.UploadFileOutput{}, fmt.Errorf("file.data must be valid base64 of at most %d decoded bytes", mcpFilesMaxInlineBytes)
	}

	if err := transfer.verify(payload); err != nil {
		return nil, types.UploadFileOutput{}, fmt.Errorf("cannot verify file.data: %w", err)
	}

	file, err := r.fileManager.SaveFile(
		ctx,
		scope,
		filemanager.SaveFileRequest{
			OrganizationID: transfer.OrganizationID,
			FileName:       transfer.FileName,
			MimeType:       transfer.MimeType,
			Content:        bytes.NewReader(payload),
		},
	)
	if err != nil {
		return nil, types.UploadFileOutput{}, mcpx.MapError(ctx, r.logger, "cannot save file", err)
	}

	return nil, newUploadFileOutput(file), nil
}

// receiveFileUpload serves the PUT that carries the bytes of an out-of-band
// upload.
func (r *Resolver) receiveFileUpload(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	identity := authn.IdentityFromContext(ctx)

	if err := r.fileManager.ReceiveUpload(ctx, chi.URLParam(req, "token"), identity.ID, req.Body); err != nil {
		switch {
		case errors.Is(err, filemanager.ErrUploadNotFound):
			jsonx.RenderNotFound(w, filemanager.ErrUploadNotFound)
		case errors.Is(err, filemanager.ErrUploadAlreadyReceived):
			jsonx.RenderConflict(w, filemanager.ErrUploadAlreadyReceived)
		case errors.Is(err, filemanager.ErrUploadSizeMismatch):
			jsonx.RenderBadRequest(w, filemanager.ErrUploadSizeMismatch)
		case errors.Is(err, filemanager.ErrUploadDigestMismatch):
			jsonx.RenderBadRequest(w, filemanager.ErrUploadDigestMismatch)
		case errors.Is(err, filemanager.ErrUploadBodyRead):
			jsonx.RenderBadRequest(w, filemanager.ErrUploadBodyRead)
		default:
			r.logger.ErrorCtx(ctx, "cannot receive file upload", log.Error(err))
			jsonx.RenderInternalServerError(w)
		}

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func newFileTransferRequest(args uploadFileTransferArgs) (fileTransferRequest, error) {
	fileID := strings.TrimSpace(args.File.ID)
	if fileID == "" || utf8.RuneCountInString(fileID) > maxFileIDLength {
		return fileTransferRequest{}, fmt.Errorf("file.id is required and must be 1 to %d characters", maxFileIDLength)
	}

	if args.File.Size < 0 {
		return fileTransferRequest{}, errors.New("file.size must not be negative")
	}

	fileName := strings.TrimSpace(args.File.Name)
	mimeType := filevalidation.ResolveContentType(args.File.MIMEType, fileName)

	if err := fileTransferValidator.Validate(fileName, mimeType, args.File.Size); err != nil {
		return fileTransferRequest{}, fmt.Errorf("cannot validate file: %w", err)
	}

	if len(fileName) > prosemirror.MaxFileNameBytes {
		return fileTransferRequest{}, fmt.Errorf("file.name must be at most %d bytes", prosemirror.MaxFileNameBytes)
	}

	digest, err := decodeFileDigest(args.File.Digest)
	if err != nil {
		return fileTransferRequest{}, fmt.Errorf("cannot decode file.digest: %w", err)
	}

	return fileTransferRequest{
		OrganizationID: args.OrganizationID,
		FileID:         fileID,
		FileName:       fileName,
		MimeType:       mimeType,
		FileSize:       args.File.Size,
		SHA256Digest:   digest,
	}, nil
}

func (t fileTransferRequest) fingerprint() ([]byte, error) {
	raw, err := json.Marshal(t)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal file transfer request: %w", err)
	}

	return hash.SHA256(raw), nil
}

func (t fileTransferRequest) verify(payload []byte) error {
	if int64(len(payload)) != t.FileSize {
		return fmt.Errorf("decoded size %d does not match declared size %d", len(payload), t.FileSize)
	}

	if t.SHA256Digest != nil && !bytes.Equal(hash.SHA256(payload), t.SHA256Digest) {
		return errors.New("file digest mismatch")
	}

	return nil
}

func decodeFileDigest(digest *mcpfiles.FileDigest) ([]byte, error) {
	if digest == nil {
		return nil, nil
	}

	if digest.Algorithm != "sha-256" {
		return nil, fmt.Errorf("unsupported digest algorithm %q", digest.Algorithm)
	}

	value, err := base64.RawURLEncoding.DecodeString(digest.Value)
	if err != nil || len(value) != sha256.Size {
		return nil, errors.New("file.digest.value must be a base64url-encoded SHA-256 digest without padding")
	}

	return value, nil
}

func invalidRequestStateError(err error) error {
	return &jsonrpc.Error{
		Code:    jsonrpc.CodeInvalidParams,
		Message: fmt.Sprintf("invalid requestState: %s", err),
	}
}

func missingUploadCapabilityError() error {
	required := &mcp.ClientCapabilities{}
	required.AddExtension(
		mcpfiles.FilesExtensionID,
		map[string]any{"upload": map[string]any{}},
	)

	data, err := json.Marshal(mcp.MissingRequiredClientCapabilityData{RequiredCapabilities: required})
	if err != nil {
		return fmt.Errorf("cannot marshal required client capabilities: %w", err)
	}

	return &jsonrpc.Error{
		Code:    mcp.CodeMissingRequiredClientCapabilities,
		Message: "out-of-band upload requires the client's files upload capability; send file.data inline or use uploadFile",
		Data:    data,
	}
}

func newUploadFileOutput(file *coredata.File) types.UploadFileOutput {
	return types.UploadFileOutput{
		ID:       file.ID,
		FileName: file.FileName,
		MimeType: file.MimeType,
		Size:     int(file.FileSize),
	}
}
