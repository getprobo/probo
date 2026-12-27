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
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// ListGitHubOrganizations lists the organization that owns the
// installation. Configuration stores GET /orgs/{org} fields only.
// Plan, billing, and secret values are left out. A list error returns
// no observations, so that kind writes nothing.
func ListGitHubOrganizations(
	ctx context.Context,
	client *http.Client,
	apiBase string,
) ([]AssetObservation, error) {
	if client == nil {
		return nil, fmt.Errorf("cannot list organizations: missing session")
	}

	if apiBase == "" {
		return nil, fmt.Errorf("cannot list organizations: missing API base")
	}

	login, err := githubInstallationOrganization(ctx, client, apiBase)
	if err != nil {
		return nil, err
	}

	org, err := fetchGitHubOrganization(ctx, client, apiBase, login)
	if err != nil {
		return nil, err
	}

	observed, err := observeOrganization(org)
	if err != nil {
		return nil, err
	}

	return []AssetObservation{observed}, nil
}

func githubInstallationOrganization(
	ctx context.Context,
	client *http.Client,
	apiBase string,
) (string, error) {
	endpoint, err := githubPagedEndpoint(apiBase, 1, nil, "installation", "repositories")
	if err != nil {
		return "", err
	}

	status, body, err := githubGet(ctx, client, "organization", endpoint)
	if err != nil {
		return "", err
	}

	if status < 200 || status >= 300 {
		return "", fmt.Errorf("cannot list organization: status %d", status)
	}

	repos, _, err := decodeGitHubRepositories(body)
	if err != nil {
		return "", fmt.Errorf("cannot list organization: %w", err)
	}

	if len(repos) == 0 {
		return "", fmt.Errorf("cannot list organization: missing organization")
	}

	login, _, err := repos[0].ownerRepo()
	if err != nil {
		return "", fmt.Errorf("cannot list organization: missing organization")
	}

	return login, nil
}

func fetchGitHubOrganization(
	ctx context.Context,
	client *http.Client,
	apiBase string,
	login string,
) (githubOrganization, error) {
	endpoint, err := githubEndpoint(apiBase, "orgs", login)
	if err != nil {
		return githubOrganization{}, err
	}

	status, body, err := githubGet(ctx, client, "organization", endpoint)
	if err != nil {
		return githubOrganization{}, err
	}

	if status < 200 || status >= 300 {
		return githubOrganization{}, fmt.Errorf("cannot list organization: status %d", status)
	}

	var org githubOrganization
	if err := json.Unmarshal(body, &org); err != nil {
		return githubOrganization{}, fmt.Errorf("cannot list organization: %w", err)
	}

	return org, nil
}

func observeOrganization(org githubOrganization) (AssetObservation, error) {
	if org.ID <= 0 {
		return AssetObservation{}, fmt.Errorf("cannot map organization: missing id")
	}

	if org.Login == "" {
		return AssetObservation{}, fmt.Errorf("cannot map organization: missing name")
	}

	return AssetObservation{
		ExternalID:    strconv.FormatInt(org.ID, 10),
		Name:          org.Login,
		Configuration: mapOrganizationConfiguration(org),
		SchemaVersion: GitHubOrganizationSchemaVersion,
	}, nil
}

func mapOrganizationConfiguration(org githubOrganization) GitHubOrganizationConfiguration {
	return GitHubOrganizationConfiguration{
		Login:                                                 org.Login,
		Name:                                                  org.Name,
		Description:                                           org.Description,
		IsVerified:                                            org.IsVerified,
		TwoFactorRequirementEnabled:                           org.TwoFactorRequirementEnabled,
		DefaultRepositoryPermission:                           org.DefaultRepositoryPermission,
		DefaultRepositoryBranch:                               org.DefaultRepositoryBranch,
		MembersCanCreateRepositories:                          org.MembersCanCreateRepositories,
		MembersCanCreatePublicRepositories:                    org.MembersCanCreatePublicRepositories,
		MembersCanCreatePrivateRepositories:                   org.MembersCanCreatePrivateRepositories,
		MembersCanCreateInternalRepositories:                  org.MembersCanCreateInternalRepositories,
		MembersCanCreatePages:                                 org.MembersCanCreatePages,
		MembersCanCreatePublicPages:                           org.MembersCanCreatePublicPages,
		MembersCanCreatePrivatePages:                          org.MembersCanCreatePrivatePages,
		MembersCanDeleteRepositories:                          org.MembersCanDeleteRepositories,
		MembersCanChangeRepoVisibility:                        org.MembersCanChangeRepoVisibility,
		MembersCanInviteOutsideCollaborators:                  org.MembersCanInviteOutsideCollaborators,
		MembersCanCreateTeams:                                 org.MembersCanCreateTeams,
		MembersCanForkPrivateRepositories:                     org.MembersCanForkPrivateRepositories,
		WebCommitSignoffRequired:                              org.WebCommitSignoffRequired,
		DeployKeysEnabledForRepositories:                      org.DeployKeysEnabledForRepositories,
		DependencyGraphEnabledForNewRepositories:              org.DependencyGraphEnabledForNewRepositories,
		DependabotAlertsEnabledForNewRepositories:             org.DependabotAlertsEnabledForNewRepositories,
		DependabotSecurityUpdatesEnabledForNewRepositories:    org.DependabotSecurityUpdatesEnabledForNewRepositories,
		AdvancedSecurityEnabledForNewRepositories:             org.AdvancedSecurityEnabledForNewRepositories,
		SecretScanningEnabledForNewRepositories:               org.SecretScanningEnabledForNewRepositories,
		SecretScanningPushProtectionEnabledForNewRepositories: org.SecretScanningPushProtectionEnabledForNewRepositories,
	}
}

type githubOrganization struct {
	ID          int64  `json:"id"`
	Login       string `json:"login"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsVerified  bool   `json:"is_verified"`

	TwoFactorRequirementEnabled *bool   `json:"two_factor_requirement_enabled"`
	DefaultRepositoryPermission *string `json:"default_repository_permission"`
	DefaultRepositoryBranch     *string `json:"default_repository_branch"`

	MembersCanCreateRepositories         *bool `json:"members_can_create_repositories"`
	MembersCanCreatePublicRepositories   *bool `json:"members_can_create_public_repositories"`
	MembersCanCreatePrivateRepositories  *bool `json:"members_can_create_private_repositories"`
	MembersCanCreateInternalRepositories *bool `json:"members_can_create_internal_repositories"`
	MembersCanCreatePages                *bool `json:"members_can_create_pages"`
	MembersCanCreatePublicPages          *bool `json:"members_can_create_public_pages"`
	MembersCanCreatePrivatePages         *bool `json:"members_can_create_private_pages"`
	MembersCanDeleteRepositories         *bool `json:"members_can_delete_repositories"`
	MembersCanChangeRepoVisibility       *bool `json:"members_can_change_repo_visibility"`
	MembersCanInviteOutsideCollaborators *bool `json:"members_can_invite_outside_collaborators"`
	MembersCanCreateTeams                *bool `json:"members_can_create_teams"`
	MembersCanForkPrivateRepositories    *bool `json:"members_can_fork_private_repositories"`
	WebCommitSignoffRequired             *bool `json:"web_commit_signoff_required"`
	DeployKeysEnabledForRepositories     *bool `json:"deploy_keys_enabled_for_repositories"`

	DependencyGraphEnabledForNewRepositories              *bool `json:"dependency_graph_enabled_for_new_repositories"`
	DependabotAlertsEnabledForNewRepositories             *bool `json:"dependabot_alerts_enabled_for_new_repositories"`
	DependabotSecurityUpdatesEnabledForNewRepositories    *bool `json:"dependabot_security_updates_enabled_for_new_repositories"`
	AdvancedSecurityEnabledForNewRepositories             *bool `json:"advanced_security_enabled_for_new_repositories"`
	SecretScanningEnabledForNewRepositories               *bool `json:"secret_scanning_enabled_for_new_repositories"`
	SecretScanningPushProtectionEnabledForNewRepositories *bool `json:"secret_scanning_push_protection_enabled_for_new_repositories"`
}
