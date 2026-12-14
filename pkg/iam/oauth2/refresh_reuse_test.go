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

package oauth2

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func TestConcurrentRefreshReuse(t *testing.T) {
	t.Parallel()

	familyID := gid.New(gid.Nil.TenantID(), coredata.OAuth2RefreshTokenEntityType)
	successorID := gid.New(gid.Nil.TenantID(), coredata.OAuth2RefreshTokenEntityType)
	rotatedAt := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	rotated := func() *coredata.OAuth2RefreshToken {
		return &coredata.OAuth2RefreshToken{
			FamilyID:     new(familyID),
			ReplacedByID: new(successorID),
			RevokedAt:    new(rotatedAt),
		}
	}

	t.Run(
		"token lock wait after the overlap window",
		func(t *testing.T) {
			t.Parallel()

			now := rotatedAt.Add(5 * time.Second)
			assert.True(t, concurrentRefreshReuse(rotated(), true, false, now))
		},
	)

	t.Run(
		"token read as active before a long identity wait",
		func(t *testing.T) {
			t.Parallel()

			now := rotatedAt.Add(5 * time.Second)
			assert.True(t, concurrentRefreshReuse(rotated(), false, true, now))
		},
	)

	t.Run(
		"request started before the rotation",
		func(t *testing.T) {
			t.Parallel()

			now := rotatedAt.Add(-time.Second)
			assert.True(t, concurrentRefreshReuse(rotated(), false, false, now))
		},
	)

	t.Run(
		"reuse inside the overlap window",
		func(t *testing.T) {
			t.Parallel()

			now := rotatedAt.Add(time.Second)
			assert.True(t, concurrentRefreshReuse(rotated(), false, false, now))
		},
	)

	t.Run(
		"later reuse of an already rotated token",
		func(t *testing.T) {
			t.Parallel()

			now := rotatedAt.Add(3 * time.Second)
			assert.False(t, concurrentRefreshReuse(rotated(), false, false, now))
		},
	)

	t.Run(
		"revocation without rotation stays replay",
		func(t *testing.T) {
			t.Parallel()

			token := rotated()
			token.ReplacedByID = nil
			assert.False(t, concurrentRefreshReuse(token, false, true, rotatedAt))
		},
	)
}
