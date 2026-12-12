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

package probod

import "go.probo.inc/probo/pkg/probodconfig"

const (
	StorageProviderS3    = probodconfig.StorageProviderS3
	StorageProviderAzure = probodconfig.StorageProviderAzure
)

type (
	FullConfig                         = probodconfig.FullConfig
	Config                             = probodconfig.Config
	UnitConfig                         = probodconfig.UnitConfig
	MetricsConfig                      = probodconfig.MetricsConfig
	TracingConfig                      = probodconfig.TracingConfig
	ESignConfig                        = probodconfig.ESignConfig
	CompliancePortalConfig             = probodconfig.CompliancePortalConfig
	CompliancePortalTLSMode            = probodconfig.CompliancePortalTLSMode
	APIConfig                          = probodconfig.APIConfig
	CorsConfig                         = probodconfig.CorsConfig
	GraphQLConfig                      = probodconfig.GraphQLConfig
	GraphQLRateLimitBudget             = probodconfig.GraphQLRateLimitBudget
	RateLimitBudget                    = probodconfig.RateLimitBudget
	RateLimitConfig                    = probodconfig.RateLimitConfig
	ProxyProtocolConfig                = probodconfig.ProxyProtocolConfig
	AuthConfig                         = probodconfig.AuthConfig
	IdentityFederationConfig           = probodconfig.IdentityFederationConfig
	IdentityFederationSigningKeyConfig = probodconfig.IdentityFederationSigningKeyConfig
	OAuth2ServerConfig                 = probodconfig.OAuth2ServerConfig
	OAuth2SigningKeyConfig             = probodconfig.OAuth2SigningKeyConfig
	CookieConfig                       = probodconfig.CookieConfig
	CookieSameSite                     = probodconfig.CookieSameSite
	PasswordConfig                     = probodconfig.PasswordConfig
	PrivateKey                         = probodconfig.PrivateKey
	RSAPrivateKey                      = probodconfig.RSAPrivateKey
	StorageConfig                      = probodconfig.StorageConfig
	StorageProvider                    = probodconfig.StorageProvider
	AWSConfig                          = probodconfig.AWSConfig
	ConnectorConfig                    = probodconfig.ConnectorConfig
	ConnectorConfigOAuth2              = probodconfig.ConnectorConfigOAuth2
	ConnectorConfigGitHubApp           = probodconfig.ConnectorConfigGitHubApp
	CustomDomainsConfig                = probodconfig.CustomDomainsConfig
	ACMEConfig                         = probodconfig.ACMEConfig
	LLMProviderConfig                  = probodconfig.LLMProviderConfig
	LLMAgentConfig                     = probodconfig.LLMAgentConfig
	EvidenceDescriberConfig            = probodconfig.EvidenceDescriberConfig
	ThirdPartyVettingWorkerConfig      = probodconfig.ThirdPartyVettingWorkerConfig
	AgentsConfig                       = probodconfig.AgentsConfig

	TrackerMappingWorkerConfig             = probodconfig.TrackerMappingWorkerConfig
	CommonPatternEnrichmentWorkerConfig    = probodconfig.CommonPatternEnrichmentWorkerConfig
	CommonThirdPartyEnrichmentWorkerConfig = probodconfig.CommonThirdPartyEnrichmentWorkerConfig

	MailerConfig        = probodconfig.MailerConfig
	SMTPConfig          = probodconfig.SMTPConfig
	NotificationsConfig = probodconfig.NotificationsConfig
	WebhookConfig       = probodconfig.WebhookConfig

	EmailNotificationConfig  = probodconfig.EmailNotificationConfig
	WeeklyNotificationConfig = probodconfig.WeeklyNotificationConfig
	TaskRecurrenceConfig     = probodconfig.TaskRecurrenceConfig
	AuditLogRetentionConfig  = probodconfig.AuditLogRetentionConfig
	OIDCProviderConfig       = probodconfig.OIDCProviderConfig
	PgConfig                 = probodconfig.PgConfig
	SAMLConfig               = probodconfig.SAMLConfig
	SCIMBridgeConfig         = probodconfig.SCIMBridgeConfig
	ITAMConfig               = probodconfig.ITAMConfig
	SlackConfig              = probodconfig.SlackConfig
	SlackbotConfig           = probodconfig.SlackbotConfig
	FaroConfig               = probodconfig.FaroConfig
	CookieBannerConfig       = probodconfig.CookieBannerConfig
)

const (
	CompliancePortalTLSModeDirect   = probodconfig.CompliancePortalTLSModeDirect
	CompliancePortalTLSModeExternal = probodconfig.CompliancePortalTLSModeExternal
	CookieSameSiteLax               = probodconfig.CookieSameSiteLax
	CookieSameSiteStrict            = probodconfig.CookieSameSiteStrict
	CookieSameSiteNone              = probodconfig.CookieSameSiteNone
)
