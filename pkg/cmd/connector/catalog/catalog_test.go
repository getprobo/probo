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

package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAPIKeyCreatable(t *testing.T) {
	t.Parallel()

	apiKey := func(settings ...Setting) Provider {
		return Provider{APIKeySupported: true, APIKeyExtraSettings: settings}
	}

	assert.True(t, APIKeyCreatable(apiKey()))
	// An optional setting has a server default, so the key alone is enough.
	assert.True(t, APIKeyCreatable(apiKey(Setting{Key: "region"})))
	assert.False(t, APIKeyCreatable(apiKey(Setting{Key: "region"}, Setting{Key: "domain", Required: true})))

	// PostHog needs one of two optional settings.
	posthog := apiKey(Setting{Key: "region"}, Setting{Key: "instanceUrl"})
	posthog.Provider = "POSTHOG"
	assert.False(t, APIKeyCreatable(posthog))
}
