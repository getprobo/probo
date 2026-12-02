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

package vetting

import (
	_ "embed"
	"fmt"
	"strings"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/agent/tools/browser"
	"go.probo.inc/probo/pkg/agent/tools/search"
	"go.probo.inc/probo/pkg/agent/tools/security"
	"go.probo.inc/probo/pkg/llm"
)

var (
	//go:embed prompts/orchestrator_base.txt
	orchestratorBasePrompt string

	//go:embed prompts/default_procedure.txt
	defaultProcedure string
)

const (
	// FTR: orchestratorMaxTurns bounds the orchestrator loop. Each turn typically
	// dispatches one sub-agent in parallel; with 16 sub-agents and a few
	// retries we need ~140 turns of headroom before timing out.
	orchestratorMaxTurns = 140

	// FTR: orchestratorThinkingBudget is the extended-thinking budget for the
	// orchestrator. It is high because the orchestrator must reason over
	// the outputs of all 16 sub-agents to produce the final report.
	orchestratorThinkingBudget = 40000
)

// FTR: subAgentEntry binds a sub-agent's LLM-facing name and description to
// the tools it needs and a typed builder. The orchestrator iterates over
// a slice of these and turns each into an agent + AsTool wrapper.
type subAgentEntry struct {
	toolName    string
	description string
	tools       []agent.Tool
	build       subAgentBuilder
}

func newOrchestratorAgent(
	client *llm.Client,
	model string,
	maxTokens int,
	procedure string,
	logger *log.Logger,
	webBrowser *browser.Browser,
	firecrawlAPIKey string,
	reporter agent.ProgressReporter,
	extraTools []agent.Tool,
) (*agent.Agent, error) {
	readOnlyBrowserTools := browser.NewReadOnlyToolset(webBrowser).Tools()

	// FTR: Interactive browser tools for sub-agents that follow links off the
	// vendor site (subprocessor lists on OneTrust/Transcend, research).
	unrestrictedBrowserTools := browser.NewInteractiveToolset(webBrowser).Tools()

	securityTools := security.NewToolset().Tools()

	maxTokensOpt := agent.WithMaxTokens(maxTokens)
	loggerOpt := agent.WithLogger(logger)

	subAgentOpts := func(step string) []agent.Option {
		opts := []agent.Option{loggerOpt, maxTokensOpt}
		if reporter != nil {
			opts = append(opts, agent.WithHooks(newSubProgressHooks(reporter, step)))
		}

		return opts
	}

	hasFirecrawl := firecrawlAPIKey != ""

	// FTR: Subprocessor agent benefits from web search when available so it can
	// find subprocessor pages hosted on third-party platforms.
	subprocessorTools := unrestrictedBrowserTools
	if hasFirecrawl {
		subprocessorTools = append(subprocessorTools, search.FirecrawlSearchTool(firecrawlAPIKey))
	}

	// Core sub-agents that always run.
	entries := []subAgentEntry{
		{
			toolName:    "crawl_third_party_website",
			description: "Crawl a thirdParty website to discover security, compliance, privacy, and legal pages. Returns structured JSON with categorized URLs (third_party_name, third_party_domain, discovered_urls, notes). Input: the thirdParty's main website URL.",
			tools:       readOnlyBrowserTools,
			build:       buildCrawlerAgent,
		},
		{
			toolName:    "assess_security",
			description: "Perform technical security checks on a domain. Returns structured JSON with per-check results (ssl, headers, dmarc, spf, breaches, dnssec, csp, cors, dns, whois) each with status (pass/warning/fail/error) and details. Input: the thirdParty's domain name (e.g. example.com).",
			tools:       securityTools,
			build:       buildSecurityAgent,
		},
		{
			toolName:    "analyze_document",
			description: "Analyze a specific document page (privacy policy, DPA, ToS) and extract key provisions. Returns structured JSON with document_type, retention, locations, GDPR/CCPA indicators, clauses, and summary. Input: the document URL.",
			tools:       readOnlyBrowserTools,
			build:       buildAnalyzerAgent,
		},
		{
			toolName:    "assess_compliance",
			description: "Identify certifications and compliance frameworks from a trust/compliance page. Returns structured JSON with certifications (name, status, details), audit reports, and frameworks. Input: the trust or compliance page URL.",
			tools:       readOnlyBrowserTools,
			build:       buildComplianceAgent,
		},
		{
			toolName:    "assess_market_presence",
			description: "Analyze a thirdParty's market presence. Returns structured JSON with notable_customers, case_studies, partnerships, company_size_signals, funding_info, and market_position. Input: the thirdParty's main website URL.",
			tools:       readOnlyBrowserTools,
			build:       buildMarketAgent,
		},
		{
			toolName:    "extract_subprocessors",
			description: "Find and extract the list of sub-processors from a thirdParty's website. Returns structured JSON with subprocessors (name, country, purpose), total_count, and source. Input: the thirdParty's main website URL or a known subprocessors page URL.",
			tools:       subprocessorTools,
			build:       buildSubprocessorAgent,
		},
		{
			toolName:    "assess_data_processing",
			description: "Assess data processing practices. Returns structured JSON with encryption, retention, deletion, data locations, transfer mechanisms, DPA status, DSAR handling, and rating. Input: a relevant page URL (privacy policy, DPA, security page, or compliance portal).",
			tools:       readOnlyBrowserTools,
			build:       buildDataProcessingAgent,
		},
		{
			toolName:    "assess_incident_response",
			description: "Evaluate incident response capabilities. Returns structured JSON with ir_plan, notification_timeline, status_page, post_mortems, recent_incidents, security_contact, and rating. Input: a relevant page URL (security page, compliance portal, or status page).",
			tools:       readOnlyBrowserTools,
			build:       buildIncidentResponseAgent,
		},
		{
			toolName:    "assess_business_continuity",
			description: "Evaluate business continuity and disaster recovery. Returns structured JSON with dr_plan, rto, rpo, cloud_providers, uptime_sla, regions, backup_strategy, and rating. Input: a relevant page URL (SLA page, compliance portal, or infrastructure docs).",
			tools:       readOnlyBrowserTools,
			build:       buildBusinessContinuityAgent,
		},
		{
			toolName:    "assess_professional_standing",
			description: "Evaluate professional standing for services firms. Returns structured JSON with licensing, memberships, insurance, team_credentials, coi_policy, and rating. Input: relevant page URL (team page, about page, credentials page).",
			tools:       readOnlyBrowserTools,
			build:       buildProfessionalStandingAgent,
		},
		{
			toolName:    "assess_ai_risk",
			description: "Evaluate AI governance (ISO 42001). Returns structured JSON with ai_involvement, use_cases, model_transparency, bias_controls, customer_data_training, human_oversight, and rating. Input: relevant page URL (AI policy, compliance portal, responsible AI page, or main website).",
			tools:       readOnlyBrowserTools,
			build:       buildAIRiskAgent,
		},
		{
			toolName:    "assess_regulatory_compliance",
			description: "Deep regulatory compliance check. Returns structured JSON with per-framework assessment (gdpr, hipaa, pci_dss, sox) each with articles, status, and notes. Input: relevant page URL (DPA, compliance page, compliance portal).",
			tools:       readOnlyBrowserTools,
			build:       buildRegulatoryComplianceAgent,
		},
	}

	// Optional sub-agents: only added when Firecrawl is configured.
	if hasFirecrawl {
		researchBrowserTools := browser.NewInteractiveToolset(webBrowser).Tools()

		searchTool := search.FirecrawlSearchTool(firecrawlAPIKey)
		govDBTool := search.CheckGovernmentDBTool(firecrawlAPIKey)
		waybackTool := search.CheckWaybackTool()
		diffTool := search.DiffDocumentsTool()

		// FTR: withResearchTools returns a fresh slice combining the supplied
		// extra tools with the research browser tools. The fresh
		// allocation is required so the four sub-agent tool slices do
		// not share a backing array.
		withResearchTools := func(extra ...agent.Tool) []agent.Tool {
			out := make([]agent.Tool, 0, len(extra)+len(researchBrowserTools))
			out = append(out, extra...)
			out = append(out, researchBrowserTools...)

			return out
		}

		websearchTools := withResearchTools(searchTool)
		financialTools := withResearchTools(searchTool, govDBTool, waybackTool)
		codeSecurityTools := withResearchTools(searchTool)
		comparisonTools := withResearchTools(searchTool, diffTool)

		entries = append(entries,
			subAgentEntry{
				toolName:    "research_third_party_externally",
				description: "Search the open web for external signals about the thirdParty. Returns structured JSON with security_incidents, regulatory_actions, customer_sentiment, recent_news, red_flags, and positive_signals. Input: the thirdParty's name and domain.",
				tools:       websearchTools,
				build:       buildWebsearchAgent,
			},
			subAgentEntry{
				toolName:    "assess_financial_stability",
				description: "Evaluate thirdParty financial stability. Returns structured JSON with company_age, funding, employee_count, legal_standing, ownership, risk_signals, overall_assessment, and confidence. Input: thirdParty name and website URL.",
				tools:       financialTools,
				build:       buildFinancialStabilityAgent,
			},
			subAgentEntry{
				toolName:    "assess_code_security",
				description: "Evaluate open-source code security posture. Returns structured JSON with has_public_repos, security_advisories, dependency_management, release_cadence, security_policy, overall_assessment, and risk_signals. Input: thirdParty name and website URL.",
				tools:       codeSecurityTools,
				build:       buildCodeSecurityAgent,
			},
			subAgentEntry{
				toolName:    "compare_thirdParty",
				description: "Find and compare alternative thirdParties. Returns structured JSON with alternatives (name, certifications, security_score), comparison_summary, third_party_strengths, third_party_weaknesses, and overall_position. Input: thirdParty name, category, and website URL.",
				tools:       comparisonTools,
				build:       buildThirdPartyComparisonAgent,
			},
		)
	}

	tools := make([]agent.Tool, 0, len(entries)+len(extraTools))
	for _, e := range entries {
		ag, err := e.build(client, model, e.tools, subAgentOpts(e.toolName)...)
		if err != nil {
			return nil, fmt.Errorf("cannot create %s sub-agent: %w", e.toolName, err)
		}

		tools = append(tools, ag.AsTool(e.toolName, e.description))
	}

	tools = append(tools, extraTools...)

	if procedure == "" {
		procedure = defaultProcedure
	}

	systemPrompt := strings.Replace(orchestratorBasePrompt, "{procedure}", procedure, 1)

	opts := []agent.Option{
		agent.WithLogger(logger),
		agent.WithInstructions(systemPrompt),
		agent.WithModel(model),
		agent.WithMaxTokens(maxTokens),
		agent.WithTools(tools...),
		agent.WithMaxTurns(orchestratorMaxTurns),
		agent.WithParallelToolCalls(true),
		agent.WithThinking(orchestratorThinkingBudget),
	}

	if reporter != nil {
		opts = append(opts, agent.WithHooks(newProgressHooks(reporter)))
	}

	return agent.New(
		"third_party_assessment_orchestrator",
		client,
		opts...,
	), nil
}
