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

package testutil

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/bootstrap"
	"go.probo.inc/probo/pkg/crypto/keys"
	"go.probo.inc/probo/pkg/crypto/pem"
)

var (
	testEnv   *TestEnv
	setupOnce sync.Once

	// Read once so tests can compare the clock with the day probod was given.
	weeklyDigestWeekday = time.Now().UTC().Weekday()

	// Every probod started by this test binary shares one database and so one
	// certificate queue. A row claimed by one process is polled by another,
	// and the CA rejects an order requested by a different account with 401.
	acmeAccountKey = sync.OnceValues(generateACMEAccountKey)
)

type TestEnv struct {
	MailpitBaseURL string
	BaseURL        string
	cmd            *exec.Cmd
	done           chan error
	outputBuf      *bytes.Buffer
	outputWriter   *switchableWriter
}

// configOptions tunes the generated probod config. Zero values keep the
// default shared e2e suite settings.
type configOptions struct {
	DisableSignup bool
	// UseBuiltInRateLimit keeps the built-in 10/60 budget. The shared suite
	// raises the global default because every test comes from one client address.
	UseBuiltInRateLimit bool
	APIAddr             string
	BaseURL             string
	MetricsAddr         string
	TrustHTTPAddr       string
	TrustHTTPSAddr      string
	EnableOIDC          bool
}

type switchableWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *switchableWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	w := s.w
	s.mu.Unlock()

	return w.Write(p)
}

func (s *switchableWriter) switchTo(w io.Writer) {
	s.mu.Lock()
	s.w = w
	s.mu.Unlock()
}

func Setup() {
	setup(false)
}

// SetupWithPublicHTTPS is Setup for suites in which probod itself fetches
// compliance portal URLs.
func SetupWithPublicHTTPS() {
	setup(true)
}

func setup(publicHTTPS bool) {
	setupOnce.Do(func() {
		binaryPath := os.Getenv("PROBO_E2E_BINARY")
		coverDir := os.Getenv("PROBO_E2E_COVERDIR")

		if binaryPath == "" {
			fmt.Fprintf(os.Stderr, "e2etest: PROBO_E2E_BINARY is required\n")
			os.Exit(1)
		}

		// Create coverage directory if specified
		if coverDir != "" {
			if err := os.MkdirAll(coverDir, 0755); err != nil {
				fmt.Fprintf(os.Stderr, "e2etest: cannot create coverage directory: %v\n", err)
				os.Exit(1)
			}
		}

		opts := configOptions{
			APIAddr:        os.Getenv("PROBO_E2E_API_ADDR"),
			BaseURL:        os.Getenv("PROBO_E2E_BASE_URL"),
			MetricsAddr:    os.Getenv("PROBO_E2E_METRICS_ADDR"),
			TrustHTTPAddr:  os.Getenv("PROBO_E2E_TRUST_HTTP_ADDR"),
			TrustHTTPSAddr: os.Getenv("PROBO_E2E_TRUST_HTTPS_ADDR"),
		}

		configPath, err := generateConfig(opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "e2etest: cannot generate config: %v\n", err)
			os.Exit(1)
		}

		if publicHTTPS {
			if err := forwardStandardHTTPS(); err != nil {
				fmt.Fprintf(os.Stderr, "e2etest: cannot expose compliance portal: %v\n", err)
				os.Exit(1)
			}
		}

		testEnv = &TestEnv{
			done: make(chan error, 1),
		}

		cmd := exec.Command(binaryPath, "-cfg-file", configPath, "-format", log.FormatPretty)
		if coverDir != "" {
			cmd.Env = append(os.Environ(), "GOCOVERDIR="+coverDir)
		} else {
			cmd.Env = os.Environ()
		}

		verbose := os.Getenv("PROBO_E2E_VERBOSE") != ""
		if verbose {
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
		} else {
			var buf bytes.Buffer

			testEnv.outputBuf = &buf
			sw := &switchableWriter{w: &buf}
			testEnv.outputWriter = sw
			cmd.Stdout = sw
			cmd.Stderr = sw
		}

		testEnv.cmd = cmd

		if err := cmd.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "e2etest: cannot start binary: %v\n", err)
			os.Exit(1)
		}

		go func() {
			err := cmd.Wait()
			testEnv.done <- err
		}()

		testEnv.BaseURL = opts.BaseURL
		if testEnv.BaseURL == "" {
			apiAddr := opts.APIAddr
			if apiAddr == "" {
				apiAddr = "localhost:18080"
			}

			testEnv.BaseURL = "http://" + apiAddr
		}

		testEnv.MailpitBaseURL = "http://localhost:8025"

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := waitForServer(ctx, testEnv.done, testEnv.BaseURL+"/api/console/v1/graphql", 30*time.Second); err != nil {
			testEnv.dumpOutputOnFailure("API server failed to start", err)
			_ = testEnv.cmd.Process.Kill()

			os.Exit(1)
		}

		if err := waitForServer(ctx, testEnv.done, testEnv.MailpitBaseURL+"/api/v1/messages", 30*time.Second); err != nil {
			testEnv.dumpOutputOnFailure("MailPit server failed to start", err)
			_ = testEnv.cmd.Process.Kill()

			os.Exit(1)
		}

		if !verbose {
			testEnv.outputWriter.switchTo(io.Discard)
		}
	})
}

func (e *TestEnv) dumpOutputOnFailure(context string, err error) {
	fmt.Fprintf(os.Stderr, "\n=== e2etest: %s: %v ===\n", context, err)

	select {
	case waitErr := <-e.done:
		if waitErr != nil {
			fmt.Fprintf(os.Stderr, "e2etest: process exited with error: %v\n", waitErr)
		} else {
			fmt.Fprintf(os.Stderr, "e2etest: process exited cleanly (unexpected)\n")
		}
	default:
		fmt.Fprintf(os.Stderr, "e2etest: process is still running\n")
	}

	if e.outputBuf != nil && e.outputBuf.Len() > 0 {
		output := e.outputBuf.Bytes()

		const maxTail = 10_000
		if len(output) > maxTail {
			fmt.Fprintf(os.Stderr, "e2etest: (showing last %d bytes of output)\n", maxTail)
			output = output[len(output)-maxTail:]
		}

		fmt.Fprintf(os.Stderr, "--- probod output start ---\n%s\n--- probod output end ---\n", output)
	} else {
		fmt.Fprintf(os.Stderr, "e2etest: no captured output available\n")
	}
}

func waitForServer(ctx context.Context, done chan error, url string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 2 * time.Second}

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-done:
			done <- err
			return fmt.Errorf("process exited before becoming ready: %v", err)
		default:
		}

		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return err
		}

		resp, err := client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			return nil
		}

		time.Sleep(100 * time.Millisecond)
	}

	return fmt.Errorf("server at %s did not become ready within %v", url, timeout)
}

func Teardown() {
	if testEnv == nil {
		return
	}

	if testEnv.cmd != nil && testEnv.cmd.Process != nil {
		_ = testEnv.cmd.Process.Signal(syscall.SIGTERM)

		select {
		case err := <-testEnv.done:
			if err != nil {
				fmt.Fprintf(os.Stderr, "e2etest: probod exit: %v\n", err)
			}
		case <-time.After(10 * time.Second):
			_ = testEnv.cmd.Process.Kill()

			if err := <-testEnv.done; err != nil {
				fmt.Fprintf(os.Stderr, "e2etest: probod exit: %v\n", err)
			}
		}
	}
}

func GetBaseURL() string {
	if testEnv == nil {
		return "http://localhost:8080"
	}

	return testEnv.BaseURL
}

// RequireWeeklyDigestDay skips the test when the UTC day the weekly digest is
// configured for is over, or ends within margin. The digest would otherwise not
// be sent until next week.
func RequireWeeklyDigestDay(t testing.TB, margin time.Duration) {
	t.Helper()

	now := time.Now().UTC()
	if now.Weekday() != weeklyDigestWeekday || now.Add(margin).Weekday() != weeklyDigestWeekday {
		t.Skipf("weekly digest day %s is over or about to end", weeklyDigestWeekday)
	}
}

func GetMailpitBaseURL() string {
	if testEnv == nil {
		return "http://localhost:8025"
	}

	return testEnv.MailpitBaseURL
}

// generateConfig builds a probod config for the e2e suite via the
// bootstrap package (which auto-generates SAML credentials) and
// writes it to a temp file. A fresh OAuth2 signing key is minted
// here and injected via env. Returns the path.
func generateConfig(opts configOptions) (string, error) {
	oauth2SigningKey, err := bootstrap.GenerateOAuth2SigningKey()
	if err != nil {
		return "", fmt.Errorf("generate oauth2 signing key: %w", err)
	}

	acmeKey, err := acmeAccountKey()
	if err != nil {
		return "", fmt.Errorf("generate acme account key: %w", err)
	}

	identityFederationSigningKey, err := bootstrap.GenerateOAuth2SigningKey()
	if err != nil {
		return "", fmt.Errorf("generate identity federation signing key: %w", err)
	}

	apiAddr := opts.APIAddr
	if apiAddr == "" {
		apiAddr = "localhost:18080"
	}

	baseURL := opts.BaseURL
	if baseURL == "" {
		baseURL = "http://" + apiAddr
	}

	metricsAddr := opts.MetricsAddr
	if metricsAddr == "" {
		metricsAddr = "localhost:19081"
	}

	trustHTTPAddr := opts.TrustHTTPAddr
	if trustHTTPAddr == "" {
		trustHTTPAddr = ":10080"
	}

	trustHTTPSAddr := opts.TrustHTTPSAddr
	if trustHTTPSAddr == "" {
		trustHTTPSAddr = ":8443"
	}

	disableSignup := "false"
	if opts.DisableSignup {
		disableSignup = "true"
	}

	env := map[string]string{
		// Required.
		"PROBOD_ENCRYPTION_KEY":            "thisisnotasecretAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"PROBOD_AUTH_COOKIE_SECRET":        "this-is-a-secure-secret-for-cookie-signing-at-least-32-bytes",
		"PROBOD_AUTH_PASSWORD_PEPPER":      "this-is-a-secure-pepper-for-password-hashing-at-least-32-bytes",
		"PROBOD_OAUTH2_SERVER_SIGNING_KEY": oauth2SigningKey,

		// Identity federation issuer. No issuer base URL is set, so the issuer is derived
		// as {base-url}/federation.
		"PROBOD_IDENTITY_FEDERATION_ENABLED":     "true",
		"PROBOD_IDENTITY_FEDERATION_SIGNING_KEY": identityFederationSigningKey,

		// Unit.
		"PROBOD_METRICS_ADDR": metricsAddr,
		"PROBOD_TRACING_ADDR": "localhost:14317",

		// Probod base.
		"PROBOD_BASE_URL": baseURL,

		// API.
		"PROBOD_API_ADDR":                 apiAddr,
		"PROBOD_API_CORS_ALLOWED_ORIGINS": baseURL,

		// PG.
		"PROBOD_PG_DATABASE":      "probod_test",
		"PROBOD_PG_POOL_SIZE":     "20",
		"PROBOD_PG_MIN_POOL_SIZE": "2",

		// Auth.
		"PROBOD_AUTH_COOKIE_SECURE":       "false",
		"PROBOD_AUTH_PASSWORD_ITERATIONS": "600000",
		"PROBOD_AUTH_DISABLE_SIGNUP":      disableSignup,

		// OAuth2 server durations kept small for faster e2e flows.
		"PROBOD_OAUTH2_SERVER_ACCESS_TOKEN_DURATION":       "10",
		"PROBOD_OAUTH2_SERVER_REFRESH_TOKEN_DURATION":      "10",
		"PROBOD_OAUTH2_SERVER_AUTHORIZATION_CODE_DURATION": "5",
		"PROBOD_OAUTH2_SERVER_DEVICE_CODE_DURATION":        "15",

		// Connector catalog. No test completes this external OAuth flow, but
		// one deterministic configured protocol lets catalog tests assert the
		// configuredProtocols migration rather than ambient deployment state.
		"PROBOD_CONNECTOR_GITHUB_CLIENT_ID":           "e2e-github-client-id",
		"PROBOD_CONNECTOR_GITHUB_CLIENT_SECRET":       "e2e-github-client-secret",
		"PROBOD_CONNECTOR_LINEAR_CLIENT_ID":           "e2e-linear-client-id",
		"PROBOD_CONNECTOR_LINEAR_CLIENT_SECRET":       "e2e-linear-client-secret",
		"PROBOD_CONNECTOR_LINEAR_SYNC_CLIENT_ID":      "e2e-linear-sync-client-id",
		"PROBOD_CONNECTOR_LINEAR_SYNC_CLIENT_SECRET":  "e2e-linear-sync-client-secret",
		"PROBOD_CONNECTOR_LINEAR_SYNC_WEBHOOK_SECRET": "e2e-linear-webhook-secret",

		// Crisp is the only app-install provider, and it stays out of the
		// catalog entirely until BOTH of these are set. Configuring it here is
		// what lets the catalog test assert installSupported rather than
		// asserting that an unconfigured provider is absent.
		"PROBOD_CONNECTOR_CRISP_PLUGIN_TOKEN": "e2e-plugin-identifier:e2e-plugin-key",
		"PROBOD_CONNECTOR_CRISP_PLUGIN_ID":    "e2e-crisp-plugin-id",

		// Trust center. Compliance pages are served exclusively over this
		// dedicated listener, addressed by Host/SNI. The managed base domain
		// yields {slug}.probopage.localhost subdomains for pages without a
		// customer custom domain.
		"PROBOD_TRUST_CENTER_HTTP_ADDR":   trustHTTPAddr,
		"PROBOD_TRUST_CENTER_HTTPS_ADDR":  trustHTTPSAddr,
		"PROBOD_TRUST_CENTER_BASE_DOMAIN": "probopage.localhost",
		"PROBOD_TRUST_CENTER_TLS_MODE":    "direct",

		// Keep certificate provisioning snappy so trust-center e2e flows do not
		// wait on the default 30s poll (step-ca validates HTTP-01 via port 80).
		"PROBOD_CUSTOM_DOMAINS_PROVISION_INTERVAL": "1",

		// AWS / S3 (SeaweedFS).
		"PROBOD_AWS_BUCKET":            "probod-test",
		"PROBOD_AWS_ACCESS_KEY_ID":     "probod",
		"PROBOD_AWS_SECRET_ACCESS_KEY": "thisisnotasecret",
		"PROBOD_AWS_ENDPOINT":          "http://127.0.0.1:8333",

		// Mailer.
		"PROBOD_MAILER_SENDER_NAME":  "Probo Test",
		"PROBOD_MAILER_SENDER_EMAIL": "no-reply@test.getprobo.com",
		"PROBOD_MAILER_INTERVAL":     "1",

		// Drain webhook data promptly so event-persistence assertions do not
		// queue behind the rest of the parallel E2E suite.
		"PROBOD_WEBHOOK_SENDER_INTERVAL": "1",

		// Clone due recurring tasks promptly so e2e does not wait on the
		// 5 minute default.
		"PROBOD_TASK_RECURRENCE_INTERVAL": "1",

		// Notify due tasks and send notification emails promptly. The digest
		// is due all day today, so a weekly preference sends on the next scan.
		"PROBOD_TASK_DUE_INTERVAL":           "1",
		"PROBOD_NOTIFICATION_EMAIL_INTERVAL": "1",
		"PROBOD_NOTIFICATION_WEEKLY_WEEKDAY": strconv.Itoa(int(weeklyDigestWeekday)),
		"PROBOD_NOTIFICATION_WEEKLY_HOUR":    "0",

		// LLM.
		"PROBOD_OPENAI_API_KEY": "thisisnotasecret",

		// Custom domains.
		"PROBOD_CUSTOM_DOMAINS_CNAME_TARGET": "custom.test.getprobo.com",
		"PROBOD_ACME_DIRECTORY":              "https://localhost:9000/acme/acme/directory",
		"PROBOD_ACME_EMAIL":                  "admin@test.getprobo.com",
		"PROBOD_ACME_ACCOUNT_KEY":            acmeKey,
	}

	// Parallel tests share one client address, so the built-in window would
	// reject ordinary sign-ups and magic-link sends. The limit is the largest
	// integer the YAML config can store: a bigger value is rounded past MaxInt
	// and rejected. The window is the largest second count that fits in a
	// time.Duration. A caller opts into 10/60 instead.
	if !opts.UseBuiltInRateLimit {
		env["PROBOD_API_GRAPHQL_RATE_LIMIT"] = fmt.Sprintf(
			`{"default":{"limit":%d,"window":%d}}`,
			1<<53-1,
			math.MaxInt64/int64(time.Second),
		)
		env["PROBOD_API_RATE_LIMIT"] = fmt.Sprintf(
			`{"default":{"limit":%d,"window":%d}}`,
			1<<53-1,
			math.MaxInt64/int64(time.Second),
		)
	}

	if opts.EnableOIDC {
		env["PROBOD_AUTH_GOOGLE_CLIENT_ID"] = "e2e-google-client-id"
		env["PROBOD_AUTH_GOOGLE_CLIENT_SECRET"] = "e2e-google-client-secret"
		env["PROBOD_AUTH_MICROSOFT_CLIENT_ID"] = "e2e-microsoft-client-id"
		env["PROBOD_AUTH_MICROSOFT_CLIENT_SECRET"] = "e2e-microsoft-client-secret"
	}

	builder := bootstrap.NewBuilder(bootstrap.NewResolver(func(key string) string {
		if v, ok := env[key]; ok {
			return v
		}

		return os.Getenv(key)
	}))

	cfg, err := builder.Build()
	if err != nil {
		return "", fmt.Errorf("build config: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "probo-e2e-")
	if err != nil {
		return "", fmt.Errorf("create temp dir: %w", err)
	}

	path := filepath.Join(tmpDir, "probod.yml")

	if err := bootstrap.WriteConfig(cfg, path, bootstrap.FormatYAML); err != nil {
		return "", fmt.Errorf("write config: %w", err)
	}

	return path, nil
}

func generateACMEAccountKey() (string, error) {
	key, err := keys.Generate(keys.TypeEC256)
	if err != nil {
		return "", fmt.Errorf("cannot generate key: %w", err)
	}

	keyPEM, err := pem.EncodePrivateKey(key)
	if err != nil {
		return "", fmt.Errorf("cannot encode key: %w", err)
	}

	return string(keyPEM), nil
}
