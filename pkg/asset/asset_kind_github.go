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
	"go.probo.inc/probo/pkg/coredata"
)

const (
	GitHubOrganizationKind          = "github.organization"
	GitHubOrganizationSchemaVersion = 1

	GitHubRepositoryKind          = "github.repository"
	GitHubRepositorySchemaVersion = 1
)

type (
	// GitHubOrganizationConfiguration is schema version 1. encoding/json
	// ignores unknown fields. Pointer fields stay null when GitHub omits
	// them from the organization payload. Plan, billing, and secret
	// values are not fields of this schema.
	GitHubOrganizationConfiguration struct {
		Login                                                 string  `json:"login"`
		Name                                                  string  `json:"name"`
		Description                                           string  `json:"description"`
		IsVerified                                            bool    `json:"is_verified"`
		TwoFactorRequirementEnabled                           *bool   `json:"two_factor_requirement_enabled"`
		DefaultRepositoryPermission                           *string `json:"default_repository_permission"`
		DefaultRepositoryBranch                               *string `json:"default_repository_branch"`
		MembersCanCreateRepositories                          *bool   `json:"members_can_create_repositories"`
		MembersCanCreatePublicRepositories                    *bool   `json:"members_can_create_public_repositories"`
		MembersCanCreatePrivateRepositories                   *bool   `json:"members_can_create_private_repositories"`
		MembersCanCreateInternalRepositories                  *bool   `json:"members_can_create_internal_repositories"`
		MembersCanCreatePages                                 *bool   `json:"members_can_create_pages"`
		MembersCanCreatePublicPages                           *bool   `json:"members_can_create_public_pages"`
		MembersCanCreatePrivatePages                          *bool   `json:"members_can_create_private_pages"`
		MembersCanDeleteRepositories                          *bool   `json:"members_can_delete_repositories"`
		MembersCanChangeRepoVisibility                        *bool   `json:"members_can_change_repo_visibility"`
		MembersCanInviteOutsideCollaborators                  *bool   `json:"members_can_invite_outside_collaborators"`
		MembersCanCreateTeams                                 *bool   `json:"members_can_create_teams"`
		MembersCanForkPrivateRepositories                     *bool   `json:"members_can_fork_private_repositories"`
		WebCommitSignoffRequired                              *bool   `json:"web_commit_signoff_required"`
		DeployKeysEnabledForRepositories                      *bool   `json:"deploy_keys_enabled_for_repositories"`
		DependencyGraphEnabledForNewRepositories              *bool   `json:"dependency_graph_enabled_for_new_repositories"`
		DependabotAlertsEnabledForNewRepositories             *bool   `json:"dependabot_alerts_enabled_for_new_repositories"`
		DependabotSecurityUpdatesEnabledForNewRepositories    *bool   `json:"dependabot_security_updates_enabled_for_new_repositories"`
		AdvancedSecurityEnabledForNewRepositories             *bool   `json:"advanced_security_enabled_for_new_repositories"`
		SecretScanningEnabledForNewRepositories               *bool   `json:"secret_scanning_enabled_for_new_repositories"`
		SecretScanningPushProtectionEnabledForNewRepositories *bool   `json:"secret_scanning_push_protection_enabled_for_new_repositories"`
	}

	// GitHubRepositoryConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones. Secret and
	// variable values are not fields of this schema.
	GitHubRepositoryConfiguration struct {
		Visibility            string                                `json:"visibility"`
		DefaultBranch         string                                `json:"default_branch"`
		Private               bool                                  `json:"private"`
		Archived              bool                                  `json:"archived"`
		Disabled              bool                                  `json:"disabled"`
		Fork                  bool                                  `json:"fork"`
		BranchProtection      []GitHubBranchProtectionConfiguration `json:"branch_protection"`
		Rulesets              []GitHubRulesetConfiguration          `json:"rulesets"`
		Environments          []GitHubEnvironmentConfiguration      `json:"environments"`
		Webhooks              []GitHubWebhookConfiguration          `json:"webhooks"`
		ActionSecretNames     []string                              `json:"action_secret_names"`
		DependabotSecretNames []string                              `json:"dependabot_secret_names"`
		ActionVariableNames   []string                              `json:"action_variable_names"`
	}

	// GitHubBranchProtectionConfiguration is schema version 1.
	// encoding/json ignores unknown fields and zero-fills missing ones.
	GitHubBranchProtectionConfiguration struct {
		Branch                         string   `json:"branch"`
		Enabled                        bool     `json:"enabled"`
		EnforceAdmins                  bool     `json:"enforce_admins"`
		RequiredStatusChecks           bool     `json:"required_status_checks"`
		StrictStatusChecks             bool     `json:"strict_status_checks"`
		StatusCheckContexts            []string `json:"status_check_contexts"`
		RequiredApprovingReviewCount   int      `json:"required_approving_review_count"`
		DismissStaleReviews            bool     `json:"dismiss_stale_reviews"`
		RequireCodeOwnerReviews        bool     `json:"require_code_owner_reviews"`
		RequireLastPushApproval        bool     `json:"require_last_push_approval"`
		RequiredSignatures             bool     `json:"required_signatures"`
		RequiredLinearHistory          bool     `json:"required_linear_history"`
		AllowForcePushes               bool     `json:"allow_force_pushes"`
		AllowDeletions                 bool     `json:"allow_deletions"`
		RequiredConversationResolution bool     `json:"required_conversation_resolution"`
		LockBranch                     bool     `json:"lock_branch"`
		Restrictions                   bool     `json:"restrictions"`
	}

	// GitHubRulesetConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	GitHubRulesetConfiguration struct {
		ID          int64    `json:"id"`
		Name        string   `json:"name"`
		Target      string   `json:"target"`
		Enforcement string   `json:"enforcement"`
		RuleTypes   []string `json:"rule_types"`
	}

	// GitHubEnvironmentConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	GitHubEnvironmentConfiguration struct {
		Name                 string   `json:"name"`
		ProtectionRuleTypes  []string `json:"protection_rule_types"`
		PreventSelfReview    bool     `json:"prevent_self_review"`
		WaitTimer            int      `json:"wait_timer"`
		ProtectedBranches    bool     `json:"protected_branches"`
		CustomBranchPolicies bool     `json:"custom_branch_policies"`
		SecretNames          []string `json:"secret_names"`
		VariableNames        []string `json:"variable_names"`
	}

	// GitHubWebhookConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones. The signing
	// secret is not a field.
	GitHubWebhookConfiguration struct {
		ID          int64    `json:"id"`
		Active      bool     `json:"active"`
		Events      []string `json:"events"`
		URL         string   `json:"url"`
		ContentType string   `json:"content_type"`
		InsecureSSL bool     `json:"insecure_ssl"`
	}
)

var githubAssetKinds = []assetKind{
	{
		key:      GitHubOrganizationKind,
		provider: coredata.ConnectorProviderGitHub,
		listHTTP: ListGitHubOrganizations,
	},
	{
		key:      GitHubRepositoryKind,
		provider: coredata.ConnectorProviderGitHub,
		listHTTP: ListGitHubRepositories,
	},
}
