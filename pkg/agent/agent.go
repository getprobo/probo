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

package agent

import (
	"context"
	"fmt"
	"io"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/llm"
)

const (
	DefaultMaxTurns              = 10
	DefaultMaxEmptyOutputRetries = 2
)

type (
	Option func(*Agent)

	Agent struct {
		name               string
		handoffDescription string
		instructions       string
		instructionsFunc   func(ctx context.Context, a *Agent) string
		model              string
		modelSettings      ModelSettings
		tools              []Tool
		handoffs           []*Handoff
		toolsets           []Toolset
		// coreTools are the tools tool search leaves loaded; nil turns
		// tool search off.
		coreTools             map[string]bool
		maxTurns              int
		wrapUpAtMaxTurns      bool
		maxEmptyOutputRetries int
		maxToolDepth          int
		client                *llm.Client
		logger                *log.Logger
		hooks                 []RunHooks
		agentHooks            AgentHooks
		inputGuardrails       []InputGuardrail
		outputGuardrails      []OutputGuardrail
		session               Session
		sessionID             string
		outputType            *OutputType
		toolUseBehavior       ToolUseBehavior
		resetToolChoice       bool
		responseFormat        *llm.ResponseFormat
		approval              *ApprovalConfig
		toolResultLimit       ToolResultLimit
	}
)

func New(name string, client *llm.Client, opts ...Option) *Agent {
	a := &Agent{
		name:                  name,
		client:                client,
		maxTurns:              DefaultMaxTurns,
		maxEmptyOutputRetries: DefaultMaxEmptyOutputRetries,
		maxToolDepth:          DefaultMaxToolDepth,
		toolUseBehavior:       RunLLMAgain(),
		resetToolChoice:       true,
		logger:                log.NewLogger(log.WithOutput(io.Discard)),
	}

	for _, opt := range opts {
		opt(a)
	}

	a.logger = a.logger.Named("agent").With(log.String("agent", name))

	return a
}

func (a *Agent) Name() string {
	return a.name
}

func (a *Agent) AsTool(name, description string) Tool {
	return newAgentTool(a, name, description)
}

func (a *Agent) HandoffDescription() string {
	return a.handoffDescription
}

// Clone creates a shallow copy of the agent with the given options applied.
func (a *Agent) Clone(opts ...Option) *Agent {
	cp := *a

	cp.tools = make([]Tool, len(a.tools))
	copy(cp.tools, a.tools)

	cp.handoffs = make([]*Handoff, len(a.handoffs))
	copy(cp.handoffs, a.handoffs)

	cp.toolsets = make([]Toolset, len(a.toolsets))
	copy(cp.toolsets, a.toolsets)

	cp.hooks = make([]RunHooks, len(a.hooks))
	copy(cp.hooks, a.hooks)

	cp.inputGuardrails = make([]InputGuardrail, len(a.inputGuardrails))
	copy(cp.inputGuardrails, a.inputGuardrails)

	cp.outputGuardrails = make([]OutputGuardrail, len(a.outputGuardrails))
	copy(cp.outputGuardrails, a.outputGuardrails)

	for _, opt := range opts {
		opt(&cp)
	}

	return &cp
}

// clone creates a shallow copy suitable for overriding pointer fields
// (e.g. responseFormat) without affecting the original. Slice fields remain
// shared; use the exported Clone method when slice mutations are needed.
func (a *Agent) clone() *Agent {
	cp := *a
	return &cp
}

func WithInstructions(s string) Option {
	return func(a *Agent) {
		a.instructions = s
		a.instructionsFunc = nil
	}
}

// WithInstructionsFunc builds the instructions at every Run, Resume,
// Restore and handoff. Text that differs within one conversation costs it
// the thinking produced before: the provider refuses that thinking, and
// the run goes on without it.
func WithInstructionsFunc(fn func(ctx context.Context, a *Agent) string) Option {
	return func(a *Agent) {
		a.instructionsFunc = fn
		a.instructions = ""
	}
}

func WithHandoffDescription(desc string) Option {
	return func(a *Agent) {
		a.handoffDescription = desc
	}
}

func WithModel(m string) Option {
	return func(a *Agent) {
		a.model = m
	}
}

func WithModelSettings(s ModelSettings) Option {
	return func(a *Agent) {
		a.modelSettings = s
	}
}

func WithTools(tools ...Tool) Option {
	return func(a *Agent) {
		a.tools = append(a.tools, tools...)
	}
}

func WithHandoffs(agents ...*Agent) Option {
	return func(a *Agent) {
		for _, ag := range agents {
			if ag != nil {
				a.handoffs = append(a.handoffs, &Handoff{Agent: ag})
			}
		}
	}
}

func WithHandoffConfigs(handoffs ...*Handoff) Option {
	return func(a *Agent) {
		for _, h := range handoffs {
			if h != nil && h.Agent != nil {
				a.handoffs = append(a.handoffs, h)
			}
		}
	}
}

func WithMaxTurns(n int) Option {
	return func(a *Agent) {
		if n < 1 {
			n = 1
		}

		a.maxTurns = n
	}
}

// WithWrapUpAtMaxTurns makes a run that reaches its turn limit end with an
// answer instead of *MaxTurnsExceededError: one more model call, with tool
// calls turned off, asks the model what it did and what is left, and the
// run returns that answer with StopReasonMaxTurns, or with
// StopReasonContextExceeded if it filled the context window. The history
// keeps the work, so a new run on Result.Messages goes on with a new count.
func WithWrapUpAtMaxTurns(wrapUp bool) Option {
	return func(a *Agent) {
		a.wrapUpAtMaxTurns = wrapUp
	}
}

// WithMaxEmptyOutputRetries bounds the number of times the core loop
// will re-ask the model to produce a structured output after it
// returned a thinking-only empty response on a synthesis turn.
func WithMaxEmptyOutputRetries(n int) Option {
	return func(a *Agent) {
		if n < 0 {
			n = 0
		}

		a.maxEmptyOutputRetries = n
	}
}

func WithMaxToolDepth(n int) Option {
	return func(a *Agent) {
		if n < 1 {
			n = 1
		}

		a.maxToolDepth = n
	}
}

func WithTemperature(t float64) Option {
	return func(a *Agent) {
		a.modelSettings.Temperature = &t
	}
}

func WithTopP(p float64) Option {
	return func(a *Agent) {
		a.modelSettings.TopP = &p
	}
}

func WithFrequencyPenalty(p float64) Option {
	return func(a *Agent) {
		a.modelSettings.FrequencyPenalty = &p
	}
}

func WithPresencePenalty(p float64) Option {
	return func(a *Agent) {
		a.modelSettings.PresencePenalty = &p
	}
}

func WithMaxTokens(n int) Option {
	return func(a *Agent) {
		a.modelSettings.MaxTokens = &n
	}
}

func WithToolChoice(tc llm.ToolChoice) Option {
	return func(a *Agent) {
		a.modelSettings.ToolChoice = &tc
	}
}

func WithParallelToolCalls(enabled bool) Option {
	return func(a *Agent) {
		a.modelSettings.ParallelToolCalls = &enabled
	}
}

func WithThinking(budgetTokens int) Option {
	return func(a *Agent) {
		a.modelSettings.Thinking = &llm.ThinkingConfig{
			Enabled:      true,
			BudgetTokens: budgetTokens,
		}
	}
}

// WithEffort sets how thoroughly the model works, trading quality for
// tokens: low for quick lookups, high for careful drafting.
func WithEffort(e llm.Effort) Option {
	return func(a *Agent) {
		a.modelSettings.Effort = e
	}
}

// WithAutoCache caches each request's prompt so the next turn reads it
// back for less. It pays off for agents that run several turns; a
// one-shot agent pays for the write and never reads it.
func WithAutoCache(hint llm.CacheHint) Option {
	return func(a *Agent) {
		a.modelSettings.AutoCache = &hint
	}
}

// WithProviderOptions sends opts with every model request, for provider
// settings that ModelSettings does not model, such as beta headers.
func WithProviderOptions(opts map[string]llm.ProviderOptions) Option {
	return func(a *Agent) {
		a.modelSettings.ProviderOptions = opts
	}
}

func WithLogger(l *log.Logger) Option {
	return func(a *Agent) {
		a.logger = l
	}
}

func WithHooks(hooks ...RunHooks) Option {
	return func(a *Agent) {
		a.hooks = append(a.hooks, hooks...)
	}
}

func WithAgentHooks(hooks AgentHooks) Option {
	return func(a *Agent) {
		a.agentHooks = hooks
	}
}

func WithInputGuardrails(guards ...InputGuardrail) Option {
	return func(a *Agent) {
		a.inputGuardrails = append(a.inputGuardrails, guards...)
	}
}

func WithOutputGuardrails(guards ...OutputGuardrail) Option {
	return func(a *Agent) {
		a.outputGuardrails = append(a.outputGuardrails, guards...)
	}
}

func WithSession(s Session, sessionID string) Option {
	return func(a *Agent) {
		a.session = s
		a.sessionID = sessionID
	}
}

func WithOutputType(t *OutputType) Option {
	return func(a *Agent) {
		a.outputType = t
	}
}

func WithToolUseBehavior(b ToolUseBehavior) Option {
	return func(a *Agent) {
		a.toolUseBehavior = b
	}
}

func WithResetToolChoice(reset bool) Option {
	return func(a *Agent) {
		a.resetToolChoice = reset
	}
}

func WithMCPServers(servers ...*MCPServer) Option {
	return func(a *Agent) {
		for _, s := range servers {
			if s != nil {
				a.toolsets = append(a.toolsets, s)
			}
		}
	}
}

// WithToolSearch defers every tool but the core ones and the handoffs.
// The model loads a deferred tool by finding it with the provider's tool
// search, and every request still declares it, so the tools sent never
// change during a run. A provider without tool search sends every tool
// as usual.
//
// A handoff keeps the search results in the history, and the provider
// resolves the tools they name on every request: an agent handed to on
// the same provider must declare those tools, or the handoff needs an
// input filter that drops the llm.OpaquePart blocks.
func WithToolSearch(core ...string) Option {
	return func(a *Agent) {
		a.coreTools = make(map[string]bool, len(core))
		for _, name := range core {
			a.coreTools[name] = true
		}
	}
}

// WithToolsets adds toolsets, resolved after the agent's tools and
// handoffs, in option order. Nil entries are skipped.
func WithToolsets(toolsets ...Toolset) Option {
	return func(a *Agent) {
		for _, ts := range toolsets {
			if ts != nil {
				a.toolsets = append(a.toolsets, ts)
			}
		}
	}
}

// WithToolResultLimit caps the tool results the model sees. A result is
// cut once, when it enters the history, so every later request sends the
// same bytes. A sub-agent with an output type always answers in full.
func WithToolResultLimit(l ToolResultLimit) Option {
	return func(a *Agent) {
		a.toolResultLimit = l
	}
}

func WithApproval(config ApprovalConfig) Option {
	config.toolNameSet = buildToolNameSet(config.ToolNames)

	return func(a *Agent) {
		a.approval = &config
	}
}

func (a *Agent) resolveTools(ctx context.Context) ([]ToolDescriptor, map[string]ToolDescriptor, error) {
	var all []ToolDescriptor

	for _, t := range a.tools {
		all = append(all, t)
	}

	for _, h := range a.handoffs {
		all = append(all, h.tool())
	}

	for _, ts := range a.toolsets {
		tools, err := ts.Tools(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("cannot resolve tools of toolset %q: %w", ts.Name(), err)
		}

		for _, t := range tools {
			all = append(all, t)
		}
	}

	toolMap := make(map[string]ToolDescriptor, len(all))
	for _, t := range all {
		name := t.Name()
		if _, exists := toolMap[name]; exists {
			return nil, nil, fmt.Errorf("cannot resolve tools: duplicate tool name %q", name)
		}

		toolMap[name] = t
	}

	return all, toolMap, nil
}

func (a *Agent) buildSystemPrompt(ctx context.Context) string {
	instr := a.instructions
	if a.instructionsFunc != nil {
		instr = a.instructionsFunc(ctx, a)
	}

	data := systemPromptData{
		Instructions: instr,
	}

	for _, h := range a.handoffs {
		desc := h.toolDescription()
		if len([]rune(desc)) > 200 {
			desc = string([]rune(desc)[:200]) + "..."
		}

		data.Handoffs = append(
			data.Handoffs,
			systemPromptHandoff{
				Name:        h.Agent.name,
				Description: desc,
			},
		)
	}

	return buildSystemPrompt(data)
}
