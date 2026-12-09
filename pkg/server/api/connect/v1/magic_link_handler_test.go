// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission to use, copy, modify, and/or distribute this software for any
// purpose with or without fee is hereby granted, provided that the above
// copyright notice and this permission notice appear in all copies.
//
// THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH
// REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY
// AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT,
// INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM
// LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR
// OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR
// PERFORMANCE OF THIS SOFTWARE.

package connect_v1_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/mail"
	"go.probo.inc/probo/pkg/netx/httpx"
	"go.probo.inc/probo/pkg/ratelimit"
	"go.probo.inc/probo/pkg/securecookie"
	"go.probo.inc/probo/pkg/server/api/clientip"
	connect_v1 "go.probo.inc/probo/pkg/server/api/connect/v1"
	"go.probo.inc/probo/pkg/statelesstoken"
)

func newTestMagicLinkHandler(t *testing.T) *connect_v1.MagicLinkHandler {
	t.Helper()

	return connect_v1.NewMagicLinkHandler(
		nil,
		baseurl.MustParse("https://auth.example.com"),
		securecookie.Config{Secret: "01234567890123456789012345678901"},
		log.NewLogger(log.WithOutput(io.Discard)),
		nil,
	)
}

func postMagicLinkForm(t *testing.T, handler http.HandlerFunc, values url.Values) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/connect/v1/magic-link/send",
		strings.NewReader(values.Encode()),
	)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()
	handler(rec, req)

	return rec
}

func TestMagicLinkHandler_SendHandler_Validation(t *testing.T) {
	t.Parallel()

	handler := newTestMagicLinkHandler(t)

	t.Run("rejects missing continue", func(t *testing.T) {
		t.Parallel()

		rec := postMagicLinkForm(
			t,
			handler.SendHandler,
			url.Values{
				"email": {"user@example.com"},
			},
		)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("rejects invalid email", func(t *testing.T) {
		t.Parallel()

		rec := postMagicLinkForm(
			t,
			handler.SendHandler,
			url.Values{
				"email":    {"not-an-email"},
				"continue": {"/"},
			},
		)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("rejects unsafe continue URL", func(t *testing.T) {
		t.Parallel()

		rec := postMagicLinkForm(
			t,
			handler.SendHandler,
			url.Values{
				"email":    {"user@example.com"},
				"continue": {"//evil.example.com"},
			},
		)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestMagicLinkRateLimitMiddleware_SharesBucketAcrossSubpath(t *testing.T) {
	t.Parallel()

	limiter := httpx.NewLimiter(
		ratelimit.Budget{Limit: 10, Window: 60},
		map[string]ratelimit.Budget{
			"magic-link": {Limit: 1, Window: 60},
		},
	)
	handler := newRateLimitMagicLinkHandler(t, func(_ context.Context, host string) bool {
		return host == "app.example"
	})
	middleware := limiter.Middleware("magic-link", clientip.Extract, handler.RateLimitReject)

	rec := postMagicLinkForm(
		t,
		middleware(http.HandlerFunc(handler.SendHandler)).ServeHTTP,
		url.Values{
			"email": {"not-an-email"},
		},
	)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, `"magic-link";q=1;w=60`, rec.Header().Get("RateLimit-Policy"))

	continueURL := "https://app.example/callback?from=magic-link"
	token := magicLinkToken(t, &continueURL)
	verifyQuery := url.Values{}
	verifyQuery.Set("token", token)
	verify := httptest.NewRequest(http.MethodGet, "/magic-link/verify?"+verifyQuery.Encode(), nil)
	verifyRec := httptest.NewRecorder()
	middleware(http.HandlerFunc(handler.ConfirmRedirectHandler)).ServeHTTP(verifyRec, verify)

	assert.Equal(t, http.StatusFound, verifyRec.Code)
	assertRateLimitRedirect(t, verifyRec, continueURL)
	assert.Equal(t, `"magic-link";q=1;w=60`, verifyRec.Header().Get("RateLimit-Policy"))
	assert.Equal(t, "60", verifyRec.Header().Get("Retry-After"))

	confirm := httptest.NewRequest(http.MethodPost, "/magic-link/verify", strings.NewReader("token="))
	confirm.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	confirm.RemoteAddr = "203.0.113.10:1234"
	confirmRec := httptest.NewRecorder()
	middleware(http.HandlerFunc(handler.VerifyHandler)).ServeHTTP(confirmRec, confirm)

	assert.NotEqual(t, http.StatusTooManyRequests, confirmRec.Code)
	assert.Equal(t, `"magic-link";r=0;t=60`, confirmRec.Header().Get("RateLimit"))
}

func TestMagicLinkRateLimitReject_DropsUntrustedContinue(t *testing.T) {
	t.Parallel()

	limiter := httpx.NewLimiter(
		ratelimit.Budget{Limit: 10, Window: 60},
		map[string]ratelimit.Budget{
			"magic-link": {Limit: 1, Window: 60},
		},
	)
	handler := newRateLimitMagicLinkHandler(t, func(_ context.Context, host string) bool {
		return host == "app.example"
	})
	middleware := limiter.Middleware("magic-link", clientip.Extract, handler.RateLimitReject)
	middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/", nil),
	)

	continueURL := "https://evil.example/callback"
	token := magicLinkToken(t, &continueURL)
	query := url.Values{}
	query.Set("token", token)
	req := httptest.NewRequest(http.MethodGet, "/magic-link/verify?"+query.Encode(), nil)
	rec := httptest.NewRecorder()
	middleware(http.HandlerFunc(handler.ConfirmRedirectHandler)).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusFound, rec.Code)
	assertRateLimitRedirect(t, rec, "")
}

func newRateLimitMagicLinkHandler(
	t *testing.T,
	allowed func(context.Context, string) bool,
) *connect_v1.MagicLinkHandler {
	t.Helper()

	svc := &iam.Service{}
	svc.AuthService = iam.NewAuthService(svc)

	return connect_v1.NewMagicLinkHandler(
		svc,
		baseurl.MustParse("https://auth.example.com"),
		securecookie.Config{Secret: "01234567890123456789012345678901"},
		log.NewLogger(log.WithOutput(io.Discard)),
		allowed,
	)
}

func magicLinkToken(t *testing.T, continueURL *string) string {
	t.Helper()

	// The test service has an empty token secret, so the signature matches it.
	token, err := statelesstoken.NewToken(
		"",
		iam.TokenTypeMagicLink,
		time.Hour,
		iam.MagicLinkData{
			Email:    mail.Addr("user@example.com"),
			Continue: continueURL,
		},
	)
	require.NoError(t, err)

	return token
}

func assertRateLimitRedirect(t *testing.T, rec *httptest.ResponseRecorder, continueURL string) {
	t.Helper()

	location, err := url.Parse(rec.Header().Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, "/auth/error", location.Path)
	assert.Equal(t, "magic_link_rate_limited", location.Query().Get("error"))
	assert.Equal(t, continueURL, location.Query().Get("continue"))
}

func TestMagicLinkHandler_ConfirmRedirectHandler(t *testing.T) {
	t.Parallel()

	handler := newTestMagicLinkHandler(t)

	t.Run("redirects to confirm page without consuming", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequest(
			http.MethodGet,
			"/api/connect/v1/magic-link/verify?token=abc.def",
			nil,
		)
		rec := httptest.NewRecorder()

		handler.ConfirmRedirectHandler(rec, req)

		assert.Equal(t, http.StatusFound, rec.Code)
		assert.Equal(t, "/auth/magic-link?token=abc.def", rec.Header().Get("Location"))
	})

	t.Run("rejects missing token", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequest(http.MethodGet, "/api/connect/v1/magic-link/verify", nil)
		rec := httptest.NewRecorder()

		handler.ConfirmRedirectHandler(rec, req)

		assert.Equal(t, http.StatusFound, rec.Code)

		location, err := url.Parse(rec.Header().Get("Location"))
		assert.NoError(t, err)
		assert.Equal(t, "/auth/error", location.Path)
		assert.Equal(t, "magic_link_invalid", location.Query().Get("error"))
	})
}

func TestMagicLinkHandler_VerifyHandler_Validation(t *testing.T) {
	t.Parallel()

	handler := newTestMagicLinkHandler(t)

	t.Run("rejects missing token", func(t *testing.T) {
		t.Parallel()

		rec := postMagicLinkForm(
			t,
			handler.VerifyHandler,
			url.Values{},
		)

		assert.Equal(t, http.StatusFound, rec.Code)
		assertUncachedAcceptVary(t, rec)

		location, err := url.Parse(rec.Header().Get("Location"))
		assert.NoError(t, err)
		assert.Equal(t, "/auth/error", location.Path)
		assert.Equal(t, "magic_link_invalid", location.Query().Get("error"))
	})

	t.Run("returns json redirect when accepted", func(t *testing.T) {
		t.Parallel()

		rec := postMagicLinkJSON(t, handler.VerifyHandler, url.Values{}, "application/json")

		assert.Equal(t, http.StatusOK, rec.Code)
		assertUncachedAcceptVary(t, rec)
		assertJSONRedirectError(t, rec, "magic_link_invalid")
	})

	t.Run("ignores json accept with q=0", func(t *testing.T) {
		t.Parallel()

		rec := postMagicLinkJSON(t, handler.VerifyHandler, url.Values{}, "application/json;q=0")

		assert.Equal(t, http.StatusFound, rec.Code)
		assertUncachedAcceptVary(t, rec)

		location, err := url.Parse(rec.Header().Get("Location"))
		assert.NoError(t, err)
		assert.Equal(t, "/auth/error", location.Path)
		assert.Equal(t, "magic_link_invalid", location.Query().Get("error"))
	})

	t.Run("ignores json substring media types", func(t *testing.T) {
		t.Parallel()

		rec := postMagicLinkJSON(t, handler.VerifyHandler, url.Values{}, "application/jsonp")

		assert.Equal(t, http.StatusFound, rec.Code)
		assertUncachedAcceptVary(t, rec)
	})
}

func postMagicLinkJSON(
	t *testing.T,
	handler http.HandlerFunc,
	values url.Values,
	accept string,
) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/connect/v1/magic-link/verify",
		strings.NewReader(values.Encode()),
	)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", accept)

	rec := httptest.NewRecorder()
	handler(rec, req)

	return rec
}

func assertUncachedAcceptVary(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	assert.Equal(t, "Accept", rec.Header().Get("Vary"))
	assert.Contains(t, rec.Header().Get("Cache-Control"), "no-store")
}

func assertJSONRedirectError(t *testing.T, rec *httptest.ResponseRecorder, code string) {
	t.Helper()

	var payload struct {
		RedirectURL string `json:"redirect_url"`
	}
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&payload))

	location, err := url.Parse(payload.RedirectURL)
	assert.NoError(t, err)
	assert.Equal(t, "/auth/error", location.Path)
	assert.Equal(t, code, location.Query().Get("error"))
}
