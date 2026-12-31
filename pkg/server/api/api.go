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

package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"go.gearno.de/kit/httpserver"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/accessreview"
	"go.probo.inc/probo/pkg/agentexecution"
	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/certmanager"
	cloudaws "go.probo.inc/probo/pkg/cloud/aws"
	cloudazure "go.probo.inc/probo/pkg/cloud/azure"
	cloudgcp "go.probo.inc/probo/pkg/cloud/gcp"
	"go.probo.inc/probo/pkg/complianceportal/management"
	"go.probo.inc/probo/pkg/complianceportal/visitor"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/cookiebanner"
	"go.probo.inc/probo/pkg/document"
	employeeportalmgmt "go.probo.inc/probo/pkg/employeeportal/management"
	"go.probo.inc/probo/pkg/esign"
	"go.probo.inc/probo/pkg/filemanager"
	"go.probo.inc/probo/pkg/geoloc"
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/identityfederation"
	"go.probo.inc/probo/pkg/itam"
	"go.probo.inc/probo/pkg/mailman"
	"go.probo.inc/probo/pkg/notification"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/probot"
	slackchannel "go.probo.inc/probo/pkg/probot/channel/slack"
	"go.probo.inc/probo/pkg/probot/identitybinding"
	"go.probo.inc/probo/pkg/ratelimit"
	"go.probo.inc/probo/pkg/realtime"
	"go.probo.inc/probo/pkg/resourcealias"
	"go.probo.inc/probo/pkg/riskmanagement"
	"go.probo.inc/probo/pkg/saferedirect"
	"go.probo.inc/probo/pkg/securecookie"
	agent_v1 "go.probo.inc/probo/pkg/server/api/agent/v1"
	asana_v1 "go.probo.inc/probo/pkg/server/api/asana/v1"
	collaboration_v1 "go.probo.inc/probo/pkg/server/api/collaboration/v1"
	connect_v1 "go.probo.inc/probo/pkg/server/api/connect/v1"
	console_v1 "go.probo.inc/probo/pkg/server/api/console/v1"
	cookiebanner_v1 "go.probo.inc/probo/pkg/server/api/cookiebanner/v1"
	files_v1 "go.probo.inc/probo/pkg/server/api/files/v1"
	linear_v1 "go.probo.inc/probo/pkg/server/api/linear/v1"
	mcp_v1 "go.probo.inc/probo/pkg/server/api/mcp/v1"
	sign_v1 "go.probo.inc/probo/pkg/server/api/sign/v1"
	slack_v1 "go.probo.inc/probo/pkg/server/api/slack/v1"
	"go.probo.inc/probo/pkg/server/gqlx"
	"go.probo.inc/probo/pkg/sign"
	"go.probo.inc/probo/pkg/slack"
	"go.probo.inc/probo/pkg/tag"
	"go.probo.inc/probo/pkg/task"
	"go.probo.inc/probo/pkg/thirdparty"
)

type (
	BotDeliveryDestinations = console_v1.BotDeliveryDestinations
	ComplianceMessages      = console_v1.ComplianceMessages

	Config struct {
		BaseURL                 *baseurl.BaseURL
		AllowedOrigins          []string
		Probo                   *probo.Service
		CollaborationEvents     *realtime.Events
		ShutdownContext         context.Context
		ResourceAlias           *resourcealias.Service
		Tag                     *tag.Service
		File                    *filemanager.Service
		IAM                     *iam.Service
		Visitor                 *visitor.Service
		ESign                   *esign.Service
		Management              *management.Service
		CertManager             *certmanager.Service
		AccessReview            *accessreview.Service
		AgentExecution          *agentexecution.Service
		Slack                   *slack.Service
		BotDeliveryDestinations BotDeliveryDestinations
		ComplianceMessages      ComplianceMessages
		Slackbot                *slackchannel.Service
		SlackInteractiveInbox   *slackchannel.InteractiveCommandInbox
		ProbotIdentityBindings  *identitybinding.Service
		SlackbotInstallations   *slackchannel.InstallationService
		ProbotCapabilities      *probot.CapabilityRegistry
		Mailman                 *mailman.Service
		CookieBanner            *cookiebanner.Service
		EmployeePortal          *employeeportalmgmt.Service
		Sign                    *sign.Service
		PG                      *pg.Client
		Geoloc                  *geoloc.Service
		ThirdParty              *thirdparty.Service
		RiskManagement          *riskmanagement.Service
		ITAM                    *itam.Service
		Task                    *task.Service
		Document                *document.Service
		Notification            *notification.Service
		Cookie                  securecookie.Config
		TokenSecret             string
		// InstallStateKey signs the app-install state tokens the connector
		// install ceremony carries across the vendor.
		InstallStateKey      string
		ConnectorRegistry    *connectorprotocol.Registry
		ProviderRegistry     *provider.Registry
		CustomDomainCname    string
		GraphQLLimits        gqlx.Limits
		RateLimitDefault     ratelimit.Budget
		RateLimits           map[string]ratelimit.Budget
		HTTPRateLimitDefault ratelimit.Budget
		HTTPRateLimits       map[string]ratelimit.Budget
		Logger               *log.Logger

		// IdentityFederationIssuer is nil when identity federation is disabled.
		IdentityFederationIssuer *identityfederation.Issuer
		AWSConnectorInstall      cloudaws.ConnectorInstallConfig
		GCPConnectorInstall      cloudgcp.ConnectorInstallConfig
		AzureConnectorInstall    cloudazure.ConnectorInstallConfig
		LinearWebhookSecret      string
		MCPFeedbackURL           string
	}

	Server struct {
		cfg                  Config
		csrf                 *http.CrossOriginProtection
		consoleHandler       http.Handler
		collaborationHandler http.Handler
		cookieBannerHandler  http.Handler
		filesHandler         http.Handler
		mcpHandler           http.Handler
		slackHandler         http.Handler
		linearHandler        http.Handler
		asanaHandler         http.Handler
		connectHandler       http.Handler
		agentHandler         http.Handler
		signHandler          http.Handler
	}
)

var (
	ErrMissingProboService        = errors.New("server configuration requires a valid probo.Service instance")
	ErrMissingIAMService          = errors.New("server configuration requires a valid iam.Service instance")
	ErrMissingSlackService        = errors.New("server configuration requires a valid slack.Service instance")
	ErrMissingITAMService         = errors.New("server configuration requires a valid itam.Service instance")
	ErrMissingTaskService         = errors.New("server configuration requires a valid task.Service instance")
	ErrMissingDocumentService     = errors.New("server configuration requires a valid document.Service instance")
	ErrMissingNotificationService = errors.New("server configuration requires a valid notification.Service instance")
	ErrMissingMailmanService      = errors.New("server configuration requires a valid mailman.Service instance")
)

func methodNotAllowed(w http.ResponseWriter, r *http.Request) {
	defer func() { _ = r.Body.Close() }()

	httpserver.RenderJSON(
		w,
		http.StatusMethodNotAllowed,
		map[string]string{
			"error": "method not allowed",
		},
	)
}

func notFound(w http.ResponseWriter, r *http.Request) {
	defer func() { _ = r.Body.Close() }()

	httpserver.RenderJSON(
		w,
		http.StatusNotFound,
		map[string]string{
			"error": "not found",
		},
	)
}

func NewServer(cfg Config) (*Server, error) {
	if cfg.Probo == nil {
		return nil, ErrMissingProboService
	}

	if cfg.IAM == nil {
		return nil, ErrMissingIAMService
	}

	if cfg.Slack == nil {
		return nil, ErrMissingSlackService
	}

	if cfg.ITAM == nil {
		return nil, ErrMissingITAMService
	}

	if cfg.Task == nil {
		return nil, ErrMissingTaskService
	}

	if cfg.Document == nil {
		return nil, ErrMissingDocumentService
	}

	if cfg.Notification == nil {
		return nil, ErrMissingNotificationService
	}

	if cfg.Mailman == nil {
		return nil, ErrMissingMailmanService
	}

	csrf := http.NewCrossOriginProtection()
	for _, origin := range cfg.AllowedOrigins {
		if err := csrf.AddTrustedOrigin(origin); err != nil {
			return nil, fmt.Errorf("cannot add trusted origin %q: %w", origin, err)
		}
	}

	// The SAML Assertion Consumer Service endpoint receives cross-origin
	// POSTs from external identity providers by design.
	csrf.AddInsecureBypassPattern("POST /connect/v1/saml/2.0/consume")

	// Linear webhooks are signed POSTs from Linear's servers. Authentication
	// is HMAC, not cookies, so CSRF does not apply.
	csrf.AddInsecureBypassPattern("POST /linear/v1/webhooks")

	// Asana webhooks are signed POSTs from Asana's servers. The handshake
	// echoes X-Hook-Secret and later requests carry X-Hook-Signature.
	csrf.AddInsecureBypassPattern("POST /asana/v1/webhooks/{rest...}")

	// The cookie banner API is called cross-origin from customer websites
	// by the JS SDK. CORS is handled by the cookie banner middleware.
	// GET and OPTIONS are safe methods (always allowed), but we bypass
	// POST explicitly since it comes from customer origins.
	csrf.AddInsecureBypassPattern("POST /cookie-banner/v1/{rest...}")

	// The Sign API is bearer-token authenticated by API keys; CSRF
	// does not apply. It also accepts cross-origin POSTs from customer sites
	// (browser SDK path), so bypass CSRF for all methods.
	csrf.AddInsecureBypassPattern("POST /sign/v1/{rest...}")

	// OAuth2 token, introspection, revocation, and device authorization
	// endpoints receive cross-origin POSTs from external clients.
	csrf.AddInsecureBypassPattern("POST /connect/v1/oauth2/token")
	csrf.AddInsecureBypassPattern("POST /connect/v1/oauth2/introspect")
	csrf.AddInsecureBypassPattern("POST /connect/v1/oauth2/revoke")
	csrf.AddInsecureBypassPattern("POST /connect/v1/oauth2/device")

	// MCP is a bearer-token API called by external clients (ChatGPT, Claude,
	// Composio, IDEs). Authentication is the Authorization header, not
	// cookies, so CSRF does not apply. Clients send Sec-Fetch-Site:
	// cross-site by design.
	csrf.AddInsecureBypassPattern("POST /mcp/v1")
	csrf.AddInsecureBypassPattern("POST /mcp/v1/{rest...}")
	csrf.AddInsecureBypassPattern("DELETE /mcp/v1")
	csrf.AddInsecureBypassPattern("DELETE /mcp/v1/{rest...}")
	csrf.AddInsecureBypassPattern("PUT /mcp/v1/uploads/{token}")

	csrf.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger := httpserver.LoggerFromContext(r.Context())
		if logger == nil {
			logger = cfg.Logger
		}

		logger.WarnCtx(
			r.Context(),
			"cross-origin request denied",
			log.String("path", r.URL.Path),
			log.String("host", r.Host),
			log.String("origin", r.Header.Get("Origin")),
			log.String("sec_fetch_site", r.Header.Get("Sec-Fetch-Site")),
		)

		httpserver.RenderJSON(
			w,
			http.StatusForbidden,
			map[string]string{
				"error": "cross-origin request denied",
			},
		)
	}))

	shutdownCtx := cfg.ShutdownContext
	if shutdownCtx == nil {
		shutdownCtx = context.Background()
	}

	collabHub := collaboration_v1.NewHub(
		cfg.Probo.Collaboration,
		cfg.CollaborationEvents,
	)

	collabHandler := &collaboration_v1.Handler{
		Logger:         cfg.Logger.Named("collaboration.v1"),
		Probo:          cfg.Probo,
		Document:       cfg.Document,
		IAM:            cfg.IAM,
		BaseURL:        cfg.BaseURL,
		AllowedOrigins: cfg.AllowedOrigins,
		Hub:            collabHub,
		Shutdown:       shutdownCtx,
	}

	return &Server{
		cfg:  cfg,
		csrf: csrf,
		consoleHandler: console_v1.NewMux(
			cfg.Logger.Named("console.v1"),
			cfg.Probo,
			collabHandler,
			cfg.ResourceAlias,
			cfg.Tag,
			cfg.IAM,
			cfg.ESign,
			cfg.Sign,
			cfg.Management,
			cfg.CertManager,
			cfg.AccessReview,
			cfg.AgentExecution,
			cfg.Mailman,
			cfg.CookieBanner,
			cfg.EmployeePortal,
			cfg.Cookie,
			cfg.InstallStateKey,
			cfg.ConnectorRegistry,
			cfg.ProviderRegistry,
			cfg.File,
			cfg.BaseURL,
			cfg.AllowedOrigins,
			cfg.CustomDomainCname,
			cfg.ThirdParty,
			cfg.RiskManagement,
			cfg.ProbotIdentityBindings,
			cfg.SlackbotInstallations,
			cfg.BotDeliveryDestinations,
			cfg.ComplianceMessages,
			cfg.GraphQLLimits,
			cfg.ITAM,
			cfg.Task,
			cfg.Document,
			cfg.Notification,
			cfg.IdentityFederationIssuer,
			cfg.AWSConnectorInstall,
			cfg.GCPConnectorInstall,
			cfg.AzureConnectorInstall,
		),
		signHandler: func() http.Handler {
			if cfg.Sign == nil || cfg.PG == nil {
				return http.NotFoundHandler()
			}

			return sign_v1.NewMux(
				cfg.Logger.Named("sign.v1"),
				cfg.Sign,
				cfg.Geoloc,
			)
		}(),
		cookieBannerHandler: cookiebanner_v1.NewMux(
			cfg.Logger.Named("cookiebanner.v1"),
			cfg.CookieBanner,
			cfg.Geoloc,
		),
		filesHandler: files_v1.NewMux(
			cfg.Logger.Named("files.v1"),
			cfg.File,
			cfg.Probo,
			cfg.IAM,
			cfg.Cookie,
			cfg.BaseURL,
		),
		mcpHandler: mcp_v1.NewMux(
			cfg.Logger.Named("mcp.v1"),
			cfg.Probo,
			cfg.Management,
			cfg.CertManager,
			cfg.ResourceAlias,
			cfg.Tag,
			cfg.ThirdParty,
			cfg.IAM,
			cfg.AccessReview,
			cfg.CookieBanner,
			cfg.EmployeePortal,
			cfg.RiskManagement,
			cfg.ITAM,
			cfg.Task,
			cfg.Document,
			cfg.Mailman,
			cfg.File,
			cfg.BaseURL,
			cfg.IdentityFederationIssuer,
			cfg.AWSConnectorInstall,
			cfg.GCPConnectorInstall,
			cfg.AzureConnectorInstall,
			cfg.CustomDomainCname,
			cfg.SlackbotInstallations,
			cfg.BotDeliveryDestinations,
			mcp_v1.NewFeedbackConfig(cfg.MCPFeedbackURL),
		),
		slackHandler: slack_v1.NewMux(
			cfg.Logger.Named("slack.v1"),
			cfg.Slack,
			cfg.SlackInteractiveInbox,
			cfg.Slackbot,
			cfg.SlackbotInstallations,
		),
		asanaHandler: asana_v1.NewMux(
			cfg.Logger.Named("asana.v1"),
			cfg.Task.Sync.Asana,
		),
		linearHandler: linear_v1.NewMux(
			cfg.Logger.Named("linear.v1"),
			cfg.Task.Sync.Linear,
			cfg.LinearWebhookSecret,
		),
		connectHandler: connect_v1.NewMux(
			cfg.Logger.Named("connect.v1"),
			cfg.IAM,
			cfg.Visitor,
			cfg.Cookie,
			cfg.File,
			cfg.EmployeePortal,
			cfg.Notification,
			cfg.BaseURL,
			saferedirect.Any(
				saferedirect.StaticHosts(cfg.BaseURL.Host()),
				saferedirect.Origins(cfg.AllowedOrigins...),
				cfg.Visitor.IsVerifiedRedirectHost,
			),
			cfg.GraphQLLimits,
			cfg.RateLimitDefault,
			cfg.RateLimits,
			cfg.HTTPRateLimitDefault,
			cfg.HTTPRateLimits,
			cfg.SlackbotInstallations != nil,
		),
		agentHandler: agent_v1.NewMux(
			cfg.Logger.Named("agent.v1"),
			cfg.ITAM,
		),
		collaborationHandler: collaboration_v1.NewMux(
			collabHandler,
			cfg.IAM,
			cfg.Cookie,
		),
	}, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	corsOpts := cors.Options{
		AllowedOrigins:     s.cfg.AllowedOrigins,
		AllowedMethods:     []string{"GET", "POST", "PUT", "DELETE", "HEAD"},
		AllowedHeaders:     []string{"content-type", "traceparent", "authorization"},
		ExposedHeaders:     []string{"x-request-id"},
		AllowCredentials:   true,
		MaxAge:             600, // 10 minutes (chrome >= 76 maximum value c.f. https://source.chromium.org/chromium/chromium/src/+/main:services/network/public/cpp/cors/preflight_result.cc;drc=52002151773d8cd9ffc5f557cd7cc880fddcae3e;l=36)
		OptionsPassthrough: false,
		Debug:              false,
	}

	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("X-XSS-Protection", "0")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'self'")
	w.Header().Set("Permissions-Policy", "microphone=(), camera=(), geolocation=()")

	router := chi.NewRouter()
	router.MethodNotAllowed(methodNotAllowed)
	router.NotFound(notFound)

	// Cookie banner has its own per-banner CORS middleware; mount it
	// outside the global CORS handler so OPTIONS preflights from
	// customer websites are not swallowed by the stricter AllowedOrigins
	// list that applies to console/connect routes.
	router.Mount("/cookie-banner/v1", http.StripPrefix("/cookie-banner/v1", s.cookieBannerHandler))

	// Agent API should never be called from a browser; mount it outside
	// to avoid CORS headers being set on it.
	router.Mount("/agent/v1", http.StripPrefix("/agent/v1", s.agentHandler))

	// Sign API has its own per-agreement CORS handling; bearer-token
	// authenticated so CSRF does not apply.
	router.Mount("/sign/v1", http.StripPrefix("/sign/v1", s.signHandler))

	router.Group(func(r chi.Router) {
		r.Use(cors.Handler(corsOpts))
		r.Mount("/console/v1", http.StripPrefix("/console/v1", s.consoleHandler))
		r.Mount("/collaboration/v1", http.StripPrefix("/collaboration/v1", s.collaborationHandler))
		r.Mount("/connect/v1", http.StripPrefix("/connect/v1", s.connectHandler))
		r.Mount("/files/v1", http.StripPrefix("/files/v1", s.filesHandler))
		r.Mount("/mcp/v1", http.StripPrefix("/mcp/v1", s.mcpHandler))
		r.Mount("/slack/v1", http.StripPrefix("/slack/v1", s.slackHandler))
		r.Mount("/linear/v1", http.StripPrefix("/linear/v1", s.linearHandler))
		r.Mount("/asana/v1", http.StripPrefix("/asana/v1", s.asanaHandler))
	})

	s.csrf.Handler(router).ServeHTTP(w, r)
}
