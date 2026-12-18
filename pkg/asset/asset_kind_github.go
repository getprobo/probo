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
	GitHubRepositoryKind          = "github.repository"
	GitHubRepositorySchemaVersion = 1
)

type (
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
		key:      GitHubRepositoryKind,
		provider: coredata.ConnectorProviderGitHub,
		listHTTP: ListGitHubRepositories,
	},
}
