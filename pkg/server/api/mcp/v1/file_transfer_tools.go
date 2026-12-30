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
	mcpgenmcp "go.probo.inc/mcpgen/mcp"
	"go.probo.inc/probo/pkg/complianceportal/management"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/hash"
	employeeportalmgmt "go.probo.inc/probo/pkg/employeeportal/management"
	"go.probo.inc/probo/pkg/filemanager"
	"go.probo.inc/probo/pkg/filevalidation"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/server/api/authn"
	"go.probo.inc/probo/pkg/server/api/mcp/mcpfiles"
	"go.probo.inc/probo/pkg/server/api/mcp/mcpx"
	"go.probo.inc/probo/pkg/server/api/mcp/v1/types"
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

	uploadInternalControlEvidenceArgs struct {
		InternalControlID gid.GID            `json:"internal_control_id"`
		File              mcpfiles.FileInput `json:"file"`
	}

	uploadInternalControlEvidenceOutput struct {
		Evidence *types.Evidence `json:"evidence"`
	}

	uploadAuditReportArgs struct {
		AuditID gid.GID            `json:"audit_id"`
		File    mcpfiles.FileInput `json:"file"`
	}

	uploadAuditReportOutput struct {
		Audit *types.Audit `json:"audit"`
	}

	uploadThirdPartyComplianceReportArgs struct {
		ThirdPartyID gid.GID            `json:"third_party_id"`
		ReportDate   time.Time          `json:"report_date"`
		ValidUntil   *time.Time         `json:"valid_until,omitempty"`
		ReportName   string             `json:"report_name"`
		File         mcpfiles.FileInput `json:"file"`
	}

	thirdPartyComplianceReportOutput struct {
		ID           gid.GID    `json:"id"`
		ThirdPartyID gid.GID    `json:"third_party_id"`
		ReportName   string     `json:"report_name"`
		ReportDate   time.Time  `json:"report_date"`
		ValidUntil   *time.Time `json:"valid_until,omitempty"`
		FileID       *gid.GID   `json:"file_id,omitempty"`
		CreatedAt    time.Time  `json:"created_at"`
		UpdatedAt    time.Time  `json:"updated_at"`
	}

	uploadThirdPartyComplianceReportOutput struct {
		ThirdPartyComplianceReport thirdPartyComplianceReportOutput `json:"third_party_compliance_report"`
	}

	uploadThirdPartyAgreementTransferArgs struct {
		ThirdPartyID gid.GID                          `json:"third_party_id"`
		Title        string                           `json:"title"`
		Type         coredata.ThirdPartyAgreementType `json:"type"`
		Validity     *types.Period                    `json:"validity,omitempty"`
		File         mcpfiles.FileInput               `json:"file"`
	}

	createCompliancePortalFileArgs struct {
		CompliancePortalID         gid.GID                             `json:"compliance_portal_id"`
		Name                       string                              `json:"name"`
		Category                   string                              `json:"category"`
		CompliancePortalVisibility coredata.CompliancePortalVisibility `json:"compliance_portal_visibility"`
		File                       mcpfiles.FileInput                  `json:"file"`
	}

	createCompliancePortalFileOutput struct {
		CompliancePortalFile *types.CompliancePortalFile `json:"compliance_portal_file"`
	}

	uploadCompliancePortalNDAArgs struct {
		CompliancePortalID gid.GID            `json:"compliance_portal_id"`
		FileName           *string            `json:"file_name,omitempty"`
		File               mcpfiles.FileInput `json:"file"`
	}

	uploadCompliancePortalNDAOutput struct {
		CompliancePortal *types.CompliancePortal `json:"compliance_portal"`
	}

	importFrameworkArgs struct {
		OrganizationID gid.GID            `json:"organization_id"`
		File           mcpfiles.FileInput `json:"file"`
	}

	importFrameworkOutput struct {
		Framework *types.Framework `json:"framework"`
	}

	importInternalControlArgs struct {
		OrganizationID gid.GID            `json:"organization_id"`
		File           mcpfiles.FileInput `json:"file"`
	}

	importInternalControlOutput struct {
		InternalControls []*types.InternalControl `json:"internal_controls"`
	}

	updateCompliancePortalBrandArgs struct {
		CompliancePortalID gid.GID             `json:"compliance_portal_id"`
		LogoFile           *mcpfiles.FileInput `json:"logo_file,omitempty"`
		DarkLogoFile       *mcpfiles.FileInput `json:"dark_logo_file,omitempty"`
	}

	updateCompliancePortalBrandOutput struct {
		CompliancePortal *types.CompliancePortal `json:"compliance_portal"`
	}

	updateEmployeePortalBrandArgs struct {
		EmployeePortalID gid.GID             `json:"employee_portal_id"`
		LogoFile         *mcpfiles.FileInput `json:"logo_file,omitempty"`
		DarkLogoFile     *mcpfiles.FileInput `json:"dark_logo_file,omitempty"`
	}

	updateEmployeePortalBrandOutput struct {
		EmployeePortal *types.EmployeePortal `json:"employee_portal"`
	}

	uploadCompliancePortalReferenceLogoArgs struct {
		ID   gid.GID            `json:"id"`
		File mcpfiles.FileInput `json:"file"`
	}

	uploadCompliancePortalReferenceLogoOutput struct {
		CompliancePortalReference *types.CompliancePortalReference `json:"compliance_portal_reference"`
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

func addRecoveredTool[In, Out any](
	srv *mcp.Server,
	tool *mcp.Tool,
	recoverFunc mcpgenmcp.RecoverFunc,
	handler func(context.Context, *mcp.CallToolRequest, In) (*mcp.CallToolResult, Out, error),
) {
	mcp.AddTool(
		srv,
		tool,
		func(
			ctx context.Context,
			req *mcp.CallToolRequest,
			input In,
		) (result *mcp.CallToolResult, output Out, err error) {
			defer func() {
				if r := recover(); r != nil {
					err = recoverFunc(ctx, r)
				}
			}()

			return handler(ctx, req, input)
		},
	)
}

func standardUploadAnnotations(title string) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    false,
		DestructiveHint: new(false),
		IdempotentHint:  false,
		OpenWorldHint:   new(false),
	}
}

func registerFileTransferTools(srv *mcp.Server, r *Resolver, recoverFunc mcpgenmcp.RecoverFunc) {
	addRecoveredTool(
		srv,
		&mcp.Tool{
			Name:        "uploadInternalControlEvidence",
			Title:       "Upload Internal Control Evidence",
			Description: "Upload a file as evidence for an internal control using io.modelcontextprotocol/files.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"internal_control_id": map[string]any{
						"type":        "string",
						"description": "The ID of the internal control to attach the evidence to.",
					},
					"file": mcpfiles.FileInputJSONSchema(nil, fileTransferValidator.MaxFileSize),
				},
				"required": []string{"internal_control_id", "file"},
			},
			Annotations: standardUploadAnnotations("Upload Internal Control Evidence"),
		},
		recoverFunc,
		r.uploadInternalControlEvidence,
	)

	addRecoveredTool(
		srv,
		&mcp.Tool{
			Name:        "uploadAuditReport",
			Title:       "Upload Audit Report",
			Description: "Upload a PDF report to an audit using io.modelcontextprotocol/files.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"audit_id": map[string]any{
						"type":        "string",
						"description": "The ID of the audit to attach the report to.",
					},
					"file": mcpfiles.FileInputJSONSchema([]string{"application/pdf"}, pdfMaxFileSize),
				},
				"required": []string{"audit_id", "file"},
			},
			Annotations: standardUploadAnnotations("Upload Audit Report"),
		},
		recoverFunc,
		r.uploadAuditReport,
	)

	addRecoveredTool(
		srv,
		&mcp.Tool{
			Name:        "uploadThirdPartyComplianceReport",
			Title:       "Upload Third Party Compliance Report",
			Description: "Upload a compliance report for a third party using io.modelcontextprotocol/files.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"third_party_id": map[string]any{
						"type":        "string",
						"description": "The ID of the third party.",
					},
					"report_name": map[string]any{
						"type":        "string",
						"description": "Display name for the compliance report.",
					},
					"report_date": map[string]any{
						"type":        "string",
						"format":      "date-time",
						"description": "Date of the compliance report (RFC 3339).",
					},
					"valid_until": map[string]any{
						"type":        "string",
						"format":      "date-time",
						"description": "Optional expiration date of the compliance report (RFC 3339).",
					},
					"file": mcpfiles.FileInputJSONSchema([]string{"application/pdf"}, pdfMaxFileSize),
				},
				"required": []string{"third_party_id", "report_name", "report_date", "file"},
			},
			Annotations: standardUploadAnnotations("Upload Third Party Compliance Report"),
		},
		recoverFunc,
		r.uploadThirdPartyComplianceReport,
	)

	addRecoveredTool(
		srv,
		&mcp.Tool{
			Name:        "uploadThirdPartyAgreementTransfer",
			Title:       "Upload Third Party Agreement Transfer",
			Description: "Upload a PDF agreement for a third party using io.modelcontextprotocol/files.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"third_party_id": map[string]any{
						"type":        "string",
						"description": "The ID of the third party.",
					},
					"title": map[string]any{
						"type":        "string",
						"description": "Title of the agreement.",
					},
					"type": map[string]any{
						"type":        "string",
						"description": "Agreement type (e.g. DPA, BAA, MSA, NDA, SLA, OTHER).",
					},
					"validity": map[string]any{
						"type":        "object",
						"description": "Optional validity period with valid_from and valid_until.",
					},
					"file": mcpfiles.FileInputJSONSchema([]string{"application/pdf"}, probo.ThirdPartyAgreementMaxFileSize),
				},
				"required": []string{"third_party_id", "title", "type", "file"},
			},
			Annotations: standardUploadAnnotations("Upload Third Party Agreement Transfer"),
		},
		recoverFunc,
		r.uploadThirdPartyAgreementTransfer,
	)

	addRecoveredTool(
		srv,
		&mcp.Tool{
			Name:        "createCompliancePortalFile",
			Title:       "Create Compliance Portal File",
			Description: "Upload a file to a compliance portal using io.modelcontextprotocol/files.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"compliance_portal_id": map[string]any{
						"type":        "string",
						"description": "The ID of the compliance portal.",
					},
					"name": map[string]any{
						"type":        "string",
						"description": "Display name of the file.",
					},
					"category": map[string]any{
						"type":        "string",
						"description": "Category under which the file is listed.",
					},
					"compliance_portal_visibility": map[string]any{
						"type":        "string",
						"enum":        []string{"NONE", "PRIVATE", "PUBLIC"},
						"description": "Visibility of the file on the compliance portal.",
					},
					"file": mcpfiles.FileInputJSONSchema(nil, fileTransferValidator.MaxFileSize),
				},
				"required": []string{"compliance_portal_id", "name", "category", "compliance_portal_visibility", "file"},
			},
			Annotations: standardUploadAnnotations("Create Compliance Portal File"),
		},
		recoverFunc,
		r.createCompliancePortalFile,
	)

	addRecoveredTool(
		srv,
		&mcp.Tool{
			Name:        "uploadCompliancePortalNDA",
			Title:       "Upload Compliance Portal NDA",
			Description: "Upload a PDF NDA for a compliance portal using io.modelcontextprotocol/files.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"compliance_portal_id": map[string]any{
						"type":        "string",
						"description": "The ID of the compliance portal.",
					},
					"file_name": map[string]any{
						"type":        "string",
						"description": "Optional override for the NDA file name; defaults to file.name.",
					},
					"file": mcpfiles.FileInputJSONSchema([]string{"application/pdf"}, pdfMaxFileSize),
				},
				"required": []string{"compliance_portal_id", "file"},
			},
			Annotations: standardUploadAnnotations("Upload Compliance Portal NDA"),
		},
		recoverFunc,
		r.uploadCompliancePortalNDA,
	)

	addRecoveredTool(
		srv,
		&mcp.Tool{
			Name:        "importFramework",
			Title:       "Import Framework",
			Description: "Import a framework from a JSON file using io.modelcontextprotocol/files.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"organization_id": map[string]any{
						"type":        "string",
						"description": "The ID of the organization to import the framework into.",
					},
					"file": mcpfiles.FileInputJSONSchema([]string{"application/json"}, importMaxFileSize),
				},
				"required": []string{"organization_id", "file"},
			},
			Annotations: standardUploadAnnotations("Import Framework"),
		},
		recoverFunc,
		r.importFramework,
	)

	addRecoveredTool(
		srv,
		&mcp.Tool{
			Name:        "importInternalControl",
			Title:       "Import Internal Control",
			Description: "Import internal controls from a JSON file using io.modelcontextprotocol/files.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"organization_id": map[string]any{
						"type":        "string",
						"description": "The ID of the organization to import internal controls into.",
					},
					"file": mcpfiles.FileInputJSONSchema([]string{"application/json"}, importMaxFileSize),
				},
				"required": []string{"organization_id", "file"},
			},
			Annotations: standardUploadAnnotations("Import Internal Control"),
		},
		recoverFunc,
		r.importInternalControl,
	)

	addRecoveredTool(
		srv,
		&mcp.Tool{
			Name:        "updateCompliancePortalBrand",
			Title:       "Update Compliance Portal Brand",
			Description: "Upload a light or dark logo for a compliance portal using io.modelcontextprotocol/files.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"compliance_portal_id": map[string]any{
						"type":        "string",
						"description": "The ID of the compliance portal.",
					},
					"logo_file":      mcpfiles.FileInputJSONSchema([]string{"image/*"}, brandLogoMaxFileSize),
					"dark_logo_file": mcpfiles.FileInputJSONSchema([]string{"image/*"}, brandLogoMaxFileSize),
				},
				"required": []string{"compliance_portal_id"},
			},
			Annotations: standardUploadAnnotations("Update Compliance Portal Brand"),
		},
		recoverFunc,
		r.updateCompliancePortalBrand,
	)

	addRecoveredTool(
		srv,
		&mcp.Tool{
			Name:        "updateEmployeePortalBrand",
			Title:       "Update Employee Portal Brand",
			Description: "Upload a light or dark logo for an employee portal using io.modelcontextprotocol/files.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"employee_portal_id": map[string]any{
						"type":        "string",
						"description": "The ID of the employee portal.",
					},
					"logo_file":      mcpfiles.FileInputJSONSchema([]string{"image/*"}, brandLogoMaxFileSize),
					"dark_logo_file": mcpfiles.FileInputJSONSchema([]string{"image/*"}, brandLogoMaxFileSize),
				},
				"required": []string{"employee_portal_id"},
			},
			Annotations: standardUploadAnnotations("Update Employee Portal Brand"),
		},
		recoverFunc,
		r.updateEmployeePortalBrand,
	)

	addRecoveredTool(
		srv,
		&mcp.Tool{
			Name:        "uploadCompliancePortalReferenceLogo",
			Title:       "Upload Compliance Portal Reference Logo",
			Description: "Upload a logo image for a compliance portal reference using io.modelcontextprotocol/files.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "string",
						"description": "The ID of the compliance portal reference.",
					},
					"file": mcpfiles.FileInputJSONSchema([]string{"image/*"}, brandLogoMaxFileSize),
				},
				"required": []string{"id", "file"},
			},
			Annotations: standardUploadAnnotations("Upload Compliance Portal Reference Logo"),
		},
		recoverFunc,
		r.uploadCompliancePortalReferenceLogo,
	)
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

func (r *Resolver) uploadInternalControlEvidence(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *uploadInternalControlEvidenceArgs,
) (*mcp.CallToolResult, uploadInternalControlEvidenceOutput, error) {
	scope, err := r.Authorize(ctx, input.InternalControlID, probo.ActionInternalControlEvidenceUpload)
	if err != nil {
		return nil, uploadInternalControlEvidenceOutput{}, err
	}

	internalControl, err := r.proboSvc.InternalControls.Get(ctx, scope, input.InternalControlID)
	if err != nil {
		return nil, uploadInternalControlEvidenceOutput{}, mcpx.MapError(ctx, r.logger, "cannot load internal control", err)
	}

	resolved, uploadReq, err := r.resolveFileInput(
		ctx,
		req,
		scope,
		internalControl.OrganizationID,
		input.File,
		map[string]any{
			"tool":                "uploadInternalControlEvidence",
			"internal_control_id": input.InternalControlID,
		},
		fileTransferValidator,
	)
	if err != nil || uploadReq != nil {
		return uploadReq, uploadInternalControlEvidenceOutput{}, err
	}

	defer resolved.Close()

	evidence, err := r.proboSvc.Evidences.UploadInternalControlEvidence(
		ctx,
		scope,
		probo.UploadInternalControlEvidenceRequest{
			InternalControlID: input.InternalControlID,
			File: probo.FileUpload{
				Content:     resolved.Content,
				Filename:    resolved.FileName,
				Size:        resolved.FileSize,
				ContentType: resolved.MimeType,
			},
		},
	)
	if err != nil {
		return nil, uploadInternalControlEvidenceOutput{}, mcpx.MapError(ctx, r.logger, "cannot upload internal control evidence", err)
	}

	resolved.Consume(ctx)

	var file *types.File

	if evidence.EvidenceFileId != nil {
		loaded, err := r.loadFile(ctx, scope, *evidence.EvidenceFileId)
		if err == nil {
			file = loaded
		}
	}

	return nil, uploadInternalControlEvidenceOutput{
		Evidence: types.NewEvidence(evidence, file),
	}, nil
}

func (r *Resolver) uploadAuditReport(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *uploadAuditReportArgs,
) (*mcp.CallToolResult, uploadAuditReportOutput, error) {
	scope, err := r.Authorize(ctx, input.AuditID, probo.ActionAuditReportUpload)
	if err != nil {
		return nil, uploadAuditReportOutput{}, err
	}

	audit, err := r.proboSvc.Audits.Get(ctx, scope, input.AuditID)
	if err != nil {
		return nil, uploadAuditReportOutput{}, mcpx.MapError(ctx, r.logger, "cannot load audit", err)
	}

	resolved, uploadReq, err := r.resolveFileInput(
		ctx,
		req,
		scope,
		audit.OrganizationID,
		input.File,
		map[string]any{
			"tool":     "uploadAuditReport",
			"audit_id": input.AuditID,
		},
		pdfFileValidator,
	)
	if err != nil || uploadReq != nil {
		return uploadReq, uploadAuditReportOutput{}, err
	}

	defer resolved.Close()

	updatedAudit, err := r.proboSvc.Audits.UploadReport(
		ctx,
		scope,
		&probo.UploadAuditReportRequest{
			AuditID: input.AuditID,
			File: probo.File{
				Content:     resolved.Content,
				Filename:    resolved.FileName,
				Size:        resolved.FileSize,
				ContentType: resolved.MimeType,
			},
		},
	)
	if err != nil {
		return nil, uploadAuditReportOutput{}, mcpx.MapError(ctx, r.logger, "cannot upload audit report", err)
	}

	resolved.Consume(ctx)

	auditOut, err := r.newAudit(ctx, scope, updatedAudit)
	if err != nil {
		return nil, uploadAuditReportOutput{}, mcpx.MapError(ctx, r.logger, "cannot format audit", err)
	}

	return nil, uploadAuditReportOutput{Audit: auditOut}, nil
}

func (r *Resolver) uploadThirdPartyComplianceReport(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *uploadThirdPartyComplianceReportArgs,
) (*mcp.CallToolResult, uploadThirdPartyComplianceReportOutput, error) {
	scope, err := r.Authorize(ctx, input.ThirdPartyID, probo.ActionThirdPartyComplianceReportUpload)
	if err != nil {
		return nil, uploadThirdPartyComplianceReportOutput{}, err
	}

	thirdParty, err := r.proboSvc.ThirdParties.Get(ctx, scope, input.ThirdPartyID)
	if err != nil {
		return nil, uploadThirdPartyComplianceReportOutput{}, mcpx.MapError(ctx, r.logger, "cannot load third party", err)
	}

	resolved, uploadReq, err := r.resolveFileInput(
		ctx,
		req,
		scope,
		thirdParty.OrganizationID,
		input.File,
		map[string]any{
			"tool":           "uploadThirdPartyComplianceReport",
			"third_party_id": input.ThirdPartyID,
			"report_name":    input.ReportName,
			"report_date":    input.ReportDate,
			"valid_until":    input.ValidUntil,
		},
		pdfFileValidator,
	)
	if err != nil || uploadReq != nil {
		return uploadReq, uploadThirdPartyComplianceReportOutput{}, err
	}

	defer resolved.Close()

	report, err := r.proboSvc.ThirdPartyComplianceReports.Upload(
		ctx,
		scope,
		input.ThirdPartyID,
		&probo.ThirdPartyComplianceReportCreateRequest{
			File: probo.FileUpload{
				Filename:    resolved.FileName,
				Size:        resolved.FileSize,
				Content:     resolved.Content,
				ContentType: resolved.MimeType,
			},
			ReportDate: input.ReportDate,
			ValidUntil: input.ValidUntil,
			ReportName: input.ReportName,
		},
	)
	if err != nil {
		return nil, uploadThirdPartyComplianceReportOutput{}, mcpx.MapError(ctx, r.logger, "cannot upload third party compliance report", err)
	}

	resolved.Consume(ctx)

	return nil, uploadThirdPartyComplianceReportOutput{
		ThirdPartyComplianceReport: thirdPartyComplianceReportOutput{
			ID:           report.ID,
			ThirdPartyID: report.ThirdPartyID,
			ReportName:   report.ReportName,
			ReportDate:   report.ReportDate,
			ValidUntil:   report.ValidUntil,
			FileID:       report.ReportFileId,
			CreatedAt:    report.CreatedAt,
			UpdatedAt:    report.UpdatedAt,
		},
	}, nil
}

func (r *Resolver) uploadThirdPartyAgreementTransfer(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *uploadThirdPartyAgreementTransferArgs,
) (*mcp.CallToolResult, types.UploadThirdPartyAgreementOutput, error) {
	scope, err := r.Authorize(ctx, input.ThirdPartyID, probo.ActionThirdPartyAgreementUpload)
	if err != nil {
		return nil, types.UploadThirdPartyAgreementOutput{}, err
	}

	thirdParty, err := r.proboSvc.ThirdParties.Get(ctx, scope, input.ThirdPartyID)
	if err != nil {
		return nil, types.UploadThirdPartyAgreementOutput{}, mcpx.MapError(ctx, r.logger, "cannot load third party", err)
	}

	resolved, uploadReq, err := r.resolveFileInput(
		ctx,
		req,
		scope,
		thirdParty.OrganizationID,
		input.File,
		map[string]any{
			"tool":           "uploadThirdPartyAgreementTransfer",
			"third_party_id": input.ThirdPartyID,
			"title":          input.Title,
			"type":           input.Type,
			"validity":       input.Validity,
		},
		pdfFileValidator,
	)
	if err != nil || uploadReq != nil {
		return uploadReq, types.UploadThirdPartyAgreementOutput{}, err
	}

	defer resolved.Close()

	validFrom, validUntil := types.PeriodDates(input.Validity)

	agreement, err := r.proboSvc.ThirdPartyAgreements.Upload(
		ctx,
		scope,
		input.ThirdPartyID,
		&probo.ThirdPartyAgreementCreateRequest{
			File: probo.FileUpload{
				Content:     resolved.Content,
				Filename:    resolved.FileName,
				Size:        resolved.FileSize,
				ContentType: resolved.MimeType,
			},
			Title:      input.Title,
			Type:       input.Type,
			ValidFrom:  validFrom,
			ValidUntil: validUntil,
		},
	)
	if err != nil {
		return nil, types.UploadThirdPartyAgreementOutput{}, mcpx.MapError(ctx, r.logger, "cannot upload third party agreement", err)
	}

	resolved.Consume(ctx)

	return nil, types.UploadThirdPartyAgreementOutput{
		ThirdPartyAgreement: types.NewThirdPartyAgreement(agreement),
	}, nil
}

func (r *Resolver) createCompliancePortalFile(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *createCompliancePortalFileArgs,
) (*mcp.CallToolResult, createCompliancePortalFileOutput, error) {
	scope, err := r.Authorize(ctx, input.CompliancePortalID, management.ActionCompliancePortalFileCreate)
	if err != nil {
		return nil, createCompliancePortalFileOutput{}, err
	}

	portal, err := r.management.Get(ctx, scope, input.CompliancePortalID)
	if err != nil {
		return nil, createCompliancePortalFileOutput{}, mcpx.MapError(ctx, r.logger, "cannot load compliance portal", err)
	}

	resolved, uploadReq, err := r.resolveFileInput(
		ctx,
		req,
		scope,
		portal.OrganizationID,
		input.File,
		map[string]any{
			"tool":                         "createCompliancePortalFile",
			"compliance_portal_id":         input.CompliancePortalID,
			"name":                         input.Name,
			"category":                     input.Category,
			"compliance_portal_visibility": input.CompliancePortalVisibility,
		},
		fileTransferValidator,
	)
	if err != nil || uploadReq != nil {
		return uploadReq, createCompliancePortalFileOutput{}, err
	}

	defer resolved.Close()

	cpFile, err := r.management.CreateFile(
		ctx,
		scope,
		&management.CreateFileRequest{
			CompliancePortalID: input.CompliancePortalID,
			Name:               input.Name,
			Category:           input.Category,
			File: management.File{
				Content:     resolved.Content,
				Filename:    resolved.FileName,
				Size:        resolved.FileSize,
				ContentType: resolved.MimeType,
			},
			CompliancePortalVisibility: input.CompliancePortalVisibility,
		},
	)
	if err != nil {
		return nil, createCompliancePortalFileOutput{}, mcpx.MapError(ctx, r.logger, "cannot create compliance portal file", err)
	}

	resolved.Consume(ctx)

	var file *types.File
	if loaded, err := r.loadFile(ctx, scope, cpFile.FileID); err == nil {
		file = loaded
	}

	return nil, createCompliancePortalFileOutput{
		CompliancePortalFile: types.NewCompliancePortalFile(cpFile, file),
	}, nil
}

func (r *Resolver) uploadCompliancePortalNDA(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *uploadCompliancePortalNDAArgs,
) (*mcp.CallToolResult, uploadCompliancePortalNDAOutput, error) {
	scope, err := r.Authorize(ctx, input.CompliancePortalID, management.ActionCompliancePortalNonDisclosureAgreementUpload)
	if err != nil {
		return nil, uploadCompliancePortalNDAOutput{}, err
	}

	portal, err := r.management.Get(ctx, scope, input.CompliancePortalID)
	if err != nil {
		return nil, uploadCompliancePortalNDAOutput{}, mcpx.MapError(ctx, r.logger, "cannot load compliance portal", err)
	}

	resolved, uploadReq, err := r.resolveFileInput(
		ctx,
		req,
		scope,
		portal.OrganizationID,
		input.File,
		map[string]any{
			"tool":                 "uploadCompliancePortalNDA",
			"compliance_portal_id": input.CompliancePortalID,
			"file_name":            input.FileName,
		},
		pdfFileValidator,
	)
	if err != nil || uploadReq != nil {
		return uploadReq, uploadCompliancePortalNDAOutput{}, err
	}

	defer resolved.Close()

	fileName := resolved.FileName
	if input.FileName != nil && strings.TrimSpace(*input.FileName) != "" {
		fileName = strings.TrimSpace(*input.FileName)
	}

	updatedPortal, _, err := r.management.UploadNDA(
		ctx,
		scope,
		&management.UploadNDARequest{
			CompliancePortalID: input.CompliancePortalID,
			File:               resolved.Content,
			FileName:           fileName,
		},
	)
	if err != nil {
		return nil, uploadCompliancePortalNDAOutput{}, mcpx.MapError(ctx, r.logger, "cannot upload compliance portal NDA", err)
	}

	resolved.Consume(ctx)

	return nil, uploadCompliancePortalNDAOutput{
		CompliancePortal: types.NewCompliancePortal(updatedPortal),
	}, nil
}

func (r *Resolver) importFramework(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *importFrameworkArgs,
) (*mcp.CallToolResult, importFrameworkOutput, error) {
	scope, err := r.Authorize(ctx, input.OrganizationID, probo.ActionFrameworkImport)
	if err != nil {
		return nil, importFrameworkOutput{}, err
	}

	resolved, uploadReq, err := r.resolveFileInput(
		ctx,
		req,
		scope,
		input.OrganizationID,
		input.File,
		map[string]any{
			"tool":            "importFramework",
			"organization_id": input.OrganizationID,
		},
		jsonImportValidator,
	)
	if err != nil || uploadReq != nil {
		return uploadReq, importFrameworkOutput{}, err
	}

	defer resolved.Close()

	importReq := probo.ImportFrameworkRequest{}
	if err := json.NewDecoder(resolved.Content).Decode(&importReq.Framework); err != nil {
		return nil, importFrameworkOutput{}, fmt.Errorf("cannot decode framework JSON: %w", err)
	}

	framework, err := r.proboSvc.Frameworks.Import(ctx, scope, input.OrganizationID, importReq)
	if err != nil {
		return nil, importFrameworkOutput{}, mcpx.MapError(ctx, r.logger, "cannot import framework", err)
	}

	resolved.Consume(ctx)

	return nil, importFrameworkOutput{
		Framework: types.NewFramework(framework),
	}, nil
}

func (r *Resolver) importInternalControl(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *importInternalControlArgs,
) (*mcp.CallToolResult, importInternalControlOutput, error) {
	scope, err := r.Authorize(ctx, input.OrganizationID, probo.ActionInternalControlImport)
	if err != nil {
		return nil, importInternalControlOutput{}, err
	}

	resolved, uploadReq, err := r.resolveFileInput(
		ctx,
		req,
		scope,
		input.OrganizationID,
		input.File,
		map[string]any{
			"tool":            "importInternalControl",
			"organization_id": input.OrganizationID,
		},
		jsonImportValidator,
	)
	if err != nil || uploadReq != nil {
		return uploadReq, importInternalControlOutput{}, err
	}

	defer resolved.Close()

	var importReq probo.ImportInternalControlRequest
	if err := json.NewDecoder(resolved.Content).Decode(&importReq.InternalControls); err != nil {
		return nil, importInternalControlOutput{}, fmt.Errorf("cannot decode internal controls JSON: %w", err)
	}

	identity := authn.IdentityFromContext(ctx)
	importReq.IdentityID = &identity.ID

	internalControls, err := r.proboSvc.InternalControls.Import(ctx, scope, input.OrganizationID, importReq)
	if err != nil {
		return nil, importInternalControlOutput{}, mcpx.MapError(ctx, r.logger, "cannot import internal controls", err)
	}

	resolved.Consume(ctx)

	out := make([]*types.InternalControl, 0, len(internalControls.Data))
	for _, ic := range internalControls.Data {
		out = append(out, types.NewInternalControl(ic))
	}

	return nil, importInternalControlOutput{
		InternalControls: out,
	}, nil
}

func (r *Resolver) updateCompliancePortalBrand(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *updateCompliancePortalBrandArgs,
) (*mcp.CallToolResult, updateCompliancePortalBrandOutput, error) {
	scope, err := r.Authorize(ctx, input.CompliancePortalID, management.ActionCompliancePortalUpdate)
	if err != nil {
		return nil, updateCompliancePortalBrandOutput{}, err
	}

	if input.LogoFile == nil && input.DarkLogoFile == nil {
		return nil, updateCompliancePortalBrandOutput{}, errors.New("at least one of logo_file or dark_logo_file is required")
	}

	if input.LogoFile != nil && input.DarkLogoFile != nil && input.LogoFile.Data == nil && input.DarkLogoFile.Data == nil {
		return nil, updateCompliancePortalBrandOutput{}, errors.New("upload logo_file and dark_logo_file in separate calls when using out-of-band transfer")
	}

	portal, err := r.management.Get(ctx, scope, input.CompliancePortalID)
	if err != nil {
		return nil, updateCompliancePortalBrandOutput{}, mcpx.MapError(ctx, r.logger, "cannot load compliance portal", err)
	}

	brandReq := &management.UpdateBrandRequest{
		CompliancePortalID: input.CompliancePortalID,
	}

	var toClose []*resolvedFile
	defer func() {
		for _, f := range toClose {
			f.Close()
		}
	}()

	if input.LogoFile != nil {
		resolved, uploadReq, err := r.resolveFileInput(
			ctx,
			req,
			scope,
			portal.OrganizationID,
			*input.LogoFile,
			map[string]any{
				"tool":                 "updateCompliancePortalBrand",
				"compliance_portal_id": input.CompliancePortalID,
				"field":                "logo_file",
			},
			imageFileValidator,
		)
		if err != nil || uploadReq != nil {
			return uploadReq, updateCompliancePortalBrandOutput{}, err
		}

		toClose = append(toClose, resolved)
		fu := &management.FileUpload{
			Content:     resolved.Content,
			Filename:    resolved.FileName,
			Size:        resolved.FileSize,
			ContentType: resolved.MimeType,
		}
		brandReq.LogoFile = &fu
	}

	if input.DarkLogoFile != nil {
		resolved, uploadReq, err := r.resolveFileInput(
			ctx,
			req,
			scope,
			portal.OrganizationID,
			*input.DarkLogoFile,
			map[string]any{
				"tool":                 "updateCompliancePortalBrand",
				"compliance_portal_id": input.CompliancePortalID,
				"field":                "dark_logo_file",
			},
			imageFileValidator,
		)
		if err != nil || uploadReq != nil {
			return uploadReq, updateCompliancePortalBrandOutput{}, err
		}

		toClose = append(toClose, resolved)
		fu := &management.FileUpload{
			Content:     resolved.Content,
			Filename:    resolved.FileName,
			Size:        resolved.FileSize,
			ContentType: resolved.MimeType,
		}
		brandReq.DarkLogoFile = &fu
	}

	updatedPortal, _, err := r.management.UpdateBrand(ctx, scope, brandReq)
	if err != nil {
		return nil, updateCompliancePortalBrandOutput{}, mcpx.MapError(ctx, r.logger, "cannot update compliance portal brand", err)
	}

	for _, f := range toClose {
		f.Consume(ctx)
	}

	return nil, updateCompliancePortalBrandOutput{
		CompliancePortal: types.NewCompliancePortal(updatedPortal),
	}, nil
}

func (r *Resolver) updateEmployeePortalBrand(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *updateEmployeePortalBrandArgs,
) (*mcp.CallToolResult, updateEmployeePortalBrandOutput, error) {
	scope, err := r.Authorize(ctx, input.EmployeePortalID, employeeportalmgmt.ActionEmployeePortalUploadBrand)
	if err != nil {
		return nil, updateEmployeePortalBrandOutput{}, err
	}

	if input.LogoFile == nil && input.DarkLogoFile == nil {
		return nil, updateEmployeePortalBrandOutput{}, errors.New("at least one of logo_file or dark_logo_file is required")
	}

	if input.LogoFile != nil && input.DarkLogoFile != nil && input.LogoFile.Data == nil && input.DarkLogoFile.Data == nil {
		return nil, updateEmployeePortalBrandOutput{}, errors.New("upload logo_file and dark_logo_file in separate calls when using out-of-band transfer")
	}

	portal, err := r.employeePortal.Get(ctx, scope, input.EmployeePortalID)
	if err != nil {
		return nil, updateEmployeePortalBrandOutput{}, mcpx.MapError(ctx, r.logger, "cannot load employee portal", err)
	}

	brandReq := &employeeportalmgmt.UpdateBrandRequest{
		EmployeePortalID: input.EmployeePortalID,
	}

	var toClose []*resolvedFile
	defer func() {
		for _, f := range toClose {
			f.Close()
		}
	}()

	if input.LogoFile != nil {
		resolved, uploadReq, err := r.resolveFileInput(
			ctx,
			req,
			scope,
			portal.OrganizationID,
			*input.LogoFile,
			map[string]any{
				"tool":               "updateEmployeePortalBrand",
				"employee_portal_id": input.EmployeePortalID,
				"field":              "logo_file",
			},
			imageFileValidator,
		)
		if err != nil || uploadReq != nil {
			return uploadReq, updateEmployeePortalBrandOutput{}, err
		}

		toClose = append(toClose, resolved)
		fu := &employeeportalmgmt.FileUpload{
			Content:     resolved.Content,
			Filename:    resolved.FileName,
			Size:        resolved.FileSize,
			ContentType: resolved.MimeType,
		}
		brandReq.LogoFile = &fu
	}

	if input.DarkLogoFile != nil {
		resolved, uploadReq, err := r.resolveFileInput(
			ctx,
			req,
			scope,
			portal.OrganizationID,
			*input.DarkLogoFile,
			map[string]any{
				"tool":               "updateEmployeePortalBrand",
				"employee_portal_id": input.EmployeePortalID,
				"field":              "dark_logo_file",
			},
			imageFileValidator,
		)
		if err != nil || uploadReq != nil {
			return uploadReq, updateEmployeePortalBrandOutput{}, err
		}

		toClose = append(toClose, resolved)
		fu := &employeeportalmgmt.FileUpload{
			Content:     resolved.Content,
			Filename:    resolved.FileName,
			Size:        resolved.FileSize,
			ContentType: resolved.MimeType,
		}
		brandReq.DarkLogoFile = &fu
	}

	updatedPortal, err := r.employeePortal.UpdateBrand(ctx, scope, brandReq)
	if err != nil {
		return nil, updateEmployeePortalBrandOutput{}, mcpx.MapError(ctx, r.logger, "cannot update employee portal brand", err)
	}

	for _, f := range toClose {
		f.Consume(ctx)
	}

	return nil, updateEmployeePortalBrandOutput{
		EmployeePortal: types.NewEmployeePortal(updatedPortal),
	}, nil
}

func (r *Resolver) uploadCompliancePortalReferenceLogo(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *uploadCompliancePortalReferenceLogoArgs,
) (*mcp.CallToolResult, uploadCompliancePortalReferenceLogoOutput, error) {
	scope, err := r.Authorize(ctx, input.ID, management.ActionCompliancePortalReferenceUpdate)
	if err != nil {
		return nil, uploadCompliancePortalReferenceLogoOutput{}, err
	}

	reference, err := r.management.GetReference(ctx, scope, input.ID)
	if err != nil {
		return nil, uploadCompliancePortalReferenceLogoOutput{}, mcpx.MapError(ctx, r.logger, "cannot load compliance portal reference", err)
	}

	resolved, uploadReq, err := r.resolveFileInput(
		ctx,
		req,
		scope,
		reference.OrganizationID,
		input.File,
		map[string]any{
			"tool": "uploadCompliancePortalReferenceLogo",
			"id":   input.ID,
		},
		imageFileValidator,
	)
	if err != nil || uploadReq != nil {
		return uploadReq, uploadCompliancePortalReferenceLogoOutput{}, err
	}

	defer resolved.Close()

	updatedReference, err := r.management.UpdateReference(
		ctx,
		scope,
		&management.UpdateReferenceRequest{
			ID: input.ID,
			LogoFile: &management.File{
				Content:     resolved.Content,
				Filename:    resolved.FileName,
				Size:        resolved.FileSize,
				ContentType: resolved.MimeType,
			},
		},
	)
	if err != nil {
		return nil, uploadCompliancePortalReferenceLogoOutput{}, mcpx.MapError(ctx, r.logger, "cannot update compliance portal reference logo", err)
	}

	resolved.Consume(ctx)

	return nil, uploadCompliancePortalReferenceLogoOutput{
		CompliancePortalReference: types.NewCompliancePortalReference(updatedReference),
	}, nil
}
