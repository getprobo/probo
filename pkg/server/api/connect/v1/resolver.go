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

//go:generate go run github.com/99designs/gqlgen generate

// Copyright (c) 2025 Probo Inc <hello@probo.com>.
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

package connect_v1

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/complianceportal/visitor"
	employeeportalmgmt "go.probo.inc/probo/pkg/employeeportal/management"
	"go.probo.inc/probo/pkg/filemanager"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/iam/oauth2scope"
	"go.probo.inc/probo/pkg/mail"
	"go.probo.inc/probo/pkg/netx/httpx"
	"go.probo.inc/probo/pkg/notification"
	"go.probo.inc/probo/pkg/ratelimit"
	"go.probo.inc/probo/pkg/saferedirect"
	"go.probo.inc/probo/pkg/securecookie"
	"go.probo.inc/probo/pkg/server/api/authn"
	"go.probo.inc/probo/pkg/server/api/authz"
	"go.probo.inc/probo/pkg/server/api/clientip"
	"go.probo.inc/probo/pkg/server/api/connect/v1/dataloader"
	"go.probo.inc/probo/pkg/server/api/connect/v1/types"
	"go.probo.inc/probo/pkg/server/gqlx"
)

type (
	Resolver struct {
		authorize         authz.AuthorizeFunc
		batchAuthorize    authz.BatchAuthorizeFunc
		logger            *log.Logger
		iam               *iam.Service
		scopeRegistry     *oauth2scope.Registry
		fileManager       *filemanager.Service
		employeePortal    *employeeportalmgmt.Service
		notification      *notification.Service
		baseURL           *baseurl.BaseURL
		sessionCookie     *authn.Cookie
		slackbotAvailable bool
	}
)

// requireMembershipOnPrivateInstance refuses identities without an active
// organization membership when signup is disabled. Magic-link and OIDC
// sign-in still create such identities there, for compliance-portal visitors.
func (r *Resolver) requireMembershipOnPrivateInstance(
	ctx context.Context,
	identityID gid.GID,
	action string,
) error {
	if r.iam.IsSignUpEnabled() {
		return nil
	}

	hasMembership, err := r.iam.IdentityHasMembership(ctx, identityID, nil)
	if err != nil {
		r.logger.ErrorCtx(ctx, "cannot check identity membership", log.Error(err))

		return gqlx.Internal(ctx)
	}

	if !hasMembership {
		return gqlx.MembershipRequiredf(
			ctx,
			"an organization membership is required to %s",
			action,
		)
	}

	return nil
}

func NewMux(
	logger *log.Logger,
	svc *iam.Service,
	visitorSvc *visitor.Service,
	cookieConfig securecookie.Config,
	fileManagerSvc *filemanager.Service,
	employeePortalSvc *employeeportalmgmt.Service,
	notificationSvc *notification.Service,
	baseURL *baseurl.BaseURL,
	allowedRedirectHost saferedirect.AllowedHostFunc,
	graphqlLimits gqlx.Limits,
	rateLimitDefault ratelimit.Budget,
	rateLimits map[string]ratelimit.Budget,
	httpRateLimitDefault ratelimit.Budget,
	httpRateLimits map[string]ratelimit.Budget,
	slackbotAvailable bool,
) *chi.Mux {
	r := chi.NewMux()

	sessionMiddleware := authn.NewSessionMiddleware(svc, cookieConfig)
	oauth2Middleware := authn.NewOAuth2AccessTokenMiddleware(svc)
	identityPresenceMiddleware := authn.NewIdentityPresenceMiddleware(baseURL)
	graphqlHandler := NewGraphQLHandler(
		svc,
		logger,
		fileManagerSvc,
		employeePortalSvc,
		notificationSvc,
		baseURL,
		cookieConfig,
		graphqlLimits,
		rateLimitDefault,
		rateLimits,
		slackbotAvailable,
	)
	samlHandler := NewSAMLHandler(svc, cookieConfig, baseURL, logger)
	scimHandler := NewSCIMHandler(svc, logger.Named("scim"))

	router := r.With(
		sessionMiddleware,
		oauth2Middleware,
	)

	oidcHandler := NewOIDCHandler(svc, cookieConfig, logger, allowedRedirectHost)

	magicLinkHandler := NewMagicLinkHandler(
		svc,
		baseURL,
		cookieConfig,
		logger,
		allowedRedirectHost,
	)

	oauth2Handler := NewOAuth2Handler(
		svc,
		cookieConfig,
		baseURL,
		logger,
	)

	router.With(dataloader.NewMiddleware(svc)).Handle("/graphql", graphqlHandler)
	router.Get("/saml/2.0/metadata", samlHandler.MetadataHandler)
	router.Post("/saml/2.0/consume", samlHandler.ConsumeHandler)
	router.Get("/saml/2.0/{samlConfigID}", samlHandler.LoginHandler)
	router.Get("/oidc/{provider}/login", oidcHandler.LoginHandler)
	router.Get("/oidc/{provider}/callback", oidcHandler.CallbackHandler)

	httpLimiter := httpx.NewLimiter(httpRateLimitDefault, httpRateLimits)

	r.Route("/magic-link", func(r chi.Router) {
		r.Use(httpLimiter.Middleware(
			"magic-link",
			clientip.Extract,
			magicLinkHandler.RateLimitReject,
		))
		r.Post("/send", magicLinkHandler.SendHandler)
		r.Get("/verify", magicLinkHandler.ConfirmRedirectHandler)
		r.Post("/verify", magicLinkHandler.VerifyHandler)
	})

	// SCIM 2.0 endpoints - these use their own bearer token authentication
	scimServer := NewSCIMServer(scimHandler)
	r.Mount(
		"/scim/2.0",
		http.StripPrefix(
			"/scim/2.0",
			scimHandler.BearerTokenMiddleware(
				scimHandler.EventLoggingMiddleware(scimServer),
			),
		),
	)

	// OAuth2 / OpenID Connect server endpoints.

	// Public endpoints (no authentication).
	r.Get(oauth2JWKSPath, oauth2Handler.JWKSHandler)
	r.Post(oauth2TokenPath, oauth2Handler.TokenHandler)
	r.Post(oauth2DeviceAuthorizationPath, oauth2Handler.DeviceAuthHandler)

	// Bearer-token authenticated endpoints.
	bearerAuth := r.With(oauth2Handler.BearerTokenMiddleware)
	bearerAuth.Get(oauth2UserinfoPath, oauth2Handler.UserInfoHandler)

	// Client-authenticated endpoints.
	clientAuth := r.With(oauth2Handler.ClientAuthMiddleware)
	clientAuth.Post(oauth2IntrospectPath, oauth2Handler.IntrospectHandler)
	clientAuth.Post(oauth2RevokePath, oauth2Handler.RevokeHandler)

	// Session-authenticated endpoints.
	router.Get(oauth2AuthorizePath, oauth2Handler.AuthorizeHandler)

	requireIdentity := router.With(identityPresenceMiddleware)
	requireIdentity.Post(oauth2RegisterPath, oauth2Handler.RegisterHandler)

	return r
}

func (r *Resolver) Permission(ctx context.Context, obj types.Node, action string) (bool, error) {
	return r.permission(ctx, obj, action, nil)
}

func (r *Resolver) permission(
	ctx context.Context,
	obj types.Node,
	action string,
	attributes map[string]any,
	extra ...authz.AuthorizeFuncOption,
) (bool, error) {
	opts := []authz.AuthorizeFuncOption{authz.WithDryRun()}
	opts = append(opts, extra...)

	for key, value := range attributes {
		if s, ok := value.(string); ok {
			opts = append(opts, authz.WithAttr(key, s))
		}
	}

	_, err := r.authorize(ctx, obj.GetID(), action, opts...)

	return err == nil, nil
}

func (r *Resolver) SSOLoginURL(samlConfigID gid.GID) string {
	return r.baseURL.WithPath("/api/connect/v1/saml/2.0/" + samlConfigID.String()).MustString()
}

// No enabled configuration is an absent URL, not a GraphQL error.
func (r *Resolver) samlLoginURL(ctx context.Context, email mail.Addr) (*string, error) {
	count, err := r.iam.AccountService.CountSAMLConfigurationsForEmail(ctx, email)
	if err != nil {
		r.logger.ErrorCtx(ctx, "cannot count SAML configurations for email", log.Error(err))
		return nil, gqlx.Internal(ctx)
	}

	if count == 0 {
		return nil, nil
	}

	if count != 1 {
		return nil, gqlx.Invalidf(
			ctx,
			"multiple SSO configurations found for this domain. Please use your organization-specific SSO login URL",
		)
	}

	samlConfigs, err := r.iam.AccountService.ListSAMLConfigurationsForEmail(ctx, email)
	if err != nil {
		r.logger.ErrorCtx(ctx, "cannot list SAML configurations for email", log.Error(err))
		return nil, gqlx.Internal(ctx)
	}

	if len(samlConfigs) == 0 {
		r.logger.ErrorCtx(ctx, "cannot find SAML config")
		return nil, gqlx.NotFoundf(ctx, "cannot find SAML config")
	}

	samlConfig := samlConfigs[0]
	if !samlConfig.SSOEnabled() {
		return nil, nil
	}

	return new(r.SSOLoginURL(samlConfig.ID)), nil
}
