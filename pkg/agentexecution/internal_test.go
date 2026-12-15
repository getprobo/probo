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

package agentexecution

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func TestWorkerOptions(t *testing.T) {
	t.Parallel()

	t.Run(
		"interval updates only when positive",
		func(t *testing.T) {
			t.Parallel()

			cfg := workerConfig{interval: 3 * time.Second}

			WithWorkerInterval(0)(&cfg)
			assert.Equal(t, 3*time.Second, cfg.interval)

			WithWorkerInterval(7 * time.Second)(&cfg)
			assert.Equal(t, 7*time.Second, cfg.interval)
		},
	)

	t.Run(
		"max concurrency updates only when positive",
		func(t *testing.T) {
			t.Parallel()

			cfg := workerConfig{maxConcurrency: 2}

			WithWorkerMaxConcurrency(0)(&cfg)
			assert.Equal(t, 2, cfg.maxConcurrency)

			WithWorkerMaxConcurrency(9)(&cfg)
			assert.Equal(t, 9, cfg.maxConcurrency)
		},
	)
}

func TestSameIdentity(t *testing.T) {
	t.Parallel()

	alice := gid.New(gid.NilTenant, coredata.IdentityEntityType)
	bob := gid.New(gid.NilTenant, coredata.IdentityEntityType)
	aliceAgain := alice

	assert.False(t, sameIdentity(nil, nil))
	assert.True(t, sameIdentity(&alice, &aliceAgain))
	assert.False(t, sameIdentity(&alice, nil))
	assert.False(t, sameIdentity(nil, &bob))
	assert.False(t, sameIdentity(&alice, &bob))
}
