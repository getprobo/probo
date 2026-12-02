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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const (
	changeEmailMutation = `
		mutation($input: ChangeEmailInput!) {
			changeEmail(input: $input) {
				success
			}
		}
	`

	viewerEmailQuery = `
		query {
			viewer {
				email
				emailVerified
			}
		}
	`

	testUserPassword = "TestPassword123!"
)

type viewerEmail struct {
	Viewer struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"emailVerified"`
	} `json:"viewer"`
}

func TestChangeEmail(t *testing.T) {
	t.Parallel()

	t.Run(
		"keeps the current verified address until the new one is confirmed",
		func(t *testing.T) {
			t.Parallel()

			client := testutil.NewClient(t, testutil.RoleOwner)
			oldEmail := client.GetEmail()
			newEmail := uniqueEmail("changed")

			requestEmailChange(t, client, newEmail)

			viewer := queryViewerEmail(t, client)
			assert.Equal(t, oldEmail, viewer.Viewer.Email)
			assert.True(t, viewer.Viewer.EmailVerified)

			token := client.GetEmailConfirmationToken(newEmail)
			require.NoError(t, verifyEmailToken(client, token))

			viewer = queryViewerEmail(t, client)
			assert.Equal(t, newEmail, viewer.Viewer.Email)
			assert.True(t, viewer.Viewer.EmailVerified)

			err := verifyEmailToken(client, token)
			testutil.RequireErrorCode(t, err, "INVALID")

			viewer = queryViewerEmail(t, client)
			assert.Equal(t, newEmail, viewer.Viewer.Email)
		},
	)

	t.Run(
		"rejects a token issued before a later change",
		func(t *testing.T) {
			t.Parallel()

			client := testutil.NewClient(t, testutil.RoleOwner)
			firstEmail := uniqueEmail("first")
			secondEmail := uniqueEmail("second")

			requestEmailChange(t, client, firstEmail)
			staleToken := client.GetEmailConfirmationToken(firstEmail)

			requestEmailChange(t, client, secondEmail)
			require.NoError(t, verifyEmailToken(client, client.GetEmailConfirmationToken(secondEmail)))

			err := verifyEmailToken(client, staleToken)
			testutil.RequireErrorCode(t, err, "INVALID")

			viewer := queryViewerEmail(t, client)
			assert.Equal(t, secondEmail, viewer.Viewer.Email)
			assert.True(t, viewer.Viewer.EmailVerified)
		},
	)

	t.Run(
		"rejects a used token after the address changes back",
		func(t *testing.T) {
			t.Parallel()

			client := testutil.NewClient(t, testutil.RoleOwner)
			originalEmail := client.GetEmail()
			otherEmail := uniqueEmail("away")

			requestEmailChange(t, client, otherEmail)
			usedToken := client.GetEmailConfirmationToken(otherEmail)
			require.NoError(t, verifyEmailToken(client, usedToken))

			signUpToken := client.GetEmailConfirmationToken(originalEmail)
			requestEmailChange(t, client, originalEmail)
			changeBackToken := confirmationTokenOtherThan(t, client, originalEmail, signUpToken)
			require.NoError(t, verifyEmailToken(client, changeBackToken))

			err := verifyEmailToken(client, usedToken)
			testutil.RequireErrorCode(t, err, "INVALID")

			viewer := queryViewerEmail(t, client)
			assert.Equal(t, originalEmail, viewer.Viewer.Email)
		},
	)

	t.Run(
		"sends nothing for an address another account already has",
		func(t *testing.T) {
			t.Parallel()

			client := testutil.NewClient(t, testutil.RoleOwner)
			other := testutil.NewClient(t, testutil.RoleOwner)
			oldEmail := client.GetEmail()
			takenEmail := other.GetEmail()
			query := fmt.Sprintf("to:%s subject:\"Confirm your email address\"", takenEmail)

			before, err := client.SearchMails(query)
			require.NoError(t, err)

			requestEmailChange(t, client, takenEmail)

			require.Never(
				t,
				func() bool {
					after, err := client.SearchMails(query)
					require.NoError(t, err)

					return len(after.Messages) != len(before.Messages)
				},
				3*time.Second,
				200*time.Millisecond,
				"no confirmation email may be sent to an address another account has",
			)

			viewer := queryViewerEmail(t, client)
			assert.Equal(t, oldEmail, viewer.Viewer.Email)
			assert.True(t, viewer.Viewer.EmailVerified)
		},
	)

	t.Run(
		"rejects an address another account took in the meantime",
		func(t *testing.T) {
			t.Parallel()

			client := testutil.NewClient(t, testutil.RoleOwner)
			other := testutil.NewClient(t, testutil.RoleOwner)
			oldEmail := client.GetEmail()
			wantedEmail := uniqueEmail("wanted")

			requestEmailChange(t, client, wantedEmail)
			clientToken := client.GetEmailConfirmationToken(wantedEmail)

			requestEmailChange(t, other, wantedEmail)
			otherToken := confirmationTokenOtherThan(t, other, wantedEmail, clientToken)
			require.NoError(t, verifyEmailToken(other, otherToken))

			err := verifyEmailToken(client, clientToken)
			testutil.RequireErrorCode(t, err, "INVALID")

			viewer := queryViewerEmail(t, client)
			assert.Equal(t, oldEmail, viewer.Viewer.Email)
			assert.True(t, viewer.Viewer.EmailVerified)
		},
	)
}

func uniqueEmail(prefix string) string {
	return fmt.Sprintf("%s-%d@e2e.probo.test", prefix, time.Now().UnixNano())
}

func requestEmailChange(t *testing.T, client *testutil.Client, newEmail string) {
	t.Helper()

	var result struct {
		ChangeEmail struct {
			Success bool `json:"success"`
		} `json:"changeEmail"`
	}

	err := client.ExecuteConnect(
		changeEmailMutation,
		map[string]any{
			"input": map[string]any{
				"newEmail": newEmail,
				"password": testUserPassword,
			},
		},
		&result,
	)
	require.NoError(t, err, "cannot request email change")
	require.True(t, result.ChangeEmail.Success)
}

func queryViewerEmail(t *testing.T, client *testutil.Client) viewerEmail {
	t.Helper()

	var result viewerEmail

	err := client.ExecuteConnect(viewerEmailQuery, nil, &result)
	require.NoError(t, err, "cannot query viewer")

	return result
}

// FTR: confirmationTokenOtherThan waits for a confirmation email to address whose
// token differs from excluded, since two accounts asked to move to the same
// address.
func confirmationTokenOtherThan(t *testing.T, client *testutil.Client, address, excluded string) string {
	t.Helper()

	var token string

	require.Eventually(
		t,
		func() bool {
			mails, err := client.SearchMails(fmt.Sprintf("to:%s subject:\"Confirm your email address\"", address))
			require.NoError(t, err)

			for _, msg := range mails.Messages {
				links, err := client.CheckMessageLinks(msg.ResolvedID())
				require.NoError(t, err)

				for _, link := range links.Links {
					linkURL, err := url.Parse(link.URL)
					require.NoError(t, err)

					if candidate := linkURL.Query().Get("token"); candidate != "" && candidate != excluded {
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

func verifyEmailToken(client *testutil.Client, token string) error {
	var result struct {
		VerifyEmail struct {
			Success bool `json:"success"`
		} `json:"verifyEmail"`
	}

	return client.ExecuteConnect(
		verifyEmailMutation,
		map[string]any{
			"input": map[string]any{"token": token},
		},
		&result,
	)
}
