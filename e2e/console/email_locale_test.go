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
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func requireMailWithSubject(
	t *testing.T,
	client *testutil.Client,
	address string,
	subject string,
) *testutil.MailpitMessageDetail {
	t.Helper()

	var detail *testutil.MailpitMessageDetail

	require.Eventually(
		t,
		func() bool {
			var err error

			detail, err = client.FindMailpitMessage(
				fmt.Sprintf("to:%q", address),
				func(message *testutil.MailpitMessageDetail) bool {
					return message.Subject == subject
				},
			)

			return err == nil
		},
		30*time.Second,
		200*time.Millisecond,
		"email %q must be sent",
		subject,
	)

	return detail
}

func signUpForEmail(t *testing.T, client *testutil.Client, email string) {
	t.Helper()

	err := client.ExecuteConnect(
		signUpMutation,
		map[string]any{
			"input": map[string]any{
				"email":    email,
				"password": "TestPassword123!",
				"fullName": "Locale User",
			},
		},
		nil,
	)
	require.NoError(t, err)
}

func TestEmailLocale_FollowsTheBrowserLanguage(t *testing.T) {
	t.Parallel()

	t.Run("sign up", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name           string
			acceptLanguage string
			subject        string
			html           string
		}{
			{
				name:           "french",
				acceptLanguage: "fr-FR,fr;q=0.9,en;q=0.8",
				subject:        "Confirmez votre adresse e-mail",
				html:           `<html dir="ltr" lang="fr">`,
			},
			{
				name:           "arabic reads right to left",
				acceptLanguage: "ar-EG",
				subject:        "أكّد عنوان بريدك الإلكتروني",
				html:           `<html dir="rtl" lang="ar">`,
			},
			{
				name:           "unsupported language falls back to english",
				acceptLanguage: "fi",
				subject:        "Confirm your email address",
				html:           `<html dir="ltr" lang="en">`,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				client := testutil.NewUnauthenticatedClient(t)
				client.SetAcceptLanguage(tt.acceptLanguage)

				email := factory.SafeEmail()
				signUpForEmail(t, client, email)

				message := requireMailWithSubject(t, client, email, tt.subject)
				assert.Contains(t, message.HTML, tt.html)
			})
		}
	})

	t.Run("password reset", func(t *testing.T) {
		t.Parallel()

		client := testutil.NewUnauthenticatedClient(t)
		email := factory.SafeEmail()
		signUpForEmail(t, client, email)

		client.SetAcceptLanguage("de-DE")

		err := client.ExecuteConnect(
			`mutation($input: ForgotPasswordInput!) { forgotPassword(input: $input) { success } }`,
			map[string]any{"input": map[string]any{"email": email}},
			nil,
		)
		require.NoError(t, err)

		requireMailWithSubject(t, client, email, "Setzen Sie Ihr Passwort zurück")
	})
}

func TestEmailLocale_FollowsTheDirectoryLanguage(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	member := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
	setNotificationEmail(t, member, "TASK_ASSIGNED", "EACH")

	// The directory takes over the existing member and sets their language.
	sc := newSCIMClient(t, owner)
	email := member.GetEmail()
	payload := buildUserPayload(email, "Camille Martin", factory.SafeName("ext"), true)
	payload["preferredLanguage"] = "fr-CA"

	body, status := sc.doRequest(http.MethodPost, "/Users", payload)
	require.Equal(t, http.StatusCreated, status, body)

	taskID := factory.NewTaskWithoutInternalControl(owner).WithName("Rotate keys").Create()
	assignTask(t, owner, taskID, member.GetProfileID().String())

	var organization struct {
		Node struct {
			Name string `json:"name"`
		} `json:"node"`
	}

	err := owner.Execute(
		`query($id: ID!) { node(id: $id) { ... on Organization { name } } }`,
		map[string]any{"id": owner.GetOrganizationID().String()},
		&organization,
	)
	require.NoError(t, err)

	message := requireMailWithSubject(
		t,
		owner,
		email,
		organization.Node.Name+" : des tâches de conformité vous sont assignées",
	)
	assert.Contains(t, message.HTML, "Rotate keys")
	assert.Contains(t, message.HTML, `<html dir="ltr" lang="fr">`)
}
