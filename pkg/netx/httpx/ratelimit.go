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

package httpx

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"go.gearno.de/kit/httpserver"
	"go.probo.inc/probo/pkg/ratelimit"
)

// Limiter spends one named token bucket per caller-supplied client address
// and writes the RateLimit headers for that single policy.
type Limiter struct {
	inner *ratelimit.Limiter
}

// NewLimiter returns a process-local limiter. fallback applies when budgets
// has no entry for the policy name. A zero fallback is 10 requests per 60
// seconds.
func NewLimiter(fallback ratelimit.Budget, budgets map[string]ratelimit.Budget) *Limiter {
	return &Limiter{inner: ratelimit.New(fallback, budgets)}
}

// Allow spends one token for policy on clientIP. It sets RateLimit-Policy
// and RateLimit on w. Retry-After is set only when the bucket is empty.
// It returns false when the request is rejected. A budget with limit or
// window below 1 rejects without writing headers.
func (l *Limiter) Allow(w http.ResponseWriter, policy, clientIP string) bool {
	decision := l.inner.Allow(policy, clientIP)
	if decision.Limit < 1 || decision.Window < 1 {
		return false
	}

	header := w.Header()
	header.Set("RateLimit-Policy", FormatRateLimitPolicy(policy, decision.Limit, decision.Window))
	header.Set("RateLimit", FormatRateLimitQuota(policy, decision.Remaining, decision.Reset))

	if decision.Allowed {
		header.Del("Retry-After")

		return true
	}

	header.Set("Retry-After", strconv.Itoa(decision.Reset))

	return false
}

// Middleware spends one token for policy on each request. partition selects
// the bucket, usually the client IP. A rejected request does not call next.
// reject writes that response; a nil reject is WriteTooManyRequests. Two
// policy names do not share a bucket.
func (l *Limiter) Middleware(
	policy string,
	partition func(*http.Request) string,
	reject func(http.ResponseWriter, *http.Request),
) func(http.Handler) http.Handler {
	if reject == nil {
		reject = WriteTooManyRequests
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if l.Allow(w, policy, partition(r)) {
				next.ServeHTTP(w, r)

				return
			}

			reject(w, r)
		})
	}
}

// WriteTooManyRequests writes the default 429 body.
func WriteTooManyRequests(w http.ResponseWriter, _ *http.Request) {
	httpserver.RenderError(
		w,
		http.StatusTooManyRequests,
		errors.New("too many attempts, try again later"),
	)
}

// FormatRateLimitPolicy formats one RateLimit-Policy parameter.
func FormatRateLimitPolicy(name string, limit, window int) string {
	return fmt.Sprintf("%s;q=%d;w=%d", strconv.Quote(name), limit, window)
}

// FormatRateLimitQuota formats one RateLimit parameter.
func FormatRateLimitQuota(name string, remaining, reset int) string {
	return fmt.Sprintf("%s;r=%d;t=%d", strconv.Quote(name), remaining, reset)
}
