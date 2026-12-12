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

package ratelimit

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/99designs/gqlgen/graphql"
	"go.probo.inc/probo/pkg/netx/httpx"
	"go.probo.inc/probo/pkg/ratelimit"
	"go.probo.inc/probo/pkg/server/api/clientip"
	"go.probo.inc/probo/pkg/server/gqlx"
)

type (
	// Budget is the shared token-bucket budget. It lives in pkg/ratelimit.
	Budget = ratelimit.Budget

	Limiter struct {
		inner *ratelimit.Limiter
	}

	policy struct {
		limit     int
		window    int
		remaining int
		reset     int
		rejected  bool
	}

	report struct {
		mu       sync.Mutex
		policies map[string]policy
	}
)

type reportKey struct{}

// WithReport collects the rate-limit headers for one HTTP response.
func WithReport(ctx context.Context) context.Context {
	return context.WithValue(ctx, reportKey{}, &report{
		policies: map[string]policy{},
	})
}

// New returns a process-local token-bucket limiter. fallback applies when
// budgets has no entry for the field. budgets is keyed by the field name.
// A zero fallback is 10 requests per 60 seconds.
func New(fallback Budget, budgets map[string]Budget) *Limiter {
	return &Limiter{inner: ratelimit.New(fallback, budgets)}
}

// Directive rejects the field once this client IP has spent the token bucket
// for the field. A configured budget replaces the global one. It does not
// call next when the bucket is empty.
func (l *Limiter) Directive(
	ctx context.Context,
	obj any,
	next graphql.Resolver,
) (any, error) {
	name := policyName(ctx)
	req := gqlx.HTTPRequestFromContext(ctx)
	decision := l.inner.Allow(name, bucketKey(ctx, clientip.Extract(req)))

	if decision.Limit < 1 || decision.Window < 1 {
		return nil, gqlx.RateLimited(ctx)
	}

	writeReport(ctx, name, decision)

	if !decision.Allowed {
		return nil, gqlx.RateLimited(ctx)
	}

	return next(ctx)
}

func bucketKey(ctx context.Context, ip string) string {
	object := "unknown"
	field := "unknown"

	if fc := graphql.GetFieldContext(ctx); fc != nil {
		if fc.Object != "" {
			object = fc.Object
		}

		if fc.Field.Name != "" {
			field = fc.Field.Name
		}
	}

	return ip + "\x00" + object + "." + field
}

func policyName(ctx context.Context) string {
	field := "unknown"
	if fc := graphql.GetFieldContext(ctx); fc != nil && fc.Field.Name != "" {
		field = fc.Field.Name
	}

	return field
}

func writeReport(ctx context.Context, name string, decision ratelimit.Decision) {
	current, _ := ctx.Value(reportKey{}).(*report)
	if current == nil {
		return
	}

	current.mu.Lock()
	defer current.mu.Unlock()

	current.policies[name] = policy{
		limit:     decision.Limit,
		window:    decision.Window,
		remaining: decision.Remaining,
		reset:     decision.Reset,
		rejected:  !decision.Allowed,
	}

	names := slices.Sorted(maps.Keys(current.policies))
	policyHeader := make([]string, 0, len(names))
	limitHeader := make([]string, 0, len(names))
	retryAfter := 0

	for _, policyName := range names {
		item := current.policies[policyName]
		policyHeader = append(
			policyHeader,
			httpx.FormatRateLimitPolicy(policyName, item.limit, item.window),
		)
		limitHeader = append(
			limitHeader,
			httpx.FormatRateLimitQuota(policyName, item.remaining, item.reset),
		)

		if item.rejected && item.reset > retryAfter {
			retryAfter = item.reset
		}
	}

	writer := gqlx.HTTPResponseWriterFromContext(ctx)
	header := writer.Header()
	header.Set("RateLimit-Policy", strings.Join(policyHeader, ", "))
	header.Set("RateLimit", strings.Join(limitHeader, ", "))

	if retryAfter > 0 {
		header.Set("Retry-After", strconv.Itoa(retryAfter))

		return
	}

	header.Del("Retry-After")
}
