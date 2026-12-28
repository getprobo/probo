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

//go:generate go run go.probo.inc/mcpgen generate

package mcp_v1

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"net/http"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/accessreview"
	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/certmanager"
	cloudaws "go.probo.inc/probo/pkg/cloud/aws"
	cloudazure "go.probo.inc/probo/pkg/cloud/azure"
	cloudgcp "go.probo.inc/probo/pkg/cloud/gcp"
	"go.probo.inc/probo/pkg/collaboration"
	"go.probo.inc/probo/pkg/complianceportal/management"
	"go.probo.inc/probo/pkg/cookiebanner"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/document"
	employeeportalmgmt "go.probo.inc/probo/pkg/employeeportal/management"
	"go.probo.inc/probo/pkg/filemanager"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/identityfederation"
	"go.probo.inc/probo/pkg/itam"
	"go.probo.inc/probo/pkg/mailman"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/probot"
	slackchannel "go.probo.inc/probo/pkg/probot/channel/slack"
	"go.probo.inc/probo/pkg/resourcealias"
	"go.probo.inc/probo/pkg/richtext"
	"go.probo.inc/probo/pkg/riskmanagement"
	"go.probo.inc/probo/pkg/server/api/authn"
	"go.probo.inc/probo/pkg/server/api/authz"
	"go.probo.inc/probo/pkg/server/api/mcp/v1/types"
	"go.probo.inc/probo/pkg/server/gqlx"
	"go.probo.inc/probo/pkg/tag"
	"go.probo.inc/probo/pkg/task"
	"go.probo.inc/probo/pkg/thirdparty"
)

// maxDeviceListSize caps the listDevices page size: with include_postures the
// resolver runs one posture query per returned device.
const maxDeviceListSize = 100

// SlackDestinations reads the Slack channel bound to a delivery target.
type SlackDestinations interface {
	GetDestination(
		ctx context.Context,
		scope coredata.Scoper,
		organizationID gid.GID,
		target probot.DeliveryTarget,
	) (*coredata.BotDeliveryDestination, error)
}

type Resolver struct {
	proboSvc              *probo.Service
	management            *management.Service
	certManager           *certmanager.Service
	resourceAlias         *resourcealias.Service
	tag                   *tag.Service
	thirdPartySvc         *thirdparty.Service
	iamSvc                *iam.Service
	accessReview          *accessreview.Service
	cookieBanner          *cookiebanner.Service
	employeePortal        *employeeportalmgmt.Service
	riskManagement        *riskmanagement.Service
	itamSvc               *itam.Service
	task                  *task.Service
	document              *document.Service
	mailman               *mailman.Service
	logger                *log.Logger
	fileManager           *filemanager.Service
	baseURL               *baseurl.BaseURL
	calendarFeedSecret    string
	identityFederation    *identityfederation.Issuer
	awsConnectorInstall   cloudaws.ConnectorInstallConfig
	gcpConnectorInstall   cloudgcp.ConnectorInstallConfig
	azureConnectorInstall cloudazure.ConnectorInstallConfig
	customDomainCname     string
	slackbotInstallations *slackchannel.InstallationService
	slackDestinations     SlackDestinations
	feedback              FeedbackConfig
	feedbackClient        *http.Client
}

func markdownToProseMirrorJSON(markdown string) (string, error) {
	node, err := richtext.ParseMarkdown(markdown)
	if err != nil {
		return "", fmt.Errorf("cannot parse markdown: %w", err)
	}

	out, err := json.Marshal(node)
	if err != nil {
		return "", fmt.Errorf("cannot marshal prosemirror node: %w", err)
	}

	return string(out), nil
}

func optionalMarkdownToProseMirrorJSON(markdown *string) (*string, error) {
	if markdown == nil || strings.TrimSpace(*markdown) == "" {
		return nil, nil
	}

	converted, err := markdownToProseMirrorJSON(*markdown)
	if err != nil {
		return nil, err
	}

	return &converted, nil
}

func omittableMarkdownToProseMirrorJSON(field **string) (**string, error) {
	if field == nil || *field == nil {
		return field, nil
	}

	if strings.TrimSpace(**field) == "" {
		cleared := (*string)(nil)

		return &cleared, nil
	}

	converted, err := markdownToProseMirrorJSON(**field)
	if err != nil {
		return nil, err
	}

	return optionalPtr(&converted), nil
}

func (r *Resolver) Authorize(ctx context.Context, entityID gid.GID, action iam.Action, opts ...authz.AuthorizeFuncOption) (*coredata.Scope, error) {
	identity := authn.IdentityFromContext(ctx)

	params := iam.AuthorizeParams{
		Principal:          identity.ID,
		Resource:           entityID,
		Action:             action,
		ResourceAttributes: make(map[string]string),
		Request:            authz.RequestMetadataFromHTTP(gqlx.HTTPRequestFromContext(ctx)),
	}

	for _, opt := range opts {
		opt(&params)
	}

	scope, err := r.iamSvc.Authorizer.Authorize(ctx, params)
	if err == nil {
		return scope, nil
	}

	if _, ok := errors.AsType[*iam.ErrInsufficientPermissions](err); ok {
		return nil, fmt.Errorf("permission denied")
	}

	if _, ok := errors.AsType[*iam.ErrInsufficientOAuth2Scope](err); ok {
		return nil, fmt.Errorf("insufficient scope")
	}

	if _, ok := errors.AsType[*iam.ErrAssumptionRequired](err); ok {
		return nil, fmt.Errorf("assumption required")
	}

	if errors.Is(err, coredata.ErrResourceNotFound) {
		return nil, fmt.Errorf("resource not found")
	}

	r.logger.ErrorCtx(ctx, "cannot authorize MCP request", log.Error(err))

	return nil, fmt.Errorf("internal server error")
}

func (r *Resolver) AuthorizeBatch(ctx context.Context, entityIDs []gid.GID, action iam.Action) (*coredata.Scope, error) {
	identity := authn.IdentityFromContext(ctx)

	scope, err := r.iamSvc.Authorizer.AuthorizeBatch(
		ctx,
		iam.AuthorizeBatchParams{
			Principal: identity.ID,
			Resources: entityIDs,
			Action:    action,
			Request:   authz.RequestMetadataFromHTTP(gqlx.HTTPRequestFromContext(ctx)),
		},
	)
	if err == nil {
		return scope, nil
	}

	if _, ok := errors.AsType[*iam.ErrInsufficientPermissions](err); ok {
		return nil, fmt.Errorf("permission denied")
	}

	if _, ok := errors.AsType[*iam.ErrInsufficientOAuth2Scope](err); ok {
		return nil, fmt.Errorf("insufficient scope")
	}

	if _, ok := errors.AsType[*iam.ErrAssumptionRequired](err); ok {
		return nil, fmt.Errorf("assumption required")
	}

	if _, ok := errors.AsType[*iam.ErrMixedOrganizationBatch](err); ok {
		return nil, fmt.Errorf("mixed-organization batch")
	}

	if _, ok := errors.AsType[*iam.ErrEmptyResourceBatch](err); ok {
		return nil, fmt.Errorf("empty resource batch")
	}

	if _, ok := errors.AsType[*iam.ErrBatchAuthorizationUnsupportedResourceType](err); ok {
		return nil, fmt.Errorf("batch authorization unsupported for resource type")
	}

	if errors.Is(err, coredata.ErrResourceNotFound) {
		return nil, fmt.Errorf("resource not found")
	}

	r.logger.ErrorCtx(ctx, "cannot batch authorize MCP request", log.Error(err))

	return nil, fmt.Errorf("internal server error")
}

func authorizationDenied(err error) bool {
	if err == nil {
		return false
	}

	switch err.Error() {
	case "permission denied", "insufficient scope", "assumption required":
		return true
	default:
		return false
	}
}

func (r *Resolver) compliancePortalAccessWithIdentity(
	ctx context.Context,
	access *coredata.CompliancePortalAccess,
) (*types.CompliancePortalAccess, error) {
	identity, err := r.iamSvc.AccountService.GetIdentity(ctx, access.IdentityID)
	if err != nil {
		return nil, fmt.Errorf("cannot load identity: %w", err)
	}

	return types.NewCompliancePortalAccess(access, identity), nil
}

func (r *Resolver) fillSourceConnectorIDs(
	ctx context.Context,
	scope coredata.Scoper,
	rows []*coredata.AccessReviewSource,
	mapped []*types.AccessReviewSource,
) error {
	accountIDs := make([]gid.GID, 0, len(rows))
	for _, row := range rows {
		if row.ConnectorAccountID != nil {
			accountIDs = append(accountIDs, *row.ConnectorAccountID)
		}
	}

	if len(accountIDs) == 0 {
		return nil
	}

	connectorIDs, err := r.accessReview.ConnectorIDsByAccountIDs(ctx, scope, accountIDs)
	if err != nil {
		return err
	}

	types.ApplySourceConnectorIDs(mapped, rows, connectorIDs)

	return nil
}

func (r *Resolver) fillSourceLatestSyncRuns(
	ctx context.Context,
	scope coredata.Scoper,
	rows []*coredata.AccessReviewSource,
	mapped []*types.AccessReviewSource,
) error {
	if len(rows) == 0 {
		return nil
	}

	sourceIDs := make([]gid.GID, len(rows))
	for i, row := range rows {
		sourceIDs[i] = row.ID
	}

	bySourceID, err := r.accessReview.GetLatestAccessSourceSyncRunsBySourceIDs(ctx, scope, sourceIDs)
	if err != nil {
		return err
	}

	for i, row := range rows {
		run, ok := bySourceID[row.ID]
		if !ok {
			continue
		}

		mapped[i].LatestSyncRun = types.NewAccessSourceSyncRun(run)
	}

	return nil
}

func validateMCPDocumentContent(content string) error {
	if err := richtext.DocumentSchema.ValidateJSON(content); err != nil {
		return fmt.Errorf("invalid document content: %w", err)
	}

	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("invalid document content: empty")
	}

	return nil
}

func (r *Resolver) documentWithHeads(
	ctx context.Context,
	scope *coredata.Scope,
	document *coredata.Document,
) (*types.Document, error) {
	heads, err := r.document.CollaborationHeads(ctx, scope, document.ID)
	if err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) ||
			errors.Is(err, collaboration.ErrDocumentCollaborationNotFound) {
			return types.NewDocument(document), nil
		}

		return nil, fmt.Errorf("cannot load document collaboration heads: %w", err)
	}

	return types.NewDocumentWithHeads(
		document,
		collaboration.EncodeAutomergeHashes(heads),
	), nil
}

func (r *Resolver) listableSearchEntityTypes(ctx context.Context, organizationID gid.GID) ([]uint16, error) {
	identity := authn.IdentityFromContext(ctx)
	session := authn.SessionFromContext(ctx)

	var sessionID *gid.GID
	if session != nil {
		sessionID = &session.ID
	}

	entityTypes, err := tag.ListableEntityTypes(ctx, r.iamSvc.Authorizer, identity.ID, sessionID, organizationID)
	if err != nil {
		if _, ok := errors.AsType[*iam.ErrAssumptionRequired](err); ok {
			return nil, fmt.Errorf("assumption required")
		}

		r.logger.ErrorCtx(ctx, "cannot list searchable entity types", log.Error(err))

		return nil, fmt.Errorf("internal server error")
	}

	return entityTypes, nil
}
