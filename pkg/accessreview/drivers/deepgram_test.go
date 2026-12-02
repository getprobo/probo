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

package drivers

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
)

func TestDeepgramDriver(t *testing.T) {
	t.Parallel()

	rec := newRecorder(t, "testdata/deepgram", "DEEPGRAM_API_KEY")
	// FTR: Deepgram authenticates with the `Token` scheme. The matcher ignores
	// Authorization, so replay needs no auth; the value matters only when
	// re-recording.
	auth := ""
	if token := os.Getenv("DEEPGRAM_API_KEY"); token != "" {
		auth = "Token " + token
	}

	client := newVCRClient(rec, auth)

	driver := NewDeepgramDriver(client, "https://api.deepgram.com/v1")
	records, err := driver.ListAccounts(context.Background())
	require.NoError(t, err)
	// owner@example.com appears in both projects and must be deduped.
	require.Len(t, records, 3)

	// FTR: owner@example.com is first seen with only ["member"] in project-1 and
	// gains ["owner"] in project-2. The Owner role / admin flag therefore
	// depend on the cross-project scope union actually taking effect.
	owner := records[0]
	assert.Equal(t, "m-0000-0000-0001", owner.ExternalID)
	assert.Equal(t, "owner@example.com", owner.Email)
	assert.Equal(t, "Olivia Owner", owner.FullName)
	assert.Equal(t, []string{"Owner"}, owner.Roles)
	assert.Equal(t, new(true), owner.IsAdmin)
	assert.Equal(t, coredata.AccessReviewEntryAccountTypeUser, owner.AccountType)

	member := records[1]
	assert.Equal(t, "member@example.com", member.Email)
	assert.Equal(t, []string{"Member"}, member.Roles)
	assert.Equal(t, new(false), member.IsAdmin)

	dev := records[2]
	assert.Equal(t, "dev@example.com", dev.Email)
	assert.Equal(t, []string{"Member"}, dev.Roles)
}

func TestDeepgramRoles(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []string{"Owner"}, deepgramRoles([]string{"owner"}))
	assert.Equal(t, []string{"Admin"}, deepgramRoles([]string{"admin", "read:transcripts"}))
	assert.Equal(t, []string{"Member"}, deepgramRoles([]string{"read:transcripts"}))
	assert.True(t, deepgramIsAdmin([]string{"owner"}))
	assert.True(t, deepgramIsAdmin([]string{"admin"}))
	assert.False(t, deepgramIsAdmin([]string{"member"}))
}

func TestDeepgramUnionScopes(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []string{"member", "owner"}, deepgramUnionScopes([]string{"member"}, []string{"owner"}))
	assert.Equal(t, []string{"a", "b"}, deepgramUnionScopes([]string{"a", "b"}, []string{"a"}))
	assert.Empty(t, deepgramUnionScopes(nil, nil))
}
