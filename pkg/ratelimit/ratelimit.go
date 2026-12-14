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

// Package ratelimit is a process-local token bucket. It has no HTTP or
// GraphQL types. Callers choose the partition key and apply the decision.
package ratelimit

import (
	"maps"
	"math"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type (
	Budget struct {
		Limit  int `json:"limit"`
		Window int `json:"window"`
	}

	// Decision is one take against a named budget. Allowed is false when the
	// bucket is empty or the selected budget has a limit or window below 1.
	Decision struct {
		Limit     int
		Window    int
		Remaining int
		Reset     int
		Allowed   bool
	}

	Limiter struct {
		fallback Budget
		budgets  map[string]Budget
		mu       sync.Mutex
		buckets  map[string]*bucket
		sweptAt  time.Time
	}

	bucket struct {
		limiter *rate.Limiter
		window  time.Duration
		last    time.Time
	}
)

// New returns a process-local token-bucket limiter. fallback applies when
// budgets has no entry for the name. A zero fallback is 10 requests per 60
// seconds. A configured budget with limit or window below 1 rejects that name.
func New(fallback Budget, budgets map[string]Budget) *Limiter {
	if fallback.Limit < 1 || fallback.Window < 1 {
		fallback = Budget{Limit: 10, Window: 60}
	}

	copied := make(map[string]Budget, len(budgets))
	maps.Copy(copied, budgets)

	return &Limiter{
		fallback: fallback,
		budgets:  copied,
		buckets:  map[string]*bucket{},
	}
}

// Allow spends one token for name on partition. The bucket key is the name
// and the partition, so two names do not share tokens.
func (l *Limiter) Allow(name, partition string) Decision {
	budget := l.fallback
	if configured, ok := l.budgets[name]; ok {
		budget = configured
	}

	if budget.Limit < 1 || budget.Window < 1 {
		return Decision{
			Limit:  budget.Limit,
			Window: budget.Window,
		}
	}

	window := time.Duration(budget.Window) * time.Second
	ok, remaining, reset := l.allow(name+"\x00"+partition, budget.Limit, window)

	return Decision{
		Limit:     budget.Limit,
		Window:    budget.Window,
		Remaining: remaining,
		Reset:     reset,
		Allowed:   ok,
	}
}

func (l *Limiter) allow(key string, limit int, window time.Duration) (bool, int, int) {
	now := time.Now()

	l.mu.Lock()
	l.dropIdle(now)

	current := l.buckets[key]
	if current == nil {
		current = &bucket{
			limiter: rate.NewLimiter(rate.Limit(float64(limit)/window.Seconds()), limit),
			window:  window,
		}
		l.buckets[key] = current
	}

	current.last = now
	lim := current.limiter
	l.mu.Unlock()

	ok := lim.AllowN(now, 1)
	remaining, reset := remainingQuota(lim.TokensAt(now), limit, window)

	return ok, remaining, reset
}

func remainingQuota(tokens float64, limit int, window time.Duration) (int, int) {
	if tokens < 0 {
		tokens = 0
	}

	if tokens > float64(limit) {
		tokens = float64(limit)
	}

	remaining := int(math.Floor(tokens))

	deficit := float64(limit) - tokens
	if deficit <= 0 || limit < 1 || window <= 0 {
		return remaining, 0
	}

	seconds := math.Ceil(deficit * window.Seconds() / float64(limit))

	return remaining, int(seconds)
}

// dropIdle removes buckets that have been silent for a full window. By then
// the bucket would be full again, so the next request can start a new one.
// The scan runs at most once a minute.
func (l *Limiter) dropIdle(now time.Time) {
	if l.sweptAt.IsZero() {
		l.sweptAt = now

		return
	}

	if now.Sub(l.sweptAt) < time.Minute {
		return
	}

	l.sweptAt = now

	for key, current := range l.buckets {
		if now.Sub(current.last) >= current.window {
			delete(l.buckets, key)
		}
	}
}
