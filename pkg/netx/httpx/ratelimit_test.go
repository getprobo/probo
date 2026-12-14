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

package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/netx/httpx"
	"go.probo.inc/probo/pkg/ratelimit"
)

func TestLimiter_Allow_SetsHeadersAndSeparatesIP(t *testing.T) {
	t.Parallel()

	limiter := httpx.NewLimiter(ratelimit.Budget{Limit: 1, Window: 60}, nil)

	allowed := httptest.NewRecorder()
	assert.True(t, limiter.Allow(allowed, "sendMagicLink", "203.0.113.10"))
	assert.Equal(t, `"sendMagicLink";q=1;w=60`, allowed.Header().Get("RateLimit-Policy"))
	assert.Equal(t, `"sendMagicLink";r=0;t=60`, allowed.Header().Get("RateLimit"))
	assert.Empty(t, allowed.Header().Get("Retry-After"))

	rejected := httptest.NewRecorder()
	assert.False(t, limiter.Allow(rejected, "sendMagicLink", "203.0.113.10"))
	assert.Equal(t, `"sendMagicLink";q=1;w=60`, rejected.Header().Get("RateLimit-Policy"))
	assert.Equal(t, `"sendMagicLink";r=0;t=60`, rejected.Header().Get("RateLimit"))
	assert.Equal(t, "60", rejected.Header().Get("Retry-After"))

	otherIP := httptest.NewRecorder()
	assert.True(t, limiter.Allow(otherIP, "sendMagicLink", "203.0.113.11"))
	assert.Empty(t, otherIP.Header().Get("Retry-After"))
}

func TestLimiter_Middleware_SeparatesPolicyAndPartition(t *testing.T) {
	t.Parallel()

	limiter := httpx.NewLimiter(ratelimit.Budget{Limit: 1, Window: 60}, nil)
	calls := 0
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++

		w.WriteHeader(http.StatusNoContent)
	})
	partition := func(r *http.Request) string { return r.RemoteAddr }
	magicLink := limiter.Middleware("magicLink", partition, nil)
	other := limiter.Middleware("other", partition, nil)

	first := httptest.NewRequest(http.MethodGet, "/", nil)
	first.RemoteAddr = "203.0.113.10:1"
	allowed := httptest.NewRecorder()
	magicLink(next).ServeHTTP(allowed, first)
	assert.Equal(t, http.StatusNoContent, allowed.Code)
	assert.Equal(t, 1, calls)
	assert.Equal(t, `"magicLink";q=1;w=60`, allowed.Header().Get("RateLimit-Policy"))
	assert.Empty(t, allowed.Header().Get("Retry-After"))

	rejected := httptest.NewRecorder()
	magicLink(next).ServeHTTP(rejected, first)
	assert.Equal(t, http.StatusTooManyRequests, rejected.Code)
	assert.Equal(t, 1, calls)
	assert.Equal(t, "60", rejected.Header().Get("Retry-After"))
	assert.Contains(t, rejected.Body.String(), "too many attempts, try again later")

	otherPolicy := httptest.NewRecorder()
	other(next).ServeHTTP(otherPolicy, first)
	assert.Equal(t, http.StatusNoContent, otherPolicy.Code)
	assert.Equal(t, 2, calls)

	secondIP := httptest.NewRequest(http.MethodGet, "/", nil)
	secondIP.RemoteAddr = "203.0.113.11:1"
	otherIP := httptest.NewRecorder()
	magicLink(next).ServeHTTP(otherIP, secondIP)
	assert.Equal(t, http.StatusNoContent, otherIP.Code)
	assert.Equal(t, 3, calls)
}

func TestLimiter_Middleware_UsesReject(t *testing.T) {
	t.Parallel()

	limiter := httpx.NewLimiter(ratelimit.Budget{Limit: 1, Window: 60}, nil)
	partition := func(*http.Request) string { return "203.0.113.10" }
	spend := limiter.Middleware("magicLink", partition, nil)
	spend(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/", nil),
	)

	rejected := false
	middleware := limiter.Middleware("magicLink", partition, func(w http.ResponseWriter, _ *http.Request) {
		rejected = true

		w.Header().Set("Location", "/auth/error?error=magic_link_rate_limited")
		w.WriteHeader(http.StatusFound)
	})
	rec := httptest.NewRecorder()
	middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("next handler ran")
	})).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	assert.True(t, rejected)
	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, "/auth/error?error=magic_link_rate_limited", rec.Header().Get("Location"))
	assert.Equal(t, "60", rec.Header().Get("Retry-After"))
}
