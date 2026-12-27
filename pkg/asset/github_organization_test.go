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

package asset

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListGitHubOrganizations_StoresConfigurationWithoutSecretValues(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != githubAPIAccept {
			http.Error(w, "accept", http.StatusBadRequest)

			return
		}

		switch r.URL.Path {
		case "/installation/repositories":
			writeGitHubJSON(w, `{
				"total_count": 1,
				"repositories": [{
					"id": 1296269,
					"name": "app",
					"full_name": "acme/app",
					"owner": {"login": "acme"}
				}]
			}`)
		case "/orgs/acme":
			writeGitHubJSON(w, `{
				"login": "acme",
				"id": 42,
				"name": "Acme",
				"description": "Payments",
				"is_verified": true,
				"email": "billing-email-do-not-store",
				"billing_email": "billing-email-do-not-store",
				"plan": {"name": "enterprise", "seats": 20, "filled_seats": 12},
				"two_factor_requirement_enabled": true,
				"default_repository_permission": "read",
				"default_repository_branch": "main",
				"members_can_create_repositories": false,
				"members_can_create_public_repositories": false,
				"members_can_create_private_repositories": true,
				"members_can_create_internal_repositories": false,
				"members_can_create_pages": false,
				"members_can_create_public_pages": false,
				"members_can_create_private_pages": true,
				"members_can_delete_repositories": false,
				"members_can_change_repo_visibility": false,
				"members_can_invite_outside_collaborators": false,
				"members_can_create_teams": true,
				"members_can_fork_private_repositories": false,
				"web_commit_signoff_required": true,
				"deploy_keys_enabled_for_repositories": false,
				"dependency_graph_enabled_for_new_repositories": true,
				"dependabot_alerts_enabled_for_new_repositories": true,
				"dependabot_security_updates_enabled_for_new_repositories": true,
				"advanced_security_enabled_for_new_repositories": false,
				"secret_scanning_enabled_for_new_repositories": true,
				"secret_scanning_push_protection_enabled_for_new_repositories": true
			}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	observations, err := ListGitHubOrganizations(t.Context(), server.Client(), server.URL)
	require.NoError(t, err)
	require.Len(t, observations, 1)

	observed := observations[0]
	assert.Equal(t, "42", observed.ExternalID)
	assert.Equal(t, "acme", observed.Name)
	assert.Nil(t, observed.Region)
	assert.Equal(t, GitHubOrganizationSchemaVersion, observed.SchemaVersion)
	assert.Nil(t, observed.Tags)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)

	encoded := string(raw)
	assert.NotContains(t, encoded, "billing-email-do-not-store")
	assert.NotContains(t, encoded, "enterprise")
	assert.NotContains(t, encoded, `"plan"`)
	assert.NotContains(t, encoded, "secret-value")

	assert.JSONEq(t, `{
		"login": "acme",
		"name": "Acme",
		"description": "Payments",
		"is_verified": true,
		"two_factor_requirement_enabled": true,
		"default_repository_permission": "read",
		"default_repository_branch": "main",
		"members_can_create_repositories": false,
		"members_can_create_public_repositories": false,
		"members_can_create_private_repositories": true,
		"members_can_create_internal_repositories": false,
		"members_can_create_pages": false,
		"members_can_create_public_pages": false,
		"members_can_create_private_pages": true,
		"members_can_delete_repositories": false,
		"members_can_change_repo_visibility": false,
		"members_can_invite_outside_collaborators": false,
		"members_can_create_teams": true,
		"members_can_fork_private_repositories": false,
		"web_commit_signoff_required": true,
		"deploy_keys_enabled_for_repositories": false,
		"dependency_graph_enabled_for_new_repositories": true,
		"dependabot_alerts_enabled_for_new_repositories": true,
		"dependabot_security_updates_enabled_for_new_repositories": true,
		"advanced_security_enabled_for_new_repositories": false,
		"secret_scanning_enabled_for_new_repositories": true,
		"secret_scanning_push_protection_enabled_for_new_repositories": true
	}`, encoded)
}

func TestListGitHubOrganizations_PublicProfileLeavesUnknownSettingsNull(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/installation/repositories":
			writeGitHubJSON(w, `{
				"total_count": 1,
				"repositories": [{
					"id": 9,
					"name": "app",
					"full_name": "acme/app",
					"owner": {"login": "acme"}
				}]
			}`)
		case "/orgs/acme":
			writeGitHubJSON(w, `{
				"login": "acme",
				"id": 7,
				"name": "Acme",
				"description": "",
				"is_verified": false
			}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	observations, err := ListGitHubOrganizations(t.Context(), server.Client(), server.URL)
	require.NoError(t, err)
	require.Len(t, observations, 1)

	configured, ok := observations[0].Configuration.(GitHubOrganizationConfiguration)
	require.True(t, ok)
	assert.Equal(t, "acme", configured.Login)
	assert.Nil(t, configured.TwoFactorRequirementEnabled)
	assert.Nil(t, configured.DefaultRepositoryPermission)
	assert.Nil(t, configured.MembersCanCreateRepositories)
	assert.Nil(t, configured.MembersCanCreatePublicPages)
	assert.Nil(t, configured.SecretScanningEnabledForNewRepositories)
}

func TestListGitHubOrganizations_StatusErrorOmitsBody(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"message":"secret-body-do-not-store"}`)
	}))
	t.Cleanup(server.Close)

	observations, err := ListGitHubOrganizations(t.Context(), server.Client(), server.URL)
	require.Error(t, err)
	assert.Nil(t, observations)
	assert.ErrorContains(t, err, "status 500")
	assert.NotContains(t, err.Error(), "secret-body-do-not-store")
}

func TestListGitHubOrganizations_MissingSession(t *testing.T) {
	t.Parallel()

	observations, err := ListGitHubOrganizations(t.Context(), nil, "https://api.github.com")
	require.Error(t, err)
	assert.Nil(t, observations)
	assert.ErrorContains(t, err, "missing session")
}

func TestListGitHubOrganizations_EmptyInstallation(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/installation/repositories" {
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)

			return
		}

		writeGitHubJSON(w, `{"total_count": 0, "repositories": []}`)
	}))
	t.Cleanup(server.Close)

	observations, err := ListGitHubOrganizations(t.Context(), server.Client(), server.URL)
	require.Error(t, err)
	assert.Nil(t, observations)
	assert.ErrorContains(t, err, "missing organization")
}
