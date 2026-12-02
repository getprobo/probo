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

	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const (
	preRegisteredPassword = "AttackerPassword123!"

	activateFromInvitationMutation = `
		mutation($input: ActivateAccountFromInvitationInput!) {
			activateAccountFromInvitation(input: $input) {
				profile { id }
			}
		}
	`
)

func TestIdentityAdoption(t *testing.T) {
	t.Parallel()

	t.Run(
		"magic link sign-in drops the password set before verification",
		func(t *testing.T) {
			t.Parallel()

			email := factory.SafeEmail()
			preRegister(t, email)

			owner := testutil.NewUnauthenticatedClient(t)
			owner.SignInWithMagicLink(email)

			err := testutil.NewUnauthenticatedClient(t).SignIn(email, preRegisteredPassword)
			testutil.RequireErrorCode(t, err, "INVALID_CREDENTIALS")

			require.NoError(
				t,
				owner.ExecuteConnect(viewerQuery, nil, nil),
				"the magic link session must survive the adoption",
			)
		},
	)

	t.Run(
		"invitation activation drops the password set before verification",
		func(t *testing.T) {
			t.Parallel()

			orgOwner := testutil.NewClient(t, testutil.RoleOwner)
			email := factory.SafeEmail()
			preRegister(t, email)

			profileID := factory.CreateUser(
				orgOwner,
				factory.Attrs{
					"emailAddress": email,
					"fullName":     "Invited User",
				},
			)
			factory.InviteUser(orgOwner, profileID)

			invitee := testutil.NewUnauthenticatedClient(t)
			invitationToken := invitee.PollForLinkToken(`to:` + email + ` subject:"Invitation to join"`)

			err := invitee.ExecuteConnect(
				activateFromInvitationMutation,
				map[string]any{
					"input": map[string]any{"token": invitationToken},
				},
				nil,
			)
			require.NoError(t, err, "cannot activate the invitation")

			err = testutil.NewUnauthenticatedClient(t).SignIn(email, preRegisteredPassword)
			testutil.RequireErrorCode(t, err, "INVALID_CREDENTIALS")
		},
	)

	t.Run(
		"password sign-in on an identity without a password fails as invalid credentials",
		func(t *testing.T) {
			t.Parallel()

			email := factory.SafeEmail()
			testutil.NewUnauthenticatedClient(t).SignInWithMagicLink(email)

			err := testutil.NewUnauthenticatedClient(t).SignIn(email, preRegisteredPassword)
			testutil.RequireErrorCode(t, err, "INVALID_CREDENTIALS")
		},
	)
}

// FTR: preRegister signs up email with preRegisteredPassword without verifying it,
// the way someone other than the owner of the address could.
func preRegister(t *testing.T, email string) {
	t.Helper()

	client := testutil.NewUnauthenticatedClient(t)

	err := client.ExecuteConnect(
		signUpMutation,
		map[string]any{
			"input": map[string]any{
				"email":    email,
				"password": preRegisteredPassword,
				"fullName": "Pre Registered",
			},
		},
		nil,
	)
	require.NoError(t, err, "cannot sign up")

	err = client.SignIn(email, preRegisteredPassword)
	testutil.RequireErrorCode(t, err, "EMAIL_NOT_VERIFIED")
}
