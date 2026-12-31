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

package console_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func updateIdentityLocale(client *testutil.Client, locale string) (*string, error) {
	const mutation = `
		mutation UpdateLocale($input: UpdateLocaleInput!) {
			updateLocale(input: $input) {
				identity {
					id
					locale
				}
			}
		}
	`

	var result struct {
		UpdateLocale struct {
			Identity struct {
				Locale *string `json:"locale"`
			} `json:"identity"`
		} `json:"updateLocale"`
	}

	err := client.ExecuteConnect(
		mutation,
		map[string]any{"input": map[string]any{"locale": locale}},
		&result,
	)

	return result.UpdateLocale.Identity.Locale, err
}

func queryIdentityLocale(t *testing.T, client *testutil.Client) *string {
	t.Helper()

	var result struct {
		Viewer struct {
			Locale *string `json:"locale"`
		} `json:"viewer"`
	}

	err := client.ExecuteConnect(`query { viewer { locale } }`, nil, &result)
	require.NoError(t, err)

	return result.Viewer.Locale
}

func TestIdentity_UpdateLocale(t *testing.T) {
	t.Parallel()

	t.Run(
		"stores the language the viewer chooses",
		func(t *testing.T) {
			t.Parallel()

			owner := testutil.NewClient(t, testutil.RoleOwner)
			assert.Nil(t, queryIdentityLocale(t, owner))

			updated, err := updateIdentityLocale(owner, "tr")
			require.NoError(t, err)
			assert.Equal(t, new("tr"), updated)
			assert.Equal(t, new("tr"), queryIdentityLocale(t, owner))
		},
	)

	t.Run(
		"refuses an unsupported language and keeps the stored one",
		func(t *testing.T) {
			t.Parallel()

			owner := testutil.NewClient(t, testutil.RoleOwner)

			_, err := updateIdentityLocale(owner, "fr")
			require.NoError(t, err)

			_, err = updateIdentityLocale(owner, "fr-FR")
			testutil.RequireErrorCode(t, err, "INVALID")
			assert.Equal(t, new("fr"), queryIdentityLocale(t, owner))
		},
	)

	t.Run(
		"requires a session",
		func(t *testing.T) {
			t.Parallel()

			_, err := updateIdentityLocale(testutil.NewUnauthenticatedClient(t), "tr")
			testutil.RequireForbiddenError(t, err)
		},
	)
}
