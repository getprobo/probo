// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

package document

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.gearno.de/crypto/uuid"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/packages/emails"
	"go.probo.inc/probo/pkg/automerge"
	"go.probo.inc/probo/pkg/awsconfig"
	"go.probo.inc/probo/pkg/collaboration"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/hash"
	"go.probo.inc/probo/pkg/docgen"
	"go.probo.inc/probo/pkg/esign"
	"go.probo.inc/probo/pkg/filemanager"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/html2pdf"
	"go.probo.inc/probo/pkg/mail"
	"go.probo.inc/probo/pkg/notification"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/pdfutils"
	"go.probo.inc/probo/pkg/richtext"
	"go.probo.inc/probo/pkg/validator"
	"go.probo.inc/probo/pkg/webhook"
	webhooktypes "go.probo.inc/probo/pkg/webhook/types"
)

const (
	TitleMaxLength = 1000

	DocumentSignatureConsentText = "By clicking \"Review and sign\", I consent to sign this document electronically and agree that my electronic signature has the same legal validity as a handwritten signature."
)

type (
	Service struct {
		pg                *pg.Client
		s3                *s3.Client
		bucket            string
		baseURL           string
		fileManager       *filemanager.Service
		esign             *esign.Service
		collaboration     *collaboration.Service
		html2pdfConverter *html2pdf.Converter
		logger            *log.Logger
		Approvals         *ApprovalService
	}

	ErrSignatureNotCancellable struct {
		currentState  coredata.DocumentVersionSignatureState
		expectedState coredata.DocumentVersionSignatureState
	}

	ErrDocumentVersionNotPublished struct {
	}

	ErrDocumentVersionNotCurrent struct {
	}

	ErrDocumentVersionPendingApproval struct {
	}

	ErrDocumentNotArchived struct {
	}

	ErrDocumentGenerated struct {
	}

	ErrDocumentVersionSignatureAlreadySigned struct {
	}

	ErrProfileContractEnded struct {
		ProfileID gid.GID
	}

	CreateDocumentRequest struct {
		OrganizationID     gid.GID
		Title              string
		Content            string
		Classification     coredata.DocumentClassification
		DocumentType       coredata.DocumentType
		EffectiveDate      *time.Time
		DefaultApproverIDs []gid.GID
		// StartingMajor and StartingMinor set the version number the first
		// published version takes, for a document that already has a version
		// history elsewhere. Both are set or neither.
		StartingMajor *int
		StartingMinor *int
	}

	UpdateDocumentRequest struct {
		DocumentID         gid.GID
		Title              *string
		Content            *string
		Classification     *coredata.DocumentClassification
		DocumentType       *coredata.DocumentType
		EffectiveDate      **time.Time
		DefaultApproverIDs *[]gid.GID
	}

	RequestSignatureRequest struct {
		DocumentVersionID gid.GID
		Signatory         gid.GID
	}

	SignDocumentVersionRequest struct {
		DocumentVersionID gid.GID
		IdentityID        gid.GID
		SignerFullName    string
		SignerEmail       mail.Addr
		SignerIPAddr      string
		SignerUA          string
	}

	BulkRequestSignaturesRequest struct {
		DocumentIDs  []gid.GID
		SignatoryIDs []gid.GID
	}

	BulkPublishVersionsRequest struct {
		DocumentIDs []gid.GID
		Minor       bool
		// RequestApproval overrides whether each document asks its default
		// approvers first. When nil, a major publish asks them and a minor
		// publish does not.
		RequestApproval *bool
		Changelog       string
	}

	// PublishDocumentRequest publishes a draft. Minor picks the version
	// number and ApproverIDs picks whether an approval quorum opens first;
	// the two are independent.
	PublishDocumentRequest struct {
		DocumentID gid.GID
		Minor      bool
		// ApproverIDs non-empty opens an approval quorum for either bump, an
		// empty list publishes directly, and nil leaves the choice unmade.
		ApproverIDs []gid.GID
		// KeepDefaultApprovers leaves the document's saved default approvers
		// untouched. Otherwise a non-nil ApproverIDs replaces them.
		KeepDefaultApprovers bool
		Changelog            string
		IgnoreUnchanged      bool
	}

	PublishDocumentResult struct {
		Document *coredata.Document
		Version  *coredata.DocumentVersion
		Quorum   *coredata.DocumentVersionApprovalQuorum
	}
)

const (
	documentContentMaxTextLength = 200_000
	documentContentMaxJSONBytes  = 1 << 20 // 1 MiB
	startingVersionMax           = 9999
)

func (cdr *CreateDocumentRequest) Validate() error {
	v := validator.New()

	v.Check(cdr.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(cdr.Title, "title", validator.Required(), validator.SafeTextNoNewLine(TitleMaxLength))
	v.Check(
		cdr.Content,
		"content",
		validator.MaxLen(documentContentMaxJSONBytes),
		validator.ProseMirrorDocumentContent(),
		validator.ProseMirrorDocumentMaxTextLength(documentContentMaxTextLength),
	)
	v.Check(cdr.Classification, "classification", validator.Required(), validator.OneOfSlice(coredata.DocumentClassifications()))
	v.Check(cdr.DocumentType, "document_type", validator.Required(), validator.OneOfSlice(coredata.DocumentTypes()))
	v.Check(len(cdr.DefaultApproverIDs), "default_approver_ids", validator.Max(100))
	v.Check(cdr.DefaultApproverIDs, "default_approver_ids", validator.NoDuplicates())
	v.CheckEach(cdr.DefaultApproverIDs, "default_approver_ids", func(_ int, item any) {
		v.Check(item, "default_approver_ids", validator.GID(coredata.MembershipProfileEntityType))
	})

	if (cdr.StartingMajor == nil) != (cdr.StartingMinor == nil) {
		v.Check(cdr.StartingMajor, "starting_major", func(any) *validator.ValidationError {
			return &validator.ValidationError{
				Code:    validator.ErrorCodeCustom,
				Message: "starting major and minor must be set together",
			}
		})
	}

	if cdr.StartingMajor != nil && cdr.StartingMinor != nil {
		v.Check(*cdr.StartingMajor, "starting_major", validator.Min(0), validator.Max(startingVersionMax))
		v.Check(*cdr.StartingMinor, "starting_minor", validator.Min(0), validator.Max(startingVersionMax))

		if *cdr.StartingMajor == 0 && *cdr.StartingMinor == 0 {
			v.Check(cdr.StartingMinor, "starting_minor", func(any) *validator.ValidationError {
				return &validator.ValidationError{
					Code:    validator.ErrorCodeCustom,
					Message: "starting version must be higher than 0.0",
				}
			})
		}
	}

	return v.Error()
}

func (req *PublishDocumentRequest) Validate() error {
	v := validator.New()

	v.Check(req.DocumentID, "document_id", validator.Required(), validator.GID(coredata.DocumentEntityType))
	v.Check(len(req.ApproverIDs), "approver_ids", validator.Max(100))
	v.Check(req.ApproverIDs, "approver_ids", validator.NoDuplicates())
	v.CheckEach(req.ApproverIDs, "approver_ids", func(index int, item any) {
		v.Check(item, fmt.Sprintf("approver_ids[%d]", index), validator.GID(coredata.MembershipProfileEntityType))
	})
	v.Check(req.Changelog, "changelog", validator.Required(), validator.SafeText(5000))

	// approver_ids must be an explicit choice for a major publish: an empty
	// list publishes directly without approval, a non-empty list requests
	// approval. A minor publish publishes directly unless approvers are given.
	if !req.Minor && req.ApproverIDs == nil {
		v.Check(req.ApproverIDs, "approver_ids", func(any) *validator.ValidationError {
			return &validator.ValidationError{
				Code:    validator.ErrorCodeCustom,
				Message: "must be set when publishing a major version: provide approver profile IDs to request approval, or an empty list to publish directly without approval",
			}
		})
	}

	return v.Error()
}

func (udr *UpdateDocumentRequest) Validate() error {
	v := validator.New()

	v.Check(udr.DocumentID, "document_id", validator.Required(), validator.GID(coredata.DocumentEntityType))

	if udr.DefaultApproverIDs != nil {
		v.Check(len(*udr.DefaultApproverIDs), "default_approver_ids", validator.Max(100))
		v.Check(*udr.DefaultApproverIDs, "default_approver_ids", validator.NoDuplicates())
		v.CheckEach(*udr.DefaultApproverIDs, "default_approver_ids", func(_ int, item any) {
			v.Check(item, "default_approver_ids", validator.GID(coredata.MembershipProfileEntityType))
		})
	}

	v.Check(udr.Title, "title", validator.SafeTextNoNewLine(TitleMaxLength))
	v.Check(udr.Classification, "classification", validator.OneOfSlice(coredata.DocumentClassifications()))
	v.Check(
		udr.Content,
		"content",
		validator.MaxLen(documentContentMaxJSONBytes),
		validator.ProseMirrorDocumentContent(),
		validator.ProseMirrorDocumentMaxTextLength(documentContentMaxTextLength),
	)
	v.Check(udr.DocumentType, "document_type", validator.OneOfSlice(coredata.DocumentTypes()))

	return v.Error()
}

const (
	documentExportEmailExpiresIn = 24 * time.Hour

	maxFilenameLength = 200
)

var (
	invalidFilenameChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f\x7f]`)
)

func (e ErrSignatureNotCancellable) Error() string {
	return fmt.Sprintf(
		"cannot cancel signature request: signature is in state %v, expected %v",
		e.currentState,
		e.expectedState,
	)
}

func (e ErrDocumentVersionNotPublished) Error() string {
	return "document version is not published"
}

func (e ErrDocumentVersionNotCurrent) Error() string {
	return "document version is not the current published version"
}

func (e ErrDocumentVersionPendingApproval) Error() string {
	return "cannot publish a document version that is pending approval"
}

func (e ErrDocumentNotArchived) Error() string {
	return "cannot unarchive a document that is not archived"
}

func (e ErrDocumentGenerated) Error() string {
	return "cannot create draft for a generated document"
}

func (e ErrDocumentVersionSignatureAlreadySigned) Error() string {
	return "document version signature already signed"
}

func (e ErrProfileContractEnded) Error() string {
	return fmt.Sprintf("cannot use profile %q: contract has ended", e.ProfileID)
}

func NewService(
	pgClient *pg.Client,
	s3Client *s3.Client,
	bucket string,
	baseURL string,
	fileManager *filemanager.Service,
	esignService *esign.Service,
	collaborationService *collaboration.Service,
	html2pdfConverter *html2pdf.Converter,
	logger *log.Logger,
) *Service {
	svc := &Service{
		pg:                pgClient,
		s3:                s3Client,
		bucket:            bucket,
		baseURL:           baseURL,
		fileManager:       fileManager,
		esign:             esignService,
		collaboration:     collaborationService,
		html2pdfConverter: html2pdfConverter,
		logger:            logger,
	}
	svc.Approvals = &ApprovalService{svc: svc}

	return svc
}

func (s *Service) Collaboration() *collaboration.Service {
	return s.collaboration
}

func (s *Service) PrepareExport(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	documentVersionID gid.GID,
	options ExportPDFOptions,
) (*PreparedExport, error) {
	return prepareDocumentExport(ctx, conn, scope, documentVersionID, options, s.logger)
}

func (s *Service) RenderPreparedExport(
	ctx context.Context,
	prepared *PreparedExport,
) ([]byte, error) {
	return renderPreparedDocumentExport(ctx, s, s.html2pdfConverter, prepared)
}

func (s *Service) Get(
	ctx context.Context, scope coredata.Scoper,
	documentID gid.GID,
) (*coredata.Document, error) {
	document := &coredata.Document{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return document.LoadByID(ctx, conn, scope, documentID)
		},
	)
	if err != nil {
		return nil, err
	}

	return document, nil
}

func (s *Service) LiveContent(
	ctx context.Context,
	scope coredata.Scoper,
	documentID gid.GID,
) (string, error) {
	var content string

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			document := &coredata.Document{}
			if err := document.LoadByID(ctx, conn, scope, documentID); err != nil {
				return err
			}

			var err error

			content, err = s.collaboration.MaterializedContent(ctx, scope, conn, document.ID, document.Content)

			return err
		},
	)
	if err != nil {
		return "", err
	}

	return content, nil
}

func (s *Service) GetDefaultApprovers(
	ctx context.Context, scope coredata.Scoper,
	documentID gid.GID,
) (coredata.MembershipProfiles, error) {
	var approvers coredata.DocumentDefaultApprovers

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return approvers.LoadByDocumentID(ctx, conn, scope, documentID)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load default approvers: %w", err)
	}

	if len(approvers) == 0 {
		return nil, nil
	}

	profileIDs := make([]gid.GID, len(approvers))
	for i, a := range approvers {
		profileIDs[i] = a.ApproverProfileID
	}

	var profiles coredata.MembershipProfiles

	err = s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := profiles.LoadByIDs(ctx, conn, scope, profileIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
				return err
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load approver profiles: %w", err)
	}

	return profiles, nil
}

func (s *Service) GetByIDs(
	ctx context.Context, scope coredata.Scoper,
	documentIDs ...gid.GID,
) (coredata.Documents, error) {
	var documents coredata.Documents

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := documents.LoadByIDs(
				ctx,
				conn,
				scope,
				documentIDs,
			); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load documents by ids: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return documents, nil
}

func (s *Service) GetWithFilter(
	ctx context.Context, scope coredata.Scoper,
	documentID gid.GID,
	filter *coredata.DocumentFilter,
) (*coredata.Document, error) {
	document := &coredata.Document{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			err := document.LoadByIDWithFilter(ctx, conn, scope, documentID, filter)
			if err != nil {
				return fmt.Errorf("cannot load document: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return document, nil
}

func (s *Service) PublishVersionWithDefaultApprovers(
	ctx context.Context,
	scope coredata.Scoper,
	req PublishDocumentRequest,
) (*PublishDocumentResult, error) {
	var result *PublishDocumentResult

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if !req.Minor && req.ApproverIDs == nil {
				defaultApprovers := &coredata.DocumentDefaultApprovers{}
				if err := defaultApprovers.LoadByDocumentID(ctx, tx, scope, req.DocumentID); err != nil {
					return fmt.Errorf("cannot load default approvers: %w", err)
				}

				approverIDs := make([]gid.GID, len(*defaultApprovers))
				for i, a := range *defaultApprovers {
					approverIDs[i] = a.ApproverProfileID
				}

				req.ApproverIDs = approverIDs
			}

			publishResult, err := s.publish(ctx, scope, tx, req)
			if err != nil {
				return fmt.Errorf("cannot publish version: %w", err)
			}

			result = publishResult

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// PublishVersion publishes a document version. The behaviour depends on
// req.Minor and req.ApproverIDs, which are independent:
//   - Minor picks the version number: currentMajor.currentMinor+1 when true,
//     currentMajor+1.0 when false.
//   - ApproverIDs non-empty opens an approval quorum on the draft as a
//     pending version. Result.Quorum is set.
//   - ApproverIDs empty publishes the draft immediately.
//   - ApproverIDs nil publishes a minor version immediately and is rejected
//     for a major version.
//
// A non-nil ApproverIDs also replaces the document's default approvers, even
// when the list is empty, unless KeepDefaultApprovers is set.
func (s *Service) PublishVersion(
	ctx context.Context,
	scope coredata.Scoper,
	req PublishDocumentRequest,
) (*PublishDocumentResult, error) {
	var result *PublishDocumentResult

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			publishResult, err := s.publish(ctx, scope, tx, req)
			if err != nil {
				return fmt.Errorf("cannot publish version: %w", err)
			}

			result = publishResult

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *Service) publish(
	ctx context.Context,
	scope coredata.Scoper,
	tx pg.Tx,
	req PublishDocumentRequest,
) (*PublishDocumentResult, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	result := &PublishDocumentResult{}

	// Lock the collaboration document for the whole publish so the snapshot
	// materializes one revision; a concurrent persist blocks on the same row.
	// Open suggestions do not block: the snapshot leaves them out.
	collabDocument := &coredata.CollaborationDocument{}
	if err := collabDocument.LoadByDocumentIDForUpdate(ctx, tx, scope, req.DocumentID); err != nil &&
		!errors.Is(err, coredata.ErrResourceNotFound) {
		return nil, fmt.Errorf("cannot lock collaboration document: %w", err)
	}

	if err := s.EnsureNoPendingApproval(ctx, scope, tx, req.DocumentID); err != nil {
		return nil, err
	}

	document := &coredata.Document{}
	if err := document.LoadByID(ctx, tx, scope, req.DocumentID); err != nil {
		return nil, fmt.Errorf("cannot load document: %w", err)
	}

	if document.ArchivedAt != nil {
		return nil, &collaboration.ErrDocumentArchived{}
	}

	if req.ApproverIDs != nil && !req.KeepDefaultApprovers {
		defaultApprovers := &coredata.DocumentDefaultApprovers{}
		if err := defaultApprovers.MergeByDocumentID(ctx, tx, scope, req.DocumentID, document.OrganizationID, req.ApproverIDs); err != nil {
			return nil, fmt.Errorf("cannot update default approvers: %w", err)
		}
	}

	if len(req.ApproverIDs) == 0 {
		if req.Minor {
			publishedDocument, version, err := s.publishMinor(ctx, scope, tx, req.DocumentID, &req.Changelog, req.IgnoreUnchanged)
			if err != nil {
				return nil, fmt.Errorf("cannot publish minor version: %w", err)
			}

			result.Document = publishedDocument
			result.Version = version

			return result, nil
		}

		publishedDocument, version, err := s.publishMajor(ctx, scope, tx, req.DocumentID, &req.Changelog, req.IgnoreUnchanged)
		if err != nil {
			return nil, fmt.Errorf("cannot publish major version: %w", err)
		}

		result.Document = publishedDocument
		result.Version = version

		return result, nil
	}

	if req.IgnoreUnchanged {
		published := &coredata.DocumentVersion{}

		err := published.LoadLatestPublishedVersion(ctx, tx, scope, req.DocumentID)
		if err == nil {
			changed, err := s.liveDocumentChanged(ctx, scope, tx, document, published)
			if err != nil {
				return nil, err
			}

			if !changed {
				result.Document = document
				result.Version = published

				return result, nil
			}
		} else if !errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, fmt.Errorf("cannot load published version: %w", err)
		}
	}

	if err := s.requestApproval(ctx, scope, tx, req, document, result); err != nil {
		return nil, fmt.Errorf("cannot request approval: %w", err)
	}

	return result, nil
}

func (s *Service) requestApproval(
	ctx context.Context,
	scope coredata.Scoper,
	tx pg.Tx,
	req PublishDocumentRequest,
	document *coredata.Document,
	result *PublishDocumentResult,
) error {
	profiles := &coredata.MembershipProfiles{}
	if err := profiles.LoadByIDs(ctx, tx, scope, req.ApproverIDs); err != nil {
		return fmt.Errorf("cannot load approver profiles: %w", err)
	}

	now := time.Now()
	for _, p := range *profiles {
		if p.ContractEndDate != nil && p.ContractEndDate.Before(now) {
			return &ErrProfileContractEnded{ProfileID: p.ID}
		}
	}

	version, err := s.InsertSnapshot(
		ctx,
		scope,
		tx,
		document,
		req.Minor,
		coredata.DocumentVersionStatusPendingApproval,
		&req.Changelog,
	)
	if err != nil {
		return err
	}

	quorum, err := s.Approvals.RequestApproval(ctx, scope, tx, document, version, req.ApproverIDs, &req.Changelog)
	if err != nil {
		return fmt.Errorf("cannot request approval: %w", err)
	}

	result.Document = document
	result.Version = version
	result.Quorum = quorum

	if err := s.EmitDocumentEvent(
		ctx,
		scope,
		tx,
		version.DocumentID,
		coredata.WebhookEventTypeDocumentVersionApprovalQuorumRequested,
		version,
		nil,
		&quorum.ID,
		nil,
	); err != nil {
		return fmt.Errorf("cannot emit approval quorum requested webhook: %w", err)
	}

	return nil
}

func (s *Service) Create(
	ctx context.Context, scope coredata.Scoper,
	req CreateDocumentRequest,
) (*coredata.Document, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	now := time.Now()
	documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

	organization := &coredata.Organization{}

	content := req.Content
	if strings.TrimSpace(content) != "" {
		var sanitizeErr error

		content, sanitizeErr = richtext.DocumentSchema.Sanitize(content)
		if sanitizeErr != nil {
			return nil, fmt.Errorf("cannot sanitize document content: %w", sanitizeErr)
		}
	}

	document := &coredata.Document{
		ID:             documentID,
		WriteMode:      coredata.DocumentWriteModeAuthored,
		Status:         coredata.DocumentStatusActive,
		Title:          req.Title,
		Classification: req.Classification,
		DocumentType:   req.DocumentType,
		Orientation:    coredata.DocumentVersionOrientationPortrait,
		Content:        content,
		EffectiveDate:  req.EffectiveDate,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			if err := organization.LoadByID(ctx, conn, scope, req.OrganizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			document.OrganizationID = organization.ID

			if err := document.Insert(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot insert document: %w", err)
			}

			if err := coredata.UpsertSearchResource(
				ctx,
				conn,
				document.ID,
				document.OrganizationID,
				document.Title,
				document.SearchText(),
			); err != nil {
				return fmt.Errorf("cannot sync search: %w", err)
			}

			if err := s.collaboration.PutContent(
				ctx,
				conn,
				scope,
				document.ID,
				content,
			); err != nil {
				return fmt.Errorf("cannot store document content: %w", err)
			}

			if req.StartingMajor != nil && req.StartingMinor != nil {
				starting := &coredata.DocumentStartingVersion{
					DocumentID:     documentID,
					OrganizationID: organization.ID,
					Major:          *req.StartingMajor,
					Minor:          *req.StartingMinor,
					CreatedAt:      now,
				}

				if err := starting.Insert(ctx, conn, scope); err != nil {
					return fmt.Errorf("cannot store starting version: %w", err)
				}
			}

			if len(req.DefaultApproverIDs) > 0 {
				profiles := &coredata.MembershipProfiles{}
				if err := profiles.LoadByIDs(ctx, conn, scope, req.DefaultApproverIDs); err != nil {
					return fmt.Errorf("cannot load approver profiles: %w", err)
				}

				approvers := &coredata.DocumentDefaultApprovers{}
				if err := approvers.MergeByDocumentID(ctx, conn, scope, documentID, organization.ID, req.DefaultApproverIDs); err != nil {
					return fmt.Errorf("cannot set default approvers: %w", err)
				}
			}

			if err := s.EmitDocumentEvent(ctx, scope, conn, documentID, coredata.WebhookEventTypeDocumentCreated, nil, nil, nil, nil); err != nil {
				return fmt.Errorf("cannot emit document created webhook: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return document, nil
}

func (s *Service) SignDocumentVersionByIdentity(
	ctx context.Context, scope coredata.Scoper,
	req SignDocumentVersionRequest,
) (*coredata.DocumentVersionSignature, error) {
	var (
		documentVersion          *coredata.DocumentVersion
		document                 *coredata.Document
		documentVersionSignature *coredata.DocumentVersionSignature
	)

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			documentVersion = &coredata.DocumentVersion{}
			if err := documentVersion.LoadByID(ctx, conn, scope, req.DocumentVersionID); err != nil {
				return fmt.Errorf("cannot get document version: %w", err)
			}

			if documentVersion.Status != coredata.DocumentVersionStatusPublished {
				return &ErrDocumentVersionNotPublished{}
			}

			document = &coredata.Document{}
			if err := document.LoadByID(ctx, conn, scope, documentVersion.DocumentID); err != nil {
				return fmt.Errorf("cannot load document: %w", err)
			}

			if document.ArchivedAt != nil {
				return &collaboration.ErrDocumentArchived{}
			}

			profile := &coredata.MembershipProfile{}
			// FIXME: will be done differently
			if err := profile.LoadByIdentityIDAndOrganizationID(ctx, conn, scope, req.IdentityID, documentVersion.OrganizationID); err != nil {
				return fmt.Errorf("cannot find profile record for user email in organization %q: %w", documentVersion.OrganizationID, err)
			}

			documentVersionSignature = &coredata.DocumentVersionSignature{}
			if err := documentVersionSignature.LoadByDocumentVersionIDAndSignatory(ctx, conn, scope, req.DocumentVersionID, profile.ID); err != nil {
				return fmt.Errorf("cannot load document version signature: %w", err)
			}

			if documentVersionSignature.State == coredata.DocumentVersionSignatureStateSigned {
				return &ErrDocumentVersionSignatureAlreadySigned{}
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	now := time.Now()

	pdfData, err := s.ExportPDF(ctx, scope, req.DocumentVersionID, ExportPDFOptions{})
	if err != nil {
		return nil, fmt.Errorf("cannot export document PDF: %w", err)
	}

	fileRecord := &coredata.File{
		ID:             gid.New(scope.GetTenantID(), coredata.FileEntityType),
		OrganizationID: documentVersion.OrganizationID,
		BucketName:     s.bucket,
		MimeType:       "application/pdf",
		FileName:       fmt.Sprintf("signature-%s.pdf", documentVersionSignature.ID),
		FileKey:        uuid.MustNewV4().String(),
		Visibility:     coredata.FileVisibilityPrivate,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	fileSize, err := s.fileManager.PutFile(
		ctx,
		fileRecord,
		bytes.NewReader(pdfData),
		map[string]string{
			"type":            "signature-document",
			"signature-id":    documentVersionSignature.ID.String(),
			"organization-id": documentVersion.OrganizationID.String(),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot upload signature PDF: %w", err)
	}

	fileRecord.FileSize = fileSize

	signatureID := documentVersionSignature.ID

	err = s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			documentVersion = &coredata.DocumentVersion{}
			if err := documentVersion.LoadByID(ctx, tx, scope, req.DocumentVersionID); err != nil {
				return fmt.Errorf("cannot load document version: %w", err)
			}

			if documentVersion.Status != coredata.DocumentVersionStatusPublished {
				return &ErrDocumentVersionNotPublished{}
			}

			document = &coredata.Document{}
			if err := document.LoadByID(ctx, tx, scope, documentVersion.DocumentID); err != nil {
				return fmt.Errorf("cannot load document: %w", err)
			}

			if document.ArchivedAt != nil {
				return &collaboration.ErrDocumentArchived{}
			}

			documentVersionSignature = &coredata.DocumentVersionSignature{}
			if err := documentVersionSignature.LoadByID(ctx, tx, scope, signatureID); err != nil {
				return fmt.Errorf("cannot load document version signature: %w", err)
			}

			if documentVersionSignature.State == coredata.DocumentVersionSignatureStateSigned {
				return &ErrDocumentVersionSignatureAlreadySigned{}
			}

			if err := fileRecord.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert signature file record: %w", err)
			}

			esig, err := s.esign.CreateAndAcceptSignature(
				ctx,
				tx,
				&esign.CreateAndAcceptSignatureRequest{
					OrganizationID: documentVersion.OrganizationID,
					DocumentType:   coredata.ElectronicSignatureDocumentTypeFromDocumentType(documentVersion.DocumentType),
					DocumentName:   &document.Title,
					FileID:         fileRecord.ID,
					SignerEmail:    req.SignerEmail,
					SignerFullName: req.SignerFullName,
					SignerIPAddr:   req.SignerIPAddr,
					SignerUA:       req.SignerUA,
					ConsentText:    DocumentSignatureConsentText,
				},
			)
			if err != nil {
				return fmt.Errorf("cannot create electronic signature: %w", err)
			}

			documentVersionSignature.State = coredata.DocumentVersionSignatureStateSigned
			documentVersionSignature.SignedAt = &now
			documentVersionSignature.ElectronicSignatureID = &esig.ID
			documentVersionSignature.UpdatedAt = now

			if err := documentVersionSignature.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot update document version signature: %w", err)
			}

			if err := notification.Resolve(
				ctx,
				tx,
				scope,
				document.OrganizationID,
				documentVersionSignature.SignedBy,
				coredata.NotificationTypeDocumentSignatureRequested,
				document.ID,
			); err != nil {
				return fmt.Errorf("cannot resolve signature notification: %w", err)
			}

			if err := s.EmitDocumentEvent(
				ctx,
				scope,
				tx,
				documentVersion.DocumentID,
				coredata.WebhookEventTypeDocumentVersionSignatureSigned,
				documentVersion,
				documentVersionSignature,
				nil,
				nil,
			); err != nil {
				return fmt.Errorf("cannot emit document version signature signed webhook: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return documentVersionSignature, nil
}

func (s *Service) GetVersionSignature(
	ctx context.Context, scope coredata.Scoper,
	signatureID gid.GID,
) (*coredata.DocumentVersionSignature, error) {
	documentVersionSignature := &coredata.DocumentVersionSignature{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return documentVersionSignature.LoadByID(ctx, conn, scope, signatureID)
		},
	)
	if err != nil {
		return nil, err
	}

	return documentVersionSignature, nil
}

func (s *Service) BulkRequestSignatures(
	ctx context.Context, scope coredata.Scoper,
	req BulkRequestSignaturesRequest,
) ([]*coredata.DocumentVersionSignature, error) {
	var signatures []*coredata.DocumentVersionSignature

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			profiles := &coredata.MembershipProfiles{}
			if err := profiles.LoadByIDs(ctx, tx, scope, req.SignatoryIDs); err != nil {
				return fmt.Errorf("cannot load signatory profiles: %w", err)
			}

			now := time.Now()
			for _, p := range *profiles {
				if p.ContractEndDate != nil && p.ContractEndDate.Before(now) {
					return &ErrProfileContractEnded{ProfileID: p.ID}
				}
			}

			for _, documentID := range req.DocumentIDs {
				documentVersion := &coredata.DocumentVersion{}
				if err := documentVersion.LoadLatestPublishedVersion(ctx, tx, scope, documentID); err != nil {
					if errors.Is(err, coredata.ErrResourceNotFound) {
						return &ErrDocumentVersionNotPublished{}
					}

					return fmt.Errorf("cannot load published version for document %q: %w", documentID, err)
				}

				document := &coredata.Document{}
				if err := document.LoadByID(ctx, tx, scope, documentVersion.DocumentID); err != nil {
					return fmt.Errorf("cannot load document %q: %w", documentVersion.DocumentID, err)
				}

				for _, signatoryID := range req.SignatoryIDs {
					signature, created, err := s.createSignatureRequestInTx(ctx, scope, tx, document, documentVersion.ID, signatoryID)
					if err != nil {
						return fmt.Errorf("cannot create signature request for document %q and signatory %q: %w", documentID, signatoryID, err)
					}

					signatures = append(signatures, signature)

					if !created {
						continue
					}

					if err := s.emitLoadedDocumentEventInTx(
						ctx,
						scope,
						tx,
						document,
						coredata.WebhookEventTypeDocumentVersionSignatureRequested,
						documentVersion,
						signature,
						nil,
						nil,
					); err != nil {
						return fmt.Errorf("cannot emit signature requested webhook: %w", err)
					}
				}
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return signatures, nil
}

func (s *Service) createSignatureRequestInTx(
	ctx context.Context, scope coredata.Scoper,
	tx pg.Tx,
	document *coredata.Document,
	documentVersionID gid.GID,
	signatoryID gid.GID,
) (*coredata.DocumentVersionSignature, bool, error) {
	signatory := &coredata.MembershipProfile{}
	documentVersion := &coredata.DocumentVersion{}

	if err := documentVersion.LoadByID(ctx, tx, scope, documentVersionID); err != nil {
		return nil, false, fmt.Errorf("cannot load document version: %w", err)
	}

	if err := signatory.LoadByID(ctx, tx, scope, signatoryID); err != nil {
		return nil, false, fmt.Errorf("cannot load signatory: %w", err)
	}

	// A signature applies to the whole major version: minor publishes keep it
	// and the export unions signatures across every minor of the major, so a
	// signatory must have at most one signature per major. If one already
	// exists anywhere in this major (requested or signed), reuse it instead of
	// inserting a duplicate.
	existingSignature := &coredata.DocumentVersionSignature{}

	err := existingSignature.LoadByDocumentMajorAndSignatory(ctx, tx, scope, documentVersionID, signatoryID)
	if err == nil {
		return existingSignature, false, nil
	}

	if !errors.Is(err, coredata.ErrResourceNotFound) {
		return nil, false, fmt.Errorf("cannot load existing signature for signatory: %w", err)
	}

	documentVersionSignatureID := gid.New(scope.GetTenantID(), coredata.DocumentVersionSignatureEntityType)
	now := time.Now()
	documentVersionSignature := &coredata.DocumentVersionSignature{
		ID:                documentVersionSignatureID,
		OrganizationID:    documentVersion.OrganizationID,
		DocumentVersionID: documentVersionID,
		State:             coredata.DocumentVersionSignatureStateRequested,
		RequestedAt:       now,
		SignedBy:          signatory.ID,
		SignedAt:          nil,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := documentVersionSignature.Insert(ctx, tx, scope); err != nil {
		return nil, false, fmt.Errorf("cannot insert document version signature: %w", err)
	}

	if err := notification.Insert(
		ctx,
		tx,
		scope,
		notification.InsertRequest{
			OrganizationID:     document.OrganizationID,
			RecipientProfileID: signatory.ID,
			Type:               coredata.NotificationTypeDocumentSignatureRequested,
			SubjectID:          document.ID,
			Title:              document.Title,
		},
	); err != nil {
		return nil, false, fmt.Errorf("cannot insert signature notification: %w", err)
	}

	return documentVersionSignature, true, nil
}

func (s *Service) RequestSignature(
	ctx context.Context, scope coredata.Scoper,
	req RequestSignatureRequest,
) (*coredata.DocumentVersionSignature, error) {
	var signature *coredata.DocumentVersionSignature

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			documentVersion := &coredata.DocumentVersion{}
			if err := documentVersion.LoadByID(ctx, tx, scope, req.DocumentVersionID); err != nil {
				return fmt.Errorf("cannot load document version: %w", err)
			}

			document := &coredata.Document{}
			if err := document.LoadByID(ctx, tx, scope, documentVersion.DocumentID); err != nil {
				return fmt.Errorf("cannot load document: %w", err)
			}

			if document.ArchivedAt != nil {
				return &collaboration.ErrDocumentArchived{}
			}

			if documentVersion.Status != coredata.DocumentVersionStatusPublished {
				return &ErrDocumentVersionNotPublished{}
			}

			if document.CurrentPublishedMajor == nil ||
				document.CurrentPublishedMinor == nil ||
				documentVersion.Major != *document.CurrentPublishedMajor ||
				documentVersion.Minor != *document.CurrentPublishedMinor {
				return &ErrDocumentVersionNotCurrent{}
			}

			profile := &coredata.MembershipProfile{}
			if err := profile.LoadByID(ctx, tx, scope, req.Signatory); err != nil {
				return fmt.Errorf("cannot load signatory profile: %w", err)
			}

			if profile.ContractEndDate != nil && profile.ContractEndDate.Before(time.Now()) {
				return &ErrProfileContractEnded{ProfileID: profile.ID}
			}

			var (
				err     error
				created bool
			)

			signature, created, err = s.createSignatureRequestInTx(ctx, scope, tx, document, req.DocumentVersionID, req.Signatory)
			if err != nil {
				return fmt.Errorf("cannot create signature request: %w", err)
			}

			if !created {
				return nil
			}

			if err := s.EmitDocumentEvent(
				ctx,
				scope,
				tx,
				documentVersion.DocumentID,
				coredata.WebhookEventTypeDocumentVersionSignatureRequested,
				documentVersion,
				signature,
				nil,
				nil,
			); err != nil {
				return fmt.Errorf("cannot emit document version signature requested webhook: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return signature, nil
}

func (s *Service) ListSignatures(
	ctx context.Context, scope coredata.Scoper,
	documentVersionID gid.GID,
	cursor *page.Cursor[coredata.DocumentVersionSignatureOrderField],
	filter *coredata.DocumentVersionSignatureFilter,
) (*page.Page[*coredata.DocumentVersionSignature, coredata.DocumentVersionSignatureOrderField], error) {
	var documentVersionSignatures coredata.DocumentVersionSignatures

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return documentVersionSignatures.LoadByDocumentVersionID(ctx, conn, scope, documentVersionID, cursor, filter)
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(documentVersionSignatures, cursor), nil
}

func (s *Service) IsVersionSignedByUserEmail(
	ctx context.Context, scope coredata.Scoper,
	documentVersionID gid.GID,
	userEmail mail.Addr,
) (bool, error) {
	documentVersionSignature := &coredata.DocumentVersionSignature{}

	var signed bool

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var err error

			signed, err = documentVersionSignature.IsSignedByUserEmail(
				ctx,
				conn,
				scope,
				documentVersionID,
				userEmail,
			)

			return err
		},
	)
	if err != nil {
		return false, fmt.Errorf("cannot check if document version is signed: %w", err)
	}

	return signed, nil
}

func (s *Service) EmitDocumentEvent(
	ctx context.Context, scope coredata.Scoper,
	tx pg.Tx,
	documentID gid.GID,
	eventType coredata.WebhookEventType,
	version *coredata.DocumentVersion,
	signature *coredata.DocumentVersionSignature,
	quorumID *gid.GID,
	updatedFrom any,
) error {
	document := &coredata.Document{}
	if err := document.LoadByID(ctx, tx, scope, documentID); err != nil {
		return fmt.Errorf("cannot load document for %q webhook: %w", eventType, err)
	}

	return s.emitLoadedDocumentEventInTx(ctx, scope, tx, document, eventType, version, signature, quorumID, updatedFrom)
}

func (s *Service) emitLoadedDocumentEventInTx(
	ctx context.Context, scope coredata.Scoper,
	tx pg.Tx,
	document *coredata.Document,
	eventType coredata.WebhookEventType,
	version *coredata.DocumentVersion,
	signature *coredata.DocumentVersionSignature,
	quorumID *gid.GID,
	updatedFrom any,
) error {
	subscriptions := coredata.WebhookSubscriptions{}

	exists, err := subscriptions.ExistsByOrganizationIDAndEventType(ctx, tx, scope, document.OrganizationID, eventType)
	if err != nil {
		return fmt.Errorf("cannot check webhook subscriptions for %q: %w", eventType, err)
	}

	if !exists {
		return nil
	}

	var payload any

	switch {
	case signature != nil:
		payload = webhooktypes.NewDocumentVersionSignature(signature, version, document)
	case quorumID != nil:
		payload, err = s.loadDocumentApprovalQuorumForWebhook(ctx, scope, tx, *quorumID, version, document)
		if err != nil {
			return fmt.Errorf("cannot build approval quorum payload for %q webhook: %w", eventType, err)
		}
	case version != nil:
		payload = webhooktypes.NewDocumentVersion(version, document)
	default:
		payload = webhooktypes.NewDocument(document)
	}

	if err := webhook.InsertUpdateData(
		ctx,
		tx,
		scope,
		document.OrganizationID,
		eventType,
		payload,
		updatedFrom,
	); err != nil {
		return fmt.Errorf("cannot insert %q webhook event: %w", eventType, err)
	}

	return nil
}

func (s *Service) emitDocumentLifecycleEventsInTx(
	ctx context.Context, scope coredata.Scoper,
	tx pg.Tx,
	documentIDs []gid.GID,
	eventType coredata.WebhookEventType,
) error {
	if len(documentIDs) == 0 {
		return nil
	}

	documents := coredata.Documents{}
	if err := documents.LoadByIDs(ctx, tx, scope, documentIDs); err != nil {
		return fmt.Errorf("cannot load documents for %q webhook: %w", eventType, err)
	}

	subscribed := make(map[gid.GID]bool)

	for _, document := range documents {
		hasSubscription, cached := subscribed[document.OrganizationID]
		if !cached {
			subscriptions := coredata.WebhookSubscriptions{}

			exists, err := subscriptions.ExistsByOrganizationIDAndEventType(ctx, tx, scope, document.OrganizationID, eventType)
			if err != nil {
				return fmt.Errorf("cannot check webhook subscriptions for %q: %w", eventType, err)
			}

			hasSubscription = exists
			subscribed[document.OrganizationID] = exists
		}

		if !hasSubscription {
			continue
		}

		if err := webhook.InsertData(
			ctx,
			tx,
			scope,
			document.OrganizationID,
			eventType,
			webhooktypes.NewDocument(document),
		); err != nil {
			return fmt.Errorf("cannot insert %q webhook event: %w", eventType, err)
		}
	}

	return nil
}

func (s *Service) loadDocumentApprovalQuorumForWebhook(
	ctx context.Context, scope coredata.Scoper,
	tx pg.Tx,
	quorumID gid.GID,
	version *coredata.DocumentVersion,
	document *coredata.Document,
) (*webhooktypes.DocumentApprovalQuorum, error) {
	quorum := &coredata.DocumentVersionApprovalQuorum{}
	if err := quorum.LoadByID(ctx, tx, scope, quorumID); err != nil {
		return nil, fmt.Errorf("cannot load approval quorum for webhook: %w", err)
	}

	decisions, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.DocumentVersionApprovalDecisionOrderField]{
			Field:     coredata.DocumentVersionApprovalDecisionOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(
			ctx context.Context,
			cursor *page.Cursor[coredata.DocumentVersionApprovalDecisionOrderField],
		) ([]*coredata.DocumentVersionApprovalDecision, error) {
			var batch coredata.DocumentVersionApprovalDecisions
			if err := batch.LoadByQuorumID(ctx, tx, scope, quorumID, cursor, coredata.NewDocumentVersionApprovalDecisionFilter(nil)); err != nil {
				return nil, fmt.Errorf("cannot load approval decisions: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load approval decisions for webhook: %w", err)
	}

	return webhooktypes.NewDocumentApprovalQuorum(quorum, decisions, version, document), nil
}

func (s *Service) SoftDelete(
	ctx context.Context, scope coredata.Scoper,
	documentID gid.GID,
) error {
	document := coredata.Document{ID: documentID}

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := s.EmitDocumentEvent(ctx, scope, tx, documentID, coredata.WebhookEventTypeDocumentDeleted, nil, nil, nil, nil); err != nil {
				return fmt.Errorf("cannot emit document deleted webhook: %w", err)
			}

			if err := s.deleteDocumentEntityMappings(ctx, scope, tx, []gid.GID{documentID}); err != nil {
				return err
			}

			if err := s.clearDocumentReferences(ctx, scope, tx, []gid.GID{documentID}); err != nil {
				return err
			}

			if err := document.SoftDelete(ctx, tx, scope); err != nil {
				return err
			}

			if err := coredata.DeleteSearchResource(ctx, tx, documentID); err != nil {
				return fmt.Errorf("cannot delete search resource: %w", err)
			}

			return nil
		},
	)
}

func (s *Service) BulkSoftDelete(
	ctx context.Context, scope coredata.Scoper,
	documentIDs []gid.GID,
) error {
	documents := coredata.Documents{}

	for _, documentID := range documentIDs {
		documents = append(documents, &coredata.Document{ID: documentID})
	}

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := s.emitDocumentLifecycleEventsInTx(ctx, scope, tx, documentIDs, coredata.WebhookEventTypeDocumentDeleted); err != nil {
				return fmt.Errorf("cannot emit document deleted webhooks: %w", err)
			}

			if err := s.deleteDocumentEntityMappings(ctx, scope, tx, documentIDs); err != nil {
				return err
			}

			if err := s.clearDocumentReferences(ctx, scope, tx, documentIDs); err != nil {
				return err
			}

			if err := documents.BulkSoftDelete(ctx, tx, scope); err != nil {
				return err
			}

			if err := coredata.DeleteSearchResources(ctx, tx, documentIDs); err != nil {
				return fmt.Errorf("cannot delete search resource: %w", err)
			}

			return nil
		},
	)
}

func (s *Service) BulkArchive(
	ctx context.Context, scope coredata.Scoper,
	documentIDs []gid.GID,
) error {
	documents := coredata.Documents{}

	for _, documentID := range documentIDs {
		documents = append(documents, &coredata.Document{ID: documentID})
	}

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			for _, documentID := range documentIDs {
				if err := s.teardownDocumentWorkflowsInTx(ctx, scope, tx, documentID); err != nil {
					return err
				}
			}

			if err := s.deleteDocumentEntityMappings(ctx, scope, tx, documentIDs); err != nil {
				return err
			}

			if err := s.clearDocumentReferences(ctx, scope, tx, documentIDs); err != nil {
				return err
			}

			if err := documents.BulkArchive(ctx, tx, scope); err != nil {
				return err
			}

			if err := s.emitDocumentLifecycleEventsInTx(ctx, scope, tx, documentIDs, coredata.WebhookEventTypeDocumentArchived); err != nil {
				return fmt.Errorf("cannot emit document archived webhooks: %w", err)
			}

			return nil
		},
	)
}

func (s *Service) BulkUnarchive(
	ctx context.Context, scope coredata.Scoper,
	documentIDs []gid.GID,
) error {
	documents := coredata.Documents{}

	for _, documentID := range documentIDs {
		documents = append(documents, &coredata.Document{ID: documentID})
	}

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			for _, documentID := range documentIDs {
				if err := s.ensureDraftReadyOnUnarchiveInTx(ctx, scope, tx, documentID); err != nil {
					return err
				}
			}

			if err := documents.BulkUnarchive(ctx, tx, scope); err != nil {
				return err
			}

			if err := s.emitDocumentLifecycleEventsInTx(ctx, scope, tx, documentIDs, coredata.WebhookEventTypeDocumentUnarchived); err != nil {
				return fmt.Errorf("cannot emit document unarchived webhooks: %w", err)
			}

			return nil
		},
	)
}

func (s *Service) deleteDocumentEntityMappings(
	ctx context.Context, scope coredata.Scoper,
	tx pg.Tx,
	documentIDs []gid.GID,
) error {
	if len(documentIDs) == 0 {
		return nil
	}

	controlDocument := coredata.ControlDocument{}
	if err := controlDocument.DeleteByDocumentIDs(ctx, tx, scope, documentIDs); err != nil {
		return fmt.Errorf("cannot delete control mappings: %w", err)
	}

	riskDocument := coredata.RiskDocument{}
	if err := riskDocument.DeleteByDocumentIDs(ctx, tx, scope, documentIDs); err != nil {
		return fmt.Errorf("cannot delete risk mappings: %w", err)
	}

	internalControlDocument := coredata.InternalControlDocument{}
	if err := internalControlDocument.DeleteByDocumentIDs(ctx, tx, scope, documentIDs); err != nil {
		return fmt.Errorf("cannot delete internal control mappings: %w", err)
	}

	employeePortalDocument := coredata.EmployeePortalDocument{}
	if err := employeePortalDocument.DeleteByDocumentIDs(ctx, tx, scope, documentIDs); err != nil {
		return fmt.Errorf("cannot delete employee portal document mappings: %w", err)
	}

	return nil
}

// clearDocumentReferences nullifies references to the given document IDs in
// generated_documents, statements_of_applicability, and risk_analyses. This must be called
// inside a transaction before soft-deleting or archiving documents, because
// those operations are UPDATEs and do not trigger ON DELETE SET NULL.
func (s *Service) clearDocumentReferences(
	ctx context.Context, scope coredata.Scoper,
	tx pg.Tx,
	documentIDs []gid.GID,
) error {
	datum := coredata.Datum{}
	if err := datum.ClearGeneratedDocumentID(ctx, tx, documentIDs); err != nil {
		return err
	}

	asset := coredata.Asset{}
	if err := asset.ClearGeneratedDocumentID(ctx, tx, documentIDs); err != nil {
		return err
	}

	finding := coredata.Finding{}
	if err := finding.ClearGeneratedDocumentID(ctx, tx, documentIDs); err != nil {
		return err
	}

	obligation := coredata.Obligation{}
	if err := obligation.ClearGeneratedDocumentID(ctx, tx, documentIDs); err != nil {
		return err
	}

	businessFunction := coredata.BusinessFunction{}
	if err := businessFunction.ClearGeneratedDocumentID(ctx, tx, documentIDs); err != nil {
		return err
	}

	soa := coredata.StatementOfApplicability{}
	if err := soa.ClearDocumentIDByDocumentIDs(ctx, tx, documentIDs); err != nil {
		return err
	}

	riskAnalysis := coredata.RiskAnalysis{}
	if err := riskAnalysis.ClearDocumentIDByDocumentIDs(ctx, tx, documentIDs); err != nil {
		return err
	}

	treatmentPlan := coredata.TreatmentPlan{}
	if err := treatmentPlan.ClearDocumentIDByDocumentIDs(ctx, tx, documentIDs); err != nil {
		return err
	}

	if err := coredata.DeleteCompliancePortalDocumentsByDocumentIDs(ctx, tx, scope, documentIDs); err != nil {
		return fmt.Errorf("cannot delete compliance portal documents: %w", err)
	}

	return nil
}

func (s *Service) RequestExport(
	ctx context.Context, scope coredata.Scoper,
	documentIDs []gid.GID,
	recipientEmail mail.Addr,
	recipientName string,
	options ExportPDFOptions,
) (*coredata.ExportJob, error) {
	var exportJobID gid.GID

	exportJob := &coredata.ExportJob{}

	if err := options.validate(); err != nil {
		return nil, fmt.Errorf("cannot validate PDF export options: %w", err)
	}

	err := s.pg.WithTx(ctx, func(ctx context.Context, conn pg.Tx) error {
		var organizationID gid.GID

		for _, documentID := range documentIDs {
			document := &coredata.Document{}
			if err := document.LoadByID(ctx, conn, scope, documentID); err != nil {
				return fmt.Errorf("cannot load document %q: %w", documentID, err)
			}

			organizationID = document.OrganizationID
		}

		now := time.Now()
		exportJobID = gid.New(scope.GetTenantID(), coredata.ExportJobEntityType)

		args := coredata.DocumentExportArguments{
			DocumentIDs:    documentIDs,
			WithWatermark:  options.WithWatermark,
			WatermarkText:  options.WatermarkText,
			WithSignatures: options.WithSignatures,
		}

		argsJSON, err := json.Marshal(args)
		if err != nil {
			return fmt.Errorf("cannot marshal document export arguments: %w", err)
		}

		exportJob = &coredata.ExportJob{
			ID:             exportJobID,
			OrganizationID: organizationID,
			Type:           coredata.ExportJobTypeDocument,
			Arguments:      argsJSON,
			Status:         coredata.ExportJobStatusPending,
			RecipientEmail: recipientEmail,
			RecipientName:  recipientName,
			CreatedAt:      now,
		}

		if err := exportJob.Insert(ctx, conn, scope); err != nil {
			return fmt.Errorf("cannot insert export job: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return exportJob, nil
}

func (s *Service) CountVersionsForDocumentID(
	ctx context.Context, scope coredata.Scoper,
	documentID gid.GID,
	filter *coredata.DocumentVersionFilter,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			documentVersions := &coredata.DocumentVersions{}
			count, err = documentVersions.CountByDocumentID(ctx, conn, scope, documentID, filter)

			return err
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Service) CountSignaturesForVersionID(
	ctx context.Context, scope coredata.Scoper,
	documentVersionID gid.GID,
	filter *coredata.DocumentVersionSignatureFilter,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			documentVersionSignatures := &coredata.DocumentVersionSignatures{}
			count, err = documentVersionSignatures.CountByDocumentVersionID(ctx, conn, scope, documentVersionID, filter)

			return err
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Service) ListVersions(
	ctx context.Context, scope coredata.Scoper,
	documentID gid.GID,
	cursor *page.Cursor[coredata.DocumentVersionOrderField],
	filter *coredata.DocumentVersionFilter,
) (*page.Page[*coredata.DocumentVersion, coredata.DocumentVersionOrderField], error) {
	var documentVersions coredata.DocumentVersions

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			err := documentVersions.LoadByDocumentID(ctx, conn, scope, documentID, cursor, filter)
			if err != nil {
				return fmt.Errorf("cannot load document versions: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(documentVersions, cursor), nil
}

func (s *Service) GetVersion(
	ctx context.Context, scope coredata.Scoper,
	documentVersionID gid.GID,
) (*coredata.DocumentVersion, error) {
	documentVersion := &coredata.DocumentVersion{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return documentVersion.LoadByID(ctx, conn, scope, documentVersionID)
		},
	)
	if err != nil {
		return nil, err
	}

	return documentVersion, nil
}

func (s *Service) GetVersions(
	ctx context.Context, scope coredata.Scoper,
	documentVersionIDs []gid.GID,
) (coredata.DocumentVersions, error) {
	var documentVersions coredata.DocumentVersions

	if len(documentVersionIDs) == 0 {
		return documentVersions, nil
	}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return documentVersions.LoadByIDs(ctx, conn, scope, documentVersionIDs)
		},
	)
	if err != nil {
		return nil, err
	}

	byID := make(map[gid.GID]*coredata.DocumentVersion, len(documentVersions))
	for _, version := range documentVersions {
		byID[version.ID] = version
	}

	ordered := make(coredata.DocumentVersions, 0, len(documentVersionIDs))
	for _, id := range documentVersionIDs {
		version, ok := byID[id]

		if !ok {
			continue
		}

		ordered = append(ordered, version)
	}

	return ordered, nil
}

// GetVersionTags loads the given versions without their content, for callers
// that only read their metadata. Versions that are not found are left out.
func (s *Service) GetVersionTags(
	ctx context.Context, scope coredata.Scoper,
	documentVersionIDs []gid.GID,
) (coredata.DocumentVersions, error) {
	if len(documentVersionIDs) == 0 {
		return coredata.DocumentVersions{}, nil
	}

	var documentVersions coredata.DocumentVersions

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return documentVersions.LoadTagsByIDs(ctx, conn, scope, documentVersionIDs)
		},
	)
	if err != nil {
		return nil, err
	}

	return documentVersions, nil
}

func (s *Service) GetPublishedVersion(
	ctx context.Context,
	scope coredata.Scoper,
	documentID gid.GID,
) (*coredata.DocumentVersion, error) {
	documentVersion := &coredata.DocumentVersion{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return documentVersion.LoadLatestPublishedVersion(ctx, conn, scope, documentID)
		},
	)
	if err != nil {
		return nil, err
	}

	return documentVersion, nil
}

func (s *Service) GetPendingApprovalVersion(
	ctx context.Context,
	scope coredata.Scoper,
	documentID gid.GID,
) (*coredata.DocumentVersion, error) {
	documentVersion := &coredata.DocumentVersion{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return documentVersion.LoadPendingApprovalByDocumentID(ctx, conn, scope, documentID)
		},
	)
	if err != nil {
		return nil, err
	}

	return documentVersion, nil
}

func (s *Service) GetLatestVersion(
	ctx context.Context,
	scope coredata.Scoper,
	documentID gid.GID,
) (*coredata.DocumentVersion, error) {
	documentVersion := &coredata.DocumentVersion{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return documentVersion.LoadLatestVersion(ctx, conn, scope, documentID)
		},
	)
	if err != nil {
		return nil, err
	}

	return documentVersion, nil
}

func (s *Service) IsSigned(
	ctx context.Context, scope coredata.Scoper,
	documentID gid.GID,
	userEmail mail.Addr,
) (bool, error) {
	document := &coredata.Document{}

	var signed bool

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var err error

			signed, err = document.IsLastSignableVersionSignedByUserEmail(
				ctx,
				conn,
				scope,
				documentID,
				userEmail,
			)

			return err
		},
	)
	if err != nil {
		return false, fmt.Errorf("cannot check if document is signed: %w", err)
	}

	return signed, nil
}

func (s *Service) GetViewerApprovalState(
	ctx context.Context, scope coredata.Scoper,
	documentID gid.GID,
	identityID gid.GID,
) (coredata.DocumentVersionApprovalDecisionState, error) {
	document := &coredata.Document{}

	var state coredata.DocumentVersionApprovalDecisionState

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var err error

			state, err = document.GetViewerApprovalStateForLastVersion(
				ctx,
				conn,
				scope,
				documentID,
				identityID,
			)

			return err
		},
	)
	if err != nil {
		return "", fmt.Errorf("cannot get viewer approval state: %w", err)
	}

	return state, nil
}

func (s *Service) CountForOrganizationID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	filter *coredata.DocumentFilter,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			documents := &coredata.Documents{}

			count, err = documents.CountByOrganizationID(ctx, conn, scope, organizationID, filter)
			if err != nil {
				return fmt.Errorf("cannot count documents: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count documents: %w", err)
	}

	return count, nil
}

func (s *Service) ListByOrganizationID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[coredata.DocumentOrderField],
	filter *coredata.DocumentFilter,
) (*page.Page[*coredata.Document, coredata.DocumentOrderField], error) {
	var documents coredata.Documents

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return documents.LoadByOrganizationID(
				ctx,
				conn,
				scope,
				organizationID,
				cursor,
				filter,
			)
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(documents, cursor), nil
}

func (s *Service) CountForControlID(
	ctx context.Context, scope coredata.Scoper,
	controlID gid.GID,
	filter *coredata.DocumentFilter,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			documents := &coredata.Documents{}

			count, err = documents.CountByControlID(ctx, conn, scope, controlID, filter)
			if err != nil {
				return fmt.Errorf("cannot count documents: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count documents: %w", err)
	}

	return count, nil
}

func (s *Service) ListForControlID(
	ctx context.Context, scope coredata.Scoper,
	controlID gid.GID,
	cursor *page.Cursor[coredata.DocumentOrderField],
	filter *coredata.DocumentFilter,
) (*page.Page[*coredata.Document, coredata.DocumentOrderField], error) {
	var documents coredata.Documents

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return documents.LoadByControlID(ctx, conn, scope, controlID, cursor, filter)
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(documents, cursor), nil
}

func (s *Service) CountForRiskID(
	ctx context.Context, scope coredata.Scoper,
	riskID gid.GID,
	filter *coredata.DocumentFilter,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			documents := &coredata.Documents{}

			count, err = documents.CountByRiskID(ctx, conn, scope, riskID, filter)
			if err != nil {
				return fmt.Errorf("cannot count documents: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count documents: %w", err)
	}

	return count, nil
}

func (s *Service) ListForRiskID(
	ctx context.Context, scope coredata.Scoper,
	riskID gid.GID,
	cursor *page.Cursor[coredata.DocumentOrderField],
	filter *coredata.DocumentFilter,
) (*page.Page[*coredata.Document, coredata.DocumentOrderField], error) {
	var documents coredata.Documents

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return documents.LoadByRiskID(ctx, conn, scope, riskID, cursor, filter)
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(documents, cursor), nil
}

func (s *Service) CountForInternalControlID(
	ctx context.Context, scope coredata.Scoper,
	internalControlID gid.GID,
	filter *coredata.DocumentFilter,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			documents := &coredata.Documents{}

			count, err = documents.CountByInternalControlID(ctx, conn, scope, internalControlID, filter)
			if err != nil {
				return fmt.Errorf("cannot count documents: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Service) ListForInternalControlID(
	ctx context.Context, scope coredata.Scoper,
	internalControlID gid.GID,
	cursor *page.Cursor[coredata.DocumentOrderField],
	filter *coredata.DocumentFilter,
) (*page.Page[*coredata.Document, coredata.DocumentOrderField], error) {
	var documents coredata.Documents

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := documents.LoadByInternalControlID(ctx, conn, scope, internalControlID, cursor, filter); err != nil {
				return fmt.Errorf("cannot list documents for internalControl: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(documents, cursor), nil
}

func (s *Service) Update(
	ctx context.Context, scope coredata.Scoper,
	req UpdateDocumentRequest,
) (*coredata.Document, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	document := &coredata.Document{}
	now := time.Now()

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := document.LoadByID(ctx, tx, scope, req.DocumentID); err != nil {
				return fmt.Errorf("cannot load document %q: %w", req.DocumentID, err)
			}

			if document.ArchivedAt != nil {
				return &collaboration.ErrDocumentArchived{}
			}

			if req.Content != nil && document.WriteMode == coredata.DocumentWriteModeGenerated {
				return &collaboration.ErrDocumentVersionGenerated{}
			}

			previousDocument := *document
			changed := false

			if req.Title != nil && *req.Title != document.Title {
				document.Title = *req.Title
				changed = true
			}

			if req.Classification != nil && *req.Classification != document.Classification {
				document.Classification = *req.Classification
				changed = true
			}

			if req.DocumentType != nil && *req.DocumentType != document.DocumentType {
				document.DocumentType = *req.DocumentType
				changed = true
			}

			if req.EffectiveDate != nil && !equalTimePtr(*req.EffectiveDate, document.EffectiveDate) {
				document.EffectiveDate = *req.EffectiveDate
				changed = true
			}

			var sanitizedContent string

			if req.Content != nil {
				content := *req.Content
				if strings.TrimSpace(content) != "" {
					sanitized, sanitizeErr := richtext.DocumentSchema.Sanitize(content)
					if sanitizeErr != nil {
						return fmt.Errorf("cannot sanitize document content: %w", sanitizeErr)
					}

					content = sanitized
				}

				sanitizedContent = content
				changed = true
			}

			if req.DefaultApproverIDs != nil {
				if len(*req.DefaultApproverIDs) > 0 {
					profiles := &coredata.MembershipProfiles{}
					if err := profiles.LoadByIDs(ctx, tx, scope, *req.DefaultApproverIDs); err != nil {
						return fmt.Errorf("cannot load approver profiles: %w", err)
					}
				}

				defaultApprovers := &coredata.DocumentDefaultApprovers{}
				if err := defaultApprovers.MergeByDocumentID(ctx, tx, scope, req.DocumentID, document.OrganizationID, *req.DefaultApproverIDs); err != nil {
					return fmt.Errorf("cannot update default approvers: %w", err)
				}

				changed = true
			}

			if !changed {
				return nil
			}

			if req.Content != nil {
				if err := s.collaboration.PutContent(
					ctx,
					tx,
					scope,
					req.DocumentID,
					sanitizedContent,
				); err != nil {
					return fmt.Errorf("cannot apply collaboration content: %w", err)
				}

				content, err := s.collaboration.MaterializedContent(
					ctx,
					scope,
					tx,
					req.DocumentID,
					sanitizedContent,
				)
				if err != nil {
					return fmt.Errorf("cannot read collaboration content: %w", err)
				}

				document.Content = content

				document.UpdatedAt = now
				if err := document.UpdateContent(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot update document content: %w", err)
				}
			}

			metadataChanged := req.Title != nil ||
				req.Classification != nil ||
				req.DocumentType != nil ||
				req.EffectiveDate != nil ||
				req.DefaultApproverIDs != nil
			if metadataChanged {
				document.UpdatedAt = now
				if err := document.Update(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot update document: %w", err)
				}

				if err := coredata.UpsertSearchResource(
					ctx,
					tx,
					document.ID,
					document.OrganizationID,
					document.Title,
					document.SearchText(),
				); err != nil {
					return fmt.Errorf("cannot sync search: %w", err)
				}
			}

			if err := s.EmitDocumentEvent(ctx, scope, tx, req.DocumentID, coredata.WebhookEventTypeDocumentUpdated, nil, nil, nil, webhooktypes.NewDocument(&previousDocument)); err != nil {
				return fmt.Errorf("cannot emit document updated webhook: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return document, nil
}

func (s *Service) teardownDocumentWorkflowsInTx(
	ctx context.Context, scope coredata.Scoper,
	tx pg.Tx,
	documentID gid.GID,
) error {
	document := &coredata.Document{}
	if err := document.LoadByID(ctx, tx, scope, documentID); err != nil {
		return fmt.Errorf("cannot load document %q: %w", documentID, err)
	}

	if err := s.Approvals.voidPendingApprovalForDocumentInTx(
		ctx,
		scope,
		tx,
		document,
	); err != nil {
		return err
	}

	return s.cancelRequestedSignaturesForDocumentInTx(ctx, scope, tx, documentID)
}

func (s *Service) ensureDraftReadyOnUnarchiveInTx(
	ctx context.Context, scope coredata.Scoper,
	tx pg.Tx,
	documentID gid.GID,
) error {
	document := &coredata.Document{}
	if err := document.LoadByID(ctx, tx, scope, documentID); err != nil {
		return fmt.Errorf("cannot load document %q: %w", documentID, err)
	}

	return s.Approvals.voidPendingApprovalForDocumentInTx(
		ctx,
		scope,
		tx,
		document,
	)
}

func (s *Service) Archive(
	ctx context.Context, scope coredata.Scoper,
	documentID gid.GID,
) (*coredata.Document, error) {
	document := &coredata.Document{}
	now := time.Now()

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := document.LoadByID(ctx, tx, scope, documentID); err != nil {
				return fmt.Errorf("cannot load document %q: %w", documentID, err)
			}

			if document.ArchivedAt != nil {
				return &collaboration.ErrDocumentArchived{}
			}

			if err := s.teardownDocumentWorkflowsInTx(ctx, scope, tx, documentID); err != nil {
				return err
			}

			if err := s.deleteDocumentEntityMappings(ctx, scope, tx, []gid.GID{documentID}); err != nil {
				return err
			}

			if err := s.clearDocumentReferences(ctx, scope, tx, []gid.GID{documentID}); err != nil {
				return err
			}

			document.Status = coredata.DocumentStatusArchived
			document.ArchivedAt = &now
			document.UpdatedAt = now

			if err := document.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot archive document: %w", err)
			}

			if err := coredata.UpsertSearchResource(
				ctx,
				tx,
				document.ID,
				document.OrganizationID,
				document.Title,
				document.SearchText(),
			); err != nil {
				return fmt.Errorf("cannot sync search: %w", err)
			}

			if err := s.EmitDocumentEvent(ctx, scope, tx, documentID, coredata.WebhookEventTypeDocumentArchived, nil, nil, nil, nil); err != nil {
				return fmt.Errorf("cannot emit document archived webhook: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return document, nil
}

func (s *Service) Unarchive(
	ctx context.Context, scope coredata.Scoper,
	documentID gid.GID,
) (*coredata.Document, error) {
	document := &coredata.Document{}
	now := time.Now()

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := document.LoadByID(ctx, tx, scope, documentID); err != nil {
				return fmt.Errorf("cannot load document %q: %w", documentID, err)
			}

			if document.ArchivedAt == nil {
				return &ErrDocumentNotArchived{}
			}

			if err := s.ensureDraftReadyOnUnarchiveInTx(ctx, scope, tx, documentID); err != nil {
				return err
			}

			document.Status = coredata.DocumentStatusActive
			document.ArchivedAt = nil
			document.UpdatedAt = now

			if err := document.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot unarchive document: %w", err)
			}

			if err := coredata.UpsertSearchResource(
				ctx,
				tx,
				document.ID,
				document.OrganizationID,
				document.Title,
				document.SearchText(),
			); err != nil {
				return fmt.Errorf("cannot sync search: %w", err)
			}

			if err := s.EmitDocumentEvent(ctx, scope, tx, documentID, coredata.WebhookEventTypeDocumentUnarchived, nil, nil, nil, nil); err != nil {
				return fmt.Errorf("cannot emit document unarchived webhook: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return document, nil
}

func (s *Service) CancelSignatureRequest(
	ctx context.Context, scope coredata.Scoper,
	documentVersionSignatureID gid.GID,
) error {
	documentVersionSignature := &coredata.DocumentVersionSignature{}

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := documentVersionSignature.LoadByID(ctx, tx, scope, documentVersionSignatureID); err != nil {
				return fmt.Errorf("cannot load document version signature: %w", err)
			}

			documentVersion := &coredata.DocumentVersion{}
			if err := documentVersion.LoadByID(ctx, tx, scope, documentVersionSignature.DocumentVersionID); err != nil {
				return fmt.Errorf("cannot load document version: %w", err)
			}

			document := &coredata.Document{}
			if err := document.LoadByID(ctx, tx, scope, documentVersion.DocumentID); err != nil {
				return fmt.Errorf("cannot load document: %w", err)
			}

			if document.ArchivedAt != nil {
				return &collaboration.ErrDocumentArchived{}
			}

			if documentVersionSignature.State != coredata.DocumentVersionSignatureStateRequested {
				return ErrSignatureNotCancellable{
					currentState:  documentVersionSignature.State,
					expectedState: coredata.DocumentVersionSignatureStateRequested,
				}
			}

			if err := documentVersionSignature.Delete(ctx, tx, scope, documentVersionSignatureID); err != nil {
				return fmt.Errorf("cannot delete document version signature: %w", err)
			}

			if err := notification.Resolve(
				ctx,
				tx,
				scope,
				documentVersionSignature.OrganizationID,
				documentVersionSignature.SignedBy,
				coredata.NotificationTypeDocumentSignatureRequested,
				documentVersion.DocumentID,
			); err != nil {
				return fmt.Errorf("cannot resolve signature notification: %w", err)
			}

			if err := s.EmitDocumentEvent(
				ctx,
				scope,
				tx,
				documentVersion.DocumentID,
				coredata.WebhookEventTypeDocumentVersionSignatureCancelled,
				documentVersion,
				documentVersionSignature,
				nil,
				nil,
			); err != nil {
				return fmt.Errorf("cannot emit document version signature cancelled webhook: %w", err)
			}

			return nil
		},
	)
}

type ExportPDFOptions struct {
	WithWatermark  bool
	WatermarkText  *string
	WithSignatures bool
}

func (o ExportPDFOptions) validate() error {
	if !o.WithWatermark {
		return nil
	}

	if o.WatermarkText == nil {
		return fmt.Errorf("watermark text is required when with watermark is true")
	}

	if err := pdfutils.ValidateWatermarkText(*o.WatermarkText); err != nil {
		return fmt.Errorf("cannot validate watermark text: %w", err)
	}

	return nil
}

func (s *Service) ExportPDF(
	ctx context.Context, scope coredata.Scoper,
	documentVersionID gid.GID,
	options ExportPDFOptions,
) ([]byte, error) {
	var data []byte

	if err := options.validate(); err != nil {
		return nil, fmt.Errorf("cannot validate PDF export options: %w", err)
	}

	var prepared *PreparedExport

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			var err error

			prepared, err = prepareDocumentExport(ctx, conn, scope, documentVersionID, options, s.logger)
			if err != nil {
				return fmt.Errorf("cannot export document PDF: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot prepare document PDF: %w", err)
	}

	data, err = renderPreparedDocumentExport(ctx, s, s.html2pdfConverter, prepared)
	if err != nil {
		return nil, fmt.Errorf("cannot export document PDF: %w", err)
	}

	return data, nil
}

// ExportLivePDF renders the live document, as it stands, without a
// version. A draft that was never published or sent for approval has no
// version to export. The live document carries no signatures, so
// WithSignatures is ignored.
func (s *Service) ExportLivePDF(
	ctx context.Context,
	scope coredata.Scoper,
	documentID gid.GID,
	options ExportPDFOptions,
) ([]byte, error) {
	options.WithSignatures = false

	if err := options.validate(); err != nil {
		return nil, fmt.Errorf("cannot validate PDF export options: %w", err)
	}

	var prepared *PreparedExport

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			document := &coredata.Document{}
			if err := document.LoadByID(ctx, conn, scope, documentID); err != nil {
				return fmt.Errorf("cannot load document: %w", err)
			}

			var err error

			prepared, err = s.prepareLiveDocumentExport(ctx, conn, scope, document, options)
			if err != nil {
				return fmt.Errorf("cannot prepare live document export: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot prepare live document PDF: %w", err)
	}

	data, err := renderPreparedDocumentExport(ctx, s, s.html2pdfConverter, prepared)
	if err != nil {
		return nil, fmt.Errorf("cannot export live document PDF: %w", err)
	}

	return data, nil
}

func (s *Service) BuildAndUploadExport(ctx context.Context, scope coredata.Scoper, exportJobID gid.GID) (*coredata.ExportJob, error) {
	exportJob := &coredata.ExportJob{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := exportJob.LoadByID(ctx, tx, scope, exportJobID); err != nil {
				return fmt.Errorf("cannot load export job: %w", err)
			}

			documentIDs, err := exportJob.GetDocumentIDs()
			if err != nil {
				return fmt.Errorf("cannot get document IDs: %w", err)
			}

			if len(documentIDs) == 0 {
				return fmt.Errorf("no document IDs found")
			}

			var organizationID gid.GID

			firstDocument := &coredata.Document{}
			if err := firstDocument.LoadByID(ctx, tx, scope, documentIDs[0]); err != nil {
				return fmt.Errorf("cannot load document for organization ID: %w", err)
			}

			organizationID = firstDocument.OrganizationID

			tempDir := os.TempDir()

			tempFile, err := os.CreateTemp(tempDir, "probo-document-export-*.zip")
			if err != nil {
				return fmt.Errorf("cannot create temp file: %w", err)
			}

			defer func() { _ = tempFile.Close() }()
			defer func() { _ = os.Remove(tempFile.Name()) }()

			exportArgs, err := exportJob.GetDocumentExportArguments()
			if err != nil {
				return fmt.Errorf("cannot get export arguments: %w", err)
			}

			exportOptions := ExportPDFOptions{
				WithWatermark:  exportArgs.WithWatermark,
				WatermarkText:  exportArgs.WatermarkText,
				WithSignatures: exportArgs.WithSignatures,
			}

			err = s.Export(ctx, scope, documentIDs, tempFile, exportOptions)
			if err != nil {
				return fmt.Errorf("cannot export documents: %w", err)
			}

			uuid, err := uuid.NewV4()
			if err != nil {
				return fmt.Errorf("cannot generate uuid: %w", err)
			}

			if _, err := tempFile.Seek(0, 0); err != nil {
				return fmt.Errorf("cannot seek temp file: %w", err)
			}

			fileInfo, err := tempFile.Stat()
			if err != nil {
				return fmt.Errorf("cannot stat temp file: %w", err)
			}

			_, err = s.s3.PutObject(
				ctx,
				&s3.PutObjectInput{
					Bucket:        new(s.bucket),
					Key:           new(uuid.String()),
					Body:          tempFile,
					ContentLength: new(fileInfo.Size()),
					ContentType:   new("application/zip"),
					CacheControl:  new("private, max-age=3600"),
					Metadata: map[string]string{
						"type":            "document-export",
						"export-job-id":   exportJob.ID.String(),
						"organization-id": organizationID.String(),
					},
				},
			)
			if err != nil {
				return fmt.Errorf("cannot upload file to S3: %w", err)
			}

			now := time.Now()

			file := coredata.File{
				ID:             gid.New(exportJob.ID.TenantID(), coredata.FileEntityType),
				OrganizationID: organizationID,
				BucketName:     s.bucket,
				MimeType:       "application/zip",
				FileName:       fmt.Sprintf("Documents Export %s.zip", now.Format("2006-01-02")),
				FileKey:        uuid.String(),
				FileSize:       fileInfo.Size(),
				Visibility:     coredata.FileVisibilityPrivate,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			if err := file.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert file: %w", err)
			}

			exportJob.FileID = &file.ID
			if err := exportJob.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot update export job: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return exportJob, nil
}

type PreparedExport struct {
	version    *coredata.DocumentVersion
	input      *documentPDFInput
	storedFile *coredata.File
	signatures []docgen.SignatureData
	options    ExportPDFOptions
}

func prepareDocumentExport(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	documentVersionID gid.GID,
	options ExportPDFOptions,
	logger *log.Logger,
) (*PreparedExport, error) {
	version := &coredata.DocumentVersion{}
	if err := version.LoadByID(ctx, conn, scope, documentVersionID); err != nil {
		return nil, fmt.Errorf("cannot load document version: %w", err)
	}

	prepared := &PreparedExport{
		version: version,
		options: options,
	}

	if version.FileID != nil {
		fileRecord := &coredata.File{}
		if err := fileRecord.LoadByID(ctx, conn, scope, *version.FileID); err != nil {
			return nil, fmt.Errorf("cannot load document version file: %w", err)
		}

		prepared.storedFile = fileRecord
	} else {
		input, err := loadDocumentPDFInput(ctx, conn, scope, version, logger)
		if err != nil {
			return nil, fmt.Errorf("cannot load document PDF input: %w", err)
		}

		prepared.input = input
	}

	if options.WithSignatures {
		signatures, err := loadSignaturePageData(ctx, conn, scope, version)
		if err != nil {
			return nil, fmt.Errorf("cannot load signature page: %w", err)
		}

		prepared.signatures = signatures
	}

	return prepared, nil
}

// prepareLiveDocumentExport builds an unsaved version from the live
// document. It carries the number the next major version would take, and no
// publication date or approvers.
func (s *Service) prepareLiveDocumentExport(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	document *coredata.Document,
	options ExportPDFOptions,
) (*PreparedExport, error) {
	content, err := s.collaboration.MaterializedContent(ctx, scope, conn, document.ID, document.Content)
	if err != nil {
		return nil, fmt.Errorf("cannot read live document content: %w", err)
	}

	major, minor, err := s.snapshotNumber(ctx, scope, conn, document, false)
	if err != nil {
		return nil, fmt.Errorf("cannot compute live document number: %w", err)
	}

	horizontalLogoFile, err := loadOrganizationHorizontalLogo(ctx, conn, scope, document.OrganizationID)
	if err != nil {
		return nil, fmt.Errorf("cannot load organization horizontal logo: %w", err)
	}

	version := &coredata.DocumentVersion{
		OrganizationID: document.OrganizationID,
		DocumentID:     document.ID,
		Title:          document.Title,
		Major:          major,
		Minor:          minor,
		Classification: document.Classification,
		DocumentType:   document.DocumentType,
		Content:        content,
		Orientation:    document.Orientation,
		EffectiveDate:  document.EffectiveDate,
		CreatedAt:      document.UpdatedAt,
		UpdatedAt:      document.UpdatedAt,
	}

	options.WithSignatures = false

	return &PreparedExport{
		version: version,
		input: &documentPDFInput{
			version:            version,
			content:            content,
			horizontalLogoFile: horizontalLogoFile,
			imageFiles:         docgen.ContentImageFiles(ctx, conn, scope, content, s.logger),
		},
		options: options,
	}, nil
}

// prepareCurrentDocumentExport exports the version pending approval, else
// the latest published version, else the live draft.
func (s *Service) prepareCurrentDocumentExport(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	document *coredata.Document,
	options ExportPDFOptions,
) (*PreparedExport, error) {
	pending := &coredata.DocumentVersion{}

	err := pending.LoadPendingApprovalByDocumentID(ctx, conn, scope, document.ID)
	if err == nil {
		return prepareDocumentExport(ctx, conn, scope, pending.ID, options, s.logger)
	}

	if !errors.Is(err, coredata.ErrResourceNotFound) {
		return nil, fmt.Errorf("cannot load pending approval version: %w", err)
	}

	published := &coredata.DocumentVersion{}

	err = published.LoadLatestPublishedVersion(ctx, conn, scope, document.ID)
	if err == nil {
		return prepareDocumentExport(ctx, conn, scope, published.ID, options, s.logger)
	}

	if !errors.Is(err, coredata.ErrResourceNotFound) {
		return nil, fmt.Errorf("cannot load latest published version: %w", err)
	}

	return s.prepareLiveDocumentExport(ctx, conn, scope, document, options)
}

func renderPreparedDocumentExport(
	ctx context.Context,
	svc *Service,
	html2pdfConverter *html2pdf.Converter,
	prepared *PreparedExport,
) ([]byte, error) {
	pdfData, err := prepared.documentPDF(ctx, svc, html2pdfConverter)
	if err != nil {
		return nil, fmt.Errorf("cannot render document PDF: %w", err)
	}

	if len(prepared.signatures) > 0 {
		signaturePagePDF, err := renderSignaturePagePDF(ctx, html2pdfConverter, prepared.version, prepared.signatures)
		if err != nil {
			return nil, fmt.Errorf("cannot generate signature page: %w", err)
		}

		if signaturePagePDF != nil {
			pdfData, err = pdfutils.MergePDFs(ctx, pdfData, signaturePagePDF)
			if err != nil {
				return nil, fmt.Errorf("cannot merge signature page: %w", err)
			}
		}
	}

	if prepared.options.WithWatermark {
		if prepared.options.WatermarkText == nil {
			return nil, fmt.Errorf("watermark text is required with watermark enabled")
		}

		pdfData, err = pdfutils.AddWatermarkWithTimestamp(
			ctx,
			pdfData,
			prepared.version.Classification.String(),
			*prepared.options.WatermarkText,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot add watermark to PDF: %w", err)
		}
	}

	return pdfData, nil
}

func (p *PreparedExport) documentPDF(
	ctx context.Context,
	svc *Service,
	html2pdfConverter *html2pdf.Converter,
) ([]byte, error) {
	if p.storedFile != nil {
		pdfData, err := svc.fileManager.GetFileBytes(ctx, p.storedFile)
		if err != nil {
			return nil, fmt.Errorf("cannot download document version PDF: %w", err)
		}

		return pdfData, nil
	}

	p.input.content = docgen.EmbedContentImages(ctx, svc.logger, p.input.content, p.input.imageFiles, svc.fileManager)

	options := p.options
	options.WithWatermark = false
	options.WatermarkText = nil

	pdfData, err := renderDocumentPDF(ctx, svc, html2pdfConverter, p.input, options)
	if err != nil {
		return nil, fmt.Errorf("cannot render document content: %w", err)
	}

	return pdfData, nil
}

func loadSignaturePageData(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	version *coredata.DocumentVersion,
) ([]docgen.SignatureData, error) {
	signaturesWithPeople := &coredata.DocumentVersionSignaturesWithPeople{}
	if err := signaturesWithPeople.LoadByDocumentVersionIDWithPeople(ctx, conn, scope, version.ID, 1_000); err != nil {
		return nil, fmt.Errorf("cannot load document version signatures: %w", err)
	}

	if len(*signaturesWithPeople) == 0 {
		return nil, nil
	}

	signatureData := make([]docgen.SignatureData, len(*signaturesWithPeople))
	for i, sig := range *signaturesWithPeople {
		signatureData[i] = docgen.SignatureData{
			SignedBy:    sig.SignedByFullName,
			SignedAt:    sig.SignedAt,
			State:       sig.State,
			RequestedAt: sig.RequestedAt,
		}
	}

	return signatureData, nil
}

func renderSignaturePagePDF(
	ctx context.Context,
	html2pdfConverter *html2pdf.Converter,
	version *coredata.DocumentVersion,
	signatures []docgen.SignatureData,
) ([]byte, error) {
	if len(signatures) == 0 {
		return nil, nil
	}

	isLandscape := version.Orientation == coredata.DocumentVersionOrientationLandscape

	htmlContent, err := docgen.RenderSignaturePageHTML(docgen.SignaturePageData{
		Signatures: signatures,
		Landscape:  isLandscape,
	})
	if err != nil {
		return nil, fmt.Errorf("cannot render signature page HTML: %w", err)
	}

	orientation := html2pdf.OrientationPortrait
	if isLandscape {
		orientation = html2pdf.OrientationLandscape
	}

	cfg := html2pdf.RenderConfig{
		PageFormat:      html2pdf.PageFormatA4,
		Orientation:     orientation,
		MarginTop:       html2pdf.NewMarginInches(1.0),
		MarginBottom:    html2pdf.NewMarginInches(1.0),
		MarginLeft:      html2pdf.NewMarginInches(1.0),
		MarginRight:     html2pdf.NewMarginInches(1.0),
		PrintBackground: true,
		Scale:           1.0,
	}

	pdfReader, err := html2pdfConverter.GeneratePDF(ctx, htmlContent, cfg)
	if err != nil {
		return nil, fmt.Errorf("cannot generate signature page PDF: %w", err)
	}

	pdfData, err := io.ReadAll(pdfReader)
	if err != nil {
		return nil, fmt.Errorf("cannot read signature page PDF: %w", err)
	}

	return pdfData, nil
}

type documentPDFInput struct {
	version            *coredata.DocumentVersion
	content            string
	approverNames      []string
	horizontalLogoFile *coredata.File
	imageFiles         []*coredata.File
}

func loadDocumentPDFInput(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	version *coredata.DocumentVersion,
	logger *log.Logger,
) (*documentPDFInput, error) {
	document := &coredata.Document{}
	if err := document.LoadByID(ctx, conn, scope, version.DocumentID); err != nil {
		return nil, fmt.Errorf("cannot load document: %w", err)
	}

	// Only show approvers from the last approved quorum in the export.
	var approverNames []string

	lastQuorum := &coredata.DocumentVersionApprovalQuorum{}
	if err := lastQuorum.LoadLastByDocumentVersionID(ctx, conn, scope, version.ID); err != nil {
		if !errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, fmt.Errorf("cannot load last approval quorum: %w", err)
		}
	} else if lastQuorum.Status == coredata.DocumentVersionApprovalQuorumStatusApproved {
		approvedDecisions := &coredata.DocumentVersionApprovalDecisions{}

		approvedFilter := coredata.NewDocumentVersionApprovalDecisionFilter(
			coredata.DocumentVersionApprovalDecisionStates{coredata.DocumentVersionApprovalDecisionStateApproved},
		)
		if err := approvedDecisions.LoadByQuorumID(
			ctx,
			conn,
			scope,
			lastQuorum.ID,
			page.NewCursor(
				100,
				nil,
				page.Head,
				page.OrderBy[coredata.DocumentVersionApprovalDecisionOrderField]{
					Field:     coredata.DocumentVersionApprovalDecisionOrderFieldCreatedAt,
					Direction: page.OrderDirectionAsc,
				},
			),
			approvedFilter,
		); err != nil {
			return nil, fmt.Errorf("cannot load approved decisions: %w", err)
		}

		approverProfileIDs := make([]gid.GID, 0, len(*approvedDecisions))
		for _, d := range *approvedDecisions {
			approverProfileIDs = append(approverProfileIDs, d.ApproverID)
		}

		if len(approverProfileIDs) > 0 {
			approverProfiles := coredata.MembershipProfiles{}
			if err := approverProfiles.LoadByIDs(ctx, conn, scope, approverProfileIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
				return nil, fmt.Errorf("cannot load approver profiles: %w", err)
			}

			approverNames = make([]string, 0, len(approverProfiles))
			for _, p := range approverProfiles {
				approverNames = append(approverNames, p.FullName)
			}
		}
	}

	horizontalLogoFile, err := loadOrganizationHorizontalLogo(ctx, conn, scope, document.OrganizationID)
	if err != nil {
		return nil, fmt.Errorf("cannot load organization horizontal logo: %w", err)
	}

	return &documentPDFInput{
		version:            version,
		content:            version.Content,
		approverNames:      approverNames,
		horizontalLogoFile: horizontalLogoFile,
		imageFiles:         docgen.ContentImageFiles(ctx, conn, scope, version.Content, logger),
	}, nil
}

// loadOrganizationHorizontalLogo returns nil when the logo is unset or its
// file cannot be loaded, so the export renders without it.
func loadOrganizationHorizontalLogo(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
) (*coredata.File, error) {
	organization := &coredata.Organization{}
	if err := organization.LoadByID(ctx, conn, scope, organizationID); err != nil {
		return nil, fmt.Errorf("cannot load organization: %w", err)
	}

	if organization.HorizontalLogoFileID == nil {
		return nil, nil
	}

	fileRecord := &coredata.File{}
	if err := fileRecord.LoadByID(ctx, conn, scope, *organization.HorizontalLogoFileID); err != nil {
		return nil, nil
	}

	return fileRecord, nil
}

func renderDocumentPDF(
	ctx context.Context,
	svc *Service,
	html2pdfConverter *html2pdf.Converter,
	input *documentPDFInput,
	options ExportPDFOptions,
) ([]byte, error) {
	version := input.version

	content := input.content
	if content == "" {
		content = version.Content
	}

	classification := docgen.ClassificationSecret

	switch version.Classification {
	case coredata.DocumentClassificationPublic:
		classification = docgen.ClassificationPublic
	case coredata.DocumentClassificationInternal:
		classification = docgen.ClassificationInternal
	case coredata.DocumentClassificationConfidential:
		classification = docgen.ClassificationConfidential
	}

	horizontalLogoBase64 := ""

	if input.horizontalLogoFile != nil {
		base64Data, mimeType, logoErr := svc.fileManager.GetFileBase64(ctx, input.horizontalLogoFile)
		if logoErr == nil {
			horizontalLogoBase64 = fmt.Sprintf("data:%s;base64,%s", mimeType, base64Data)
		}
	}

	isLandscape := version.Orientation == coredata.DocumentVersionOrientationLandscape

	docData := docgen.DocumentData{
		Title:                       version.Title,
		Content:                     json.RawMessage([]byte(content)),
		Major:                       version.Major,
		Minor:                       version.Minor,
		Classification:              classification,
		Approvers:                   input.approverNames,
		EffectiveDate:               version.EffectiveDate,
		PublishedAt:                 version.PublishedAt,
		CompanyHorizontalLogoBase64: horizontalLogoBase64,
		Landscape:                   isLandscape,
		BaseURL:                     svc.baseURL,
	}

	htmlContent, err := docgen.RenderHTML(docData)
	if err != nil {
		return nil, fmt.Errorf("cannot generate HTML: %w", err)
	}

	orientation := html2pdf.OrientationPortrait
	if isLandscape {
		orientation = html2pdf.OrientationLandscape
	}

	cfg := html2pdf.RenderConfig{
		PageFormat:        html2pdf.PageFormatA4,
		Orientation:       orientation,
		MarginTop:         html2pdf.NewMarginInches(1.0),
		MarginBottom:      html2pdf.NewMarginInches(1.0),
		MarginLeft:        html2pdf.NewMarginInches(1.0),
		MarginRight:       html2pdf.NewMarginInches(1.0),
		PrintBackground:   true,
		Scale:             1.0,
		WaitForExpression: "window.__mermaidReady === true",
	}

	pdfReader, err := html2pdfConverter.GeneratePDF(ctx, htmlContent, cfg)
	if err != nil {
		return nil, fmt.Errorf("cannot generate PDF: %w", err)
	}

	pdfData, err := io.ReadAll(pdfReader)
	if err != nil {
		return nil, fmt.Errorf("cannot read PDF data: %w", err)
	}

	if options.WithWatermark {
		if options.WatermarkText == nil {
			return nil, fmt.Errorf("watermark text is required with watermark enabled")
		}

		watermarkedPDF, err := pdfutils.AddWatermarkWithTimestamp(
			ctx,
			pdfData,
			version.Classification.String(),
			*options.WatermarkText,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot add watermark to PDF: %w", err)
		}

		return watermarkedPDF, nil
	}

	return pdfData, nil
}

func (s *Service) Export(
	ctx context.Context, scope coredata.Scoper,
	documentIDs []gid.GID,
	file io.Writer,
	options ExportPDFOptions,
) (err error) {
	if err := options.validate(); err != nil {
		return fmt.Errorf("cannot validate PDF export options: %w", err)
	}

	archive := zip.NewWriter(file)

	defer func() {
		if closeErr := archive.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("cannot close archive: %w", closeErr)
		}
	}()

	type archiveDocument struct {
		filename string
		prepared *PreparedExport
	}

	var documents []archiveDocument

	err = s.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			for i, documentID := range documentIDs {
				document := &coredata.Document{}
				if err := document.LoadByID(ctx, conn, scope, documentID); err != nil {
					return fmt.Errorf("cannot load document %q: %w", documentID, err)
				}

				prepared, err := s.prepareCurrentDocumentExport(ctx, conn, scope, document, options)
				if err != nil {
					return fmt.Errorf("cannot export document PDF for %q: %w", documentID, err)
				}

				documents = append(documents, archiveDocument{
					filename: fmt.Sprintf("%d_%s.pdf", i+1, sanitizeFilename(document.Title)),
					prepared: prepared,
				})
			}

			return nil
		},
	)
	if err != nil {
		return fmt.Errorf("cannot prepare document export: %w", err)
	}

	for _, document := range documents {
		exportedPDF, err := renderPreparedDocumentExport(ctx, s, s.html2pdfConverter, document.prepared)
		if err != nil {
			return fmt.Errorf("cannot export document PDF: %w", err)
		}

		w, err := archive.Create(document.filename)
		if err != nil {
			return fmt.Errorf("cannot create document in archive: %w", err)
		}

		if _, err := w.Write(exportedPDF); err != nil {
			return fmt.Errorf("cannot write document to archive: %w", err)
		}
	}

	return nil
}

func (s *Service) SendExportEmail(
	ctx context.Context, scope coredata.Scoper,
	fileID gid.GID,
	recipientName string,
	recipientEmail mail.Addr,
) error {
	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			file := &coredata.File{}
			if err := file.LoadByID(ctx, tx, scope, fileID); err != nil {
				return fmt.Errorf("cannot load file: %w", err)
			}

			downloadURL, err := s.GenerateDocumentExportDownloadURL(ctx, scope, file)
			if err != nil {
				return fmt.Errorf("cannot generate download URL: %w", err)
			}

			emailPresenter := emails.NewPresenter(s.baseURL, recipientName)

			subject, textBody, htmlBody, err := emailPresenter.RenderDocumentExport(
				ctx,
				downloadURL,
			)
			if err != nil {
				return fmt.Errorf("cannot render document export email: %w", err)
			}

			email := coredata.NewEmail(
				recipientName,
				recipientEmail,
				subject,
				textBody,
				htmlBody,
				nil,
			)

			if err := email.Insert(ctx, tx); err != nil {
				return fmt.Errorf("cannot insert email: %w", err)
			}

			return nil
		},
	)
}

func (s *Service) GenerateDocumentExportDownloadURL(
	ctx context.Context, scope coredata.Scoper,
	file *coredata.File,
) (string, error) {
	presignClient := s3.NewPresignClient(s.s3)

	presignedReq, err := presignClient.PresignGetObject(
		ctx,
		&s3.GetObjectInput{
			Bucket:                     new(s.bucket),
			Key:                        new(file.FileKey),
			ResponseCacheControl:       new("max-age=3600, public"),
			ResponseContentType:        new(file.MimeType),
			ResponseContentDisposition: new(fmt.Sprintf("attachment; filename=\"%s\"", file.FileName)),
		},
		awsconfig.UnsignedChecksumMode,
		func(opts *s3.PresignOptions) {
			opts.Expires = documentExportEmailExpiresIn
		},
	)
	if err != nil {
		return "", fmt.Errorf("cannot presign GetObject request: %w", err)
	}

	return presignedReq.URL, nil
}

func sanitizeFilename(title string) string {
	if title == "" {
		return "Untitled"
	}

	sanitized := invalidFilenameChars.ReplaceAllString(title, "_")

	sanitized = strings.TrimFunc(sanitized, func(r rune) bool {
		return unicode.IsSpace(r) || r == '.'
	})

	sanitized = regexp.MustCompile(`[\s_]+`).ReplaceAllString(sanitized, "_")

	if sanitized == "" || sanitized == "_" {
		sanitized = "Untitled"
	}

	if len(sanitized) > maxFilenameLength-20 {
		sanitized = sanitized[:maxFilenameLength-20]
		sanitized = strings.TrimFunc(sanitized, func(r rune) bool {
			return r == unicode.ReplacementChar
		})
	}

	return sanitized
}

func (s *Service) EnsureNoPendingApproval(
	ctx context.Context,
	scope coredata.Scoper,
	tx pg.Tx,
	documentID gid.GID,
) error {
	pending := &coredata.DocumentVersion{}

	err := pending.LoadPendingApprovalByDocumentID(ctx, tx, scope, documentID)
	if errors.Is(err, coredata.ErrResourceNotFound) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("cannot load pending approval: %w", err)
	}

	return &ErrDocumentVersionPendingApproval{}
}

// snapshotNumber returns the number the next version takes. Before anything
// is published, a starting version chosen at creation wins over the bump.
func (s *Service) snapshotNumber(
	ctx context.Context,
	scope coredata.Scoper,
	conn pg.Querier,
	document *coredata.Document,
	minor bool,
) (int, int, error) {
	if document.CurrentPublishedMajor == nil || document.CurrentPublishedMinor == nil {
		starting := &coredata.DocumentStartingVersion{}

		err := starting.LoadByDocumentID(ctx, conn, scope, document.ID)
		if err == nil {
			return starting.Major, starting.Minor, nil
		}

		if !errors.Is(err, coredata.ErrResourceNotFound) {
			return 0, 0, fmt.Errorf("cannot load starting version: %w", err)
		}

		if minor {
			return 0, 1, nil
		}

		return 1, 0, nil
	}

	if minor {
		return *document.CurrentPublishedMajor, *document.CurrentPublishedMinor + 1, nil
	}

	return *document.CurrentPublishedMajor + 1, 0, nil
}

func (s *Service) liveDocumentChanged(
	ctx context.Context,
	scope coredata.Scoper,
	tx pg.Tx,
	document *coredata.Document,
	published *coredata.DocumentVersion,
) (bool, error) {
	content, err := s.collaboration.MaterializedContent(ctx, scope, tx, document.ID, document.Content)
	if err != nil {
		return false, err
	}

	changed := content != published.Content ||
		document.Title != published.Title ||
		document.Classification != published.Classification ||
		document.DocumentType != published.DocumentType ||
		document.Orientation != published.Orientation ||
		!equalTimePtr(document.EffectiveDate, published.EffectiveDate)

	return changed, nil
}

func equalTimePtr(a, b *time.Time) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}

	return a.Equal(*b)
}

func (s *Service) InsertSnapshot(
	ctx context.Context,
	scope coredata.Scoper,
	tx pg.Tx,
	document *coredata.Document,
	minor bool,
	status coredata.DocumentVersionStatus,
	changelog *string,
) (*coredata.DocumentVersion, error) {
	heads, err := s.collaboration.EncodedHeads(ctx, scope, tx, document.ID)
	if err != nil {
		return nil, fmt.Errorf("cannot read live document heads: %w", err)
	}

	// A document created before the collaboration record existed has none
	// yet. Its stored content is the state it was last saved at, so the record
	// is seeded from it here; the version is then tied to the history like any
	// other.
	if len(heads) == 0 {
		if err := s.collaboration.PutContent(ctx, tx, scope, document.ID, document.Content); err != nil {
			return nil, fmt.Errorf("cannot seed collaboration record for document %s: %w", document.ID, err)
		}

		heads, err = s.collaboration.EncodedHeads(ctx, scope, tx, document.ID)
		if err != nil {
			return nil, fmt.Errorf("cannot read live document heads: %w", err)
		}
	}

	// A version without heads cannot be tied to the history, so it is never
	// stored.
	if len(heads) == 0 {
		return nil, fmt.Errorf("cannot snapshot document %s: no collaboration heads", document.ID)
	}

	content, err := s.collaboration.MaterializedContent(ctx, scope, tx, document.ID, document.Content)
	if err != nil {
		return nil, fmt.Errorf("cannot read live document content: %w", err)
	}

	major, minorNumber, err := s.snapshotNumber(ctx, scope, tx, document, minor)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	version := &coredata.DocumentVersion{
		ID:             gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType),
		OrganizationID: document.OrganizationID,
		DocumentID:     document.ID,
		Title:          document.Title,
		Major:          major,
		Minor:          minorNumber,
		Classification: document.Classification,
		DocumentType:   document.DocumentType,
		Content:        content,
		Orientation:    document.Orientation,
		EffectiveDate:  document.EffectiveDate,
		Status:         status,
		CreatedAt:      now,
		UpdatedAt:      now,

		CollaborationHeads: heads,
	}

	if changelog != nil {
		version.Changelog = *changelog
	}

	if status == coredata.DocumentVersionStatusPublished {
		version.PublishedAt = &now
		document.CurrentPublishedMajor = &major
		document.CurrentPublishedMinor = &minorNumber
		document.UpdatedAt = now

		if err := document.Update(ctx, tx, scope); err != nil {
			return nil, fmt.Errorf("cannot advance published version: %w", err)
		}

		if err := coredata.UpsertSearchResource(
			ctx,
			tx,
			document.ID,
			document.OrganizationID,
			document.Title,
			document.SearchText(),
		); err != nil {
			return nil, fmt.Errorf("cannot sync search: %w", err)
		}
	}

	if err := version.Insert(ctx, tx, scope); err != nil {
		return nil, fmt.Errorf("cannot insert document snapshot: %w", err)
	}

	return version, nil
}

func (s *Service) finalizePublish(
	ctx context.Context, scope coredata.Scoper,
	tx pg.Tx,
	document *coredata.Document,
	documentVersion *coredata.DocumentVersion,
	changelog *string,
) error {
	now := time.Now()

	if changelog != nil {
		documentVersion.Changelog = *changelog
	}

	document.UpdatedAt = now
	documentVersion.Status = coredata.DocumentVersionStatusPublished
	documentVersion.PublishedAt = &now
	documentVersion.UpdatedAt = now

	if err := document.Update(ctx, tx, scope); err != nil {
		return fmt.Errorf("cannot update document: %w", err)
	}

	if err := coredata.UpsertSearchResource(
		ctx,
		tx,
		document.ID,
		document.OrganizationID,
		document.Title,
		document.SearchText(),
	); err != nil {
		return fmt.Errorf("cannot sync search: %w", err)
	}

	if err := documentVersion.Update(ctx, tx, scope); err != nil {
		return fmt.Errorf("cannot update document version: %w", err)
	}

	return nil
}

// publishMajor publishes the document's draft as a new major version
// (currentMajor+1.0) and emits the version-published webhook. ignoreExisting is
// set by bulk publish to treat an already-published version as an idempotent
// no-op.
func (s *Service) publishMajor(
	ctx context.Context,
	scope coredata.Scoper,
	tx pg.Tx,
	documentID gid.GID,
	changelog *string,
	ignoreExisting bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	document := &coredata.Document{}
	if err := document.LoadByID(ctx, tx, scope, documentID); err != nil {
		return nil, nil, fmt.Errorf("cannot load document %q: %w", documentID, err)
	}

	if document.ArchivedAt != nil {
		return nil, nil, &collaboration.ErrDocumentArchived{}
	}

	if err := s.EnsureNoPendingApproval(ctx, scope, tx, documentID); err != nil {
		return nil, nil, err
	}

	if ignoreExisting {
		published := &coredata.DocumentVersion{}

		err := published.LoadLatestPublishedVersion(ctx, tx, scope, documentID)
		if err == nil {
			changed, err := s.liveDocumentChanged(ctx, scope, tx, document, published)
			if err != nil {
				return nil, nil, err
			}

			if !changed {
				return document, published, nil
			}
		} else if !errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, nil, fmt.Errorf("cannot load published version: %w", err)
		}
	}

	version, err := s.InsertSnapshot(
		ctx,
		scope,
		tx,
		document,
		false,
		coredata.DocumentVersionStatusPublished,
		changelog,
	)
	if err != nil {
		return nil, nil, err
	}

	if err := s.CancelPreviousMajorSignatureRequestsInTx(ctx, scope, tx, documentID, version.Major); err != nil {
		return nil, nil, err
	}

	if err := s.EmitDocumentEvent(
		ctx,
		scope,
		tx,
		version.DocumentID,
		coredata.WebhookEventTypeDocumentVersionPublished,
		version,
		nil,
		nil,
		nil,
	); err != nil {
		return nil, nil, fmt.Errorf("cannot emit document version published webhook: %w", err)
	}

	return document, version, nil
}

func (s *Service) cancelRequestedSignaturesForDocumentInTx(
	ctx context.Context, scope coredata.Scoper,
	tx pg.Tx,
	documentID gid.GID,
) error {
	signatures := &coredata.DocumentVersionSignatures{}
	if err := signatures.LoadRequestedByDocumentID(ctx, tx, scope, documentID); err != nil {
		return fmt.Errorf("cannot load requested document version signatures: %w", err)
	}

	if len(*signatures) == 0 {
		return nil
	}

	versionIDs := make([]gid.GID, len(*signatures))
	for i, signature := range *signatures {
		versionIDs[i] = signature.DocumentVersionID
	}

	versions := &coredata.DocumentVersions{}
	if err := versions.LoadByIDs(ctx, tx, scope, versionIDs); err != nil {
		return fmt.Errorf("cannot load document versions: %w", err)
	}

	versionsByID := make(map[gid.GID]*coredata.DocumentVersion, len(*versions))
	for _, version := range *versions {
		versionsByID[version.ID] = version
	}

	for _, signature := range *signatures {
		version, ok := versionsByID[signature.DocumentVersionID]
		if !ok {
			return fmt.Errorf("cannot load document version %q: %w", signature.DocumentVersionID, coredata.ErrResourceNotFound)
		}

		if err := signature.Delete(ctx, tx, scope, signature.ID); err != nil {
			return fmt.Errorf("cannot delete document version signature: %w", err)
		}

		if err := s.EmitDocumentEvent(
			ctx,
			scope,
			tx,
			documentID,
			coredata.WebhookEventTypeDocumentVersionSignatureCancelled,
			version,
			signature,
			nil,
			nil,
		); err != nil {
			return fmt.Errorf("cannot emit document version signature cancelled webhook: %w", err)
		}
	}

	seen := make(map[gid.GID]struct{}, len(*signatures))
	for _, signature := range *signatures {
		if _, ok := seen[signature.SignedBy]; ok {
			continue
		}

		seen[signature.SignedBy] = struct{}{}
		if err := notification.Resolve(
			ctx,
			tx,
			scope,
			signature.OrganizationID,
			signature.SignedBy,
			coredata.NotificationTypeDocumentSignatureRequested,
			documentID,
		); err != nil {
			return fmt.Errorf("cannot resolve signature notification: %w", err)
		}
	}

	return nil
}

func (s *Service) CancelPreviousMajorSignatureRequestsInTx(
	ctx context.Context, scope coredata.Scoper,
	tx pg.Tx,
	documentID gid.GID,
	major int,
) error {
	signatures := &coredata.DocumentVersionSignatures{}

	deleted, err := signatures.DeleteRequestedByDocumentIDBelowMajor(ctx, tx, scope, documentID, major)
	if err != nil {
		return fmt.Errorf("cannot cancel signature requests from previous major versions: %w", err)
	}

	// The inbox row is per document. A removed request stops reminders
	// unless this recipient still has another open request.
	seen := make(map[gid.GID]struct{}, len(deleted))
	for _, signature := range deleted {
		if _, ok := seen[signature.SignedBy]; ok {
			continue
		}

		seen[signature.SignedBy] = struct{}{}
		if err := notification.Resolve(
			ctx,
			tx,
			scope,
			signature.OrganizationID,
			signature.SignedBy,
			coredata.NotificationTypeDocumentSignatureRequested,
			documentID,
		); err != nil {
			return fmt.Errorf("cannot resolve signature notification: %w", err)
		}
	}

	return nil
}

// publishMinor publishes the document's draft as a minor version and emits the
// version-published webhook. ignoreExisting is set by bulk publish to treat an
// already-published version as an idempotent no-op.
func (s *Service) publishMinor(
	ctx context.Context,
	scope coredata.Scoper,
	tx pg.Tx,
	documentID gid.GID,
	changelog *string,
	ignoreExisting bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	document := &coredata.Document{}
	if err := document.LoadByID(ctx, tx, scope, documentID); err != nil {
		return nil, nil, fmt.Errorf("cannot load document %q: %w", documentID, err)
	}

	if document.ArchivedAt != nil {
		return nil, nil, &collaboration.ErrDocumentArchived{}
	}

	if err := s.EnsureNoPendingApproval(ctx, scope, tx, documentID); err != nil {
		return nil, nil, err
	}

	if ignoreExisting {
		published := &coredata.DocumentVersion{}

		err := published.LoadLatestPublishedVersion(ctx, tx, scope, documentID)
		if err == nil {
			changed, err := s.liveDocumentChanged(ctx, scope, tx, document, published)
			if err != nil {
				return nil, nil, err
			}

			if !changed {
				return document, published, nil
			}
		} else if !errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, nil, fmt.Errorf("cannot load published version: %w", err)
		}
	}

	version, err := s.InsertSnapshot(
		ctx,
		scope,
		tx,
		document,
		true,
		coredata.DocumentVersionStatusPublished,
		changelog,
	)
	if err != nil {
		return nil, nil, err
	}

	if err := s.moveRequestedSignaturesToVersionInTx(ctx, scope, tx, version.ID); err != nil {
		return nil, nil, err
	}

	if err := s.EmitDocumentEvent(
		ctx,
		scope,
		tx,
		version.DocumentID,
		coredata.WebhookEventTypeDocumentVersionPublished,
		version,
		nil,
		nil,
		nil,
	); err != nil {
		return nil, nil, fmt.Errorf("cannot emit document version published webhook: %w", err)
	}

	return document, version, nil
}

func (s *Service) moveRequestedSignaturesToVersionInTx(
	ctx context.Context, scope coredata.Scoper,
	tx pg.Tx,
	documentVersionID gid.GID,
) error {
	signatures := &coredata.DocumentVersionSignatures{}
	if err := signatures.MoveRequestedToVersionWithinMajor(ctx, tx, scope, documentVersionID); err != nil {
		return fmt.Errorf("cannot move signature requests to the newly published minor version: %w", err)
	}

	return nil
}

func fireDocumentReacceptanceRequired(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	version *coredata.DocumentVersion,
) error {
	var configs coredata.Agreements
	if err := configs.LoadByDocumentID(ctx, tx, scope, version.DocumentID); err != nil {
		return fmt.Errorf("cannot load agreements for reacceptance: %w", err)
	}

	for _, cfg := range configs {
		if cfg.State != coredata.AgreementStateActive {
			continue
		}

		switch cfg.ReacceptancePolicy {
		case coredata.AgreementReacceptancePolicyNever:
			continue
		case coredata.AgreementReacceptancePolicyOnMajor:
			if version.Minor != 0 {
				continue
			}
		}

		if err := webhook.InsertData(
			ctx,
			tx,
			scope,
			cfg.OrganizationID,
			coredata.WebhookEventTypeAgreementReacceptanceRequired,
			map[string]any{
				"agreement_id":        cfg.ID.String(),
				"document_id":         cfg.DocumentID.String(),
				"new_version_id":      version.ID.String(),
				"new_version_major":   version.Major,
				"new_version_minor":   version.Minor,
				"reacceptance_policy": cfg.ReacceptancePolicy.String(),
			},
		); err != nil {
			return fmt.Errorf("cannot fire reacceptance webhook: %w", err)
		}
	}

	return nil
}

func (s *Service) generateAndUploadPublicationPDF(
	ctx context.Context, scope coredata.Scoper,
	documentVersion *coredata.DocumentVersion,
) error {
	var prepared *PreparedExport

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var err error

			prepared, err = prepareDocumentExport(ctx, conn, scope, documentVersion.ID, ExportPDFOptions{}, s.logger)

			return err
		},
	)
	if err != nil {
		return fmt.Errorf("cannot generate publication PDF: %w", err)
	}

	pdfData, err := renderPreparedDocumentExport(ctx, s, s.html2pdfConverter, prepared)
	if err != nil {
		return fmt.Errorf("cannot generate publication PDF: %w", err)
	}

	now := time.Now()

	fileRecord := &coredata.File{
		ID:             gid.New(scope.GetTenantID(), coredata.FileEntityType),
		OrganizationID: documentVersion.OrganizationID,
		BucketName:     s.bucket,
		MimeType:       "application/pdf",
		FileName:       fmt.Sprintf("%s v%d.%d.pdf", documentVersion.Title, documentVersion.Major, documentVersion.Minor),
		FileKey:        uuid.MustNewV4().String(),
		Visibility:     coredata.FileVisibilityPrivate,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	fileSize, err := s.fileManager.PutFile(
		ctx,
		fileRecord,
		bytes.NewReader(pdfData),
		map[string]string{
			"type":                "document-version-pdf",
			"document-version-id": documentVersion.ID.String(),
			"organization-id":     documentVersion.OrganizationID.String(),
		},
	)
	if err != nil {
		return fmt.Errorf("cannot upload publication PDF: %w", err)
	}

	fileRecord.FileSize = fileSize

	err = s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := fileRecord.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert file record: %w", err)
			}

			documentVersion.FileID = &fileRecord.ID
			contentHash := hash.SHA256Hex(pdfData)
			documentVersion.ContentSha256 = &contentHash
			documentVersion.PresentableAt = &now

			documentVersion.UpdatedAt = now
			if err := documentVersion.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot update document version with file ID: %w", err)
			}

			if err := fireDocumentReacceptanceRequired(ctx, tx, scope, documentVersion); err != nil {
				return err
			}

			return nil
		},
	)
	if err != nil {
		return fmt.Errorf("cannot save publication PDF file record: %w", err)
	}

	return nil
}

func (s *Service) CollaborationHeads(
	ctx context.Context,
	scope coredata.Scoper,
	documentID gid.GID,
) ([]automerge.Hash, error) {
	return s.collaboration.Heads(ctx, scope, documentID)
}

func (s *Service) LoadDocument(
	ctx context.Context,
	scope coredata.Scoper,
	documentID gid.GID,
) (*coredata.Document, error) {
	document := &coredata.Document{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return document.LoadByID(ctx, conn, scope, documentID)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load document: %w", err)
	}

	return document, nil
}
