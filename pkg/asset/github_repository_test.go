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

func TestListGitHubRepositories_StoresConfigurationWithoutSecretValues(t *testing.T) {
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
					"private": true,
					"visibility": "private",
					"default_branch": "main",
					"archived": false,
					"disabled": false,
					"fork": false,
					"topics": ["payments", "api"],
					"owner": {"login": "acme"}
				}]
			}`)
		case "/repos/acme/app/branches/main/protection":
			writeGitHubJSON(w, `{
				"required_status_checks": {
					"strict": true,
					"contexts": ["ci"],
					"checks": [{"context": "ci", "app_id": null}]
				},
				"enforce_admins": {"enabled": true},
				"required_pull_request_reviews": {
					"dismiss_stale_reviews": true,
					"require_code_owner_reviews": true,
					"required_approving_review_count": 2,
					"require_last_push_approval": true
				},
				"required_signatures": {"enabled": true},
				"required_linear_history": {"enabled": true},
				"allow_force_pushes": {"enabled": false},
				"allow_deletions": {"enabled": false},
				"required_conversation_resolution": {"enabled": true},
				"lock_branch": {"enabled": false},
				"restrictions": {
					"users": [{"login": "restricted-user"}],
					"teams": [{"slug": "platform"}]
				}
			}`)
		case "/repos/acme/app/rulesets":
			writeGitHubJSON(w, `[{"id": 7, "name": "protect-main"}]`)
		case "/repos/acme/app/rulesets/7":
			writeGitHubJSON(w, `{
				"id": 7,
				"name": "protect-main",
				"target": "branch",
				"enforcement": "active",
				"bypass_actors": [{"actor_type": "User", "actor_id": 1, "login": "octocat"}],
				"rules": [{"type": "pull_request"}, {"type": "deletion"}]
			}`)
		case "/repos/acme/app/environments":
			writeGitHubJSON(w, `{
				"total_count": 1,
				"environments": [{
					"name": "production",
					"protection_rules": [
						{
							"type": "required_reviewers",
							"prevent_self_review": true,
							"reviewers": [{"type": "User", "reviewer": {"login": "env-reviewer"}}]
						},
						{"type": "wait_timer", "wait_timer": 30}
					],
					"deployment_branch_policy": {
						"protected_branches": true,
						"custom_branch_policies": false
					}
				}]
			}`)
		case "/repos/acme/app/environments/production/secrets":
			writeGitHubJSON(w, `{"total_count": 1, "secrets": [{"name": "PROD_TOKEN"}]}`)
		case "/repos/acme/app/environments/production/variables":
			writeGitHubJSON(w, `{
				"total_count": 1,
				"variables": [{"name": "ENV_REGION", "value": "env-variable-value-do-not-store"}]
			}`)
		case "/repos/acme/app/hooks":
			writeGitHubJSON(w, `[{
				"id": 4,
				"active": true,
				"events": ["push", "pull_request"],
				"config": {
					"url": "https://example.com/hooks/app",
					"content_type": "json",
					"insecure_ssl": "0",
					"secret": "webhook-secret-do-not-store"
				}
			}]`)
		case "/repos/acme/app/actions/secrets":
			writeGitHubJSON(w, `{"total_count": 1, "secrets": [{"name": "GHA_TOKEN"}]}`)
		case "/repos/acme/app/dependabot/secrets":
			writeGitHubJSON(w, `{"total_count": 1, "secrets": [{"name": "DEPLOY_KEY"}]}`)
		case "/repos/acme/app/actions/variables":
			writeGitHubJSON(w, `{
				"total_count": 1,
				"variables": [{"name": "APP_ENV", "value": "variable-value-do-not-store"}]
			}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	observations, err := ListGitHubRepositories(t.Context(), server.Client(), server.URL)
	require.NoError(t, err)
	require.Len(t, observations, 1)

	observed := observations[0]
	assert.Equal(t, "1296269", observed.ExternalID)
	assert.Equal(t, "acme/app", observed.Name)
	assert.Nil(t, observed.Region)
	assert.Equal(t, GitHubRepositorySchemaVersion, observed.SchemaVersion)
	assert.Equal(
		t,
		[]AssetTag{
			{Key: "topic", Value: "api"},
			{Key: "topic", Value: "payments"},
		},
		observed.Tags,
	)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)

	encoded := string(raw)

	for _, secret := range []string{
		"variable-value-do-not-store",
		"env-variable-value-do-not-store",
		"webhook-secret-do-not-store",
		"restricted-user",
		"env-reviewer",
		"octocat",
	} {
		assert.NotContains(t, encoded, secret)
	}

	assert.JSONEq(t, `{
		"visibility": "private",
		"default_branch": "main",
		"private": true,
		"archived": false,
		"disabled": false,
		"fork": false,
		"branch_protection": [{
			"branch": "main",
			"enabled": true,
			"enforce_admins": true,
			"required_status_checks": true,
			"strict_status_checks": true,
			"status_check_contexts": ["ci"],
			"required_approving_review_count": 2,
			"dismiss_stale_reviews": true,
			"require_code_owner_reviews": true,
			"require_last_push_approval": true,
			"required_signatures": true,
			"required_linear_history": true,
			"allow_force_pushes": false,
			"allow_deletions": false,
			"required_conversation_resolution": true,
			"lock_branch": false,
			"restrictions": true
		}],
		"rulesets": [{
			"id": 7,
			"name": "protect-main",
			"target": "branch",
			"enforcement": "active",
			"rule_types": ["deletion", "pull_request"]
		}],
		"environments": [{
			"name": "production",
			"protection_rule_types": ["required_reviewers", "wait_timer"],
			"prevent_self_review": true,
			"wait_timer": 30,
			"protected_branches": true,
			"custom_branch_policies": false,
			"secret_names": ["PROD_TOKEN"],
			"variable_names": ["ENV_REGION"]
		}],
		"webhooks": [{
			"id": 4,
			"active": true,
			"events": ["pull_request", "push"],
			"url": "https://example.com/hooks/app",
			"content_type": "json",
			"insecure_ssl": false
		}],
		"action_secret_names": ["GHA_TOKEN"],
		"dependabot_secret_names": ["DEPLOY_KEY"],
		"action_variable_names": ["APP_ENV"]
	}`, encoded)
}

func TestListGitHubRepositories_UnprotectedBranch(t *testing.T) {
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
					"default_branch": "main",
					"owner": {"login": "acme"}
				}]
			}`)
		case "/repos/acme/app/branches/main/protection":
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"message":"branch protection not enabled"}`)
		case "/repos/acme/app/rulesets", "/repos/acme/app/hooks":
			writeGitHubJSON(w, `[]`)
		case "/repos/acme/app/environments":
			writeGitHubJSON(w, `{"total_count": 0, "environments": []}`)
		case "/repos/acme/app/actions/secrets", "/repos/acme/app/dependabot/secrets":
			writeGitHubJSON(w, `{"total_count": 0, "secrets": []}`)
		case "/repos/acme/app/actions/variables":
			writeGitHubJSON(w, `{"total_count": 0, "variables": []}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	observations, err := ListGitHubRepositories(t.Context(), server.Client(), server.URL)
	require.NoError(t, err)
	require.Len(t, observations, 1)

	configured, ok := observations[0].Configuration.(GitHubRepositoryConfiguration)
	require.True(t, ok)
	require.Len(t, configured.BranchProtection, 1)
	assert.Equal(t, "main", configured.BranchProtection[0].Branch)
	assert.False(t, configured.BranchProtection[0].Enabled)
	assert.Empty(t, configured.Rulesets)
	assert.Empty(t, configured.Webhooks)
	assert.Empty(t, configured.ActionSecretNames)
}

func TestListGitHubRepositories_DefaultBranchProtectionOnly(t *testing.T) {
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
					"default_branch": "main",
					"owner": {"login": "acme"}
				}]
			}`)
		case "/repos/acme/app/branches":
			writeGitHubJSON(w, `[{"name":"develop","protected":true},{"name":"main","protected":true}]`)
		case "/repos/acme/app/branches/main/protection":
			writeGitHubJSON(w, `{"enforce_admins": {"enabled": true}}`)
		case "/repos/acme/app/branches/develop/protection":
			writeGitHubJSON(w, `{"enforce_admins": {"enabled": false}}`)
		case "/repos/acme/app/rulesets", "/repos/acme/app/hooks":
			writeGitHubJSON(w, `[]`)
		case "/repos/acme/app/environments":
			writeGitHubJSON(w, `{"total_count": 0, "environments": []}`)
		case "/repos/acme/app/actions/secrets", "/repos/acme/app/dependabot/secrets":
			writeGitHubJSON(w, `{"total_count": 0, "secrets": []}`)
		case "/repos/acme/app/actions/variables":
			writeGitHubJSON(w, `{"total_count": 0, "variables": []}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	observations, err := ListGitHubRepositories(t.Context(), server.Client(), server.URL)
	require.NoError(t, err)
	require.Len(t, observations, 1)

	configured, ok := observations[0].Configuration.(GitHubRepositoryConfiguration)
	require.True(t, ok)
	require.Len(t, configured.BranchProtection, 1)
	assert.Equal(t, "main", configured.BranchProtection[0].Branch)
	assert.True(t, configured.BranchProtection[0].Enabled)
	assert.True(t, configured.BranchProtection[0].EnforceAdmins)
}

func TestListGitHubRepositories_StatusErrorOmitsBody(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"message":"secret-body-do-not-store"}`)
	}))
	t.Cleanup(server.Close)

	observations, err := ListGitHubRepositories(t.Context(), server.Client(), server.URL)
	require.Error(t, err)
	assert.Nil(t, observations)
	assert.ErrorContains(t, err, "status 500")
	assert.NotContains(t, err.Error(), "secret-body-do-not-store")
}

func TestListGitHubRepositories_PageLimitReturnsNoObservations(t *testing.T) {
	t.Parallel()

	body := fullInstallationPage(1_000_000)
	pages := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/installation/repositories" {
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)

			return
		}

		pages++
		if pages > maxAssetListPages {
			t.Errorf("fetched page %d", pages)
		}

		writeGitHubJSON(w, body)
	}))
	t.Cleanup(server.Close)

	observations, err := ListGitHubRepositories(t.Context(), server.Client(), server.URL)
	require.ErrorIs(t, err, errAssetPageLimit)
	assert.Nil(t, observations)
	assert.Equal(t, maxAssetListPages, pages)
}

func TestListGitHubRepositories_MissingSession(t *testing.T) {
	t.Parallel()

	observations, err := ListGitHubRepositories(t.Context(), nil, "https://api.github.com")
	require.Error(t, err)
	assert.Nil(t, observations)
	assert.ErrorContains(t, err, "missing session")
}

func writeGitHubJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, body)
}

func fullInstallationPage(total int) string {
	repos := make([]map[string]any, githubPerPage)
	for i := range repos {
		repos[i] = map[string]any{
			"id":        i + 1,
			"name":      "app",
			"full_name": "acme/app",
			"owner":     map[string]string{"login": "acme"},
		}
	}

	body, err := json.Marshal(map[string]any{
		"total_count":  total,
		"repositories": repos,
	})
	if err != nil {
		panic(err)
	}

	return string(body)
}
