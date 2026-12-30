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

package probodconfig

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

type (
	// LLMProviderConfig holds authentication and connection settings for an
	// LLM provider (e.g. OpenAI, Anthropic).
	LLMProviderConfig struct {
		Type    string `json:"type"`               // "openai", "anthropic", "bedrock"
		APIKey  string `json:"api-key,omitempty"`  // for OpenAI and Anthropic
		BaseURL string `json:"base-url,omitempty"` // provider endpoint, empty uses the provider default
		Region  string `json:"region,omitempty"`   // AWS signing region for Bedrock
	}

	// LLMAgentConfig holds model parameters for a single agent. Provider
	// references one of the keys in AgentsConfig.Providers.
	LLMAgentConfig struct {
		Provider    string   `json:"provider,omitempty"` // key into AgentsConfig.Providers
		ModelName   string   `json:"model-name,omitempty"`
		Temperature *float64 `json:"temperature,omitempty"`
		MaxTokens   *int     `json:"max-tokens,omitempty"`
	}

	// EvidenceDescriberConfig holds worker-side tuning for the evidence
	// description background worker. LLM parameters for the same worker
	// live under AgentsConfig.EvidenceDescriber.
	EvidenceDescriberConfig struct {
		Interval       int `json:"interval"`    // seconds between polls
		StaleAfter     int `json:"stale-after"` // seconds before a claim is recycled
		MaxConcurrency int `json:"max-concurrency"`
	}

	// ThirdPartyVettingWorkerConfig holds worker-side tuning for the
	// third-party vetting background worker. LLM parameters for the
	// vetter live under AgentsConfig.ThirdPartyVetter.
	ThirdPartyVettingWorkerConfig struct {
		Interval       int `json:"interval"`    // seconds between polls
		StaleAfter     int `json:"stale-after"` // seconds before a claim is recycled
		MaxConcurrency int `json:"max-concurrency"`
	}

	// TrackerMappingWorkerConfig holds worker-side tuning for the
	// tracker-mapping background worker. LLM parameters for the mapping
	// agent it runs live under AgentsConfig.TrackerMapping. AgentTimeout
	// and AgentMaxTurns bound a single mapping agent run.
	TrackerMappingWorkerConfig struct {
		Interval       int `json:"interval"` // seconds between polls
		MaxConcurrency int `json:"max-concurrency"`
		StaleAfter     int `json:"stale-after"`   // seconds before a claim is recycled
		AgentTimeout   int `json:"agent-timeout"` // seconds, single agent run
		AgentMaxTurns  int `json:"agent-max-turns"`
	}

	// CommonPatternEnrichmentWorkerConfig holds worker-side tuning for
	// the common-pattern enrichment background worker. LLM parameters
	// for the enrichment agent live under AgentsConfig.TrackerEnrichment.
	CommonPatternEnrichmentWorkerConfig struct {
		Interval       int `json:"interval"` // seconds between polls
		MaxConcurrency int `json:"max-concurrency"`
		StaleAfter     int `json:"stale-after"`   // seconds before a claim is recycled
		AgentTimeout   int `json:"agent-timeout"` // seconds, single agent run
		AgentMaxTurns  int `json:"agent-max-turns"`
	}

	// CommonThirdPartyEnrichmentWorkerConfig holds worker-side tuning for
	// the common-third-party enrichment background worker. LLM parameters
	// for its agents live under AgentsConfig.CommonThirdPartyEnrichment.
	// ConfidenceThreshold is the floor a resolved value must clear before
	// it is written to its column; MaxAttempts caps stale-recovery
	// retries.
	CommonThirdPartyEnrichmentWorkerConfig struct {
		Interval            int     `json:"interval"` // seconds between polls
		MaxConcurrency      int     `json:"max-concurrency"`
		StaleAfter          int     `json:"stale-after"`   // seconds before a claim is recycled
		AgentTimeout        int     `json:"agent-timeout"` // seconds, single agent run
		AgentMaxTurns       int     `json:"agent-max-turns"`
		ConfidenceThreshold float64 `json:"confidence-threshold"`
		MaxAttempts         int     `json:"max-attempts"`
	}

	// AgentToolsConfig holds API keys and settings for external tools
	// that agents can use (web search, scraping, etc.).
	AgentToolsConfig struct {
		FirecrawlAPIKey string `json:"firecrawl-api-key,omitempty"`
	}

	// AgentsConfig groups LLM provider credentials and per-agent model
	// settings. Default is used as a fallback when an agent-specific field
	// is zero-valued.
	AgentsConfig struct {
		Providers                  map[string]LLMProviderConfig `json:"providers,omitempty"`
		Default                    LLMAgentConfig               `json:"defaults"`
		Probo                      LLMAgentConfig               `json:"probo,omitzero"`
		EvidenceDescriber          LLMAgentConfig               `json:"evidence-describer,omitzero"`
		ThirdPartyVetter           LLMAgentConfig               `json:"third-party-vetter,omitzero"`
		TrackerMapping             LLMAgentConfig               `json:"tracker-mapping,omitzero"`
		TrackerEnrichment          LLMAgentConfig               `json:"tracker-enrichment,omitzero"`
		CommonThirdPartyEnrichment LLMAgentConfig               `json:"common-third-party-enrichment,omitzero"`
		Slackbot                   LLMAgentConfig               `json:"slackbot,omitzero"`
		Tools                      AgentToolsConfig             `json:"tools,omitzero"`
	}
)

var (
	bedrockRegion = regexp.MustCompile(`^[a-z]{2}(-[a-z]+)+-[0-9]+$`)
	vpcEndpointID = regexp.MustCompile(`^vpce-[a-z0-9-]+$`)
)

// Validate reports a BaseURL that is not an absolute https URL, so a
// typo fails at startup instead of on every LLM call. An empty
// BaseURL is valid and selects the provider default.
func (c LLMProviderConfig) Validate() error {
	if c.Type == "bedrock" {
		if c.APIKey != "" {
			return fmt.Errorf("bedrock uses AWS credentials, remove api-key")
		}

		if !bedrockRegion.MatchString(c.Region) {
			return fmt.Errorf("bedrock requires a valid AWS region")
		}

		if c.BaseURL != "" {
			return c.validateBedrockEndpoint()
		}
	}

	if c.BaseURL == "" {
		return nil
	}

	u, err := url.Parse(c.BaseURL)
	if err != nil {
		return fmt.Errorf("cannot parse %s base URL: %w", c.Type, err)
	}

	if u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("%s base URL must be an absolute https URL, got %q", c.Type, c.BaseURL)
	}

	return nil
}

// An explicit destination for the server's IAM credentials must be a
// Bedrock Runtime interface endpoint in the configured signing region.
func (c LLMProviderConfig) validateBedrockEndpoint() error {
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Host != u.Hostname() ||
		(u.Path != "" && u.Path != "/") || u.RawPath != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return fmt.Errorf("bedrock endpoint must be an https origin")
	}

	domain := "amazonaws.com"
	if strings.HasPrefix(c.Region, "cn-") {
		domain = "amazonaws.com.cn"
	}

	id, service, _ := strings.Cut(u.Hostname(), ".")
	if !vpcEndpointID.MatchString(id) || service != "bedrock-runtime."+c.Region+".vpce."+domain {
		return fmt.Errorf("bedrock endpoint must be a Bedrock Runtime VPC endpoint in %s", c.Region)
	}

	return nil
}

func (c LLMProviderConfig) IsZero() bool {
	return c.Type != "bedrock" && c.APIKey == ""
}

func (c LLMAgentConfig) IsZero() bool {
	return c.Provider == "" && c.ModelName == ""
}

func (c AgentToolsConfig) IsZero() bool {
	return c.FirecrawlAPIKey == ""
}

// ResolveAgent fills in zero-valued fields from the default config.
// Model names belong to a provider, so an override needs its own model.
func (c *AgentsConfig) ResolveAgent(agent LLMAgentConfig) LLMAgentConfig {
	if agent.Provider == "" {
		agent.Provider = c.Default.Provider
	}

	if agent.ModelName == "" && agent.Provider == c.Default.Provider {
		agent.ModelName = c.Default.ModelName
	}

	if agent.MaxTokens == nil && c.Default.MaxTokens != nil {
		agent.MaxTokens = new(*c.Default.MaxTokens)
	}

	return agent
}
