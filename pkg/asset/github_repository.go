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
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
)

const (
	githubPerPage       = 100
	githubResponseLimit = 8 << 20

	githubAPIVersion = "2022-11-28"
	githubAPIAccept  = "application/vnd.github+json"
)

// ListGitHubRepositories lists the repositories the installation can access.
// Secret and variable values are left out of the configuration. A list error
// returns no observations, so that kind writes nothing.
func ListGitHubRepositories(
	ctx context.Context,
	client *http.Client,
	apiBase string,
) ([]AssetObservation, error) {
	if client == nil {
		return nil, fmt.Errorf("cannot list repositories: missing session")
	}

	if apiBase == "" {
		return nil, fmt.Errorf("cannot list repositories: missing API base")
	}

	repos, err := listInstallationRepositories(ctx, client, apiBase)
	if err != nil {
		return nil, err
	}

	observations := make([]AssetObservation, 0, len(repos))

	for _, repo := range repos {
		observed, err := observeRepository(ctx, client, apiBase, repo)
		if err != nil {
			return nil, err
		}

		observations = append(observations, observed)
	}

	return observations, nil
}

func listInstallationRepositories(
	ctx context.Context,
	client *http.Client,
	apiBase string,
) ([]githubRepository, error) {
	return githubCollect(
		ctx,
		client,
		"repositories",
		func(page int) (string, error) {
			return githubPagedEndpoint(apiBase, page, nil, "installation", "repositories")
		},
		decodeGitHubRepositories,
	)
}

func observeRepository(
	ctx context.Context,
	client *http.Client,
	apiBase string,
	repo githubRepository,
) (AssetObservation, error) {
	if repo.ID <= 0 {
		return AssetObservation{}, fmt.Errorf("cannot map repository: missing id")
	}

	name, err := repo.assetName()
	if err != nil {
		return AssetObservation{}, err
	}

	owner, repoName, err := repo.ownerRepo()
	if err != nil {
		return AssetObservation{}, err
	}

	configuration, err := loadRepositoryConfiguration(ctx, client, apiBase, owner, repoName, repo)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID:    strconv.FormatInt(repo.ID, 10),
		Name:          name,
		Configuration: configuration,
		SchemaVersion: GitHubRepositorySchemaVersion,
		Tags:          githubTopicTags(repo.Topics),
	}, nil
}

func loadRepositoryConfiguration(
	ctx context.Context,
	client *http.Client,
	apiBase string,
	owner string,
	repoName string,
	repo githubRepository,
) (GitHubRepositoryConfiguration, error) {
	protection, err := loadBranchProtection(ctx, client, apiBase, owner, repoName, repo.DefaultBranch)
	if err != nil {
		return GitHubRepositoryConfiguration{}, err
	}

	rulesets, err := loadRulesets(ctx, client, apiBase, owner, repoName)
	if err != nil {
		return GitHubRepositoryConfiguration{}, err
	}

	environments, err := loadEnvironments(ctx, client, apiBase, owner, repoName)
	if err != nil {
		return GitHubRepositoryConfiguration{}, err
	}

	webhooks, err := loadWebhooks(ctx, client, apiBase, owner, repoName)
	if err != nil {
		return GitHubRepositoryConfiguration{}, err
	}

	actionSecrets, err := loadNamedPage(
		ctx,
		client,
		apiBase,
		"action secrets",
		"secrets",
		"repos",
		owner,
		repoName,
		"actions",
		"secrets",
	)
	if err != nil {
		return GitHubRepositoryConfiguration{}, err
	}

	dependabotSecrets, err := loadNamedPage(
		ctx,
		client,
		apiBase,
		"dependabot secrets",
		"secrets",
		"repos",
		owner,
		repoName,
		"dependabot",
		"secrets",
	)
	if err != nil {
		return GitHubRepositoryConfiguration{}, err
	}

	variables, err := loadNamedPage(
		ctx,
		client,
		apiBase,
		"action variables",
		"variables",
		"repos",
		owner,
		repoName,
		"actions",
		"variables",
	)
	if err != nil {
		return GitHubRepositoryConfiguration{}, err
	}

	return GitHubRepositoryConfiguration{
		Visibility:            repo.Visibility,
		DefaultBranch:         repo.DefaultBranch,
		Private:               repo.Private,
		Archived:              repo.Archived,
		Disabled:              repo.Disabled,
		Fork:                  repo.Fork,
		BranchProtection:      protection,
		Rulesets:              rulesets,
		Environments:          environments,
		Webhooks:              webhooks,
		ActionSecretNames:     actionSecrets,
		DependabotSecretNames: dependabotSecrets,
		ActionVariableNames:   variables,
	}, nil
}

func loadBranchProtection(
	ctx context.Context,
	client *http.Client,
	apiBase string,
	owner string,
	repoName string,
	defaultBranch string,
) ([]GitHubBranchProtectionConfiguration, error) {
	listed, err := githubCollect(
		ctx,
		client,
		"protected branches",
		func(page int) (string, error) {
			return githubPagedEndpoint(
				apiBase,
				page,
				url.Values{"protected": {"true"}},
				"repos",
				owner,
				repoName,
				"branches",
			)
		},
		decodeGitHubBranches,
	)
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(listed)+1)
	seen := make(map[string]struct{}, len(listed)+1)
	add := func(name string) {
		if name == "" {
			return
		}

		if _, ok := seen[name]; ok {
			return
		}

		seen[name] = struct{}{}
		names = append(names, name)
	}

	add(defaultBranch)

	for _, branch := range listed {
		add(branch.Name)
	}

	slices.Sort(names)

	configured := make([]GitHubBranchProtectionConfiguration, 0, len(names))

	for _, name := range names {
		protection, err := fetchBranchProtection(ctx, client, apiBase, owner, repoName, name)
		if err != nil {
			return nil, err
		}

		configured = append(configured, protection)
	}

	return configured, nil
}

func fetchBranchProtection(
	ctx context.Context,
	client *http.Client,
	apiBase string,
	owner string,
	repoName string,
	branch string,
) (GitHubBranchProtectionConfiguration, error) {
	endpoint, err := githubEndpoint(
		apiBase,
		"repos",
		owner,
		repoName,
		"branches",
		branch,
		"protection",
	)
	if err != nil {
		return GitHubBranchProtectionConfiguration{}, err
	}

	status, body, err := githubGet(ctx, client, "branch protection", endpoint)
	if err != nil {
		return GitHubBranchProtectionConfiguration{}, err
	}

	// GitHub answers 404 when the branch has no protection rules.
	if status == http.StatusNotFound {
		return disabledBranchProtection(branch), nil
	}

	if status < 200 || status >= 300 {
		return GitHubBranchProtectionConfiguration{}, fmt.Errorf("cannot list branch protection: status %d", status)
	}

	var payload githubProtection
	if err := json.Unmarshal(body, &payload); err != nil {
		return GitHubBranchProtectionConfiguration{}, fmt.Errorf("cannot list branch protection: %w", err)
	}

	return mapBranchProtection(branch, &payload), nil
}

func disabledBranchProtection(branch string) GitHubBranchProtectionConfiguration {
	return GitHubBranchProtectionConfiguration{
		Branch:              branch,
		StatusCheckContexts: []string{},
	}
}

func mapBranchProtection(branch string, payload *githubProtection) GitHubBranchProtectionConfiguration {
	configured := GitHubBranchProtectionConfiguration{
		Branch:              branch,
		Enabled:             true,
		StatusCheckContexts: []string{},
	}

	if payload == nil {
		return configured
	}

	if payload.RequiredStatusChecks != nil {
		configured.RequiredStatusChecks = true
		configured.StrictStatusChecks = payload.RequiredStatusChecks.Strict

		contexts := make([]string, 0, len(payload.RequiredStatusChecks.Contexts)+len(payload.RequiredStatusChecks.Checks))
		for _, contextName := range payload.RequiredStatusChecks.Contexts {
			if contextName != "" {
				contexts = append(contexts, contextName)
			}
		}

		for _, check := range payload.RequiredStatusChecks.Checks {
			if check.Context != "" {
				contexts = append(contexts, check.Context)
			}
		}

		configured.StatusCheckContexts = githubStrings(contexts)
	}

	if payload.EnforceAdmins != nil {
		configured.EnforceAdmins = payload.EnforceAdmins.Enabled
	}

	if payload.RequiredPullRequestReviews != nil {
		reviews := payload.RequiredPullRequestReviews
		configured.RequiredApprovingReviewCount = reviews.RequiredApprovingReviewCount
		configured.DismissStaleReviews = reviews.DismissStaleReviews
		configured.RequireCodeOwnerReviews = reviews.RequireCodeOwnerReviews
		configured.RequireLastPushApproval = reviews.RequireLastPushApproval
	}

	if payload.RequiredSignatures != nil {
		configured.RequiredSignatures = payload.RequiredSignatures.Enabled
	}

	if payload.RequiredLinearHistory != nil {
		configured.RequiredLinearHistory = payload.RequiredLinearHistory.Enabled
	}

	if payload.AllowForcePushes != nil {
		configured.AllowForcePushes = payload.AllowForcePushes.Enabled
	}

	if payload.AllowDeletions != nil {
		configured.AllowDeletions = payload.AllowDeletions.Enabled
	}

	if payload.RequiredConversationResolution != nil {
		configured.RequiredConversationResolution = payload.RequiredConversationResolution.Enabled
	}

	if payload.LockBranch != nil {
		configured.LockBranch = payload.LockBranch.Enabled
	}

	configured.Restrictions = payload.Restrictions != nil

	return configured
}

func loadRulesets(
	ctx context.Context,
	client *http.Client,
	apiBase string,
	owner string,
	repoName string,
) ([]GitHubRulesetConfiguration, error) {
	summaries, err := githubCollect(
		ctx,
		client,
		"rulesets",
		func(page int) (string, error) {
			return githubPagedEndpoint(apiBase, page, nil, "repos", owner, repoName, "rulesets")
		},
		decodeGitHubRulesetSummaries,
	)
	if err != nil {
		return nil, err
	}

	configured := make([]GitHubRulesetConfiguration, 0, len(summaries))

	for _, summary := range summaries {
		if summary.ID <= 0 {
			return nil, fmt.Errorf("cannot map ruleset: missing id")
		}

		ruleset, err := fetchRuleset(ctx, client, apiBase, owner, repoName, summary.ID)
		if err != nil {
			return nil, err
		}

		configured = append(configured, ruleset)
	}

	slices.SortFunc(configured, func(a, b GitHubRulesetConfiguration) int {
		return cmp.Compare(a.ID, b.ID)
	})

	if len(configured) == 0 {
		return []GitHubRulesetConfiguration{}, nil
	}

	return configured, nil
}

func fetchRuleset(
	ctx context.Context,
	client *http.Client,
	apiBase string,
	owner string,
	repoName string,
	id int64,
) (GitHubRulesetConfiguration, error) {
	endpoint, err := githubEndpoint(
		apiBase,
		"repos",
		owner,
		repoName,
		"rulesets",
		strconv.FormatInt(id, 10),
	)
	if err != nil {
		return GitHubRulesetConfiguration{}, err
	}

	status, body, err := githubGet(ctx, client, "ruleset", endpoint)
	if err != nil {
		return GitHubRulesetConfiguration{}, err
	}

	if status < 200 || status >= 300 {
		return GitHubRulesetConfiguration{}, fmt.Errorf("cannot list ruleset: status %d", status)
	}

	var payload githubRuleset
	if err := json.Unmarshal(body, &payload); err != nil {
		return GitHubRulesetConfiguration{}, fmt.Errorf("cannot list ruleset: %w", err)
	}

	types := make([]string, 0, len(payload.Rules))
	for _, rule := range payload.Rules {
		if rule.Type != "" {
			types = append(types, rule.Type)
		}
	}

	rulesetID := payload.ID
	if rulesetID == 0 {
		rulesetID = id
	}

	return GitHubRulesetConfiguration{
		ID:          rulesetID,
		Name:        payload.Name,
		Target:      payload.Target,
		Enforcement: payload.Enforcement,
		RuleTypes:   githubStrings(types),
	}, nil
}

func loadEnvironments(
	ctx context.Context,
	client *http.Client,
	apiBase string,
	owner string,
	repoName string,
) ([]GitHubEnvironmentConfiguration, error) {
	listed, err := githubCollect(
		ctx,
		client,
		"environments",
		func(page int) (string, error) {
			return githubPagedEndpoint(apiBase, page, nil, "repos", owner, repoName, "environments")
		},
		decodeGitHubEnvironments,
	)
	if err != nil {
		return nil, err
	}

	configured := make([]GitHubEnvironmentConfiguration, 0, len(listed))

	for _, environment := range listed {
		if environment.Name == "" {
			return nil, fmt.Errorf("cannot map environment: missing name")
		}

		secrets, err := loadNamedPage(
			ctx,
			client,
			apiBase,
			"environment secrets",
			"secrets",
			"repos",
			owner,
			repoName,
			"environments",
			environment.Name,
			"secrets",
		)
		if err != nil {
			return nil, err
		}

		variables, err := loadNamedPage(
			ctx,
			client,
			apiBase,
			"environment variables",
			"variables",
			"repos",
			owner,
			repoName,
			"environments",
			environment.Name,
			"variables",
		)
		if err != nil {
			return nil, err
		}

		configured = append(configured, mapEnvironment(environment, secrets, variables))
	}

	slices.SortFunc(configured, func(a, b GitHubEnvironmentConfiguration) int {
		return strings.Compare(a.Name, b.Name)
	})

	if len(configured) == 0 {
		return []GitHubEnvironmentConfiguration{}, nil
	}

	return configured, nil
}

func mapEnvironment(
	environment githubEnvironment,
	secrets []string,
	variables []string,
) GitHubEnvironmentConfiguration {
	types := make([]string, 0, len(environment.ProtectionRules))
	preventSelfReview := false
	waitTimer := 0

	for _, rule := range environment.ProtectionRules {
		if rule.Type != "" {
			types = append(types, rule.Type)
		}

		if rule.PreventSelfReview {
			preventSelfReview = true
		}

		if rule.WaitTimer > waitTimer {
			waitTimer = rule.WaitTimer
		}
	}

	configured := GitHubEnvironmentConfiguration{
		Name:                environment.Name,
		ProtectionRuleTypes: githubStrings(types),
		PreventSelfReview:   preventSelfReview,
		WaitTimer:           waitTimer,
		SecretNames:         secrets,
		VariableNames:       variables,
	}

	if environment.DeploymentBranchPolicy != nil {
		configured.ProtectedBranches = environment.DeploymentBranchPolicy.ProtectedBranches
		configured.CustomBranchPolicies = environment.DeploymentBranchPolicy.CustomBranchPolicies
	}

	return configured
}

func loadWebhooks(
	ctx context.Context,
	client *http.Client,
	apiBase string,
	owner string,
	repoName string,
) ([]GitHubWebhookConfiguration, error) {
	listed, err := githubCollect(
		ctx,
		client,
		"webhooks",
		func(page int) (string, error) {
			return githubPagedEndpoint(apiBase, page, nil, "repos", owner, repoName, "hooks")
		},
		decodeGitHubHooks,
	)
	if err != nil {
		return nil, err
	}

	configured := make([]GitHubWebhookConfiguration, 0, len(listed))

	for _, hook := range listed {
		if hook.ID <= 0 {
			return nil, fmt.Errorf("cannot map webhook: missing id")
		}

		configured = append(configured, GitHubWebhookConfiguration{
			ID:          hook.ID,
			Active:      hook.Active,
			Events:      githubStrings(hook.Events),
			URL:         hook.Config.URL,
			ContentType: hook.Config.ContentType,
			InsecureSSL: githubInsecureSSL(hook.Config.InsecureSSL),
		})
	}

	slices.SortFunc(configured, func(a, b GitHubWebhookConfiguration) int {
		return cmp.Compare(a.ID, b.ID)
	})

	if len(configured) == 0 {
		return []GitHubWebhookConfiguration{}, nil
	}

	return configured, nil
}

func loadNamedPage(
	ctx context.Context,
	client *http.Client,
	apiBase string,
	label string,
	field string,
	segments ...string,
) ([]string, error) {
	names, err := githubCollect(
		ctx,
		client,
		label,
		func(page int) (string, error) {
			return githubPagedEndpoint(apiBase, page, nil, segments...)
		},
		decodeGitHubNames(field),
	)
	if err != nil {
		return nil, err
	}

	return githubStrings(names), nil
}

func githubCollect[T any](
	ctx context.Context,
	client *http.Client,
	label string,
	pageURL func(int) (string, error),
	decode func([]byte) ([]T, int, error),
) ([]T, error) {
	var all []T

	for page := 1; ; page++ {
		if page > maxAssetListPages {
			return nil, errAssetPageLimit
		}

		endpoint, err := pageURL(page)
		if err != nil {
			return nil, err
		}

		status, body, err := githubGet(ctx, client, label, endpoint)
		if err != nil {
			return nil, err
		}

		if status < 200 || status >= 300 {
			return nil, fmt.Errorf("cannot list %s: status %d", label, status)
		}

		items, total, err := decode(body)
		if err != nil {
			return nil, fmt.Errorf("cannot list %s: %w", label, err)
		}

		if len(items) == 0 {
			if total > len(all) {
				return nil, fmt.Errorf("cannot list %s: incomplete list", label)
			}

			return all, nil
		}

		all = append(all, items...)

		if total > 0 && len(all) >= total {
			return all, nil
		}

		if len(items) < githubPerPage {
			if total > len(all) {
				return nil, fmt.Errorf("cannot list %s: incomplete list", label)
			}

			return all, nil
		}
	}
}

func githubGet(
	ctx context.Context,
	client *http.Client,
	label string,
	endpoint string,
) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, nil, fmt.Errorf("cannot list %s: %w", label, err)
	}

	req.Header.Set("Accept", githubAPIAccept)
	req.Header.Set("X-GitHub-Api-Version", githubAPIVersion)

	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("cannot list %s: %w", label, err)
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, githubResponseLimit+1))
	if err != nil {
		return 0, nil, fmt.Errorf("cannot list %s: %w", label, err)
	}

	if len(body) > githubResponseLimit {
		return 0, nil, fmt.Errorf("cannot list %s: response too large", label)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, nil, nil
	}

	return resp.StatusCode, body, nil
}

func githubEndpoint(apiBase string, segments ...string) (string, error) {
	escaped := make([]string, len(segments))
	for i, segment := range segments {
		escaped[i] = url.PathEscape(segment)
	}

	joined, err := url.JoinPath(apiBase, escaped...)
	if err != nil {
		return "", fmt.Errorf("cannot build GitHub URL: %w", err)
	}

	return joined, nil
}

func githubPagedEndpoint(
	apiBase string,
	page int,
	query url.Values,
	segments ...string,
) (string, error) {
	joined, err := githubEndpoint(apiBase, segments...)
	if err != nil {
		return "", err
	}

	parsed, err := url.Parse(joined)
	if err != nil {
		return "", fmt.Errorf("cannot parse GitHub URL: %w", err)
	}

	values := parsed.Query()

	for key, items := range query {
		for _, item := range items {
			values.Set(key, item)
		}
	}

	values.Set("per_page", strconv.Itoa(githubPerPage))
	values.Set("page", strconv.Itoa(page))
	parsed.RawQuery = values.Encode()

	return parsed.String(), nil
}

func githubAPIBase(conn *coredata.Connector, registries *provider.Registry) (string, error) {
	if conn != nil {
		if app, ok := conn.Connection.(*connectorprotocol.GitHubAppConnection); ok && app.APIBase != "" {
			return app.APIBase, nil
		}
	}

	if registries != nil {
		if reg, ok := registries.Get(coredata.ConnectorProviderGitHub); ok && reg.Endpoints.APIBase != "" {
			return reg.Endpoints.APIBase, nil
		}
	}

	return "", fmt.Errorf("cannot list repositories: missing API base")
}

func githubStrings(values []string) []string {
	if len(values) == 0 {
		return []string{}
	}

	copied := append([]string(nil), values...)
	slices.Sort(copied)

	return slices.Compact(copied)
}

func githubTopicTags(topics []string) []AssetTag {
	if len(topics) == 0 {
		return nil
	}

	tags := make([]AssetTag, 0, len(topics))
	seen := make(map[string]struct{}, len(topics))

	for _, topic := range topics {
		if topic == "" {
			continue
		}

		if _, ok := seen[topic]; ok {
			continue
		}

		seen[topic] = struct{}{}
		tags = append(tags, AssetTag{Key: "topic", Value: topic})
	}

	slices.SortFunc(tags, func(a, b AssetTag) int {
		return strings.Compare(a.Value, b.Value)
	})

	if len(tags) == 0 {
		return nil
	}

	return tags
}

func githubInsecureSSL(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true":
		return true
	default:
		return false
	}
}

type (
	githubRepository struct {
		ID            int64    `json:"id"`
		Name          string   `json:"name"`
		FullName      string   `json:"full_name"`
		Private       bool     `json:"private"`
		Visibility    string   `json:"visibility"`
		DefaultBranch string   `json:"default_branch"`
		Archived      bool     `json:"archived"`
		Disabled      bool     `json:"disabled"`
		Fork          bool     `json:"fork"`
		Topics        []string `json:"topics"`
		Owner         struct {
			Login string `json:"login"`
		} `json:"owner"`
	}

	githubBranch struct {
		Name string `json:"name"`
	}

	githubProtection struct {
		RequiredStatusChecks *struct {
			Strict   bool     `json:"strict"`
			Contexts []string `json:"contexts"`
			Checks   []struct {
				Context string `json:"context"`
			} `json:"checks"`
		} `json:"required_status_checks"`
		EnforceAdmins *struct {
			Enabled bool `json:"enabled"`
		} `json:"enforce_admins"`
		RequiredPullRequestReviews *struct {
			DismissStaleReviews          bool `json:"dismiss_stale_reviews"`
			RequireCodeOwnerReviews      bool `json:"require_code_owner_reviews"`
			RequiredApprovingReviewCount int  `json:"required_approving_review_count"`
			RequireLastPushApproval      bool `json:"require_last_push_approval"`
		} `json:"required_pull_request_reviews"`
		RequiredSignatures *struct {
			Enabled bool `json:"enabled"`
		} `json:"required_signatures"`
		RequiredLinearHistory *struct {
			Enabled bool `json:"enabled"`
		} `json:"required_linear_history"`
		AllowForcePushes *struct {
			Enabled bool `json:"enabled"`
		} `json:"allow_force_pushes"`
		AllowDeletions *struct {
			Enabled bool `json:"enabled"`
		} `json:"allow_deletions"`
		RequiredConversationResolution *struct {
			Enabled bool `json:"enabled"`
		} `json:"required_conversation_resolution"`
		LockBranch *struct {
			Enabled bool `json:"enabled"`
		} `json:"lock_branch"`
		Restrictions *json.RawMessage `json:"restrictions"`
	}

	githubRulesetSummary struct {
		ID int64 `json:"id"`
	}

	githubRuleset struct {
		ID          int64  `json:"id"`
		Name        string `json:"name"`
		Target      string `json:"target"`
		Enforcement string `json:"enforcement"`
		Rules       []struct {
			Type string `json:"type"`
		} `json:"rules"`
	}

	githubEnvironment struct {
		Name            string `json:"name"`
		ProtectionRules []struct {
			Type              string `json:"type"`
			PreventSelfReview bool   `json:"prevent_self_review"`
			WaitTimer         int    `json:"wait_timer"`
		} `json:"protection_rules"`
		DeploymentBranchPolicy *struct {
			ProtectedBranches    bool `json:"protected_branches"`
			CustomBranchPolicies bool `json:"custom_branch_policies"`
		} `json:"deployment_branch_policy"`
	}

	githubHook struct {
		ID     int64    `json:"id"`
		Active bool     `json:"active"`
		Events []string `json:"events"`
		Config struct {
			URL         string `json:"url"`
			ContentType string `json:"content_type"`
			InsecureSSL string `json:"insecure_ssl"`
		} `json:"config"`
	}
)

func (r githubRepository) assetName() (string, error) {
	if r.FullName != "" {
		return r.FullName, nil
	}

	if r.Owner.Login != "" && r.Name != "" {
		return r.Owner.Login + "/" + r.Name, nil
	}

	if r.Name != "" {
		return r.Name, nil
	}

	return "", fmt.Errorf("cannot map repository: missing name")
}

func (r githubRepository) ownerRepo() (string, string, error) {
	if r.Owner.Login != "" && r.Name != "" {
		return r.Owner.Login, r.Name, nil
	}

	owner, name, ok := strings.Cut(r.FullName, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return "", "", fmt.Errorf("cannot map repository: missing name")
	}

	return owner, name, nil
}

func decodeGitHubRepositories(body []byte) ([]githubRepository, int, error) {
	var page struct {
		TotalCount   int                `json:"total_count"`
		Repositories []githubRepository `json:"repositories"`
	}

	if err := json.Unmarshal(body, &page); err != nil {
		return nil, 0, err
	}

	return page.Repositories, page.TotalCount, nil
}

func decodeGitHubBranches(body []byte) ([]githubBranch, int, error) {
	var listed []githubBranch
	if err := json.Unmarshal(body, &listed); err != nil {
		return nil, 0, err
	}

	return listed, 0, nil
}

func decodeGitHubRulesetSummaries(body []byte) ([]githubRulesetSummary, int, error) {
	var listed []githubRulesetSummary
	if err := json.Unmarshal(body, &listed); err != nil {
		return nil, 0, err
	}

	return listed, 0, nil
}

func decodeGitHubEnvironments(body []byte) ([]githubEnvironment, int, error) {
	var page struct {
		TotalCount   int                 `json:"total_count"`
		Environments []githubEnvironment `json:"environments"`
	}

	if err := json.Unmarshal(body, &page); err != nil {
		return nil, 0, err
	}

	return page.Environments, page.TotalCount, nil
}

func decodeGitHubHooks(body []byte) ([]githubHook, int, error) {
	var listed []githubHook
	if err := json.Unmarshal(body, &listed); err != nil {
		return nil, 0, err
	}

	return listed, 0, nil
}

func decodeGitHubNames(field string) func([]byte) ([]string, int, error) {
	return func(body []byte) ([]string, int, error) {
		var page map[string]json.RawMessage
		if err := json.Unmarshal(body, &page); err != nil {
			return nil, 0, err
		}

		var total int
		if raw, ok := page["total_count"]; ok {
			if err := json.Unmarshal(raw, &total); err != nil {
				return nil, 0, err
			}
		}

		raw, ok := page[field]
		if !ok || string(bytesTrim(raw)) == "null" {
			return nil, total, nil
		}

		var named []struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(raw, &named); err != nil {
			return nil, 0, err
		}

		names := make([]string, 0, len(named))
		for _, item := range named {
			if item.Name == "" {
				continue
			}

			names = append(names, item.Name)
		}

		return names, total, nil
	}
}

func bytesTrim(raw json.RawMessage) string {
	return strings.TrimSpace(string(raw))
}
