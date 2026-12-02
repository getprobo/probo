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
)

func TestLinearDriver(t *testing.T) {
	t.Parallel()

	rec := newRecorder(t, "testdata/linear", "LINEAR_TOKEN")
	client := newVCRClient(rec, os.Getenv("LINEAR_TOKEN"))

	driver := NewLinearDriver(client, "https://api.linear.app/graphql")
	records, err := driver.ListAccounts(context.Background())
	require.NoError(t, err)
	require.NotEmpty(t, records)

	r := records[0]
	assert.NotEmpty(t, r.Email)
	assert.NotEmpty(t, r.FullName)
	assert.NotEmpty(t, r.ExternalID)
	assert.NotEmpty(t, r.Roles)

	// FTR: Suspended accounts are hidden unless the query opts into them, so the
	// review would silently lose them.
	require.Len(t, records, 5)
	assert.Equal(t, []string{"Owner"}, records[3].Roles)
	assert.Equal(t, new(true), records[3].IsAdmin)
	assert.Equal(t, "leaver@example.com", records[4].Email)
	assert.Equal(t, new(false), records[4].Active)
}

func TestLinearRoles(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		owner bool
		admin bool
		guest bool
		want  []string
	}{
		{name: "owner", owner: true, admin: true, want: []string{"Owner"}},
		{name: "admin", admin: true, want: []string{"Admin"}},
		{name: "guest", guest: true, want: []string{"Guest"}},
		{name: "member", want: []string{"Member"}},
	}

	for _, c := range cases {
		t.Run(
			c.name,
			func(t *testing.T) {
				t.Parallel()

				assert.Equal(t, c.want, linearRoles(c.owner, c.admin, c.guest))
			},
		)
	}
}
