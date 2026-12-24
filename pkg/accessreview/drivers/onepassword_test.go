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

func TestOnePasswordDriver(t *testing.T) {
	t.Parallel()

	rec := newRecorder(t, "testdata/onepassword", "ONEPASSWORD_TOKEN")
	client := newVCRClient(rec, bearerAuth(os.Getenv("ONEPASSWORD_TOKEN")))

	scimURL := os.Getenv("ONEPASSWORD_SCIM_URL")
	if scimURL == "" {
		scimURL = "https://scim.example.com"
	}

	driver := NewOnePasswordDriver(client, scimURL)

	records, err := driver.ListAccounts(context.Background())
	require.NoError(t, err)
	require.NotEmpty(t, records)

	r := records[0]
	assert.NotEmpty(t, r.FullName)
	assert.NotEmpty(t, r.ExternalID)
}

func TestOnePasswordSCIMUsersURL_DropsTrailingSCIMPath(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"bare host":           "https://provisioning.1password.com",
		"trailing slash":      "https://provisioning.1password.com/",
		"hosted scim url":     "https://provisioning.1password.com/scim/v2",
		"hosted scim url end": "https://provisioning.1password.com/scim/v2/",
	}

	for name, bridgeURL := range cases {
		t.Run(
			name,
			func(t *testing.T) {
				t.Parallel()

				u, err := OnePasswordSCIMUsersURL(bridgeURL)
				require.NoError(t, err)
				assert.Equal(t, "https://provisioning.1password.com/scim/v2/Users", u.String())
			},
		)
	}

	t.Run(
		"keeps the query",
		func(t *testing.T) {
			t.Parallel()

			u, err := OnePasswordSCIMUsersURL("https://scim.example.com/scim/v2?tenant=acme")
			require.NoError(t, err)
			assert.Equal(t, "https://scim.example.com/scim/v2/Users?tenant=acme", u.String())
		},
	)

	t.Run(
		"keeps an escaped path prefix",
		func(t *testing.T) {
			t.Parallel()

			u, err := OnePasswordSCIMUsersURL("https://scim.example.com/tenant%2Facme/scim/v2")
			require.NoError(t, err)
			assert.Equal(t, "https://scim.example.com/tenant%2Facme/scim/v2/Users", u.String())
		},
	)
}
