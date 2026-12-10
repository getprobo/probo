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

//go:generate go tool github.com/99designs/gqlgen generate

package console_v1

import (
	"context"
	"errors"

	"github.com/go-chi/chi/v5"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/accessreview"
	"go.probo.inc/probo/pkg/agentexecution"
	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/certmanager"
	cloudaws "go.probo.inc/probo/pkg/cloud/aws"
	cloudazure "go.probo.inc/probo/pkg/cloud/azure"
	cloudgcp "go.probo.inc/probo/pkg/cloud/gcp"
	"go.probo.inc/probo/pkg/complianceportal/management"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/cookiebanner"
	"go.probo.inc/probo/pkg/coredata"
	employeeportalmgmt "go.probo.inc/probo/pkg/employeeportal/management"
	"go.probo.inc/probo/pkg/esign"
	"go.probo.inc/probo/pkg/filemanager"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/identityfederation"
	"go.probo.inc/probo/pkg/itam"
	"go.probo.inc/probo/pkg/mailman"
	"go.probo.inc/probo/pkg/notification"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/probot"
	slackchannel "go.probo.inc/probo/pkg/probot/channel/slack"
	"go.probo.inc/probo/pkg/probot/identitybinding"
	"go.probo.inc/probo/pkg/resourcealias"
	"go.probo.inc/probo/pkg/riskmanagement"
	"go.probo.inc/probo/pkg/saferedirect"
	"go.probo.inc/probo/pkg/securecookie"
	"go.probo.inc/probo/pkg/server/api/authn"
	"go.probo.inc/probo/pkg/server/api/authz"
	collaboration_v1 "go.probo.inc/probo/pkg/server/api/collaboration/v1"
	"go.probo.inc/probo/pkg/server/api/console/v1/dataloader"
	"go.probo.inc/probo/pkg/server/api/console/v1/types"
	"go.probo.inc/probo/pkg/server/gqlx"
	"go.probo.inc/probo/pkg/sign"
	"go.probo.inc/probo/pkg/tag"
	"go.probo.inc/probo/pkg/task"
	"go.probo.inc/probo/pkg/thirdparty"
)

type (
	BotDeliveryDestinations interface {
		GetDestination(ctx context.Context, scope coredata.Scoper, organizationID gid.GID, target probot.DeliveryTarget) (*coredata.BotDeliveryDestination, error)
		SetDestination(ctx context.Context, scope coredata.Scoper, organizationID gid.GID, target probot.DeliveryTarget, externalDestinationID string) (*coredata.BotDeliveryDestination, error)
		RestoreDestination(ctx context.Context, scope coredata.Scoper, organizationID gid.GID, target probot.DeliveryTarget, previous *coredata.BotDeliveryDestination, expectedExternalDestinationID string) (*coredata.BotDeliveryDestination, error)
		ClearDestination(ctx context.Context, scope coredata.Scoper, organizationID gid.GID, target probot.DeliveryTarget) error
	}

	ComplianceMessages interface {
		QueueWelcome(ctx context.Context, organizationID, compliancePortalID gid.GID) error
	}

	Resolver struct {
		authorize               authz.AuthorizeFunc
		batchAuthorize          authz.BatchAuthorizeFunc
		probo                   *probo.Service
		resourceAlias           *resourcealias.Service
		tag                     *tag.Service
		iam                     *iam.Service
		esign                   *esign.Service
		sign                    *sign.Service
		management              *management.Service
		certManager             *certmanager.Service
		accessReview            *accessreview.Service
		agentExecution          *agentexecution.Service
		mailman                 *mailman.Service
		cookieBanner            *cookiebanner.Service
		employeePortal          *employeeportalmgmt.Service
		connectorRegistry       *connectorprotocol.Registry
		providerRegistry        *provider.Registry
		riskManagement          *riskmanagement.Service
		thirdParty              *thirdparty.Service
		itam                    *itam.Service
		task                    *task.Service
		notification            *notification.Service
		logger                  *log.Logger
		fileManager             *filemanager.Service
		baseURL                 *baseurl.BaseURL
		customDomainCname       string
		identityFederation      *identityfederation.Issuer
		awsConnectorInstall     cloudaws.ConnectorInstallConfig
		gcpConnectorInstall     cloudgcp.ConnectorInstallConfig
		azureConnectorInstall   cloudazure.ConnectorInstallConfig
		probotIdentityBindings  *identitybinding.Service
		slackbotInstallations   *slackchannel.InstallationService
		botDeliveryDestinations BotDeliveryDestinations
		complianceMessages      ComplianceMessages
	}
)

func NewMux(
	logger *log.Logger,
	proboSvc *probo.Service,
	collaborationHandler *collaboration_v1.Handler,
	resourceAliasSvc *resourcealias.Service,
	tagSvc *tag.Service,
	iamSvc *iam.Service,
	esignSvc *esign.Service,
	signSvc *sign.Service,
	managementSvc *management.Service,
	certManagerSvc *certmanager.Service,
	accessReviewSvc *accessreview.Service,
	agentExecutionSvc *agentexecution.Service,
	mailmanSvc *mailman.Service,
	cookieBannerSvc *cookiebanner.Service,
	employeePortalSvc *employeeportalmgmt.Service,
	cookieConfig securecookie.Config,
	installStateKey string,
	connectorRegistry *connectorprotocol.Registry,
	providerRegistry *provider.Registry,
	fileManagerSvc *filemanager.Service,
	baseURL *baseurl.BaseURL,
	allowedOrigins []string,
	customDomainCname string,
	thirdPartySvc *thirdparty.Service,
	riskManagementSvc *riskmanagement.Service,
	probotIdentityBindings *identitybinding.Service,
	slackbotInstallations *slackchannel.InstallationService,
	botDeliveryDestinations BotDeliveryDestinations,
	complianceMessages ComplianceMessages,
	graphqlLimits gqlx.Limits,
	itamSvc *itam.Service,
	taskSvc *task.Service,
	notificationSvc *notification.Service,
	identityFederation *identityfederation.Issuer,
	awsConnectorInstall cloudaws.ConnectorInstallConfig,
	gcpConnectorInstall cloudgcp.ConnectorInstallConfig,
	azureConnectorInstall cloudazure.ConnectorInstallConfig,
) *chi.Mux {
	r := chi.NewMux()

	safeRedirect := saferedirect.New(saferedirect.StaticHosts(baseURL.Host()))

	graphqlHandler := NewGraphQLHandler(
		iamSvc,
		proboSvc,
		resourceAliasSvc,
		tagSvc,
		esignSvc,
		signSvc,
		managementSvc,
		certManagerSvc,
		accessReviewSvc,
		agentExecutionSvc,
		mailmanSvc,
		cookieBannerSvc,
		employeePortalSvc,
		connectorRegistry,
		providerRegistry,
		customDomainCname,
		logger,
		thirdPartySvc,
		riskManagementSvc,
		fileManagerSvc,
		baseURL,
		graphqlLimits,
		itamSvc,
		taskSvc,
		notificationSvc,
		probotIdentityBindings,
		slackbotInstallations,
		botDeliveryDestinations,
		complianceMessages,
		identityFederation,
		awsConnectorInstall,
		gcpConnectorInstall,
		azureConnectorInstall,
	)

	r.Group(func(r chi.Router) {
		r.Use(authn.NewSessionMiddleware(iamSvc, cookieConfig))
		r.Use(authn.NewOAuth2AccessTokenMiddleware(iamSvc))
		r.Use(authn.NewIdentityPresenceMiddleware(baseURL))
		r.Use(newMembershipAccessMiddleware(iamSvc, logger))
		r.Use(dataloader.NewMiddleware(
			proboSvc,
			iamSvc,
			cookieBannerSvc,
			thirdPartySvc,
			managementSvc,
			riskManagementSvc,
			taskSvc,
			employeePortalSvc,
		))

		r.Handle("/graphql", graphqlHandler)
		r.Get(
			"/documents/{documentID}/collaboration",
			collaborationHandler.HandleRepo,
		)

		r.Get(
			"/connectors/initiate",
			handleConnectorInitiate(logger, proboSvc, iamSvc, connectorRegistry),
		)

		r.Get(
			"/connectors/github-app/initiate",
			handleConnectorGitHubAppInitiate(logger, proboSvc, iamSvc, connectorRegistry),
		)

		r.Get(
			"/connectors/install/initiate",
			handleConnectorInstallInitiate(logger, iamSvc, providerRegistry, installStateKey),
		)

		r.Get(
			"/connectors/complete",
			handleConnectorComplete(
				logger,
				baseURL,
				proboSvc,
				accessReviewSvc,
				connectorRegistry,
				safeRedirect,
			),
		)

		r.Get(
			"/connectors/github-app/complete",
			handleConnectorGitHubAppComplete(
				logger,
				baseURL,
				proboSvc,
				accessReviewSvc,
				connectorRegistry,
				safeRedirect,
			),
		)

		r.Get(
			"/slackbot/install/initiate",
			handleSlackbotInstallInitiate(
				logger,
				iamSvc,
				slackbotInstallations,
			),
		)
	})

	// Public in the sense that the vendor top-level-redirects the customer's
	// browser here carrying no Probo credentials of its own, so the full auth
	// group above -- session, OAuth2 access token, identity presence,
	// and membership -- cannot gate it. NewSessionMiddleware is mounted alone
	// because it is the one middleware that is non-blocking when no cookie is
	// present: it hands the request straight to the next handler, attaching an
	// identity only when a valid session cookie rides along.
	//
	// It must NEVER be paired with NewIdentityPresenceMiddleware here: that one
	// redirects or rejects an anonymous request, which would turn a legitimate
	// SameSite-blocked callback into a redirect loop instead of the explicit
	// 401 the handler renders.
	//
	// The handler then requires that attached identity to be the SAME identity
	// the state was minted for, and re-authorizes it against the organization:
	// a valid session is neither a live permission nor, on its own, a right to
	// bind a vendor tenant to any organization.
	r.Group(func(r chi.Router) {
		r.Use(authn.NewSessionMiddleware(iamSvc, cookieConfig))

		r.Get(
			"/connectors/install/{provider}/complete",
			handleConnectorInstallComplete(
				logger,
				iamSvc,
				baseURL,
				proboSvc,
				providerRegistry,
				installStateKey,
				safeRedirect,
			),
		)
	})

	r.Get(
		"/slackbot/install/complete",
		handleSlackbotInstallComplete(
			logger,
			baseURL,
			slackbotInstallations,
			safeRedirect,
		),
	)

	// Public, unauthenticated: the OAuth Client ID Metadata Document (CIMD)
	// is fetched server-to-server by public-client providers (PostHog)
	// during authorization, with no Probo credentials. Mounted outside the
	// auth group above.
	r.Get("/connectors/oauth-client-metadata", handleConnectorOAuth2ClientMetadata(baseURL))

	return r
}

func (r *Resolver) Permission(ctx context.Context, obj types.Node, action string) (bool, error) {
	_, err := r.authorize(ctx, obj.GetID(), action, authz.WithDryRun())

	return err == nil, nil
}

func (r *Resolver) listableSearchEntityTypes(ctx context.Context, organizationID gid.GID) ([]uint16, error) {
	identity := authn.IdentityFromContext(ctx)
	session := authn.SessionFromContext(ctx)

	var sessionID *gid.GID
	if session != nil {
		sessionID = &session.ID
	}

	entityTypes, err := tag.ListableEntityTypes(ctx, r.iam.Authorizer, identity.ID, sessionID, organizationID)
	if err != nil {
		if _, ok := errors.AsType[*iam.ErrAssumptionRequired](err); ok {
			return nil, gqlx.AssumptionRequired(ctx, err)
		}

		r.logger.ErrorCtx(ctx, "cannot list searchable entity types", log.Error(err))

		return nil, gqlx.Internal(ctx)
	}

	return entityTypes, nil
}

func (r *Resolver) mitigationNetScores(
	ctx context.Context,
	obj *types.Mitigation,
) (*int, *int, *int, error) {
	if obj.AsOf != nil {
		if _, err := r.authorize(ctx, obj.RiskAnalysis.ID, riskmanagement.ActionMitigationList); err != nil {
			return nil, nil, nil, err
		}

		return obj.NetLikelihood, obj.NetImpact, obj.NetRiskScore, nil
	}

	if _, err := r.authorize(ctx, obj.ID, riskmanagement.ActionMitigationGet); err != nil {
		return nil, nil, nil, err
	}

	loaders := dataloader.FromContext(ctx)

	progress, err := loaders.TreatmentProgress.Load(ctx, obj.ID)
	if err != nil {
		r.logger.ErrorCtx(ctx, "cannot get treatment plan progress", log.Error(err))
		return nil, nil, nil, gqlx.Internal(ctx)
	}

	likelihood, impact, score := riskmanagement.NetScores(
		&coredata.Mitigation{
			InherentLikelihood: obj.InherentLikelihood,
			InherentImpact:     obj.InherentImpact,
			ResidualLikelihood: obj.ResidualLikelihood,
			ResidualImpact:     obj.ResidualImpact,
		},
		progress,
	)

	return &likelihood, &impact, &score, nil
}

// parseStrCursorKey converts an optional string cursor to a *page.CursorKey
// for connections whose GraphQL schema uses String for the after/before
// arguments.
func parseStrCursorKey(s *string) *page.CursorKey {
	if s == nil {
		return nil
	}

	ck, err := page.ParseCursorKey(*s)
	if err != nil {
		return nil
	}

	return &ck
}
