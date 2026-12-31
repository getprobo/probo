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

package bootstrap

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	cloudaws "go.probo.inc/probo/pkg/cloud/aws"
	cloudazure "go.probo.inc/probo/pkg/cloud/azure"
	cloudgcp "go.probo.inc/probo/pkg/cloud/gcp"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/crypto/keys"
	"go.probo.inc/probo/pkg/crypto/pem"
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/probodconfig"
	"sigs.k8s.io/yaml"
)

// The configuration decodes key material as it is read, so a test that reaches
// Build must hand it a real key. Generating one costs enough that the suite
// shares them; a second signing key lets a test tell two keys apart.
var (
	testSigningKeyPEM = sync.OnceValue(func() string {
		keyPEM, err := GenerateOAuth2SigningKey()
		if err != nil {
			panic(err)
		}

		return keyPEM
	})

	testOtherSigningKeyPEM = sync.OnceValue(func() string {
		keyPEM, err := GenerateOAuth2SigningKey()
		if err != nil {
			panic(err)
		}

		return keyPEM
	})

	testECKeyPEM = sync.OnceValue(func() string {
		key, err := keys.Generate(keys.TypeEC256)
		if err != nil {
			panic(err)
		}

		keyPEM, err := pem.EncodePrivateKey(key)
		if err != nil {
			panic(err)
		}

		return string(keyPEM)
	})
)

func mockEnv(env map[string]string) EnvGetter {
	return func(key string) string {
		return env[key]
	}
}

// mockEnumerator wraps env in os.Environ's "KEY=VALUE" form, so a test can
// give a mockEnv-backed Resolver the enumeration capability NewResolver(nil)
// gives the real process environment for free (see Resolver.SetEnumerator).
func mockEnumerator(env map[string]string) EnvEnumerator {
	return func() []string {
		pairs := make([]string, 0, len(env))
		for k, v := range env {
			pairs = append(pairs, k+"="+v)
		}

		return pairs
	}
}

func requiredEnv() map[string]string {
	return map[string]string{
		"PROBOD_ENCRYPTION_KEY":            "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"PROBOD_AUTH_COOKIE_SECRET":        "test-cookie-secret-32-bytes-long!",
		"PROBOD_AUTH_PASSWORD_PEPPER":      "test-password-pepper-32-bytes-lo",
		"PROBOD_OAUTH2_SERVER_SIGNING_KEY": testSigningKeyPEM(),
	}
}

func TestBuilder_Build_ResolvedEncryptionKeys(t *testing.T) {
	t.Parallel()

	env := requiredEnv()
	delete(env, "PROBOD_ENCRYPTION_KEY")
	env["PROBOD_ENCRYPTION_KEYS"] = "awssm://keys"
	env["PROBOD_ENCRYPTION_WRITE_KEY"] = "awsps://writer"

	resolver := NewResolver(mockEnv(env))
	resolver.smCache = map[string]string{
		"keys": `{"current":{"backend":"local","key":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="}}`,
	}
	resolver.psCache = map[string]string{"writer": "current"}

	cfg, err := NewBuilder(resolver).Build()
	require.NoError(t, err)
	require.NoError(t, cfg.Probod.ValidateEncryption())
}

func TestBuilder_Build_EncryptionRoundTrip(t *testing.T) {
	t.Parallel()

	const (
		arn = "arn:aws:kms:eu-west-1:123456789012:key/12345678-1234-1234-1234-123456789012"
		key = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	)

	for _, named := range []bool{false, true} {
		name := "legacy"
		if named {
			name = "named"
		}

		t.Run(
			name,
			func(t *testing.T) {
				t.Parallel()

				env := requiredEnv()

				var want *probodconfig.EncryptionConfig

				if named {
					delete(env, "PROBOD_ENCRYPTION_KEY")
					env["PROBOD_ENCRYPTION_KEYS"] = `{
						"v1": {"backend":"local","key":"` + key + `"},
						"remote": {"backend":"aws-kms","key":"` + arn + `"}
					}`
					env["PROBOD_ENCRYPTION_WRITE_KEY"] = "remote"
					want = &probodconfig.EncryptionConfig{
						Keys: map[string]probodconfig.KeyConfig{
							"v1":     {Backend: "local", Key: key},
							"remote": {Backend: "aws-kms", Key: arn},
						},
						WriteKey: "remote",
					}
				}

				cfg, err := NewBuilder(NewResolver(mockEnv(env))).Build()
				require.NoError(t, err)

				for _, format := range []Format{FormatJSON, FormatYAML} {
					path := filepath.Join(t.TempDir(), "config")
					require.NoError(t, WriteConfig(cfg, path, format))
					data, err := os.ReadFile(path)
					require.NoError(t, err)

					var loaded probodconfig.FullConfig
					require.NoError(t, yaml.Unmarshal(data, &loaded))
					require.NoError(t, loaded.Probod.ValidateEncryption())
					assert.Equal(t, want, loaded.Probod.Encryption)
					assert.Equal(t, env["PROBOD_ENCRYPTION_KEY"], loaded.Probod.EncryptionKey)

					if named {
						assert.NotContains(t, string(data), "encryption-key")
					}
				}
			},
		)
	}
}

func TestBuilder_Build_InvalidEncryption(t *testing.T) {
	t.Parallel()

	const (
		key  = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
		keys = `{"current":{"backend":"local","key":"` + key + `"}}`
	)

	tests := []struct {
		name, legacy, keys, writer, want string
	}{
		{"invalid legacy key", "private!", "", "", "PROBOD_ENCRYPTION_KEY"},
		{"mixed", key, keys, "current", "PROBOD_ENCRYPTION_KEY"},
		{"legacy with writer", key, "", "current", "PROBOD_ENCRYPTION_KEY"},
		{"unresolved keys", "", "awsps://", "current", "PROBOD_ENCRYPTION_KEYS"},
		{"malformed keys", "", "private!", "current", "PROBOD_ENCRYPTION_KEYS"},
		{"extra input", "", keys + "{}", "current", "PROBOD_ENCRYPTION_KEYS"},
		{"null keys", "", "null", "current", "PROBOD_ENCRYPTION_KEYS"},
		{"empty keys", "", "{}", "current", "PROBOD_ENCRYPTION_KEYS"},
		{"unknown field", "", `{"current":{"private":"value"}}`, "current", "PROBOD_ENCRYPTION_KEYS"},
		{"missing writer", "", keys, "", "PROBOD_ENCRYPTION_WRITE_KEY"},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				env := requiredEnv()
				env["PROBOD_ENCRYPTION_KEY"] = tt.legacy
				env["PROBOD_ENCRYPTION_KEYS"] = tt.keys
				env["PROBOD_ENCRYPTION_WRITE_KEY"] = tt.writer
				cfg, err := NewBuilder(NewResolver(mockEnv(env))).Build()
				require.Error(t, err)
				assert.Nil(t, cfg)
				assert.ErrorContains(t, err, tt.want)
				assert.NotContains(t, err.Error(), "private")
				assert.NotContains(t, err.Error(), key)
			},
		)
	}
}

func TestBuilder_Build_StrayEncryptionSettings(t *testing.T) {
	t.Parallel()

	for _, field := range []string{
		"PROBOD_ENCRYPTION_BACKEND",
		"PROBOD_KMS_KEY_ARN",
	} {
		t.Run(
			field,
			func(t *testing.T) {
				t.Parallel()

				env := requiredEnv()
				env[field] = "private"
				cfg, err := NewBuilder(NewResolver(mockEnv(env))).Build()
				require.Error(t, err)
				assert.Nil(t, cfg)
				assert.NotContains(t, err.Error(), "private")
			},
		)
	}
}

func TestBuilder_Build_InvalidHTTPRateLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
	}{
		{name: "invalid JSON", raw: `{`},
		{name: "enabled", raw: `{"enabled":false}`},
		{name: "magic-link limit only", raw: `{"magic-link":{"limit":4}}`},
		{name: "magic-link window only", raw: `{"magic-link":{"window":15}}`},
		{name: "magic-link zero limit", raw: `{"magic-link":{"limit":0,"window":60}}`},
		{name: "default limit only", raw: `{"default":{"limit":4}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			env := requiredEnv()
			env["PROBOD_API_RATE_LIMIT"] = tt.raw

			b := NewBuilder(NewResolver(mockEnv(env)))
			_, err := b.Build()
			require.Error(t, err)
			assert.ErrorContains(t, err, "PROBOD_API_RATE_LIMIT")
		})
	}
}

func TestBuilder_Build_ZeroHTTPRateLimitEntryIsUnset(t *testing.T) {
	t.Parallel()

	env := requiredEnv()
	env["PROBOD_API_RATE_LIMIT"] = `{"default":{"limit":30,"window":60},"magic-link":{"limit":0,"window":0}}`

	b := NewBuilder(NewResolver(mockEnv(env)))
	cfg, err := b.Build()
	require.NoError(t, err)

	assert.Equal(t, probodconfig.RateLimitBudget{Limit: 30, Window: 60}, cfg.Probod.Api.RateLimit.Default)
	assert.Empty(t, cfg.Probod.Api.RateLimit.Budgets)
}

func TestBuilder_Build_InvalidRateLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
	}{
		{name: "invalid JSON", raw: `{`},
		{name: "enabled", raw: `{"enabled":false}`},
		{name: "limit only", raw: `{"signUp":{"limit":4}}`},
		{name: "window only", raw: `{"signUp":{"window":15}}`},
		{name: "default limit only", raw: `{"default":{"limit":4}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			env := requiredEnv()
			env["PROBOD_API_GRAPHQL_RATE_LIMIT"] = tt.raw

			b := NewBuilder(NewResolver(mockEnv(env)))
			_, err := b.Build()
			require.Error(t, err)
			assert.ErrorContains(t, err, "PROBOD_API_GRAPHQL_RATE_LIMIT")
		})
	}
}

func TestBuilder_Build_MissingRequiredEnvVars(t *testing.T) {
	tests := []struct {
		name        string
		env         map[string]string
		wantMissing []string
	}{
		{
			name:        "all missing",
			env:         map[string]string{},
			wantMissing: []string{"PROBOD_ENCRYPTION_KEY", "PROBOD_AUTH_COOKIE_SECRET", "PROBOD_AUTH_PASSWORD_PEPPER", "PROBOD_OAUTH2_SERVER_SIGNING_KEY"},
		},
		{
			name: "missing oauth2 signing key",
			env: map[string]string{
				"PROBOD_ENCRYPTION_KEY":       "key",
				"PROBOD_AUTH_COOKIE_SECRET":   "secret",
				"PROBOD_AUTH_PASSWORD_PEPPER": "pepper",
			},
			wantMissing: []string{"PROBOD_OAUTH2_SERVER_SIGNING_KEY"},
		},
		{
			name: "missing encryption key",
			env: map[string]string{
				"PROBOD_AUTH_COOKIE_SECRET":   "secret",
				"PROBOD_AUTH_PASSWORD_PEPPER": "pepper",
			},
			wantMissing: []string{"PROBOD_ENCRYPTION_KEY"},
		},
		{
			name: "missing cookie secret",
			env: map[string]string{
				"PROBOD_ENCRYPTION_KEY":       "key",
				"PROBOD_AUTH_PASSWORD_PEPPER": "pepper",
			},
			wantMissing: []string{"PROBOD_AUTH_COOKIE_SECRET"},
		},
		{
			name: "slack connector missing required fields",
			env: map[string]string{
				"PROBOD_ENCRYPTION_KEY":            "key",
				"PROBOD_AUTH_COOKIE_SECRET":        "secret",
				"PROBOD_AUTH_PASSWORD_PEPPER":      "pepper",
				"PROBOD_CONNECTOR_SLACK_CLIENT_ID": "client-id",
			},
			wantMissing: []string{"PROBOD_CONNECTOR_SLACK_CLIENT_SECRET", "PROBOD_CONNECTOR_SLACK_SIGNING_SECRET"},
		},
		{
			name: "enabled faro missing required fields",
			env: map[string]string{
				"PROBOD_ENCRYPTION_KEY":            "key",
				"PROBOD_AUTH_COOKIE_SECRET":        "secret",
				"PROBOD_AUTH_PASSWORD_PEPPER":      "pepper",
				"PROBOD_FARO_ENABLED":              "true",
				"PROBOD_OAUTH2_SERVER_SIGNING_KEY": "signing-key",
			},
			wantMissing: []string{
				"PROBOD_FARO_COLLECTOR_URL",
				"PROBOD_FARO_API_KEY",
			},
		},
		{
			name: "enabled slackbot missing required fields",
			env: map[string]string{
				"PROBOD_ENCRYPTION_KEY":            "key",
				"PROBOD_AUTH_COOKIE_SECRET":        "secret",
				"PROBOD_AUTH_PASSWORD_PEPPER":      "pepper",
				"PROBOD_SLACKBOT_ENABLED":          "true",
				"PROBOD_OAUTH2_SERVER_SIGNING_KEY": "signing-key",
			},
			wantMissing: []string{
				"PROBOD_SLACKBOT_SIGNING_SECRET",
				"PROBOD_SLACKBOT_CLIENT_ID",
				"PROBOD_SLACKBOT_CLIENT_SECRET",
				"PROBOD_SLACKBOT_REDIRECT_URI",
				"PROBOD_OPENAI_API_KEY",
			},
		},
		{
			name: "google workspace connector missing required fields",
			env: map[string]string{
				"PROBOD_ENCRYPTION_KEY":                       "key",
				"PROBOD_AUTH_COOKIE_SECRET":                   "secret",
				"PROBOD_AUTH_PASSWORD_PEPPER":                 "pepper",
				"PROBOD_CONNECTOR_GOOGLE_WORKSPACE_CLIENT_ID": "client-id",
			},
			wantMissing: []string{"PROBOD_CONNECTOR_GOOGLE_WORKSPACE_CLIENT_SECRET"},
		},
		{
			name: "microsoft 365 connector missing required fields",
			env: map[string]string{
				"PROBOD_ENCRYPTION_KEY":                    "key",
				"PROBOD_AUTH_COOKIE_SECRET":                "secret",
				"PROBOD_AUTH_PASSWORD_PEPPER":              "pepper",
				"PROBOD_CONNECTOR_MICROSOFT_365_CLIENT_ID": "client-id",
			},
			wantMissing: []string{"PROBOD_CONNECTOR_MICROSOFT_365_CLIENT_SECRET"},
		},
		{
			name: "cal.com connector missing required fields",
			env: map[string]string{
				"PROBOD_ENCRYPTION_KEY":              "key",
				"PROBOD_AUTH_COOKIE_SECRET":          "secret",
				"PROBOD_AUTH_PASSWORD_PEPPER":        "pepper",
				"PROBOD_CONNECTOR_CAL_COM_CLIENT_ID": "client-id",
			},
			wantMissing: []string{"PROBOD_CONNECTOR_CAL_COM_CLIENT_SECRET"},
		},
		{
			name: "calendly connector missing required fields",
			env: map[string]string{
				"PROBOD_ENCRYPTION_KEY":               "key",
				"PROBOD_AUTH_COOKIE_SECRET":           "secret",
				"PROBOD_AUTH_PASSWORD_PEPPER":         "pepper",
				"PROBOD_CONNECTOR_CALENDLY_CLIENT_ID": "client-id",
			},
			wantMissing: []string{"PROBOD_CONNECTOR_CALENDLY_CLIENT_SECRET"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := NewBuilder(NewResolver(mockEnv(tt.env)))
			_, err := b.Build()

			require.Error(t, err)

			for _, missing := range tt.wantMissing {
				assert.Contains(t, err.Error(), missing)
			}
		})
	}
}

func TestBuilder_Build_InvalidWeeklyNotificationSchedule(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{
			name: "weekday",
			env:  map[string]string{"PROBOD_NOTIFICATION_WEEKLY_WEEKDAY": "8"},
			want: "PROBOD_NOTIFICATION_WEEKLY_WEEKDAY must be between 0 and 6",
		},
		{
			name: "hour",
			env:  map[string]string{"PROBOD_NOTIFICATION_WEEKLY_HOUR": "25"},
			want: "PROBOD_NOTIFICATION_WEEKLY_HOUR must be between 0 and 23",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			env := requiredEnv()
			maps.Copy(env, tt.env)

			b := NewBuilder(NewResolver(mockEnv(env)))
			_, err := b.Build()

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

func TestBuilder_Build_InvalidCookieBannerTCFCmpID(t *testing.T) {
	t.Parallel()

	for _, id := range []string{"1", "4096"} {
		t.Run(
			id,
			func(t *testing.T) {
				t.Parallel()

				env := requiredEnv()
				env["PROBOD_COOKIE_BANNER_TCF_CMP_ID"] = id

				b := NewBuilder(NewResolver(mockEnv(env)))
				_, err := b.Build()

				require.Error(t, err)
				assert.Contains(t, err.Error(), "PROBOD_COOKIE_BANNER_TCF_CMP_ID must be between 2 and 4095")
			},
		)
	}
}

func TestBuilder_Build_InvalidCompliancePortalTLSMode(t *testing.T) {
	t.Parallel()

	env := requiredEnv()
	env["PROBOD_TRUST_CENTER_TLS_MODE"] = "passthrough"

	b := NewBuilder(NewResolver(mockEnv(env)))
	_, err := b.Build()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot parse PROBOD_TRUST_CENTER_TLS_MODE")
}

func TestBuilder_Build_Defaults(t *testing.T) {
	b := NewBuilder(NewResolver(mockEnv(requiredEnv())))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	// Unit config
	assert.Equal(t, "localhost:8081", cfg.Unit.Metrics.Addr)
	assert.True(t, cfg.Unit.Tracing.Enabled)
	assert.Equal(t, "localhost:4318", cfg.Unit.Tracing.Addr)
	assert.Equal(t, 512, cfg.Unit.Tracing.MaxBatchSize)
	assert.Equal(t, 5, cfg.Unit.Tracing.BatchTimeout)
	assert.Equal(t, 30, cfg.Unit.Tracing.ExportTimeout)
	assert.Equal(t, 2048, cfg.Unit.Tracing.MaxQueueSize)

	// Probod base config
	assert.Empty(t, cfg.Probod.BaseURL)
	assert.Empty(t, cfg.Probod.ChromeDPAddr)

	// API config
	assert.Empty(t, cfg.Probod.Api.Addr)
	assert.Nil(t, cfg.Probod.Api.ProxyProtocol.TrustedProxies)
	assert.Nil(t, cfg.Probod.Api.Cors.AllowedOrigins)
	assert.Equal(t, 15000, cfg.Probod.Api.GraphQL.ParserTokenLimit)
	assert.Equal(t, 2000, cfg.Probod.Api.GraphQL.ComplexityLimit)
	assert.Equal(t, 1000, cfg.Probod.Api.GraphQL.QueryCacheSize)
	assert.True(t, cfg.Probod.Api.GraphQL.DisableSuggestion)
	assert.True(t, cfg.Probod.Api.RateLimit.IsZero())
	assert.True(t, cfg.Probod.Api.GraphQL.RateLimit.IsZero())

	// PG config
	assert.Empty(t, cfg.Probod.Pg.Addr)
	assert.Empty(t, cfg.Probod.Pg.Username)
	assert.Empty(t, cfg.Probod.Pg.Password)
	assert.Empty(t, cfg.Probod.Pg.Database)
	assert.Equal(t, int32(100), cfg.Probod.Pg.PoolSize)
	assert.Equal(t, int32(10), cfg.Probod.Pg.MinPoolSize)
	assert.Equal(t, 1800, cfg.Probod.Pg.MaxConnIdleTimeSeconds)
	assert.Equal(t, 3600, cfg.Probod.Pg.MaxConnLifetimeSeconds)
	assert.Equal(t, 300, cfg.Probod.Pg.MaxConnLifetimeJitterSeconds)
	assert.Equal(t, 60, cfg.Probod.Pg.HealthCheckPeriodSeconds)
	assert.False(t, cfg.Probod.Pg.Debug)

	// Auth config
	assert.False(t, cfg.Probod.Auth.DisableSignup)
	assert.Equal(t, 3600, cfg.Probod.Auth.InvitationConfirmationTokenValidity)
	assert.Equal(t, 3600, cfg.Probod.Auth.PasswordResetTokenValidity)
	assert.Equal(t, 900, cfg.Probod.Auth.MagicLinkTokenValidity)
	assert.Equal(t, 3600, cfg.Probod.Auth.EmailConfirmationTokenValidity)
	assert.Empty(t, cfg.Probod.Auth.Cookie.Name)
	assert.Empty(t, cfg.Probod.Auth.Cookie.Domain)
	assert.Equal(t, 24, cfg.Probod.Auth.Cookie.Duration)
	assert.True(t, cfg.Probod.Auth.Cookie.Secure)
	assert.Equal(t, 1000000, cfg.Probod.Auth.Password.Iterations)

	// SAML config
	assert.Equal(t, 604800, cfg.Probod.Auth.SAML.SessionDuration)
	assert.Equal(t, 0, cfg.Probod.Auth.SAML.CleanupIntervalSeconds)
	assert.Equal(t, 60, cfg.Probod.Auth.SAML.DomainVerificationIntervalSeconds)
	assert.Empty(t, cfg.Probod.Auth.SAML.DomainVerificationResolverAddr)

	// ITAM config
	assert.Equal(t, 604800, cfg.Probod.ITAM.DeviceEnrollmentTokenValidity)

	// Trust center config
	assert.Empty(t, cfg.Probod.CompliancePortal.HTTPAddr)
	assert.Empty(t, cfg.Probod.CompliancePortal.HTTPSAddr)
	assert.Empty(t, cfg.Probod.CompliancePortal.BaseDomain)
	assert.Equal(t, probodconfig.CompliancePortalTLSModeDirect, cfg.Probod.CompliancePortal.TLSMode)
	assert.Nil(t, cfg.Probod.CompliancePortal.ProxyProtocol.TrustedProxies)

	// AWS config
	assert.Empty(t, cfg.Probod.AWS.Region)
	assert.Empty(t, cfg.Probod.AWS.Bucket)
	assert.False(t, cfg.Probod.AWS.UsePathStyle)

	// Notifications config
	assert.Empty(t, cfg.Probod.Notifications.Mailer.SenderName)
	assert.Empty(t, cfg.Probod.Notifications.Mailer.SenderEmail)
	assert.Empty(t, cfg.Probod.Notifications.Mailer.SMTP.Addr)
	assert.False(t, cfg.Probod.Notifications.Mailer.SMTP.TLSRequired)
	assert.Empty(t, cfg.Probod.Notifications.Mailer.SMTP.HelloName)
	assert.Equal(t, 60, cfg.Probod.Notifications.Mailer.MailerInterval)
	assert.Equal(t, 60, cfg.Probod.Notifications.Slack.SenderInterval)
	assert.Empty(t, cfg.Probod.Notifications.Slack.SigningSecret)
	assert.Empty(t, cfg.Probod.Notifications.FeedbackURL)
	assert.Equal(t, 5, cfg.Probod.Notifications.Webhook.SenderInterval)
	assert.Equal(t, 15, cfg.Probod.Notifications.Webhook.RequestTimeout)
	assert.Equal(t, 86400, cfg.Probod.Notifications.Webhook.CacheTTL)
	assert.Equal(t, 300, cfg.Probod.Notifications.Webhook.StaleAfter)
	assert.Equal(t, 30, cfg.Probod.Notifications.Webhook.RetryBase)
	assert.Equal(t, 14400, cfg.Probod.Notifications.Webhook.RetryMax)
	assert.Equal(t, 5, cfg.Probod.Notifications.Webhook.MaxConcurrency)
	assert.Equal(t, 300, cfg.Probod.Notifications.Email.Interval)
	assert.Equal(t, 900, cfg.Probod.Notifications.Email.DebounceDelay)
	assert.Equal(t, 86400, cfg.Probod.Notifications.Email.ReminderInterval)
	assert.Equal(t, 1, cfg.Probod.Notifications.Weekly.Weekday)
	assert.Equal(t, 16, cfg.Probod.Notifications.Weekly.Hour)
	assert.Equal(t, 300, cfg.Probod.TaskRecurrence.Interval)
	assert.Equal(t, 3600, cfg.Probod.TaskDue.Interval)
	assert.Equal(t, int(iam.DefaultAuditLogRetentionInterval/time.Second), cfg.Probod.AuditLogRetention.Interval)
	assert.Equal(t, int(iam.DefaultAuditLogRetention/time.Second), cfg.Probod.AuditLogRetention.Retention)

	// Agents tools — Firecrawl empty by default
	assert.Empty(t, cfg.Probod.Agents.Tools.FirecrawlAPIKey)

	// Agents config — default
	assert.Equal(t, "openai", cfg.Probod.Agents.Default.Provider)
	assert.Equal(t, "gpt-6.2-sol", cfg.Probod.Agents.Default.ModelName)
	assert.Equal(t, new(0.1), cfg.Probod.Agents.Default.Temperature)
	assert.Equal(t, new(32768), cfg.Probod.Agents.Default.MaxTokens)
	assert.Nil(t, cfg.Probod.Agents.Providers)
	// Agents config — per-agent overrides are empty (inherit from default)
	assert.Empty(t, cfg.Probod.Agents.Probo.Provider)
	assert.Empty(t, cfg.Probod.Agents.Probo.ModelName)
	assert.Nil(t, cfg.Probod.Agents.Probo.Temperature)
	assert.Nil(t, cfg.Probod.Agents.Probo.MaxTokens)
	assert.Empty(t, cfg.Probod.Agents.EvidenceDescriber.Provider)
	assert.Empty(t, cfg.Probod.Agents.EvidenceDescriber.ModelName)
	assert.Nil(t, cfg.Probod.Agents.EvidenceDescriber.Temperature)
	assert.Nil(t, cfg.Probod.Agents.EvidenceDescriber.MaxTokens)
	assert.Empty(t, cfg.Probod.Agents.ThirdPartyVetter.Provider)
	assert.Empty(t, cfg.Probod.Agents.ThirdPartyVetter.ModelName)
	assert.Nil(t, cfg.Probod.Agents.ThirdPartyVetter.Temperature)
	assert.Nil(t, cfg.Probod.Agents.ThirdPartyVetter.MaxTokens)
	assert.Empty(t, cfg.Probod.Agents.TrackerMapping.Provider)
	assert.Empty(t, cfg.Probod.Agents.TrackerMapping.ModelName)
	assert.Nil(t, cfg.Probod.Agents.TrackerMapping.Temperature)
	assert.Equal(t, new(32768), cfg.Probod.Agents.TrackerMapping.MaxTokens)
	assert.Empty(t, cfg.Probod.Agents.TrackerEnrichment.Provider)
	assert.Empty(t, cfg.Probod.Agents.TrackerEnrichment.ModelName)
	assert.Nil(t, cfg.Probod.Agents.TrackerEnrichment.Temperature)
	assert.Equal(t, new(32768), cfg.Probod.Agents.TrackerEnrichment.MaxTokens)
	assert.Equal(t, new(32768), cfg.Probod.Agents.CommonThirdPartyEnrichment.MaxTokens)

	// Tracker worker tuning — defaults
	assert.Equal(t, 10, cfg.Probod.TrackerMappingWorker.Interval)
	assert.Equal(t, 3, cfg.Probod.TrackerMappingWorker.MaxConcurrency)
	assert.Equal(t, 600, cfg.Probod.TrackerMappingWorker.StaleAfter)
	assert.Equal(t, 45, cfg.Probod.TrackerMappingWorker.AgentTimeout)
	assert.Equal(t, 10, cfg.Probod.TrackerMappingWorker.AgentMaxTurns)
	assert.Equal(t, 10, cfg.Probod.CommonPatternEnrichmentWorker.Interval)
	assert.Equal(t, 2, cfg.Probod.CommonPatternEnrichmentWorker.MaxConcurrency)
	assert.Equal(t, 600, cfg.Probod.CommonPatternEnrichmentWorker.StaleAfter)
	assert.Equal(t, 45, cfg.Probod.CommonPatternEnrichmentWorker.AgentTimeout)
	assert.Equal(t, 10, cfg.Probod.CommonPatternEnrichmentWorker.AgentMaxTurns)
	assert.Equal(t, 10, cfg.Probod.CommonThirdPartyEnrichmentWorker.Interval)
	assert.Equal(t, 1, cfg.Probod.CommonThirdPartyEnrichmentWorker.MaxConcurrency)
	assert.Equal(t, 900, cfg.Probod.CommonThirdPartyEnrichmentWorker.StaleAfter)
	assert.Equal(t, 90, cfg.Probod.CommonThirdPartyEnrichmentWorker.AgentTimeout)
	assert.Equal(t, 12, cfg.Probod.CommonThirdPartyEnrichmentWorker.AgentMaxTurns)
	assert.Equal(t, 0.7, cfg.Probod.CommonThirdPartyEnrichmentWorker.ConfidenceThreshold)
	assert.Equal(t, 3, cfg.Probod.CommonThirdPartyEnrichmentWorker.MaxAttempts)
	assert.Equal(t, 10, cfg.Probod.ThirdPartyVetting.Interval)
	assert.Equal(t, 1500, cfg.Probod.ThirdPartyVetting.StaleAfter)
	assert.Equal(t, 1, cfg.Probod.ThirdPartyVetting.MaxConcurrency)

	// Custom domains config
	assert.Equal(t, 3600, cfg.Probod.CustomDomains.RenewalInterval)
	assert.Equal(t, 30, cfg.Probod.CustomDomains.ProvisionInterval)
	assert.Equal(t, "custom.getprobo.com", cfg.Probod.CustomDomains.CnameTarget)
	assert.Empty(t, cfg.Probod.CustomDomains.ResolverAddr)
	assert.Empty(t, cfg.Probod.CustomDomains.ACME.Directory)
	assert.Empty(t, cfg.Probod.CustomDomains.ACME.Email)
	assert.Empty(t, cfg.Probod.CustomDomains.ACME.KeyType)

	// SCIM bridge config
	assert.Equal(t, 900, cfg.Probod.SCIMBridge.SyncInterval)
	assert.Equal(t, 30, cfg.Probod.SCIMBridge.PollInterval)

	// ESign config
	assert.Empty(t, cfg.Probod.ESign.TSAURL)

	// Branding
	assert.True(t, cfg.Probod.Branding)

	// Cookie banner
	assert.Equal(t, 4095, cfg.Probod.CookieBanner.TCFCMPID)

	// Faro stays off unless the operator turns it on.
	assert.False(t, cfg.Probod.Faro.Enabled)
	assert.Empty(t, cfg.Probod.Faro.CollectorURL)
	assert.Empty(t, cfg.Probod.Faro.APIKey)

	// No connectors by default
	assert.Empty(t, cfg.Probod.Connectors)
}

func TestBuilder_Build_CustomValues(t *testing.T) {
	env := requiredEnv()
	// Unit
	env["PROBOD_METRICS_ADDR"] = "0.0.0.0:9090"
	env["PROBOD_TRACING_ENABLED"] = "false"
	env["PROBOD_TRACING_ADDR"] = "jaeger:4317"
	env["PROBOD_TRACING_MAX_BATCH_SIZE"] = "1024"
	// Probod
	env["PROBOD_BASE_URL"] = "https://app.example.com"
	env["PROBOD_CHROME_DP_ADDR"] = "chrome:9222"
	// API
	env["PROBOD_API_ADDR"] = "0.0.0.0:8080"
	env["PROBOD_API_CORS_ALLOWED_ORIGINS"] = "https://app.example.com,https://admin.example.com"
	env["PROBOD_API_PROXY_PROTOCOL_TRUSTED_PROXIES"] = "10.0.0.1,10.0.0.2"
	env["PROBOD_API_GRAPHQL_PARSER_TOKEN_LIMIT"] = "20000"
	env["PROBOD_API_GRAPHQL_COMPLEXITY_LIMIT"] = "5000"
	env["PROBOD_API_GRAPHQL_QUERY_CACHE_SIZE"] = "2000"
	env["PROBOD_API_GRAPHQL_DISABLE_SUGGESTION"] = "false"
	env["PROBOD_API_RATE_LIMIT"] = `{"default":{"limit":30,"window":60},"magic-link":{"limit":5,"window":60}}`
	env["PROBOD_API_GRAPHQL_RATE_LIMIT"] = `{"default":{"limit":20,"window":60},"signUp":{"limit":4,"window":15}}`
	// PG
	env["PROBOD_PG_ADDR"] = "postgres.example.com:5432"
	env["PROBOD_PG_USERNAME"] = "probo"
	env["PROBOD_PG_PASSWORD"] = "secret123"
	env["PROBOD_PG_DATABASE"] = "probo_prod"
	env["PROBOD_PG_POOL_SIZE"] = "200"
	env["PROBOD_PG_MIN_POOL_SIZE"] = "25"
	env["PROBOD_PG_MAX_CONN_IDLE_TIME_SECONDS"] = "900"
	env["PROBOD_PG_MAX_CONN_LIFETIME_SECONDS"] = "7200"
	env["PROBOD_PG_MAX_CONN_LIFETIME_JITTER_SECONDS"] = "600"
	env["PROBOD_PG_HEALTH_CHECK_PERIOD_SECONDS"] = "30"
	env["PROBOD_PG_DEBUG"] = "true"
	// Auth
	env["PROBOD_AUTH_DISABLE_SIGNUP"] = "true"
	env["PROBOD_AUTH_INVITATION_TOKEN_VALIDITY"] = "7200"
	env["PROBOD_AUTH_PASSWORD_RESET_TOKEN_VALIDITY"] = "1800"
	env["PROBOD_AUTH_MAGIC_LINK_TOKEN_VALIDITY"] = "600"
	env["PROBOD_AUTH_EMAIL_CONFIRMATION_TOKEN_VALIDITY"] = "43200"
	env["PROBOD_AUTH_COOKIE_DOMAIN"] = ".example.com"
	env["PROBOD_AUTH_COOKIE_DURATION"] = "48"
	env["PROBOD_AUTH_COOKIE_SAMESITE"] = "strict"
	// SAML
	env["PROBOD_SAML_DOMAIN_VERIFICATION_INTERVAL_SECONDS"] = "120"
	env["PROBOD_SAML_DOMAIN_VERIFICATION_RESOLVER_ADDR"] = "1.1.1.1:53"
	// Trust center
	env["PROBOD_TRUST_CENTER_HTTP_ADDR"] = ":8080"
	env["PROBOD_TRUST_CENTER_HTTPS_ADDR"] = ":8443"
	env["PROBOD_TRUST_CENTER_BASE_DOMAIN"] = "probopage.example.com"
	env["PROBOD_TRUST_CENTER_TLS_MODE"] = "external"
	env["PROBOD_TRUST_CENTER_PROXY_PROTOCOL_TRUSTED_PROXIES"] = "10.0.1.1,10.0.1.2"
	// AWS
	env["PROBOD_AWS_REGION"] = "eu-west-1"
	env["PROBOD_AWS_BUCKET"] = "probo-files"
	env["PROBOD_AWS_ACCESS_KEY_ID"] = "AKIAIOSFODNN7EXAMPLE"
	env["PROBOD_AWS_SECRET_ACCESS_KEY"] = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
	env["PROBOD_AWS_ENDPOINT"] = "https://s3.example.com"
	env["PROBOD_AWS_USE_PATH_STYLE"] = "true"
	// Notifications
	env["PROBOD_WEBHOOK_SENDER_INTERVAL"] = "10"
	env["PROBOD_WEBHOOK_REQUEST_TIMEOUT"] = "20"
	env["PROBOD_WEBHOOK_CACHE_TTL"] = "3600"
	env["PROBOD_WEBHOOK_STALE_AFTER"] = "600"
	env["PROBOD_WEBHOOK_RETRY_BASE"] = "60"
	env["PROBOD_WEBHOOK_RETRY_MAX"] = "7200"
	env["PROBOD_WEBHOOK_MAX_CONCURRENCY"] = "8"
	env["PROBOD_CONNECTOR_SLACK_SIGNING_SECRET"] = "slack-signing-secret"
	env["PROBOD_FEEDBACK_URL"] = "https://example.com/feedback"
	env["PROBOD_NOTIFICATION_EMAIL_INTERVAL"] = "120"
	env["PROBOD_TASK_RECURRENCE_INTERVAL"] = "600"
	env["PROBOD_TASK_DUE_INTERVAL"] = "240"
	env["PROBOD_AUDIT_LOG_RETENTION_INTERVAL"] = "120"
	env["PROBOD_AUDIT_LOG_RETENTION"] = "3600"
	env["PROBOD_NOTIFICATION_EMAIL_DEBOUNCE_DELAY"] = "60"
	env["PROBOD_NOTIFICATION_EMAIL_REMINDER_INTERVAL"] = "43200"
	env["PROBOD_NOTIFICATION_WEEKLY_WEEKDAY"] = "3"
	env["PROBOD_NOTIFICATION_WEEKLY_HOUR"] = "9"
	// Firecrawl
	env["PROBOD_FIRECRAWL_API_KEY"] = "fc-test-key"
	// Agents — providers
	env["PROBOD_OPENAI_API_KEY"] = "sk-test-key"
	env["PROBOD_ANTHROPIC_API_KEY"] = "sk-ant-test-key"
	env["PROBOD_OPENAI_BASE_URL"] = "https://example.openai.azure.com/openai/v1/"
	env["PROBOD_ANTHROPIC_BASE_URL"] = "https://llm-gateway.example.com/anthropic"
	// Agents — default
	env["PROBOD_AGENT_DEFAULT_PROVIDER"] = "openai"
	env["PROBOD_AGENT_DEFAULT_MODEL_NAME"] = "gpt-4-turbo"
	env["PROBOD_AGENT_DEFAULT_TEMPERATURE"] = "0.5"
	env["PROBOD_AGENT_DEFAULT_MAX_TOKENS"] = "8192"
	// Agents — evidence-describer override
	env["PROBOD_AGENT_EVIDENCE_DESCRIBER_PROVIDER"] = "anthropic"
	env["PROBOD_AGENT_EVIDENCE_DESCRIBER_MODEL_NAME"] = "claude-sonnet-4-20250514"
	env["PROBOD_AGENT_EVIDENCE_DESCRIBER_TEMPERATURE"] = "0.2"
	env["PROBOD_AGENT_EVIDENCE_DESCRIBER_MAX_TOKENS"] = "4096"
	// Agents — third-party-vetter override
	env["PROBOD_AGENT_THIRD_PARTY_VETTER_PROVIDER"] = "openai"
	env["PROBOD_AGENT_THIRD_PARTY_VETTER_MODEL_NAME"] = "gpt-4o"
	env["PROBOD_AGENT_THIRD_PARTY_VETTER_TEMPERATURE"] = "0.3"
	env["PROBOD_AGENT_THIRD_PARTY_VETTER_MAX_TOKENS"] = "8192"
	// Agents — tracker-mapping override
	env["PROBOD_AGENT_TRACKER_MAPPING_PROVIDER"] = "openai"
	env["PROBOD_AGENT_TRACKER_MAPPING_MODEL_NAME"] = "gpt-4o-mini"
	env["PROBOD_AGENT_TRACKER_MAPPING_TEMPERATURE"] = "0.1"
	env["PROBOD_AGENT_TRACKER_MAPPING_MAX_TOKENS"] = "1024"
	// Agents — tracker-enrichment override
	env["PROBOD_AGENT_TRACKER_ENRICHMENT_PROVIDER"] = "openai"
	env["PROBOD_AGENT_TRACKER_ENRICHMENT_MODEL_NAME"] = "gpt-4o"
	env["PROBOD_AGENT_TRACKER_ENRICHMENT_TEMPERATURE"] = "0.2"
	env["PROBOD_AGENT_TRACKER_ENRICHMENT_MAX_TOKENS"] = "2048"
	// Tracker worker tuning override
	env["PROBOD_TRACKER_MAPPING_INTERVAL"] = "20"
	env["PROBOD_TRACKER_MAPPING_MAX_CONCURRENCY"] = "5"
	env["PROBOD_TRACKER_MAPPING_STALE_AFTER"] = "1200"
	env["PROBOD_TRACKER_MAPPING_AGENT_TIMEOUT"] = "30"
	env["PROBOD_TRACKER_MAPPING_AGENT_MAX_TURNS"] = "6"
	env["PROBOD_COMMON_PATTERN_ENRICHMENT_INTERVAL"] = "15"
	env["PROBOD_COMMON_PATTERN_ENRICHMENT_MAX_CONCURRENCY"] = "4"
	env["PROBOD_COMMON_PATTERN_ENRICHMENT_STALE_AFTER"] = "900"
	env["PROBOD_COMMON_PATTERN_ENRICHMENT_AGENT_TIMEOUT"] = "50"
	env["PROBOD_COMMON_PATTERN_ENRICHMENT_AGENT_MAX_TURNS"] = "5"
	// Common third party enrichment agent + worker tuning override
	env["PROBOD_AGENT_COMMON_THIRD_PARTY_ENRICHMENT_PROVIDER"] = "openai"
	env["PROBOD_AGENT_COMMON_THIRD_PARTY_ENRICHMENT_MODEL_NAME"] = "gpt-4o"
	env["PROBOD_AGENT_COMMON_THIRD_PARTY_ENRICHMENT_MAX_TOKENS"] = "16384"
	env["PROBOD_COMMON_THIRD_PARTY_ENRICHMENT_INTERVAL"] = "25"
	env["PROBOD_COMMON_THIRD_PARTY_ENRICHMENT_MAX_CONCURRENCY"] = "2"
	env["PROBOD_COMMON_THIRD_PARTY_ENRICHMENT_STALE_AFTER"] = "1200"
	env["PROBOD_COMMON_THIRD_PARTY_ENRICHMENT_AGENT_TIMEOUT"] = "120"
	env["PROBOD_COMMON_THIRD_PARTY_ENRICHMENT_AGENT_MAX_TURNS"] = "8"
	env["PROBOD_COMMON_THIRD_PARTY_ENRICHMENT_CONFIDENCE_THRESHOLD"] = "0.85"
	env["PROBOD_COMMON_THIRD_PARTY_ENRICHMENT_MAX_ATTEMPTS"] = "5"
	env["PROBOD_THIRD_PARTY_VETTING_INTERVAL"] = "15"
	env["PROBOD_THIRD_PARTY_VETTING_STALE_AFTER"] = "1800"
	env["PROBOD_THIRD_PARTY_VETTING_MAX_CONCURRENCY"] = "2"
	// Custom domains
	env["PROBOD_CUSTOM_DOMAINS_RESOLVER_ADDR"] = "1.1.1.1:53"
	env["PROBOD_ACME_ACCOUNT_KEY"] = testECKeyPEM()
	// SCIM bridge
	env["PROBOD_SCIM_BRIDGE_SYNC_INTERVAL"] = "1800"
	env["PROBOD_SCIM_BRIDGE_POLL_INTERVAL"] = "60"
	// ESign
	env["PROBOD_ESIGN_TSA_URL"] = "http://custom.tsa.example.com"
	// Branding
	env["PROBOD_BRANDING"] = "false"
	// Cookie banner
	env["PROBOD_COOKIE_BANNER_TCF_CMP_ID"] = "123"
	// Faro
	env["PROBOD_FARO_ENABLED"] = "true"
	env["PROBOD_FARO_COLLECTOR_URL"] = "https://collector.example.com/collect"
	env["PROBOD_FARO_API_KEY"] = "faro-api-key"
	// Slackbot
	env["PROBOD_SLACKBOT_ENABLED"] = "true"
	env["PROBOD_SLACKBOT_SIGNING_SECRET"] = "slackbot-signing-secret"
	env["PROBOD_SLACKBOT_CLIENT_ID"] = "slackbot-client-id"
	env["PROBOD_SLACKBOT_CLIENT_SECRET"] = "slackbot-client-secret"
	env["PROBOD_SLACKBOT_REDIRECT_URI"] = "https://console.example.com/api/console/v1/slackbot/install/complete"
	env["PROBOD_AGENT_SLACKBOT_PROVIDER"] = "openai"
	env["PROBOD_AGENT_SLACKBOT_MODEL_NAME"] = "gpt-4o-mini"
	env["PROBOD_AGENT_SLACKBOT_MAX_TOKENS"] = "2048"

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	// Unit
	assert.Equal(t, "0.0.0.0:9090", cfg.Unit.Metrics.Addr)
	assert.False(t, cfg.Unit.Tracing.Enabled)
	assert.Equal(t, "jaeger:4317", cfg.Unit.Tracing.Addr)
	assert.Equal(t, 1024, cfg.Unit.Tracing.MaxBatchSize)
	// Probod
	assert.Equal(t, "https://app.example.com", cfg.Probod.BaseURL)
	assert.Equal(t, "chrome:9222", cfg.Probod.ChromeDPAddr)
	// API
	assert.Equal(t, "0.0.0.0:8080", cfg.Probod.Api.Addr)
	assert.Equal(t, []string{"10.0.0.1", "10.0.0.2"}, cfg.Probod.Api.ProxyProtocol.TrustedProxies)
	assert.Equal(t, []string{"https://app.example.com", "https://admin.example.com"}, cfg.Probod.Api.Cors.AllowedOrigins)
	assert.Equal(t, 20000, cfg.Probod.Api.GraphQL.ParserTokenLimit)
	assert.Equal(t, 5000, cfg.Probod.Api.GraphQL.ComplexityLimit)
	assert.Equal(t, 2000, cfg.Probod.Api.GraphQL.QueryCacheSize)
	assert.False(t, cfg.Probod.Api.GraphQL.DisableSuggestion)
	assert.Equal(t, probodconfig.RateLimitBudget{Limit: 30, Window: 60}, cfg.Probod.Api.RateLimit.Default)
	assert.Equal(t, map[string]probodconfig.RateLimitBudget{
		"magic-link": {Limit: 5, Window: 60},
	}, cfg.Probod.Api.RateLimit.Budgets)
	assert.Equal(t, probodconfig.GraphQLRateLimitBudget{Limit: 20, Window: 60}, cfg.Probod.Api.GraphQL.RateLimit.Default)
	assert.Equal(t, map[string]probodconfig.GraphQLRateLimitBudget{
		"signUp": {Limit: 4, Window: 15},
	}, cfg.Probod.Api.GraphQL.RateLimit.Budgets)
	// PG
	assert.Equal(t, "postgres.example.com:5432", cfg.Probod.Pg.Addr)
	assert.Equal(t, "probo", cfg.Probod.Pg.Username)
	assert.Equal(t, "secret123", cfg.Probod.Pg.Password)
	assert.Equal(t, "probo_prod", cfg.Probod.Pg.Database)
	assert.Equal(t, int32(200), cfg.Probod.Pg.PoolSize)
	assert.Equal(t, int32(25), cfg.Probod.Pg.MinPoolSize)
	assert.Equal(t, 900, cfg.Probod.Pg.MaxConnIdleTimeSeconds)
	assert.Equal(t, 7200, cfg.Probod.Pg.MaxConnLifetimeSeconds)
	assert.Equal(t, 600, cfg.Probod.Pg.MaxConnLifetimeJitterSeconds)
	assert.Equal(t, 30, cfg.Probod.Pg.HealthCheckPeriodSeconds)
	assert.True(t, cfg.Probod.Pg.Debug)
	// Auth
	assert.True(t, cfg.Probod.Auth.DisableSignup)
	assert.Equal(t, 7200, cfg.Probod.Auth.InvitationConfirmationTokenValidity)
	assert.Equal(t, 1800, cfg.Probod.Auth.PasswordResetTokenValidity)
	assert.Equal(t, 600, cfg.Probod.Auth.MagicLinkTokenValidity)
	assert.Equal(t, 43200, cfg.Probod.Auth.EmailConfirmationTokenValidity)
	assert.Equal(t, ".example.com", cfg.Probod.Auth.Cookie.Domain)
	assert.Equal(t, 48, cfg.Probod.Auth.Cookie.Duration)
	assert.Equal(t, probodconfig.CookieSameSiteStrict, cfg.Probod.Auth.Cookie.SameSite)
	// SAML
	assert.Equal(t, 120, cfg.Probod.Auth.SAML.DomainVerificationIntervalSeconds)
	assert.Equal(t, "1.1.1.1:53", cfg.Probod.Auth.SAML.DomainVerificationResolverAddr)
	// Trust center
	assert.Equal(t, ":8080", cfg.Probod.CompliancePortal.HTTPAddr)
	assert.Equal(t, ":8443", cfg.Probod.CompliancePortal.HTTPSAddr)
	assert.Equal(t, "probopage.example.com", cfg.Probod.CompliancePortal.BaseDomain)
	assert.Equal(t, probodconfig.CompliancePortalTLSModeExternal, cfg.Probod.CompliancePortal.TLSMode)
	assert.Equal(t, []string{"10.0.1.1", "10.0.1.2"}, cfg.Probod.CompliancePortal.ProxyProtocol.TrustedProxies)
	// AWS
	assert.Equal(t, "eu-west-1", cfg.Probod.AWS.Region)
	assert.Equal(t, "probo-files", cfg.Probod.AWS.Bucket)
	assert.Equal(t, "AKIAIOSFODNN7EXAMPLE", cfg.Probod.AWS.AccessKeyID)
	assert.Equal(t, "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", cfg.Probod.AWS.SecretAccessKey)
	assert.Equal(t, "https://s3.example.com", cfg.Probod.AWS.Endpoint)
	assert.True(t, cfg.Probod.AWS.UsePathStyle)
	// Notifications
	assert.Equal(t, "slack-signing-secret", cfg.Probod.Notifications.Slack.SigningSecret)
	assert.Equal(t, "https://example.com/feedback", cfg.Probod.Notifications.FeedbackURL)
	assert.Equal(t, 10, cfg.Probod.Notifications.Webhook.SenderInterval)
	assert.Equal(t, 20, cfg.Probod.Notifications.Webhook.RequestTimeout)
	assert.Equal(t, 3600, cfg.Probod.Notifications.Webhook.CacheTTL)
	assert.Equal(t, 600, cfg.Probod.Notifications.Webhook.StaleAfter)
	assert.Equal(t, 60, cfg.Probod.Notifications.Webhook.RetryBase)
	assert.Equal(t, 7200, cfg.Probod.Notifications.Webhook.RetryMax)
	assert.Equal(t, 8, cfg.Probod.Notifications.Webhook.MaxConcurrency)
	assert.Equal(t, 120, cfg.Probod.Notifications.Email.Interval)
	assert.Equal(t, 600, cfg.Probod.TaskRecurrence.Interval)
	assert.Equal(t, 240, cfg.Probod.TaskDue.Interval)
	assert.Equal(t, 120, cfg.Probod.AuditLogRetention.Interval)
	assert.Equal(t, 3600, cfg.Probod.AuditLogRetention.Retention)
	assert.Equal(t, 60, cfg.Probod.Notifications.Email.DebounceDelay)
	assert.Equal(t, 43200, cfg.Probod.Notifications.Email.ReminderInterval)
	assert.Equal(t, 3, cfg.Probod.Notifications.Weekly.Weekday)
	assert.Equal(t, 9, cfg.Probod.Notifications.Weekly.Hour)
	// Agents tools — Firecrawl
	assert.Equal(t, "fc-test-key", cfg.Probod.Agents.Tools.FirecrawlAPIKey)
	// Agents — providers
	assert.Equal(t, "openai", cfg.Probod.Agents.Providers["openai"].Type)
	assert.Equal(t, "sk-test-key", cfg.Probod.Agents.Providers["openai"].APIKey)
	assert.Equal(t, "anthropic", cfg.Probod.Agents.Providers["anthropic"].Type)
	assert.Equal(t, "sk-ant-test-key", cfg.Probod.Agents.Providers["anthropic"].APIKey)
	assert.Equal(t, "https://example.openai.azure.com/openai/v1/", cfg.Probod.Agents.Providers["openai"].BaseURL)
	assert.Equal(t, "https://llm-gateway.example.com/anthropic", cfg.Probod.Agents.Providers["anthropic"].BaseURL)
	// Agents — default
	assert.Equal(t, "openai", cfg.Probod.Agents.Default.Provider)
	assert.Equal(t, "gpt-4-turbo", cfg.Probod.Agents.Default.ModelName)
	assert.Equal(t, new(0.5), cfg.Probod.Agents.Default.Temperature)
	assert.Equal(t, new(8192), cfg.Probod.Agents.Default.MaxTokens)
	// Agents — probo inherits default (no overrides set)
	assert.Empty(t, cfg.Probod.Agents.Probo.Provider)
	assert.Empty(t, cfg.Probod.Agents.Probo.ModelName)
	// Agents — evidence-describer overrides
	assert.Equal(t, "anthropic", cfg.Probod.Agents.EvidenceDescriber.Provider)
	assert.Equal(t, "claude-sonnet-4-20250514", cfg.Probod.Agents.EvidenceDescriber.ModelName)
	assert.Equal(t, new(0.2), cfg.Probod.Agents.EvidenceDescriber.Temperature)
	assert.Equal(t, new(4096), cfg.Probod.Agents.EvidenceDescriber.MaxTokens)
	// Agents — third-party-vetter overrides
	assert.Equal(t, "openai", cfg.Probod.Agents.ThirdPartyVetter.Provider)
	assert.Equal(t, "gpt-4o", cfg.Probod.Agents.ThirdPartyVetter.ModelName)
	assert.Equal(t, new(0.3), cfg.Probod.Agents.ThirdPartyVetter.Temperature)
	assert.Equal(t, new(8192), cfg.Probod.Agents.ThirdPartyVetter.MaxTokens)
	// Agents — tracker-mapping overrides
	assert.Equal(t, "openai", cfg.Probod.Agents.TrackerMapping.Provider)
	assert.Equal(t, "gpt-4o-mini", cfg.Probod.Agents.TrackerMapping.ModelName)
	assert.Equal(t, new(0.1), cfg.Probod.Agents.TrackerMapping.Temperature)
	assert.Equal(t, new(1024), cfg.Probod.Agents.TrackerMapping.MaxTokens)
	// Agents — tracker-enrichment overrides
	assert.Equal(t, "openai", cfg.Probod.Agents.TrackerEnrichment.Provider)
	assert.Equal(t, "gpt-4o", cfg.Probod.Agents.TrackerEnrichment.ModelName)
	assert.Equal(t, new(0.2), cfg.Probod.Agents.TrackerEnrichment.Temperature)
	assert.Equal(t, new(2048), cfg.Probod.Agents.TrackerEnrichment.MaxTokens)
	// Tracker worker tuning — overrides
	assert.Equal(t, 20, cfg.Probod.TrackerMappingWorker.Interval)
	assert.Equal(t, 5, cfg.Probod.TrackerMappingWorker.MaxConcurrency)
	assert.Equal(t, 1200, cfg.Probod.TrackerMappingWorker.StaleAfter)
	assert.Equal(t, 30, cfg.Probod.TrackerMappingWorker.AgentTimeout)
	assert.Equal(t, 6, cfg.Probod.TrackerMappingWorker.AgentMaxTurns)
	assert.Equal(t, 15, cfg.Probod.CommonPatternEnrichmentWorker.Interval)
	assert.Equal(t, 4, cfg.Probod.CommonPatternEnrichmentWorker.MaxConcurrency)
	assert.Equal(t, 900, cfg.Probod.CommonPatternEnrichmentWorker.StaleAfter)
	assert.Equal(t, 50, cfg.Probod.CommonPatternEnrichmentWorker.AgentTimeout)
	assert.Equal(t, 5, cfg.Probod.CommonPatternEnrichmentWorker.AgentMaxTurns)
	assert.Equal(t, "openai", cfg.Probod.Agents.CommonThirdPartyEnrichment.Provider)
	assert.Equal(t, "gpt-4o", cfg.Probod.Agents.CommonThirdPartyEnrichment.ModelName)
	require.NotNil(t, cfg.Probod.Agents.CommonThirdPartyEnrichment.MaxTokens)
	assert.Equal(t, 16384, *cfg.Probod.Agents.CommonThirdPartyEnrichment.MaxTokens)
	assert.Equal(t, 25, cfg.Probod.CommonThirdPartyEnrichmentWorker.Interval)
	assert.Equal(t, 2, cfg.Probod.CommonThirdPartyEnrichmentWorker.MaxConcurrency)
	assert.Equal(t, 1200, cfg.Probod.CommonThirdPartyEnrichmentWorker.StaleAfter)
	assert.Equal(t, 120, cfg.Probod.CommonThirdPartyEnrichmentWorker.AgentTimeout)
	assert.Equal(t, 8, cfg.Probod.CommonThirdPartyEnrichmentWorker.AgentMaxTurns)
	assert.Equal(t, 0.85, cfg.Probod.CommonThirdPartyEnrichmentWorker.ConfidenceThreshold)
	assert.Equal(t, 5, cfg.Probod.CommonThirdPartyEnrichmentWorker.MaxAttempts)
	assert.Equal(t, 15, cfg.Probod.ThirdPartyVetting.Interval)
	assert.Equal(t, 1800, cfg.Probod.ThirdPartyVetting.StaleAfter)
	assert.Equal(t, 2, cfg.Probod.ThirdPartyVetting.MaxConcurrency)
	// Custom domains
	assert.Equal(t, "1.1.1.1:53", cfg.Probod.CustomDomains.ResolverAddr)
	assert.Equal(t, testECKeyPEM(), cfg.Probod.CustomDomains.ACME.AccountKey.PEM())
	// SCIM bridge
	assert.Equal(t, 1800, cfg.Probod.SCIMBridge.SyncInterval)
	assert.Equal(t, 60, cfg.Probod.SCIMBridge.PollInterval)
	// ESign
	assert.Equal(t, "http://custom.tsa.example.com", cfg.Probod.ESign.TSAURL)
	// Branding
	assert.False(t, cfg.Probod.Branding)
	// Cookie banner
	assert.Equal(t, 123, cfg.Probod.CookieBanner.TCFCMPID)
	// Slackbot
	assert.True(t, cfg.Probod.Faro.Enabled)
	assert.Equal(t, "https://collector.example.com/collect", cfg.Probod.Faro.CollectorURL)
	assert.Equal(t, "faro-api-key", cfg.Probod.Faro.APIKey)
	assert.True(t, cfg.Probod.Slackbot.Enabled)
	assert.Equal(t, "slackbot-signing-secret", cfg.Probod.Slackbot.SigningSecret)
	assert.Equal(t, "slackbot-client-id", cfg.Probod.Slackbot.ClientID)
	assert.Equal(t, "slackbot-client-secret", cfg.Probod.Slackbot.ClientSecret)
	assert.Equal(t, "https://console.example.com/api/console/v1/slackbot/install/complete", cfg.Probod.Slackbot.RedirectURI)
	assert.Equal(t, "openai", cfg.Probod.Agents.Slackbot.Provider)
	assert.Equal(t, "gpt-4o-mini", cfg.Probod.Agents.Slackbot.ModelName)
	require.NotNil(t, cfg.Probod.Agents.Slackbot.MaxTokens)
	assert.Equal(t, 2048, *cfg.Probod.Agents.Slackbot.MaxTokens)
}

func TestBuilder_Build_GoogleWorkspaceConnector(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_CONNECTOR_GOOGLE_WORKSPACE_CLIENT_ID"] = "gw-client-id"
	env["PROBOD_CONNECTOR_GOOGLE_WORKSPACE_CLIENT_SECRET"] = "gw-client-secret"

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	require.Len(t, cfg.Probod.Connectors, 1)
	connector := cfg.Probod.Connectors[0]
	assert.Equal(t, "GOOGLE_WORKSPACE", connector.Provider)
	assert.Equal(t, "oauth2", string(connector.Protocol))
	rawConfig := connector.RawConfig.(probodconfig.ConnectorConfigOAuth2)
	assert.Equal(t, "gw-client-id", rawConfig.ClientID)
	assert.Equal(t, "gw-client-secret", rawConfig.ClientSecret)
}

func TestBuilder_Build_GitHubAppConnector(t *testing.T) {
	t.Parallel()

	env := requiredEnv()
	env["PROBOD_CONNECTOR_GITHUB_APP_ID"] = "123456"
	env["PROBOD_CONNECTOR_GITHUB_APP_CLIENT_ID"] = "Iv1.example"
	env["PROBOD_CONNECTOR_GITHUB_APP_CLIENT_SECRET"] = "client-secret"
	env["PROBOD_CONNECTOR_GITHUB_APP_SLUG"] = "probo"
	env["PROBOD_CONNECTOR_GITHUB_APP_PRIVATE_KEY"] = "private-key"

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	require.Len(t, cfg.Probod.Connectors, 1)
	c := cfg.Probod.Connectors[0]
	assert.Equal(t, "GITHUB", c.Provider)
	assert.Equal(t, connectorprotocol.ProtocolGitHubApp, c.Protocol)

	raw := c.RawConfig.(probodconfig.ConnectorConfigGitHubApp)
	assert.Equal(t, "123456", raw.AppID)
	assert.Equal(t, "Iv1.example", raw.ClientID)
	assert.Equal(t, "client-secret", raw.ClientSecret)
	assert.Equal(t, "probo", raw.Slug)
	assert.Equal(t, "private-key", raw.PrivateKey)
}

func TestBuilder_Build_Microsoft365Connector(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_CONNECTOR_MICROSOFT_365_CLIENT_ID"] = "ms365-client-id"
	env["PROBOD_CONNECTOR_MICROSOFT_365_CLIENT_SECRET"] = "ms365-client-secret"

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	require.Len(t, cfg.Probod.Connectors, 1)
	connector := cfg.Probod.Connectors[0]
	assert.Equal(t, "MICROSOFT_365", connector.Provider)
	assert.Equal(t, "oauth2", string(connector.Protocol))
	rawConfig := connector.RawConfig.(probodconfig.ConnectorConfigOAuth2)
	assert.Equal(t, "ms365-client-id", rawConfig.ClientID)
	assert.Equal(t, "ms365-client-secret", rawConfig.ClientSecret)
}

func TestBuilder_Build_AccessReviewConnectors(t *testing.T) {
	// All non-Vercel access-review providers added by this PR. Vercel
	// has its own dedicated test because it carries an additional
	// CONNECTOR_VERCEL_INTEGRATION_SLUG env var.
	providers := []string{
		"GITLAB", "BITBUCKET", "HEROKU", "PAGERDUTY",
		"ASANA", "NETLIFY", "CLICKUP", "MONDAY", "DATADOG",
		"ZENDESK", "LINEAR", "GOOGLE_ANALYTICS", "SQUARE", "FRONT",
		"CAL_COM", "CALENDLY", "ATTIO",
		"OVHCLOUD", "OVHCLOUD_US",
		"PLANETSCALE",
	}

	env := requiredEnv()
	for _, provider := range providers {
		env["PROBOD_CONNECTOR_"+provider+"_CLIENT_ID"] = strings.ToLower(provider) + "-id"
		env["PROBOD_CONNECTOR_"+provider+"_CLIENT_SECRET"] = strings.ToLower(provider) + "-secret"
	}

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	require.Len(t, cfg.Probod.Connectors, len(providers))

	byProvider := make(map[string]probodconfig.ConnectorConfig, len(cfg.Probod.Connectors))
	for _, c := range cfg.Probod.Connectors {
		byProvider[c.Provider] = c
	}

	for _, provider := range providers {
		c, ok := byProvider[provider]
		require.True(t, ok, "missing %s connector", provider)
		assert.Equal(t, "oauth2", string(c.Protocol))
		raw := c.RawConfig.(probodconfig.ConnectorConfigOAuth2)
		assert.NotEmpty(t, raw.ClientID, "%s client-id", provider)
		assert.NotEmpty(t, raw.ClientSecret, "%s client-secret", provider)
		assert.Empty(t, raw.IntegrationSlug, "%s should not carry integration-slug", provider)
	}
}

func TestBuilder_Build_OVHcloudConnector(t *testing.T) {
	t.Run("one connector per configured region", func(t *testing.T) {
		env := requiredEnv()
		env["PROBOD_CONNECTOR_OVHCLOUD_CLIENT_ID"] = "eu-id"
		env["PROBOD_CONNECTOR_OVHCLOUD_CLIENT_SECRET"] = "eu-secret"
		env["PROBOD_CONNECTOR_OVHCLOUD_US_CLIENT_ID"] = "us-id"
		env["PROBOD_CONNECTOR_OVHCLOUD_US_CLIENT_SECRET"] = "us-secret"

		b := NewBuilder(NewResolver(mockEnv(env)))
		b.samlCertificate = "test-cert"
		b.samlPrivateKey = testSigningKeyPEM()

		cfg, err := b.Build()
		require.NoError(t, err)

		require.Len(t, cfg.Probod.Connectors, 2)

		byProvider := map[string]probodconfig.ConnectorConfig{}
		for _, c := range cfg.Probod.Connectors {
			byProvider[c.Provider] = c
		}

		for _, tc := range []struct {
			provider string
			clientID string
			secret   string
		}{
			{"OVHCLOUD", "eu-id", "eu-secret"},
			{"OVHCLOUD_US", "us-id", "us-secret"},
		} {
			c := byProvider[tc.provider]
			assert.Equal(t, "oauth2", string(c.Protocol))
			raw := c.RawConfig.(probodconfig.ConnectorConfigOAuth2)
			assert.Equal(t, tc.clientID, raw.ClientID)
			assert.Equal(t, tc.secret, raw.ClientSecret)
		}
	})

	t.Run("a region without its secret fails validation", func(t *testing.T) {
		env := requiredEnv()
		env["PROBOD_CONNECTOR_OVHCLOUD_US_CLIENT_ID"] = "us-id"

		b := NewBuilder(NewResolver(mockEnv(env)))
		b.samlCertificate = "test-cert"
		b.samlPrivateKey = testSigningKeyPEM()

		_, err := b.Build()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "PROBOD_CONNECTOR_OVHCLOUD_US_CLIENT_SECRET")
	})
}

func TestBuilder_Build_VercelConnector(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_CONNECTOR_VERCEL_CLIENT_ID"] = "vercel-id"
	env["PROBOD_CONNECTOR_VERCEL_CLIENT_SECRET"] = "vercel-secret"
	env["PROBOD_CONNECTOR_VERCEL_INTEGRATION_SLUG"] = "probo-app"

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	require.Len(t, cfg.Probod.Connectors, 1)
	c := cfg.Probod.Connectors[0]
	assert.Equal(t, "VERCEL", c.Provider)
	assert.Equal(t, "oauth2", string(c.Protocol))
	raw := c.RawConfig.(probodconfig.ConnectorConfigOAuth2)
	assert.Equal(t, "vercel-id", raw.ClientID)
	assert.Equal(t, "vercel-secret", raw.ClientSecret)
	assert.Equal(t, "probo-app", raw.IntegrationSlug)
}

func TestBuilder_Build_LinearWebhookSecret(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_CONNECTOR_LINEAR_SYNC_CLIENT_ID"] = "linear-sync-client-id"
	env["PROBOD_CONNECTOR_LINEAR_SYNC_CLIENT_SECRET"] = "linear-sync-client-secret"
	env["PROBOD_CONNECTOR_LINEAR_SYNC_WEBHOOK_SECRET"] = "linear-sync-webhook-secret"

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	require.Len(t, cfg.Probod.Connectors, 1)
	c := cfg.Probod.Connectors[0]
	assert.Equal(t, "LINEAR_SYNC", c.Provider)
	assert.Equal(t, "oauth2", string(c.Protocol))
	raw := c.RawConfig.(probodconfig.ConnectorConfigOAuth2)
	assert.Equal(t, "linear-sync-client-id", raw.ClientID)
	assert.Equal(t, "linear-sync-client-secret", raw.ClientSecret)
	assert.Equal(t, "linear-sync-webhook-secret", cfg.Probod.GetLinearWebhookSecret())
}

func TestBuilder_Build_SlackConnector(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_CONNECTOR_SLACK_CLIENT_ID"] = "slack-client-id"
	env["PROBOD_CONNECTOR_SLACK_CLIENT_SECRET"] = "slack-client-secret"
	env["PROBOD_CONNECTOR_SLACK_SIGNING_SECRET"] = "slack-signing-secret"

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	require.Len(t, cfg.Probod.Connectors, 1)
	connector := cfg.Probod.Connectors[0]
	assert.Equal(t, "SLACK", connector.Provider)
	assert.Equal(t, "oauth2", string(connector.Protocol))
	rawConfig := connector.RawConfig.(probodconfig.ConnectorConfigOAuth2)
	assert.Equal(t, "slack-client-id", rawConfig.ClientID)
	assert.Equal(t, "slack-client-secret", rawConfig.ClientSecret)

	rawSettings := connector.RawSettings.(map[string]any)
	assert.Equal(t, "slack-signing-secret", rawSettings["signing-secret"])
}

func TestBuilder_Build_CrispConnector(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_CONNECTOR_CRISP_PLUGIN_TOKEN"] = "plugin-identifier:plugin-key"
	env["PROBOD_CONNECTOR_CRISP_PLUGIN_ID"] = "e979a1c3-2c41-4e93-a8ed-410ace27318e"

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	require.Len(t, cfg.Probod.Connectors, 1)
	connector := cfg.Probod.Connectors[0]
	assert.Equal(t, "CRISP", connector.Provider)
	assert.Equal(t, "api_key", string(connector.Protocol))
	rawConfig := connector.RawConfig.(probodconfig.ConnectorConfigAPIKey)
	assert.Equal(t, "plugin-identifier:plugin-key", rawConfig.APIKey)
	assert.Equal(t, "e979a1c3-2c41-4e93-a8ed-410ace27318e", rawConfig.ResourceID)
}

func TestBuilder_Build_CrispConnectorAbsentWithoutToken(t *testing.T) {
	// Without the plugin token the connector must not be configured, which
	// is what keeps Crisp deactivated until Crisp validates the plugin.
	b := NewBuilder(NewResolver(mockEnv(requiredEnv())))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	for _, c := range cfg.Probod.Connectors {
		assert.NotEqual(t, "CRISP", c.Provider)
	}
}

func TestBuilder_Build_CrispConnectorAbsentWithoutPluginID(t *testing.T) {
	// The plugin token alone is not enough: the per-website plugin API needs
	// the plugin ID to verify website ownership, so a half-configured Crisp
	// connector stays hidden rather than activating in a broken state.
	env := requiredEnv()
	env["PROBOD_CONNECTOR_CRISP_PLUGIN_TOKEN"] = "plugin-identifier:plugin-key"

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	for _, c := range cfg.Probod.Connectors {
		assert.NotEqual(t, "CRISP", c.Provider)
	}
}

func TestBuilder_Build_SAMLAutoGeneration(t *testing.T) {
	b := NewBuilder(NewResolver(mockEnv(requiredEnv())))

	cfg, err := b.Build()
	require.NoError(t, err)

	assert.Contains(t, cfg.Probod.Auth.SAML.Certificate, "-----BEGIN CERTIFICATE-----")
	assert.Contains(t, cfg.Probod.Auth.SAML.Certificate, "-----END CERTIFICATE-----")
	assert.Contains(t, cfg.Probod.Auth.SAML.PrivateKey.PEM(), "-----BEGIN RSA PRIVATE KEY-----")
	assert.Contains(t, cfg.Probod.Auth.SAML.PrivateKey.PEM(), "-----END RSA PRIVATE KEY-----")
	assert.NotNil(t, cfg.Probod.Auth.SAML.PrivateKey.PrivateKey())
}

func TestBuilder_Build_SAMLFromEnv(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_SAML_CERTIFICATE"] = "env-cert"
	env["PROBOD_SAML_PRIVATE_KEY"] = testOtherSigningKeyPEM()

	b := NewBuilder(NewResolver(mockEnv(env)))

	cfg, err := b.Build()
	require.NoError(t, err)

	assert.Equal(t, "env-cert", cfg.Probod.Auth.SAML.Certificate)
	assert.Equal(t, testOtherSigningKeyPEM(), cfg.Probod.Auth.SAML.PrivateKey.PEM())
}

func TestBuilder_Build_SAMLPreset(t *testing.T) {
	b := NewBuilder(NewResolver(mockEnv(requiredEnv())))
	b.samlCertificate = "preset-cert"
	b.samlPrivateKey = testOtherSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	assert.Equal(t, "preset-cert", cfg.Probod.Auth.SAML.Certificate)
	assert.Equal(t, testOtherSigningKeyPEM(), cfg.Probod.Auth.SAML.PrivateKey.PEM())
}

func TestBuilder_Build_OAuth2Defaults(t *testing.T) {
	b := NewBuilder(NewResolver(mockEnv(requiredEnv())))

	cfg, err := b.Build()
	require.NoError(t, err)

	require.Len(t, cfg.Probod.Auth.OAuth2Server.SigningKeys, 1)
	sk := cfg.Probod.Auth.OAuth2Server.SigningKeys[0]
	assert.Equal(t, testSigningKeyPEM(), sk.PrivateKey.PEM())
	assert.NotNil(t, sk.PrivateKey.PrivateKey())
	assert.Equal(t, "default", sk.KID)
	assert.True(t, sk.Active)

	assert.Equal(t, 3600, cfg.Probod.Auth.OAuth2Server.AccessTokenDuration)
	assert.Equal(t, 2592000, cfg.Probod.Auth.OAuth2Server.RefreshTokenDuration)
	assert.Equal(t, 600, cfg.Probod.Auth.OAuth2Server.AuthorizationCodeDuration)
	assert.Equal(t, 600, cfg.Probod.Auth.OAuth2Server.DeviceCodeDuration)
	assert.Nil(t, cfg.Probod.Auth.OAuth2Server.CIMDAllowedClientIDs)
}

func TestBuilder_Build_OAuth2FromEnv(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_OAUTH2_SERVER_SIGNING_KEY"] = testOtherSigningKeyPEM()
	env["PROBOD_OAUTH2_SERVER_SIGNING_KEY_KID"] = "env-kid"
	env["PROBOD_OAUTH2_SERVER_ACCESS_TOKEN_DURATION"] = "10"
	env["PROBOD_OAUTH2_SERVER_REFRESH_TOKEN_DURATION"] = "20"
	env["PROBOD_OAUTH2_SERVER_AUTHORIZATION_CODE_DURATION"] = "30"
	env["PROBOD_OAUTH2_SERVER_DEVICE_CODE_DURATION"] = "40"
	env["PROBOD_OAUTH2_SERVER_CIMD_ALLOWED_CLIENT_IDS"] = "https://chatgpt.com/oauth/client.json,https://claude.ai/oauth/client.json"

	b := NewBuilder(NewResolver(mockEnv(env)))

	cfg, err := b.Build()
	require.NoError(t, err)

	require.Len(t, cfg.Probod.Auth.OAuth2Server.SigningKeys, 1)
	sk := cfg.Probod.Auth.OAuth2Server.SigningKeys[0]
	assert.Equal(t, testOtherSigningKeyPEM(), sk.PrivateKey.PEM())
	assert.Equal(t, "env-kid", sk.KID)
	assert.True(t, sk.Active)

	assert.Equal(t, 10, cfg.Probod.Auth.OAuth2Server.AccessTokenDuration)
	assert.Equal(t, 20, cfg.Probod.Auth.OAuth2Server.RefreshTokenDuration)
	assert.Equal(t, 30, cfg.Probod.Auth.OAuth2Server.AuthorizationCodeDuration)
	assert.Equal(t, 40, cfg.Probod.Auth.OAuth2Server.DeviceCodeDuration)
	assert.Equal(
		t,
		[]string{
			"https://chatgpt.com/oauth/client.json",
			"https://claude.ai/oauth/client.json",
		},
		cfg.Probod.Auth.OAuth2Server.CIMDAllowedClientIDs,
	)
}

func TestBuilder_Build_OAuth2Preset(t *testing.T) {
	env := requiredEnv()
	delete(env, "OAUTH2_SERVER_SIGNING_KEY")

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.oauth2SigningKey = testOtherSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	require.Len(t, cfg.Probod.Auth.OAuth2Server.SigningKeys, 1)
	assert.Equal(t, testOtherSigningKeyPEM(), cfg.Probod.Auth.OAuth2Server.SigningKeys[0].PrivateKey.PEM())
}

// A key that cannot be decoded fails in probod-bootstrap, rather than at the
// next start of probod.
func TestBuilder_Build_InvalidSigningKey(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_OAUTH2_SERVER_SIGNING_KEY"] = "not-a-pem-key"

	b := NewBuilder(NewResolver(mockEnv(env)))

	_, err := b.Build()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot get OAuth2 server signing key")
}

func TestBuilder_Build_IdentityFederationDisabledByDefault(t *testing.T) {
	b := NewBuilder(NewResolver(mockEnv(requiredEnv())))

	cfg, err := b.Build()
	require.NoError(t, err)

	assert.False(t, cfg.Probod.IdentityFederation.Enabled)
	assert.Empty(t, cfg.Probod.IdentityFederation.IssuerBaseURL)
	assert.Empty(t, cfg.Probod.IdentityFederation.SigningKeys)
	assert.Equal(t, cloudaws.DefaultCloudFormationTemplateURL, cfg.Probod.IdentityFederation.CloudFormationTemplateURL)
	assert.Equal(t, cloudaws.DefaultTerraformModuleSource, cfg.Probod.IdentityFederation.TerraformModuleSource)
	assert.Equal(t, cloudgcp.DefaultTerraformModuleSource, cfg.Probod.IdentityFederation.GCPTerraformModuleSource)
	assert.Equal(t, cloudazure.DefaultTerraformModuleSource, cfg.Probod.IdentityFederation.AzureTerraformModuleSource)
	assert.Empty(t, cfg.Probod.IdentityFederation.AWSEndpoint)
}

func TestBuilder_Build_IdentityFederationInstallArtifactsFromEnv(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_IDENTITY_FEDERATION_CLOUDFORMATION_TEMPLATE_URL"] = "https://example.com/audit-role.yaml"
	env["PROBOD_IDENTITY_FEDERATION_TERRAFORM_MODULE_SOURCE"] = "example/terraform-aws-audit-role"
	env["PROBOD_IDENTITY_FEDERATION_GCP_TERRAFORM_MODULE_SOURCE"] = "example/terraform-gcp-audit-role"
	env["PROBOD_IDENTITY_FEDERATION_AZURE_TERRAFORM_MODULE_SOURCE"] = "example/terraform-azurerm-audit-role"
	env["PROBOD_IDENTITY_FEDERATION_AWS_ENDPOINT"] = "http://127.0.0.1:4566"

	b := NewBuilder(NewResolver(mockEnv(env)))

	cfg, err := b.Build()
	require.NoError(t, err)

	assert.Equal(t, "https://example.com/audit-role.yaml", cfg.Probod.IdentityFederation.CloudFormationTemplateURL)
	assert.Equal(t, "example/terraform-aws-audit-role", cfg.Probod.IdentityFederation.TerraformModuleSource)
	assert.Equal(t, "example/terraform-gcp-audit-role", cfg.Probod.IdentityFederation.GCPTerraformModuleSource)
	assert.Equal(t, "example/terraform-azurerm-audit-role", cfg.Probod.IdentityFederation.AzureTerraformModuleSource)
	assert.Equal(t, "http://127.0.0.1:4566", cfg.Probod.IdentityFederation.AWSEndpoint)
}

func TestBuilder_Build_IdentityFederationDisabledSkipsSigningKey(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_IDENTITY_FEDERATION_ENABLED"] = "false"
	env["PROBOD_IDENTITY_FEDERATION_SIGNING_KEY"] = "unused-identity-federation-key"

	b := NewBuilder(NewResolver(mockEnv(env)))

	cfg, err := b.Build()
	require.NoError(t, err)

	assert.False(t, cfg.Probod.IdentityFederation.Enabled)
	assert.Empty(t, cfg.Probod.IdentityFederation.SigningKeys)
}

func TestBuilder_Build_IdentityFederationEnabledFromEnv(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_IDENTITY_FEDERATION_ENABLED"] = "true"
	env["PROBOD_IDENTITY_FEDERATION_ISSUER_BASE_URL"] = "https://proboidentity.com"
	env["PROBOD_IDENTITY_FEDERATION_SIGNING_KEY"] = testSigningKeyPEM()
	env["PROBOD_IDENTITY_FEDERATION_SIGNING_KEY_KID"] = "env-identity-federation-kid"

	b := NewBuilder(NewResolver(mockEnv(env)))

	cfg, err := b.Build()
	require.NoError(t, err)

	assert.True(t, cfg.Probod.IdentityFederation.Enabled)
	assert.Equal(t, "https://proboidentity.com", cfg.Probod.IdentityFederation.IssuerBaseURL)

	require.Len(t, cfg.Probod.IdentityFederation.SigningKeys, 1)
	sk := cfg.Probod.IdentityFederation.SigningKeys[0]
	assert.Equal(t, testSigningKeyPEM(), sk.PrivateKey.PEM())
	assert.NotNil(t, sk.PrivateKey.PrivateKey())
	assert.Equal(t, "env-identity-federation-kid", sk.KID)
	assert.True(t, sk.Active)
}

func TestBuilder_Build_IdentityFederationEnabledDefaultsKID(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_IDENTITY_FEDERATION_ENABLED"] = "true"
	env["PROBOD_IDENTITY_FEDERATION_SIGNING_KEY"] = testSigningKeyPEM()

	b := NewBuilder(NewResolver(mockEnv(env)))

	cfg, err := b.Build()
	require.NoError(t, err)

	require.Len(t, cfg.Probod.IdentityFederation.SigningKeys, 1)
	assert.Equal(t, "default", cfg.Probod.IdentityFederation.SigningKeys[0].KID)
}

func TestBuilder_Build_IdentityFederationEnabledRequiresSigningKey(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_IDENTITY_FEDERATION_ENABLED"] = "true"

	b := NewBuilder(NewResolver(mockEnv(env)))

	_, err := b.Build()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "PROBOD_IDENTITY_FEDERATION_SIGNING_KEY")
}

func TestBuilder_Build_IdentityFederationPreviousSigningKey(t *testing.T) {
	t.Parallel()

	enabledEnv := func() map[string]string {
		env := requiredEnv()
		env["PROBOD_IDENTITY_FEDERATION_ENABLED"] = "true"
		env["PROBOD_IDENTITY_FEDERATION_SIGNING_KEY"] = testSigningKeyPEM()
		env["PROBOD_IDENTITY_FEDERATION_SIGNING_KEY_KID"] = "current"

		return env
	}

	t.Run(
		"retired key stays published as inactive",
		func(t *testing.T) {
			t.Parallel()

			env := enabledEnv()
			env["PROBOD_IDENTITY_FEDERATION_PREVIOUS_SIGNING_KEY"] = testOtherSigningKeyPEM()
			env["PROBOD_IDENTITY_FEDERATION_PREVIOUS_SIGNING_KEY_KID"] = "retired"

			b := NewBuilder(NewResolver(mockEnv(env)))

			cfg, err := b.Build()
			require.NoError(t, err)

			require.Len(t, cfg.Probod.IdentityFederation.SigningKeys, 2)

			active := cfg.Probod.IdentityFederation.SigningKeys[0]
			assert.Equal(t, testSigningKeyPEM(), active.PrivateKey.PEM())
			assert.Equal(t, "current", active.KID)
			assert.True(t, active.Active)

			// Published but never signing: a cloud provider that already cached
			// the key set can still verify a token minted before the rotation.
			retired := cfg.Probod.IdentityFederation.SigningKeys[1]
			assert.Equal(t, testOtherSigningKeyPEM(), retired.PrivateKey.PEM())
			assert.Equal(t, "retired", retired.KID)
			assert.False(t, retired.Active)
		},
	)

	t.Run(
		"omitted leaves a single active key",
		func(t *testing.T) {
			t.Parallel()

			b := NewBuilder(NewResolver(mockEnv(enabledEnv())))

			cfg, err := b.Build()
			require.NoError(t, err)

			require.Len(t, cfg.Probod.IdentityFederation.SigningKeys, 1)
			assert.True(t, cfg.Probod.IdentityFederation.SigningKeys[0].Active)
		},
	)

	t.Run(
		"key without kid",
		func(t *testing.T) {
			t.Parallel()

			env := enabledEnv()
			env["PROBOD_IDENTITY_FEDERATION_PREVIOUS_SIGNING_KEY"] = testOtherSigningKeyPEM()

			b := NewBuilder(NewResolver(mockEnv(env)))

			_, err := b.Build()

			require.Error(t, err)
			assert.Contains(t, err.Error(), "PROBOD_IDENTITY_FEDERATION_PREVIOUS_SIGNING_KEY_KID is required")
		},
	)

	t.Run(
		"kid without key",
		func(t *testing.T) {
			t.Parallel()

			env := enabledEnv()
			env["PROBOD_IDENTITY_FEDERATION_PREVIOUS_SIGNING_KEY_KID"] = "retired"

			b := NewBuilder(NewResolver(mockEnv(env)))

			_, err := b.Build()

			require.Error(t, err)
			assert.Contains(t, err.Error(), "PROBOD_IDENTITY_FEDERATION_PREVIOUS_SIGNING_KEY is required")
		},
	)

	t.Run(
		"kid equal to the active kid",
		func(t *testing.T) {
			t.Parallel()

			env := enabledEnv()
			env["PROBOD_IDENTITY_FEDERATION_PREVIOUS_SIGNING_KEY"] = testOtherSigningKeyPEM()
			env["PROBOD_IDENTITY_FEDERATION_PREVIOUS_SIGNING_KEY_KID"] = "current"

			b := NewBuilder(NewResolver(mockEnv(env)))

			_, err := b.Build()

			require.Error(t, err)
			assert.Contains(t, err.Error(), "must differ from PROBOD_IDENTITY_FEDERATION_SIGNING_KEY_KID")
		},
	)
}

func TestBuilder_Build_PgCABundleFromEnv(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_PG_CA_BUNDLE"] = "test-ca-bundle-content"

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	assert.Equal(t, "test-ca-bundle-content", cfg.Probod.Pg.CACertBundle)
}

func TestBuilder_Build_PgCABundleFromFile(t *testing.T) {
	tmpDir := t.TempDir()
	caFile := filepath.Join(tmpDir, "ca-bundle.pem")
	err := os.WriteFile(caFile, []byte("ca-bundle-from-file"), 0644)
	require.NoError(t, err)

	env := requiredEnv()
	env["PROBOD_PG_CA_BUNDLE_PATH"] = caFile

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	assert.Equal(t, "ca-bundle-from-file", cfg.Probod.Pg.CACertBundle)
}

func TestBuilder_Build_AuthCookieSameSiteInvalid(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_AUTH_COOKIE_SAMESITE"] = "invalid"

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	_, err := b.Build()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "PROBOD_AUTH_COOKIE_SAMESITE")
}

func TestBuilder_Build_AuthCookieSameSiteNoneRequiresSecure(t *testing.T) {
	env := requiredEnv()
	env["PROBOD_AUTH_COOKIE_SAMESITE"] = "none"
	env["PROBOD_AUTH_COOKIE_SECURE"] = "false"

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	_, err := b.Build()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "secure")
}

func TestBuilder_parseOriginsList(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "single origin",
			input: "http://localhost:8080",
			want:  []string{"http://localhost:8080"},
		},
		{
			name:  "multiple origins",
			input: "http://localhost:8080,https://example.com",
			want:  []string{"http://localhost:8080", "https://example.com"},
		},
		{
			name:  "quoted origins",
			input: `"http://localhost:8080","https://example.com"`,
			want:  []string{"http://localhost:8080", "https://example.com"},
		},
		{
			name:  "with spaces",
			input: "http://localhost:8080 , https://example.com",
			want:  []string{"http://localhost:8080", "https://example.com"},
		},
		{
			name:  "empty",
			input: "",
			want:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := NewBuilder(nil)
			got := b.parseOriginsList(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestBuilder_Build_ConnectorEndpointOverrides covers the staging case the
// override exists for: pointing DocuSign at the vendor's demo hosts from the
// deployment's environment, with no code change and no effect on any other
// provider.
func TestBuilder_Build_ConnectorEndpointOverrides(t *testing.T) {
	t.Parallel()

	env := requiredEnv()
	env["PROBOD_CONNECTOR_DOCUSIGN_ENDPOINT_AUTH"] = "https://account-d.docusign.com/oauth/auth"
	env["PROBOD_CONNECTOR_DOCUSIGN_ENDPOINT_TOKEN"] = "https://account-d.docusign.com/oauth/token"
	env["PROBOD_CONNECTOR_DOCUSIGN_ENDPOINT_PROBE"] = "https://account-d.docusign.com/oauth/userinfo"
	env["PROBOD_CONNECTOR_DOCUSIGN_ENDPOINT_IDENTITY"] = "https://account-d.docusign.com/oauth/userinfo"
	env["PROBOD_CONNECTOR_SLACK_ENDPOINT_AUTH"] = "https://auth.slack.test/oauth/v2/authorize"
	env["PROBOD_CONNECTOR_SLACK_ENDPOINT_TOKEN"] = "https://api.slack.test/oauth.v2.access"
	env["PROBOD_CONNECTOR_SLACK_ENDPOINT_API_BASE"] = "https://api.slack.test"

	b := NewBuilder(NewResolver(mockEnv(env)))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	require.Len(t, cfg.Probod.ConnectorEndpoints, 2, "only the configured providers should appear")

	got, ok := cfg.Probod.ConnectorEndpoints["DOCUSIGN"]
	require.True(t, ok)

	assert.Equal(t, "https://account-d.docusign.com/oauth/auth", got.Auth)
	assert.Equal(t, "https://account-d.docusign.com/oauth/token", got.Token)
	assert.Equal(t, "https://account-d.docusign.com/oauth/userinfo", got.Probe)
	assert.Equal(t, "https://account-d.docusign.com/oauth/userinfo", got.Identity)
	assert.Empty(t, got.APIBase, "an unset field must stay empty so the compiled default survives")

	got, ok = cfg.Probod.ConnectorEndpoints["SLACK"]
	require.True(t, ok)

	assert.Equal(t, "https://auth.slack.test/oauth/v2/authorize", got.Auth)
	assert.Equal(t, "https://api.slack.test/oauth.v2.access", got.Token)
	assert.Equal(t, "https://api.slack.test", got.APIBase)
}

// TestBuilder_Build_NoConnectorEndpointOverrides pins the default: a
// deployment that configures nothing emits no override map at all, so every
// connector keeps the endpoints compiled into it.
func TestBuilder_Build_NoConnectorEndpointOverrides(t *testing.T) {
	t.Parallel()

	b := NewBuilder(NewResolver(mockEnv(requiredEnv())))
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	cfg, err := b.Build()
	require.NoError(t, err)

	assert.Empty(t, cfg.Probod.ConnectorEndpoints)
}

// TestBuilder_Build_ConnectorEndpointTypoUnknownProvider pins the fix for a
// typo the operator would otherwise never see: getEnv resolves an unset key
// to "" exactly like a typo'd one, so
// PROBOD_CONNECTOR_GITHBU_ENDPOINT_API_BASE silently did nothing before this
// scan existed, while the operator believed GitHub was repointed.
func TestBuilder_Build_ConnectorEndpointTypoUnknownProvider(t *testing.T) {
	t.Parallel()

	env := requiredEnv()
	env["PROBOD_CONNECTOR_GITHBU_ENDPOINT_API_BASE"] = "https://api.github.com"

	resolver := NewResolver(mockEnv(env))
	resolver.SetEnumerator(mockEnumerator(env))

	b := NewBuilder(resolver)
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	_, err := b.Build()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "PROBOD_CONNECTOR_GITHBU_ENDPOINT_API_BASE")
	assert.Contains(t, err.Error(), "GITHBU")
}

// TestBuilder_Build_ConnectorEndpointTypoUnknownField mirrors the provider-typo
// case for a misspelled field segment: GITHUB is a real provider, but BASEURL
// is not one of the five endpoint fields probod resolves.
func TestBuilder_Build_ConnectorEndpointTypoUnknownField(t *testing.T) {
	t.Parallel()

	env := requiredEnv()
	env["PROBOD_CONNECTOR_GITHUB_ENDPOINT_BASEURL"] = "https://api.github.com"

	resolver := NewResolver(mockEnv(env))
	resolver.SetEnumerator(mockEnumerator(env))

	b := NewBuilder(resolver)
	b.samlCertificate = "test-cert"
	b.samlPrivateKey = testSigningKeyPEM()

	_, err := b.Build()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "PROBOD_CONNECTOR_GITHUB_ENDPOINT_BASEURL")
	assert.Contains(t, err.Error(), "BASEURL")
}
