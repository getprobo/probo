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

package ratelimit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/ratelimit"
)

func TestAllow_SeparatesNameAndPartition(t *testing.T) {
	t.Parallel()

	limiter := ratelimit.New(
		ratelimit.Budget{Limit: 2, Window: 60},
		map[string]ratelimit.Budget{
			"sendMagicLink": {Limit: 1, Window: 60},
		},
	)

	first := limiter.Allow("sendMagicLink", "203.0.113.10")
	require.True(t, first.Allowed)
	assert.Equal(t, 1, first.Limit)
	assert.Equal(t, 60, first.Window)
	assert.Equal(t, 0, first.Remaining)
	assert.Positive(t, first.Reset)

	rejected := limiter.Allow("sendMagicLink", "203.0.113.10")
	assert.False(t, rejected.Allowed)
	assert.Equal(t, 0, rejected.Remaining)
	assert.Positive(t, rejected.Reset)

	otherPartition := limiter.Allow("sendMagicLink", "203.0.113.11")
	assert.True(t, otherPartition.Allowed)

	otherName := limiter.Allow("signIn", "203.0.113.10")
	assert.True(t, otherName.Allowed)
	assert.Equal(t, 2, otherName.Limit)
	assert.Equal(t, 1, otherName.Remaining)
}

func TestAllow_RejectsConfiguredBudgetBelowOne(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		budget ratelimit.Budget
	}{
		{name: "zero limit", budget: ratelimit.Budget{Limit: 0, Window: 60}},
		{name: "zero window", budget: ratelimit.Budget{Limit: 2, Window: 0}},
		{name: "negative window", budget: ratelimit.Budget{Limit: 2, Window: -1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			limiter := ratelimit.New(
				ratelimit.Budget{Limit: 2, Window: 60},
				map[string]ratelimit.Budget{
					"sendMagicLink": tt.budget,
				},
			)

			rejected := limiter.Allow("sendMagicLink", "203.0.113.10")
			assert.False(t, rejected.Allowed)

			allowed := limiter.Allow("signIn", "203.0.113.10")
			assert.True(t, allowed.Allowed)
			assert.Equal(t, 2, allowed.Limit)
		})
	}
}

func TestNew_UsesBuiltInFallback(t *testing.T) {
	t.Parallel()

	limiter := ratelimit.New(ratelimit.Budget{}, nil)

	decision := limiter.Allow("sendMagicLink", "203.0.113.10")
	assert.True(t, decision.Allowed)
	assert.Equal(t, 10, decision.Limit)
	assert.Equal(t, 60, decision.Window)
	assert.Equal(t, 9, decision.Remaining)
}
