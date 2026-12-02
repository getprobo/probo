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
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const (
	requestResetLinkMutation = `
		mutation($input: ForgotPasswordInput!) {
			forgotPassword(input: $input) {
				success
			}
		}
	`

	resetWithLinkMutation = `
		mutation($input: ResetPasswordInput!) {
			resetPassword(input: $input) {
				success
			}
		}
	`

	changeOwnPasswordMutation = `
		mutation($input: ChangePasswordInput!) {
			changePassword(input: $input) {
				success
			}
		}
	`
)

func TestPasswordResetLink(t *testing.T) {
	t.Parallel()

	t.Run(
		"works only once",
		func(t *testing.T) {
			t.Parallel()

			owner := testutil.NewClient(t, testutil.RoleOwner)
			email := owner.GetEmail()

			link := requestResetLink(t, email)
			require.NoError(t, resetWithLink(t, link, "FirstReset123!"))
			requireSignIn(t, email, "FirstReset123!")

			err := resetWithLink(t, link, "SecondReset123!")
			testutil.RequireErrorCode(t, err, "INVALID")
			requireSignIn(t, email, "FirstReset123!")
		},
	)

	t.Run(
		"stops working once another link resets the password",
		func(t *testing.T) {
			t.Parallel()

			owner := testutil.NewClient(t, testutil.RoleOwner)
			email := owner.GetEmail()

			olderLink := requestResetLink(t, email)
			newerLink := requestResetLink(t, email, olderLink)

			require.NoError(t, resetWithLink(t, newerLink, "NewerReset123!"))

			err := resetWithLink(t, olderLink, "OlderReset123!")
			testutil.RequireErrorCode(t, err, "INVALID")
			requireSignIn(t, email, "NewerReset123!")
		},
	)

	t.Run(
		"stops working once the password is changed while signed in",
		func(t *testing.T) {
			t.Parallel()

			owner := testutil.NewClient(t, testutil.RoleOwner)
			email := owner.GetEmail()

			link := requestResetLink(t, email)

			err := owner.ExecuteConnect(
				changeOwnPasswordMutation,
				map[string]any{
					"input": map[string]any{
						"currentPassword": signupPassword,
						"newPassword":     "ChangedPassword123!",
					},
				},
				nil,
			)
			require.NoError(t, err, "cannot change password")

			err = resetWithLink(t, link, "ResetAfterChange123!")
			testutil.RequireErrorCode(t, err, "INVALID")
			requireSignIn(t, email, "ChangedPassword123!")
		},
	)
}

// FTR: requestResetLink asks for a reset link and returns the token of a reset
// email to email that is not among seen.
func requestResetLink(t *testing.T, email string, seen ...string) string {
	t.Helper()

	client := testutil.NewUnauthenticatedClient(t)

	err := client.ExecuteConnect(
		requestResetLinkMutation,
		map[string]any{
			"input": map[string]any{"email": email},
		},
		nil,
	)
	require.NoError(t, err, "cannot request a reset link")

	var token string

	require.Eventually(
		t,
		func() bool {
			mails, err := client.SearchMails(fmt.Sprintf("to:%s subject:\"Reset your password\"", email))
			require.NoError(t, err)

			for _, msg := range mails.Messages {
				links, err := client.CheckMessageLinks(msg.ResolvedID())
				require.NoError(t, err)

				for _, link := range links.Links {
					linkURL, err := url.Parse(link.URL)
					require.NoError(t, err)

					candidate := linkURL.Query().Get("token")
					if candidate != "" && !slices.Contains(seen, candidate) {
						token = candidate
						return true
					}
				}
			}

			return false
		},
		10*time.Second,
		100*time.Millisecond,
	)

	return token
}

func resetWithLink(t *testing.T, token, password string) error {
	t.Helper()

	client := testutil.NewUnauthenticatedClient(t)

	return client.ExecuteConnect(
		resetWithLinkMutation,
		map[string]any{
			"input": map[string]any{
				"token":    token,
				"password": password,
			},
		},
		nil,
	)
}

func requireSignIn(t *testing.T, email, password string) {
	t.Helper()

	require.NoError(
		t,
		testutil.NewUnauthenticatedClient(t).SignIn(email, password),
		"signing in with the expected password must work",
	)
}
