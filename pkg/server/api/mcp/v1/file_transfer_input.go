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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/hash"
	"go.probo.inc/probo/pkg/filemanager"
	"go.probo.inc/probo/pkg/filevalidation"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/server/api/authn"
	"go.probo.inc/probo/pkg/server/api/mcp/mcpfiles"
	"go.probo.inc/probo/pkg/server/api/mcp/mcpx"
)

const (
	pdfMaxFileSize       = 30 * 1024 * 1024
	importMaxFileSize    = 10 * 1024 * 1024
	brandLogoMaxFileSize = 10 * 1024 * 1024
)

var (
	pdfFileValidator = filevalidation.NewValidator(
		filevalidation.WithMimeTypes("application/pdf"),
		filevalidation.WithMaxFileSize(pdfMaxFileSize),
	)

	jsonImportValidator = filevalidation.NewValidator(
		filevalidation.WithMimeTypes("application/json"),
		filevalidation.WithMaxFileSize(importMaxFileSize),
	)

	imageFileValidator = filevalidation.NewValidator(
		filevalidation.WithCategories(filevalidation.CategoryImage),
		filevalidation.WithMaxFileSize(brandLogoMaxFileSize),
	)
)

type (
	resolvedFile struct {
		FileName string
		MimeType string
		FileSize int64
		Content  io.Reader
		closeFn  func()
		consume  func(ctx context.Context)
	}
)

func (f *resolvedFile) Close() {
	if f != nil && f.closeFn != nil {
		f.closeFn()
	}
}

func (f *resolvedFile) Consume(ctx context.Context) {
	if f != nil && f.consume != nil {
		f.consume(ctx)
	}
}

func (r *Resolver) resolveFileInput(
	ctx context.Context,
	req *mcp.CallToolRequest,
	scope *coredata.Scope,
	organizationID gid.GID,
	fileInput mcpfiles.FileInput,
	fingerprintPayload any,
	validator *filevalidation.FileValidator,
) (*resolvedFile, *mcp.CallToolResult, error) {
	fileID := strings.TrimSpace(fileInput.ID)
	if fileID == "" || utf8.RuneCountInString(fileID) > maxFileIDLength {
		return nil, nil, fmt.Errorf("file.id is required and must be 1 to %d characters", maxFileIDLength)
	}

	if fileInput.Size < 0 {
		return nil, nil, errors.New("file.size must not be negative")
	}

	fileName := strings.TrimSpace(fileInput.Name)
	mimeType := filevalidation.ResolveContentType(fileInput.MIMEType, fileName)

	if validator != nil {
		if err := validator.Validate(fileName, mimeType, fileInput.Size); err != nil {
			return nil, nil, fmt.Errorf("cannot validate file: %w", err)
		}
	}

	if len(fileName) > prosemirror.MaxFileNameBytes {
		return nil, nil, fmt.Errorf("file.name must be at most %d bytes", prosemirror.MaxFileNameBytes)
	}

	digest, err := decodeFileDigest(fileInput.Digest)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot decode file.digest: %w", err)
	}

	transfer := fileTransferRequest{
		OrganizationID: organizationID,
		FileID:         fileID,
		FileName:       fileName,
		MimeType:       mimeType,
		FileSize:       fileInput.Size,
		SHA256Digest:   digest,
	}

	rawFingerprint, err := json.Marshal(
		struct {
			Transfer fileTransferRequest `json:"transfer"`
			Payload  any                 `json:"payload"`
		}{
			Transfer: transfer,
			Payload:  fingerprintPayload,
		},
	)
	if err != nil {
		return nil, nil, mcpx.MapError(ctx, r.logger, "cannot fingerprint file transfer request", err)
	}

	fingerprint := hash.SHA256(rawFingerprint)
	identity := authn.IdentityFromContext(ctx)

	if req.Params.RequestState != "" {
		token := req.Params.RequestState

		opened, err := r.fileManager.OpenUpload(ctx, scope, token, identity.ID, fingerprint)
		if err != nil {
			switch {
			case errors.Is(err, filemanager.ErrUploadNotFound):
				return nil, nil, invalidRequestStateError(filemanager.ErrUploadNotFound)
			case errors.Is(err, filemanager.ErrUploadRequestMismatch):
				return nil, nil, invalidRequestStateError(filemanager.ErrUploadRequestMismatch)
			case errors.Is(err, filemanager.ErrUploadNotReceived):
				return nil, nil, filemanager.ErrUploadNotReceived
			}

			return nil, nil, mcpx.MapError(ctx, r.logger, "cannot open file upload", err)
		}

		return &resolvedFile{
			FileName: opened.FileName,
			MimeType: opened.MimeType,
			FileSize: opened.FileSize,
			Content:  opened.Body,
			closeFn:  func() { _ = opened.Body.Close() },
			consume: func(consumeCtx context.Context) {
				if err := r.fileManager.ConsumeUpload(context.WithoutCancel(consumeCtx), scope, token); err != nil {
					r.logger.ErrorCtx(consumeCtx, "cannot consume staged file upload", log.Error(err))
				}
			},
		}, nil, nil
	}

	if fileInput.Data != nil {
		payload, err := decodeFileContent(*fileInput.Data, mcpFilesMaxInlineBytes)
		if err != nil {
			return nil, nil, fmt.Errorf("file.data must be valid base64 of at most %d decoded bytes", mcpFilesMaxInlineBytes)
		}

		if err := transfer.verify(payload); err != nil {
			return nil, nil, fmt.Errorf("cannot verify file.data: %w", err)
		}

		return &resolvedFile{
			FileName: transfer.FileName,
			MimeType: transfer.MimeType,
			FileSize: int64(len(payload)),
			Content:  bytes.NewReader(payload),
		}, nil, nil
	}

	if !mcpfiles.ParseFilesClientCapabilities(req).Upload {
		return nil, nil, missingUploadCapabilityError()
	}

	expiresAt := time.Now().Add(mcpFilesUploadTTL)

	token, err := r.fileManager.CreateUpload(
		ctx,
		scope,
		filemanager.CreateUploadRequest{
			OrganizationID:     organizationID,
			IdentityID:         identity.ID,
			FileName:           transfer.FileName,
			MimeType:           transfer.MimeType,
			FileSize:           transfer.FileSize,
			SHA256Digest:       transfer.SHA256Digest,
			RequestFingerprint: fingerprint,
			ExpiresAt:          expiresAt,
		},
	)
	if err != nil {
		return nil, nil, mcpx.MapError(ctx, r.logger, "cannot create file upload", err)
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

	return nil, result, nil
}
