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

package agent_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

type blockingGuardrail struct {
	keyword string
}

func (g *blockingGuardrail) Name() string { return "blocker" }

func (g *blockingGuardrail) Check(_ context.Context, messages []llm.Message) (*agent.GuardrailResult, error) {
	for _, m := range messages {
		if m.Role == llm.RoleUser {
			for _, p := range m.Parts {
				if tp, ok := p.(llm.TextPart); ok {
					if tp.Text == g.keyword {
						return &agent.GuardrailResult{
							Tripwire: true,
							Message:  "blocked content detected",
						}, nil
					}
				}
			}
		}
	}

	return nil, nil
}

type outputBlocker struct{}

func (g *outputBlocker) Name() string { return "output_blocker" }

func (g *outputBlocker) Check(_ context.Context, message llm.Message) (*agent.GuardrailResult, error) {
	if message.Text() == "bad response" {
		return &agent.GuardrailResult{
			Tripwire: true,
			Message:  "output blocked",
		}, nil
	}

	return nil, nil
}

type recordingHook struct {
	agent.NoOpHooks
	runStarted     bool
	runEnded       bool
	toolStartNames []string
	toolNames      []string
	handoffs       []string
}

func (h *recordingHook) OnRunStart(_ context.Context, _ *agent.Agent, _ []llm.Message) {
	h.runStarted = true
}

func (h *recordingHook) OnRunEnd(_ context.Context, _ *agent.Agent, _ *agent.Result, _ error) {
	h.runEnded = true
}

func (h *recordingHook) OnToolStart(_ context.Context, _ *agent.Agent, tool agent.Tool, _ string) {
	h.toolStartNames = append(h.toolStartNames, tool.Name())
}

func (h *recordingHook) OnToolEnd(_ context.Context, _ *agent.Agent, tool agent.Tool, _ agent.ToolResult, _ error) {
	h.toolNames = append(h.toolNames, tool.Name())
}

func (h *recordingHook) OnHandoff(_ context.Context, from *agent.Agent, to *agent.Agent) {
	h.handoffs = append(h.handoffs, from.Name()+"->"+to.Name())
}

type recordingAgentHook struct {
	agent.NoOpAgentHooks
	started   bool
	ended     bool
	handoffed bool
}

func (h *recordingAgentHook) OnStart(_ context.Context, _ *agent.Agent) {
	h.started = true
}

func (h *recordingAgentHook) OnEnd(_ context.Context, _ *agent.Agent, _ string) {
	h.ended = true
}

func (h *recordingAgentHook) OnHandoff(_ context.Context, _ *agent.Agent, _ *agent.Agent) {
	h.handoffed = true
}

type testSession struct {
	messages map[string][]llm.Message
}

func newTestSession() *testSession {
	return &testSession{messages: make(map[string][]llm.Message)}
}

func (s *testSession) Load(_ context.Context, sessionID string) ([]llm.Message, error) {
	msgs := s.messages[sessionID]
	cp := make([]llm.Message, len(msgs))
	copy(cp, msgs)

	return cp, nil
}

func (s *testSession) Save(_ context.Context, sessionID string, messages []llm.Message) error {
	cp := make([]llm.Message, len(messages))
	copy(cp, messages)
	s.messages[sessionID] = cp

	return nil
}

type failingSession struct{}

func (s *failingSession) Load(_ context.Context, _ string) ([]llm.Message, error) {
	return nil, nil
}

func (s *failingSession) Save(_ context.Context, _ string, _ []llm.Message) error {
	return errors.New("disk full")
}

type errorLoadSession struct{}

func (s *errorLoadSession) Load(_ context.Context, _ string) ([]llm.Message, error) {
	return nil, errors.New("storage unavailable")
}

func (s *errorLoadSession) Save(_ context.Context, _ string, _ []llm.Message) error {
	return nil
}

type errorGuardrail struct {
	err error
}

func (g *errorGuardrail) Name() string { return "error_guardrail" }

func (g *errorGuardrail) Check(_ context.Context, _ []llm.Message) (*agent.GuardrailResult, error) {
	return nil, g.err
}

type errorOutputGuardrail struct {
	err error
}

func (g *errorOutputGuardrail) Name() string { return "error_output_guardrail" }

func (g *errorOutputGuardrail) Check(_ context.Context, _ llm.Message) (*agent.GuardrailResult, error) {
	return nil, g.err
}

type errorChatStream struct {
	err error
}

func (s *errorChatStream) Next() bool { return false }
func (s *errorChatStream) Event() llm.ChatCompletionStreamEvent {
	return llm.ChatCompletionStreamEvent{}
}
func (s *errorChatStream) Err() error   { return s.err }
func (s *errorChatStream) Close() error { return nil }

type errorStreamProvider struct {
	stream llm.ChatCompletionStream
	err    error
}

func (p *errorStreamProvider) ChatCompletion(_ context.Context, _ *llm.ChatCompletionRequest) (*llm.ChatCompletionResponse, error) {
	return nil, errors.New("not implemented")
}

func (p *errorStreamProvider) ChatCompletionStream(_ context.Context, _ *llm.ChatCompletionRequest) (llm.ChatCompletionStream, error) {
	return p.stream, p.err
}

func newTestClient(provider llm.Provider) *llm.Client {
	return llm.NewClient(provider, "test")
}

func userMessage(text string) llm.Message {
	return llm.Message{
		Role:  llm.RoleUser,
		Parts: []llm.Part{llm.TextPart{Text: text}},
	}
}

func assistantMessage(text string) llm.Message {
	return llm.Message{
		Role:  llm.RoleAssistant,
		Parts: []llm.Part{llm.TextPart{Text: text}},
	}
}

func TestRun(t *testing.T) {
	t.Parallel()

	t.Run(
		"simple completion",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("Hello!"),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithInstructions("You are helpful."),
				agent.WithModel("test-model"),
			)

			result, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("Hi")},
			)

			require.NoError(t, err)
			assert.Equal(t, 1, result.Turns)
			assert.Equal(t, "Hello!", result.FinalMessage().Text())
			assert.Equal(t, 10, result.Usage.InputTokens)
			assert.Equal(t, 5, result.Usage.OutputTokens)
			assert.Equal(t, "assistant", result.LastAgent.Name())
		},
	)

	t.Run(
		"sends provider options, effort and auto cache with each request",
		func(t *testing.T) {
			t.Parallel()

			noopTool := agent.FunctionTool[struct{}](
				"noop",
				"Does nothing",
				func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "done"}, nil
				},
			)
			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{ID: "tc_1", Function: llm.FunctionCall{Name: "noop", Arguments: `{}`}}),
					llmtest.StopResponse("Hello!"),
				},
			}
			opts := map[string]llm.ProviderOptions{
				"anthropic": {Headers: map[string]string{"anthropic-beta": "test-beta"}},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(noopTool),
				agent.WithProviderOptions(opts),
				agent.WithEffort(llm.EffortLow),
				agent.WithAutoCache(llm.CacheHint{TTL: llm.CacheTTL1h}),
			)

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("Hi")},
			)

			require.NoError(t, err)

			requests := provider.Requests()
			require.Len(t, requests, 2)

			for _, req := range requests {
				assert.Equal(t, opts, req.ProviderOptions)
				assert.Equal(t, llm.EffortLow, req.Effort)
				assert.Equal(t, &llm.CacheHint{TTL: llm.CacheTTL1h}, req.AutoCache)
			}
		},
	)

	t.Run(
		"returns the streaming error when the streaming fallback fails",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Errors: []error{
					&llm.ErrStreamingRequired{Err: errors.New("too long to answer without streaming")},
					&llm.ErrOverloaded{Err: errors.New("overloaded")},
				},
			}

			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"))

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("Hi")},
			)

			_, ok := errors.AsType[*llm.ErrOverloaded](err)
			assert.True(t, ok, "got %v", err)
			assert.Equal(t, 2, provider.Calls())
		},
	)

	t.Run(
		"tool call",
		func(t *testing.T) {
			t.Parallel()

			type Params struct {
				City string `json:"city"`
			}

			weatherTool := agent.FunctionTool[Params](
				"get_weather",
				"Get weather for a city",
				func(_ context.Context, p Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "Sunny, 22°C in " + p.City}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID: "tc_1",
						Function: llm.FunctionCall{
							Name:      "get_weather",
							Arguments: `{"city":"Paris"}`,
						},
					}),
					llmtest.StopResponse("It's sunny and 22°C in Paris!"),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(weatherTool),
			)

			result, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("What's the weather in Paris?")},
			)

			require.NoError(t, err)
			assert.Equal(t, 2, result.Turns)
			assert.Equal(t, "It's sunny and 22°C in Paris!", result.FinalMessage().Text())
			assert.Equal(t, 20, result.Usage.InputTokens)
		},
	)

	t.Run(
		"max turns exceeded",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_1",
						Function: llm.FunctionCall{Name: "noop", Arguments: `{}`},
					}),
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_2",
						Function: llm.FunctionCall{Name: "noop", Arguments: `{}`},
					}),
				},
			}

			type Params struct{}

			noopTool := agent.FunctionTool[Params](
				"noop",
				"No-op",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "ok"}, nil
				},
			)

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(noopTool),
				agent.WithMaxTurns(2),
			)

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("loop")},
			)

			require.Error(t, err)

			var maxTurnsErr *agent.MaxTurnsExceededError
			require.ErrorAs(t, err, &maxTurnsErr)
			assert.Equal(t, 2, maxTurnsErr.MaxTurns)
		},
	)

	t.Run(
		"duplicate tool names",
		func(t *testing.T) {
			t.Parallel()

			type Params struct{}

			makeTool := func(name string) agent.Tool {
				tool := agent.FunctionTool[Params](
					name,
					"desc",
					func(_ context.Context, _ Params) (agent.ToolResult, error) {
						return agent.ToolResult{Content: "ok"}, nil
					},
				)

				return tool
			}

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("ok"),
				},
			}

			hook := &recordingHook{}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(makeTool("search"), makeTool("search")),
				agent.WithHooks(hook),
			)

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("test")},
			)

			require.Error(t, err)
			assert.Contains(t, err.Error(), "duplicate tool name")
			assert.True(t, hook.runEnded, "a run that started also ends")
		},
	)

	t.Run(
		"context cancellation triggers graceful suspend",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("should not reach"),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
			)

			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			_, err := ag.Run(ctx, []llm.Message{userMessage("test")})

			var se *agent.SuspendedError
			require.ErrorAs(t, err, &se)
			require.NotNil(t, se.Checkpoint)
			assert.Equal(t, agent.AgentStatusSuspended, se.Checkpoint.Status)
			assert.NotEmpty(t, se.Checkpoint.Messages, "the input messages must land in the suspension checkpoint")
			assert.Equal(t, 0, provider.Calls())
		},
	)

	t.Run(
		"finish reason length treated as stop",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					{
						Model: "test-model",
						Message: llm.Message{
							Role:  llm.RoleAssistant,
							Parts: []llm.Part{llm.TextPart{Text: "Truncated response"}},
						},
						Usage:        llm.Usage{InputTokens: 10, OutputTokens: 50},
						FinishReason: llm.FinishReasonLength,
					},
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
			)

			result, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("Write a long essay")},
			)

			require.NoError(t, err)
			assert.Equal(t, 1, result.Turns)
			assert.Equal(t, "Truncated response", result.FinalMessage().Text())
			assert.Equal(t, 50, result.Usage.OutputTokens)
		},
	)

	t.Run(
		"parallel tool execution preserves ordering",
		func(t *testing.T) {
			t.Parallel()

			type Params struct{}

			tool1 := agent.FunctionTool[Params](
				"first",
				"First tool",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "result_1"}, nil
				},
			)
			tool2 := agent.FunctionTool[Params](
				"second",
				"Second tool",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "result_2"}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(
						llm.ToolCall{
							ID:       "tc_1",
							Function: llm.FunctionCall{Name: "first", Arguments: `{}`},
						},
						llm.ToolCall{
							ID:       "tc_2",
							Function: llm.FunctionCall{Name: "second", Arguments: `{}`},
						},
					),
					llmtest.StopResponse("Both done."),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(tool1, tool2),
			)

			result, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("do both")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Both done.", result.FinalMessage().Text())

			var toolMsgs []llm.Message

			for _, m := range result.Messages {
				if m.Role == llm.RoleTool {
					toolMsgs = append(toolMsgs, m)
				}
			}

			require.Len(t, toolMsgs, 2)
			assert.Equal(t, "tc_1", toolMsgs[0].ToolCallID)
			assert.Equal(t, "result_1", toolMsgs[0].Text())
			assert.Equal(t, "tc_2", toolMsgs[1].ToolCallID)
			assert.Equal(t, "result_2", toolMsgs[1].Text())
		},
	)

	t.Run(
		"parallel tool execution with partial failure",
		func(t *testing.T) {
			t.Parallel()

			type Params struct{}

			successTool := agent.FunctionTool[Params](
				"succeed",
				"Always succeeds",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "success_result"}, nil
				},
			)
			failTool := agent.FunctionTool[Params](
				"fail",
				"Always fails",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{}, errors.New("tool exploded")
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(
						llm.ToolCall{
							ID:       "tc_ok",
							Function: llm.FunctionCall{Name: "succeed", Arguments: `{}`},
						},
						llm.ToolCall{
							ID:       "tc_fail",
							Function: llm.FunctionCall{Name: "fail", Arguments: `{}`},
						},
					),
					llmtest.StopResponse("Handled both."),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(successTool, failTool),
			)

			result, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("do both")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Handled both.", result.FinalMessage().Text())

			var toolMsgs []llm.Message

			for _, m := range result.Messages {
				if m.Role == llm.RoleTool {
					toolMsgs = append(toolMsgs, m)
				}
			}

			require.Len(t, toolMsgs, 2)
			assert.Equal(t, "tc_ok", toolMsgs[0].ToolCallID)
			assert.Equal(t, "success_result", toolMsgs[0].Text())
			assert.Equal(t, "tc_fail", toolMsgs[1].ToolCallID)
			assert.Contains(t, toolMsgs[1].Text(), "Error:")
			assert.False(t, toolMsgs[0].IsError)
			assert.True(t, toolMsgs[1].IsError)
		},
	)

	t.Run(
		"tool accesses run context during execution",
		func(t *testing.T) {
			t.Parallel()

			type RequestContext struct {
				TenantID string
			}

			var capturedTenantID string

			type Params struct{}

			tool := agent.FunctionTool[Params](
				"check_tenant",
				"Check current tenant",
				func(ctx context.Context, _ Params) (agent.ToolResult, error) {
					rc := agent.RunContextFrom[*RequestContext](ctx)
					capturedTenantID = rc.TenantID

					return agent.ToolResult{Content: "tenant: " + rc.TenantID}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_1",
						Function: llm.FunctionCall{Name: "check_tenant", Arguments: `{}`},
					}),
					llmtest.StopResponse("Done"),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(tool),
			)

			ctx := agent.WithRunContext(
				context.Background(),
				&RequestContext{TenantID: "t_456"},
			)

			result, err := ag.Run(
				ctx,
				[]llm.Message{userMessage("Check my tenant")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Done", result.FinalMessage().Text())
			assert.Equal(t, "t_456", capturedTenantID)
		},
	)
}

func TestRun_Handoff(t *testing.T) {
	t.Parallel()

	t.Run(
		"basic handoff",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_1",
						Function: llm.FunctionCall{Name: "transfer_to_billing", Arguments: `{}`},
					}),
					llmtest.StopResponse("Your invoice is $42."),
				},
			}

			client := newTestClient(provider)

			billing := agent.New(
				"billing",
				client,
				agent.WithInstructions("You handle billing questions."),
				agent.WithModel("test-model"),
			)

			triage := agent.New(
				"triage",
				client,
				agent.WithInstructions("Route users to the right agent."),
				agent.WithModel("test-model"),
				agent.WithHandoffs(billing),
			)

			result, err := triage.Run(
				context.Background(),
				[]llm.Message{userMessage("How much is my invoice?")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Your invoice is $42.", result.FinalMessage().Text())
			assert.Equal(t, "billing", result.LastAgent.Name())
		},
	)

	t.Run(
		"custom tool name and description",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_1",
						Function: llm.FunctionCall{Name: "ask_billing", Arguments: `{}`},
					}),
					llmtest.StopResponse("Your invoice is $42."),
				},
			}

			client := newTestClient(provider)

			billing := agent.New(
				"billing",
				client,
				agent.WithModel("test-model"),
				agent.WithHandoffDescription("Handles all billing questions."),
			)

			triage := agent.New(
				"triage",
				client,
				agent.WithModel("test-model"),
				agent.WithHandoffConfigs(
					agent.HandoffTo(
						billing,
						agent.WithHandoffToolName("ask_billing"),
						agent.WithHandoffToolDescription("Route to billing"),
					),
				),
			)

			result, err := triage.Run(
				context.Background(),
				[]llm.Message{userMessage("How much is my invoice?")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Your invoice is $42.", result.FinalMessage().Text())
			assert.Equal(t, "billing", result.LastAgent.Name())
		},
	)

	t.Run(
		"on_handoff callback fires",
		func(t *testing.T) {
			t.Parallel()

			var callbackFired bool

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_1",
						Function: llm.FunctionCall{Name: "transfer_to_billing", Arguments: `{}`},
					}),
					llmtest.StopResponse("Done."),
				},
			}

			client := newTestClient(provider)

			billing := agent.New(
				"billing",
				client,
				agent.WithModel("test-model"),
			)

			triage := agent.New(
				"triage",
				client,
				agent.WithModel("test-model"),
				agent.WithHandoffConfigs(
					agent.HandoffTo(
						billing,
						agent.WithOnHandoff(func(_ context.Context) error {
							callbackFired = true
							return nil
						}),
					),
				),
			)

			_, err := triage.Run(
				context.Background(),
				[]llm.Message{userMessage("test")},
			)

			require.NoError(t, err)
			assert.True(t, callbackFired)
		},
	)

	t.Run(
		"input filter filters messages",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_1",
						Function: llm.FunctionCall{Name: "transfer_to_specialist", Arguments: `{}`},
					}),
					llmtest.StopResponse("Filtered."),
				},
			}

			client := newTestClient(provider)

			specialist := agent.New(
				"specialist",
				client,
				agent.WithModel("test-model"),
			)

			router := agent.New(
				"router",
				client,
				agent.WithModel("test-model"),
				agent.WithHandoffConfigs(
					agent.HandoffTo(
						specialist,
						agent.WithHandoffInputFilter(func(data agent.HandoffInputData) []llm.Message {
							var filtered []llm.Message

							for _, m := range data.NewItems {
								if m.Role == llm.RoleUser {
									filtered = append(filtered, m)
								}
							}

							return filtered
						}),
					),
				),
			)

			result, err := router.Run(
				context.Background(),
				[]llm.Message{userMessage("help me")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Filtered.", result.FinalMessage().Text())
		},
	)

	t.Run(
		"tool name sanitized from agent name",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_1",
						Function: llm.FunctionCall{Name: "transfer_to_billing_support", Arguments: `{}`},
					}),
					llmtest.StopResponse("Done."),
				},
			}

			client := newTestClient(provider)

			billing := agent.New(
				"billing support",
				client,
				agent.WithModel("test-model"),
			)

			triage := agent.New(
				"triage",
				client,
				agent.WithModel("test-model"),
				agent.WithHandoffs(billing),
			)

			result, err := triage.Run(
				context.Background(),
				[]llm.Message{userMessage("help")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Done.", result.FinalMessage().Text())
			assert.Equal(t, "billing support", result.LastAgent.Name())
		},
	)

	t.Run(
		"handoff description getter",
		func(t *testing.T) {
			t.Parallel()

			ag := agent.New(
				"billing",
				newTestClient(&llmtest.Provider{}),
				agent.WithHandoffDescription("Handles billing and invoicing."),
			)

			assert.Equal(t, "Handles billing and invoicing.", ag.HandoffDescription())
		},
	)
}

func TestRun_Guardrails(t *testing.T) {
	t.Parallel()

	t.Run(
		"input guardrail trips",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("should not reach"),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithInputGuardrails(&blockingGuardrail{keyword: "forbidden"}),
			)

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("forbidden")},
			)

			require.Error(t, err)

			var tripErr *agent.InputGuardrailTrippedError
			require.ErrorAs(t, err, &tripErr)
			assert.Equal(t, "blocker", tripErr.Guardrail)
			assert.Equal(t, 0, provider.Calls())
		},
	)

	t.Run(
		"output guardrail trips",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("bad response"),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithOutputGuardrails(&outputBlocker{}),
			)

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("test")},
			)

			require.Error(t, err)

			var tripErr *agent.OutputGuardrailTrippedError
			require.ErrorAs(t, err, &tripErr)
			assert.Equal(t, "output_blocker", tripErr.Guardrail)
		},
	)
}

func TestRun_Hooks(t *testing.T) {
	t.Parallel()

	t.Run(
		"run hooks fire during tool use",
		func(t *testing.T) {
			t.Parallel()

			type Params struct{}

			noopTool := agent.FunctionTool[Params](
				"noop",
				"No-op",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "ok"}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_1",
						Function: llm.FunctionCall{Name: "noop", Arguments: `{}`},
					}),
					llmtest.StopResponse("done"),
				},
			}

			hook := &recordingHook{}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(noopTool),
				agent.WithHooks(hook),
			)

			result, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("test")},
			)

			require.NoError(t, err)
			assert.Equal(t, "done", result.FinalMessage().Text())
			assert.True(t, hook.runStarted)
			assert.True(t, hook.runEnded)
			assert.Equal(t, []string{"noop"}, hook.toolNames)
		},
	)

	t.Run(
		"agent hooks fire during run",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("Hello!"),
				},
			}

			hook := &recordingAgentHook{}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithAgentHooks(hook),
			)

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("Hi")},
			)

			require.NoError(t, err)
			assert.True(t, hook.started)
			assert.True(t, hook.ended)
		},
	)

	t.Run(
		"target agent OnHandoff fires on handoff",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_1",
						Function: llm.FunctionCall{Name: "transfer_to_billing", Arguments: `{}`},
					}),
					llmtest.StopResponse("Done."),
				},
			}

			client := newTestClient(provider)

			billingHook := &recordingAgentHook{}
			billing := agent.New(
				"billing",
				client,
				agent.WithModel("test-model"),
				agent.WithAgentHooks(billingHook),
			)

			triage := agent.New(
				"triage",
				client,
				agent.WithModel("test-model"),
				agent.WithHandoffs(billing),
			)

			_, err := triage.Run(
				context.Background(),
				[]llm.Message{userMessage("invoice?")},
			)

			require.NoError(t, err)
			assert.True(t, billingHook.handoffed)
			assert.True(t, billingHook.started)
		},
	)

	t.Run(
		"OnRunEnd fires even on session save failure",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("Hello!"),
				},
			}

			hook := &recordingHook{}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithHooks(hook),
				agent.WithSession(&failingSession{}, "sess-1"),
			)

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("Hi")},
			)

			require.Error(t, err)
			assert.Contains(t, err.Error(), "cannot save session")
			assert.True(t, hook.runStarted, "OnRunStart should have fired")
			assert.True(t, hook.runEnded, "OnRunEnd should fire even when session save fails")
		},
	)
}

func TestRun_Session(t *testing.T) {
	t.Parallel()

	t.Run(
		"round trip across two runs",
		func(t *testing.T) {
			t.Parallel()

			store := newTestSession()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("Hi Alice!"),
					llmtest.StopResponse("Your name is Alice."),
				},
			}

			client := newTestClient(provider)

			ag1 := agent.New(
				"assistant",
				client,
				agent.WithModel("test-model"),
				agent.WithInstructions("You are a helpful assistant."),
				agent.WithSession(store, "session-1"),
			)

			_, err := ag1.Run(
				context.Background(),
				[]llm.Message{userMessage("I'm Alice")},
			)
			require.NoError(t, err)

			ag2 := agent.New(
				"assistant",
				client,
				agent.WithModel("test-model"),
				agent.WithInstructions("You are a helpful assistant."),
				agent.WithSession(store, "session-1"),
			)

			result, err := ag2.Run(
				context.Background(),
				[]llm.Message{userMessage("What's my name?")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Your name is Alice.", result.FinalMessage().Text())
			assert.Len(t, result.Messages, 4)
		},
	)
}

func TestRun_DynamicInstructions(t *testing.T) {
	t.Parallel()

	t.Run(
		"instructions from function with run context",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("Hello, Alice!"),
				},
			}

			type userInfo struct {
				Name string
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithInstructionsFunc(func(ctx context.Context, _ *agent.Agent) string {
					info := agent.RunContextFrom[*userInfo](ctx)
					return "You are helping " + info.Name + ". Be concise."
				}),
			)

			ctx := agent.WithRunContext(
				context.Background(),
				&userInfo{Name: "Alice"},
			)
			result, err := ag.Run(
				ctx,
				[]llm.Message{userMessage("Hi")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Hello, Alice!", result.FinalMessage().Text())
		},
	)

	t.Run(
		"instructionsFunc overrides static instructions",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("dynamic"),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithInstructions("static"),
				agent.WithInstructionsFunc(func(_ context.Context, _ *agent.Agent) string {
					return "dynamic"
				}),
			)

			result, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("test")},
			)

			require.NoError(t, err)
			assert.Equal(t, "dynamic", result.FinalMessage().Text())
		},
	)
}

func TestRun_ToolUseBehavior(t *testing.T) {
	t.Parallel()

	t.Run(
		"stop on first tool",
		func(t *testing.T) {
			t.Parallel()

			type Params struct{}

			tool := agent.FunctionTool[Params](
				"compute",
				"Compute something",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "computed_result"}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_1",
						Function: llm.FunctionCall{Name: "compute", Arguments: `{}`},
					}),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(tool),
				agent.WithToolUseBehavior(agent.StopOnFirstTool()),
			)

			result, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("compute")},
			)

			require.NoError(t, err)
			assert.Equal(t, "computed_result", result.FinalMessage().Text())
			assert.Equal(t, 1, result.Turns)
			assert.Equal(t, 1, provider.Calls())
		},
	)

	t.Run(
		"a call to an unknown tool does not stop the run",
		func(t *testing.T) {
			t.Parallel()

			type Params struct{}

			tool := agent.FunctionTool[Params](
				"compute",
				"Compute something",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "computed_result"}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{ID: "tc_1", Function: llm.FunctionCall{Name: "comptue", Arguments: `{}`}}),
					llmtest.ToolCallResponse(llm.ToolCall{ID: "tc_2", Function: llm.FunctionCall{Name: "compute", Arguments: `{}`}}),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(tool),
				agent.WithToolUseBehavior(agent.StopOnFirstTool()),
			)

			result, err := ag.Run(context.Background(), []llm.Message{userMessage("compute")})

			require.NoError(t, err)
			assert.Equal(t, "computed_result", result.FinalMessage().Text())
			assert.Equal(t, 2, provider.Calls())
		},
	)

	t.Run(
		"stop at specific tools",
		func(t *testing.T) {
			t.Parallel()

			type Params struct{}

			tool1 := agent.FunctionTool[Params](
				"search",
				"Search",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "search_result"}, nil
				},
			)
			tool2 := agent.FunctionTool[Params](
				"submit",
				"Submit",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "submitted"}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_1",
						Function: llm.FunctionCall{Name: "submit", Arguments: `{}`},
					}),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(tool1, tool2),
				agent.WithToolUseBehavior(agent.StopAtTools("submit")),
			)

			result, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("submit it")},
			)

			require.NoError(t, err)
			assert.Equal(t, "submitted", result.FinalMessage().Text())
		},
	)

	t.Run(
		"default run_llm_again continues loop",
		func(t *testing.T) {
			t.Parallel()

			type Params struct{}

			tool := agent.FunctionTool[Params](
				"noop",
				"No-op",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "ok"}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_1",
						Function: llm.FunctionCall{Name: "noop", Arguments: `{}`},
					}),
					llmtest.StopResponse("Final answer."),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(tool),
			)

			result, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("test")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Final answer.", result.FinalMessage().Text())
			assert.Equal(t, 2, result.Turns)
		},
	)

	t.Run(
		"custom behavior error propagation",
		func(t *testing.T) {
			t.Parallel()

			type Params struct{}

			tool := agent.FunctionTool[Params](
				"compute",
				"Compute something",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "result"}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc_1",
						Function: llm.FunctionCall{Name: "compute", Arguments: `{}`},
					}),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(tool),
				agent.WithToolUseBehavior(agent.ToolUseBehavior(func(_ context.Context, _ []agent.ToolCallResult) (string, bool, error) {
					return "", false, errors.New("custom behavior failed")
				})),
			)

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("compute")},
			)

			require.Error(t, err)
			assert.Contains(t, err.Error(), "custom behavior failed")
		},
	)
}

func TestRun_OutputType(t *testing.T) {
	t.Parallel()

	type Info struct {
		Name    string `json:"name"`
		Country string `json:"country"`
	}

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.StopResponse(`{"name":"Probo","country":"FR"}`),
		},
	}

	infoType, err := agent.NewOutputType[Info]("info")
	require.NoError(t, err)

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithOutputType(infoType),
	)

	result, err := ag.Run(
		context.Background(),
		[]llm.Message{userMessage("Tell me about Probo")},
	)

	require.NoError(t, err)
	assert.Contains(t, result.FinalMessage().Text(), "Probo")
}

func TestRun_Approval(t *testing.T) {
	t.Parallel()

	t.Run(
		"tool requiring approval interrupts the run",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc1",
						Function: llm.FunctionCall{Name: "delete_account", Arguments: `{}`},
					}),
				},
			}

			deleteTool := agent.FunctionTool[struct{}](
				"delete_account",
				"Deletes the user account",
				func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "deleted"}, nil
				},
			)

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(deleteTool),
				agent.WithApproval(agent.ApprovalConfig{
					ToolNames: []string{"delete_account"},
				}),
			)

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("Delete my account")},
			)

			require.Error(t, err)

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)
			assert.Len(t, interrupted.ToolCalls, 1)
			assert.Equal(t, "delete_account", interrupted.ToolCalls[0].Function.Name)
			assert.Len(t, interrupted.PendingApprovals, 1)
			assert.Equal(t, "delete_account", interrupted.PendingApprovals[0].Function.Name)
			assert.Equal(t, 1, interrupted.Turns)
		},
	)

	t.Run(
		"resume with approval executes the tool",
		func(t *testing.T) {
			t.Parallel()

			var toolExecuted bool

			deleteTool := agent.FunctionTool[struct{}](
				"delete_account",
				"Deletes the user account",
				func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
					toolExecuted = true
					return agent.ToolResult{Content: "account deleted"}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc1",
						Function: llm.FunctionCall{Name: "delete_account", Arguments: `{}`},
					}),
					llmtest.StopResponse("Your account has been deleted."),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(deleteTool),
				agent.WithApproval(agent.ApprovalConfig{
					ToolNames: []string{"delete_account"},
				}),
			)

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("Delete my account")},
			)

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)
			assert.False(t, toolExecuted)

			result, err := agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{
					Approvals: map[string]agent.ApprovalResult{
						"tc1": {Approved: true},
					},
				},
			)

			require.NoError(t, err)
			assert.True(t, toolExecuted)
			assert.Equal(t, "Your account has been deleted.", result.FinalMessage().Text())
		},
	)

	t.Run(
		"resume with rejection denies the tool",
		func(t *testing.T) {
			t.Parallel()

			deleteTool := agent.FunctionTool[struct{}](
				"delete_account",
				"Deletes the user account",
				func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
					t.Fatal("tool should not be executed")
					return agent.ToolResult{}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc1",
						Function: llm.FunctionCall{Name: "delete_account", Arguments: `{}`},
					}),
					llmtest.StopResponse("OK, I won't delete your account."),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(deleteTool),
				agent.WithApproval(agent.ApprovalConfig{
					ToolNames: []string{"delete_account"},
				}),
			)

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("Delete my account")},
			)

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			result, err := agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{
					Approvals: map[string]agent.ApprovalResult{
						"tc1": {Approved: false, Message: "User cancelled the operation."},
					},
				},
			)

			require.NoError(t, err)
			assert.Equal(t, "OK, I won't delete your account.", result.FinalMessage().Text())
		},
	)

	t.Run(
		"ShouldApprove function takes priority",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc1",
						Function: llm.FunctionCall{Name: "safe_tool", Arguments: `{}`},
					}),
					llmtest.StopResponse("Done"),
				},
			}

			safeTool := agent.FunctionTool[struct{}](
				"safe_tool",
				"A safe tool",
				func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "safe result"}, nil
				},
			)

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(safeTool),
				agent.WithApproval(agent.ApprovalConfig{
					ShouldApprove: func(_ context.Context, tc llm.ToolCall) bool {
						return tc.Function.Name == "dangerous_tool"
					},
				}),
			)

			result, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("Do safe thing")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Done", result.FinalMessage().Text())
		},
	)

	t.Run(
		"multi-tool batch with partial approval",
		func(t *testing.T) {
			t.Parallel()

			var safeExecuted, dangerExecuted bool

			safeTool := agent.FunctionTool[struct{}](
				"safe_action",
				"A safe action",
				func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
					safeExecuted = true
					return agent.ToolResult{Content: "safe done"}, nil
				},
			)

			dangerTool := agent.FunctionTool[struct{}](
				"danger_action",
				"A dangerous action",
				func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
					dangerExecuted = true
					return agent.ToolResult{Content: "danger done"}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(
						llm.ToolCall{
							ID:       "tc_safe",
							Function: llm.FunctionCall{Name: "safe_action", Arguments: `{}`},
						},
						llm.ToolCall{
							ID:       "tc_danger",
							Function: llm.FunctionCall{Name: "danger_action", Arguments: `{}`},
						},
					),
					llmtest.StopResponse("Both actions completed."),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(safeTool, dangerTool),
				agent.WithApproval(agent.ApprovalConfig{
					ToolNames: []string{"danger_action"},
				}),
			)

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("Do both")},
			)

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)
			assert.Len(t, interrupted.ToolCalls, 2)
			assert.Len(t, interrupted.PendingApprovals, 1)
			assert.Equal(t, "danger_action", interrupted.PendingApprovals[0].Function.Name)
			assert.False(t, safeExecuted)
			assert.False(t, dangerExecuted)

			result, err := agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{
					Approvals: map[string]agent.ApprovalResult{
						"tc_danger": {Approved: true},
					},
				},
			)

			require.NoError(t, err)
			assert.True(t, safeExecuted)
			assert.True(t, dangerExecuted)
			assert.Equal(t, "Both actions completed.", result.FinalMessage().Text())
		},
	)
}

func TestResume(t *testing.T) {
	t.Parallel()

	t.Run(
		"handoff tool call with approval",
		func(t *testing.T) {
			t.Parallel()

			var handoffCallbackFired bool

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc1",
						Function: llm.FunctionCall{Name: "transfer_to_specialist", Arguments: `{}`},
					}),
					llmtest.StopResponse("Specialist handled it."),
				},
			}

			client := newTestClient(provider)

			specialist := agent.New(
				"specialist",
				client,
				agent.WithModel("test-model"),
			)

			triage := agent.New(
				"triage",
				client,
				agent.WithModel("test-model"),
				agent.WithHandoffConfigs(
					agent.HandoffTo(
						specialist,
						agent.WithOnHandoff(func(_ context.Context) error {
							handoffCallbackFired = true
							return nil
						}),
					),
				),
				agent.WithApproval(agent.ApprovalConfig{
					ToolNames: []string{"transfer_to_specialist"},
				}),
			)

			_, err := triage.Run(
				context.Background(),
				[]llm.Message{userMessage("Help me")},
			)

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)
			assert.False(t, handoffCallbackFired)

			result, err := agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{
					Approvals: map[string]agent.ApprovalResult{
						"tc1": {Approved: true},
					},
				},
			)

			require.NoError(t, err)
			assert.True(t, handoffCallbackFired)
			assert.Equal(t, "Specialist handled it.", result.FinalMessage().Text())
			assert.Equal(t, "specialist", result.LastAgent.Name())
		},
	)

	t.Run(
		"carries forward usage and turns",
		func(t *testing.T) {
			t.Parallel()

			deleteTool := agent.FunctionTool[struct{}](
				"delete_account",
				"Deletes the user account",
				func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "deleted"}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc1",
						Function: llm.FunctionCall{Name: "delete_account", Arguments: `{}`},
					}),
					llmtest.StopResponse("Account deleted."),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(deleteTool),
				agent.WithApproval(agent.ApprovalConfig{
					ToolNames: []string{"delete_account"},
				}),
			)

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("Delete my account")},
			)

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)
			assert.Equal(t, 1, interrupted.Turns)
			assert.Equal(t, 10, interrupted.Usage.InputTokens)
			assert.Equal(t, 5, interrupted.Usage.OutputTokens)

			result, err := agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{
					Approvals: map[string]agent.ApprovalResult{
						"tc1": {Approved: true},
					},
				},
			)

			require.NoError(t, err)
			assert.Equal(t, 2, result.Turns, "turns should include the interrupted turn")
			assert.Equal(t, 20, result.Usage.InputTokens, "usage should include pre-interruption tokens")
			assert.Equal(t, 10, result.Usage.OutputTokens, "usage should include pre-interruption tokens")
		},
	)

	t.Run(
		"rejected handoff stays with current agent",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{
						ID:       "tc1",
						Function: llm.FunctionCall{Name: "transfer_to_specialist", Arguments: `{}`},
					}),
					llmtest.StopResponse("OK, I will handle it myself."),
				},
			}

			client := newTestClient(provider)

			specialist := agent.New(
				"specialist",
				client,
				agent.WithModel("test-model"),
			)

			triage := agent.New(
				"triage",
				client,
				agent.WithModel("test-model"),
				agent.WithHandoffs(specialist),
				agent.WithApproval(agent.ApprovalConfig{
					ToolNames: []string{"transfer_to_specialist"},
				}),
			)

			_, err := triage.Run(
				context.Background(),
				[]llm.Message{userMessage("Help me")},
			)

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			result, err := agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{
					Approvals: map[string]agent.ApprovalResult{
						"tc1": {Approved: false, Message: "User declined the transfer."},
					},
				},
			)

			require.NoError(t, err)
			assert.Equal(t, "OK, I will handle it myself.", result.FinalMessage().Text())
			assert.Equal(t, "triage", result.LastAgent.Name())
		},
	)
}

func TestRunTyped(t *testing.T) {
	t.Parallel()

	type Info struct {
		Name    string `json:"name"`
		Country string `json:"country"`
	}

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.StopResponse(`{"name":"Stripe","country":"US"}`),
		},
	}

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithInstructions("Return structured info."),
	)

	result, err := agent.RunTyped[Info](
		context.Background(),
		ag,
		[]llm.Message{userMessage("Tell me about Stripe")},
	)

	require.NoError(t, err)
	assert.Equal(t, "Stripe", result.Output.Name)
	assert.Equal(t, "US", result.Output.Country)
}

func TestRunStreamed(t *testing.T) {
	t.Parallel()

	t.Run(
		"streams delta events and completes",
		func(t *testing.T) {
			t.Parallel()

			streamProvider := &llmtest.Provider{
				Streams: [][]llm.ChatCompletionStreamEvent{
					{
						{Delta: llm.MessageDelta{Content: "Hello"}},
						{Delta: llm.MessageDelta{Content: " world"}},
						{
							Delta:        llm.MessageDelta{Content: "!"},
							Usage:        &llm.Usage{InputTokens: 10, OutputTokens: 3},
							FinishReason: new(llm.FinishReasonStop),
						},
					},
				},
			}
			client := llm.NewClient(streamProvider, "test")

			ag := agent.New(
				"assistant",
				client,
				agent.WithModel("test-model"),
				agent.WithInstructions("Be brief."),
			)

			sr := ag.RunStreamed(
				context.Background(),
				[]llm.Message{userMessage("Hi")},
			)

			var (
				deltas      []string
				gotComplete bool
			)

			for ev := range sr.Events {
				switch ev.Type {
				case agent.StreamEventLLMDelta:
					deltas = append(deltas, ev.Delta)
				case agent.StreamEventComplete:
					gotComplete = true
				}
			}

			result, err := sr.Wait()
			require.NoError(t, err)
			assert.True(t, gotComplete)
			assert.Equal(t, []string{"Hello", " world", "!"}, deltas)
			assert.Equal(t, 1, result.Turns)
			assert.Equal(t, "Hello world!", result.FinalMessage().Text())
		},
	)

	t.Run(
		"with tool calls",
		func(t *testing.T) {
			t.Parallel()

			type Params struct{}

			tool := agent.FunctionTool[Params](
				"noop",
				"No-op",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "ok"}, nil
				},
			)

			streamProvider := &llmtest.Provider{
				Streams: [][]llm.ChatCompletionStreamEvent{
					{
						{
							Delta: llm.MessageDelta{
								ToolCalls: []llm.ToolCallDelta{
									{Index: 0, ID: "tc_1", Name: "noop", Arguments: `{}`},
								},
							},
							Usage:        &llm.Usage{InputTokens: 10, OutputTokens: 5},
							FinishReason: new(llm.FinishReasonToolCalls),
						},
					},
					{
						{Delta: llm.MessageDelta{Content: "Done!"}},
						{
							Delta:        llm.MessageDelta{},
							Usage:        &llm.Usage{InputTokens: 15, OutputTokens: 3},
							FinishReason: new(llm.FinishReasonStop),
						},
					},
				},
			}

			client := llm.NewClient(streamProvider, "test")

			ag := agent.New(
				"assistant",
				client,
				agent.WithModel("test-model"),
				agent.WithTools(tool),
			)

			sr := ag.RunStreamed(
				context.Background(),
				[]llm.Message{userMessage("test")},
			)

			var gotToolStart, gotToolEnd, gotComplete bool

			for ev := range sr.Events {
				switch ev.Type {
				case agent.StreamEventToolStart:
					gotToolStart = true
				case agent.StreamEventToolEnd:
					gotToolEnd = true
				case agent.StreamEventComplete:
					gotComplete = true
				}
			}

			result, err := sr.Wait()
			require.NoError(t, err)
			assert.True(t, gotToolStart)
			assert.True(t, gotToolEnd)
			assert.True(t, gotComplete)
			assert.Equal(t, 2, result.Turns)
			assert.Equal(t, "Done!", result.FinalMessage().Text())
		},
	)

	t.Run(
		"session save failure emits error not complete",
		func(t *testing.T) {
			t.Parallel()

			streamProvider := &llmtest.Provider{
				Streams: [][]llm.ChatCompletionStreamEvent{
					{
						{Delta: llm.MessageDelta{Content: "Hello"}},
						{
							Delta:        llm.MessageDelta{Content: "!"},
							Usage:        &llm.Usage{InputTokens: 10, OutputTokens: 2},
							FinishReason: new(llm.FinishReasonStop),
						},
					},
				},
			}

			ag := agent.New(
				"assistant",
				llm.NewClient(streamProvider, "test"),
				agent.WithModel("test-model"),
				agent.WithSession(&failingSession{}, "sess-1"),
			)

			sr := ag.RunStreamed(
				context.Background(),
				[]llm.Message{userMessage("Hi")},
			)

			var gotComplete, gotError bool

			for ev := range sr.Events {
				switch ev.Type {
				case agent.StreamEventComplete:
					gotComplete = true
				case agent.StreamEventError:
					gotError = true
				}
			}

			_, err := sr.Wait()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "cannot save session")
			assert.False(t, gotComplete, "StreamEventComplete should not be emitted when session save fails")
			assert.True(t, gotError, "StreamEventError should be emitted when session save fails")
		},
	)

	t.Run(
		"concurrent consumer receives all events before Wait returns",
		func(t *testing.T) {
			t.Parallel()

			streamProvider := &llmtest.Provider{
				Streams: [][]llm.ChatCompletionStreamEvent{
					{
						{Delta: llm.MessageDelta{Content: "Hello"}},
						{Delta: llm.MessageDelta{Content: " world"}},
						{
							Delta:        llm.MessageDelta{Content: "!"},
							Usage:        &llm.Usage{InputTokens: 10, OutputTokens: 3},
							FinishReason: new(llm.FinishReasonStop),
						},
					},
				},
			}
			client := llm.NewClient(streamProvider, "test")

			ag := agent.New(
				"assistant",
				client,
				agent.WithModel("test-model"),
			)

			sr := ag.RunStreamed(
				context.Background(),
				[]llm.Message{userMessage("Hi")},
			)

			var collected []agent.StreamEvent

			done := make(chan struct{})

			go func() {
				defer close(done)

				for ev := range sr.Events {
					collected = append(collected, ev)
				}
			}()

			result, err := sr.Wait()

			<-done

			require.NoError(t, err)
			assert.Equal(t, "Hello world!", result.FinalMessage().Text())

			var (
				deltaCount                              int
				gotAgentStart, gotAgentEnd, gotComplete bool
			)

			for _, ev := range collected {
				switch ev.Type {
				case agent.StreamEventLLMDelta:
					deltaCount++
				case agent.StreamEventAgentStart:
					gotAgentStart = true
				case agent.StreamEventAgentEnd:
					gotAgentEnd = true
				case agent.StreamEventComplete:
					gotComplete = true
				}
			}

			assert.Equal(t, 3, deltaCount, "all delta events should reach the consumer")
			assert.True(t, gotAgentStart, "agent_start event should reach the consumer")
			assert.True(t, gotAgentEnd, "agent_end event should reach the consumer")
			assert.True(t, gotComplete, "complete event should reach the consumer")
		},
	)
}

func TestClone(t *testing.T) {
	t.Parallel()

	t.Run(
		"preserves name and overrides instructions",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("ok"),
				},
			}

			original := agent.New(
				"original",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithInstructions("original instructions"),
			)

			cloned := original.Clone(
				agent.WithInstructions("cloned instructions"),
			)

			assert.Equal(t, "original", cloned.Name())
		},
	)

	t.Run(
		"does not mutate original tool list",
		func(t *testing.T) {
			t.Parallel()

			type Params struct{}

			tool1 := agent.FunctionTool[Params](
				"t1",
				"desc",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "ok"}, nil
				},
			)
			tool2 := agent.FunctionTool[Params](
				"t2",
				"desc",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "ok"}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("ok"),
					llmtest.StopResponse("ok"),
				},
			}

			original := agent.New(
				"original",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(tool1),
			)

			cloned := original.Clone(agent.WithTools(tool2))

			originalResult, err := original.Run(
				context.Background(),
				[]llm.Message{userMessage("test")},
			)
			require.NoError(t, err)
			assert.Equal(t, "ok", originalResult.FinalMessage().Text())

			clonedResult, err := cloned.Run(
				context.Background(),
				[]llm.Message{userMessage("test")},
			)
			require.NoError(t, err)
			assert.Equal(t, "ok", clonedResult.FinalMessage().Text())
		},
	)
}

func TestWithMaxTurns(t *testing.T) {
	t.Parallel()

	t.Run(
		"zero clamps to minimum",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("ok"),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithMaxTurns(0),
			)

			result, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("test")},
			)

			require.NoError(t, err)
			assert.Equal(t, 1, result.Turns)
		},
	)

	t.Run(
		"negative clamps to minimum",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("ok"),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithMaxTurns(-5),
			)

			result, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("test")},
			)

			require.NoError(t, err)
			assert.Equal(t, 1, result.Turns)
		},
	)
}

func TestGenerateSchema_EmbeddedStruct(t *testing.T) {
	t.Parallel()

	type Base struct {
		ID   string `json:"id" jsonschema:"unique identifier"`
		Kind string `json:"kind"`
	}

	type Params struct {
		Base
		Name string `json:"name"`
	}

	tool := agent.FunctionTool[Params](
		"create",
		"Create item",
		func(_ context.Context, _ Params) (agent.ToolResult, error) {
			return agent.ToolResult{Content: "ok"}, nil
		},
	)

	var schema map[string]any
	require.NoError(t, json.Unmarshal(tool.Definition().Parameters, &schema))
	assert.Equal(t, "object", schema["type"])

	props := schema["properties"].(map[string]any)
	assert.Contains(t, props, "id")
	assert.Contains(t, props, "kind")
	assert.Contains(t, props, "name")
	assert.NotContains(t, props, "Base")

	idProp := props["id"].(map[string]any)
	assert.Equal(t, "string", idProp["type"])
	assert.Equal(t, "unique identifier", idProp["description"])

	required := schema["required"].([]any)
	assert.Contains(t, required, "id")
	assert.Contains(t, required, "kind")
	assert.Contains(t, required, "name")
}

func TestRun_InputGuardrailError(t *testing.T) {
	t.Parallel()

	guardrail := &errorGuardrail{err: errors.New("check failed")}

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.StopResponse("should not reach"),
		},
	}

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithInputGuardrails(guardrail),
	)

	_, err := ag.Run(
		context.Background(),
		[]llm.Message{userMessage("test")},
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot run input guardrail")
	assert.Contains(t, err.Error(), "check failed")
	assert.Equal(t, 0, provider.Calls())
}

func TestRun_OutputGuardrailError(t *testing.T) {
	t.Parallel()

	guardrail := &errorOutputGuardrail{err: errors.New("output check failed")}

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.StopResponse("hello"),
		},
	}

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithOutputGuardrails(guardrail),
	)

	_, err := ag.Run(
		context.Background(),
		[]llm.Message{userMessage("test")},
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot run output guardrail")
	assert.Contains(t, err.Error(), "output check failed")
}

func TestRun_HandoffCallbackError(t *testing.T) {
	t.Parallel()

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(llm.ToolCall{
				ID:       "tc_1",
				Function: llm.FunctionCall{Name: "transfer_to_billing", Arguments: `{}`},
			}),
		},
	}

	client := newTestClient(provider)

	billing := agent.New(
		"billing",
		client,
		agent.WithModel("test-model"),
	)

	triage := agent.New(
		"triage",
		client,
		agent.WithModel("test-model"),
		agent.WithHandoffConfigs(
			agent.HandoffTo(
				billing,
				agent.WithOnHandoff(func(_ context.Context) error {
					return errors.New("handoff setup failed")
				}),
			),
		),
	)

	_, err := triage.Run(
		context.Background(),
		[]llm.Message{userMessage("help")},
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot execute handoff callback")
	assert.Contains(t, err.Error(), "handoff setup failed")
}

func TestRun_ContentFilterFinishReason(t *testing.T) {
	t.Parallel()

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			{
				Model: "test-model",
				Message: llm.Message{
					Role:  llm.RoleAssistant,
					Parts: []llm.Part{llm.TextPart{Text: ""}},
				},
				Usage:        llm.Usage{InputTokens: 10, OutputTokens: 0},
				FinishReason: llm.FinishReasonContentFilter,
			},
		},
	}

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
	)

	_, err := ag.Run(
		context.Background(),
		[]llm.Message{userMessage("bad prompt")},
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "content was filtered")
}

func TestRun_UnknownToolCall(t *testing.T) {
	t.Parallel()

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(llm.ToolCall{
				ID:       "tc_1",
				Function: llm.FunctionCall{Name: "nonexistent_tool", Arguments: `{}`},
			}),
			llmtest.StopResponse("Sorry."),
		},
	}

	type Params struct{}

	tool := agent.FunctionTool[Params](
		"real_tool",
		"A real tool",
		func(_ context.Context, _ Params) (agent.ToolResult, error) {
			return agent.ToolResult{Content: "ok"}, nil
		},
	)

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(tool),
	)

	result, err := ag.Run(
		context.Background(),
		[]llm.Message{userMessage("test")},
	)
	require.NoError(t, err)

	answer := result.Messages[len(result.Messages)-2]
	assert.Equal(t, llm.RoleTool, answer.Role)
	assert.True(t, answer.IsError)
	assert.Equal(t, `Error: there is no tool named "nonexistent_tool". Did you mean real_tool?`, answer.Text())
}

func TestRun_UnknownToolNeedsNoApproval(t *testing.T) {
	t.Parallel()

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(llm.ToolCall{ID: "tc_1", Function: llm.FunctionCall{Name: "delete_al", Arguments: `{}`}}),
			llmtest.StopResponse("Sorry."),
		},
	}

	type Params struct{}

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(
			agent.FunctionTool[Params]("delete_all", "Deletes", func(context.Context, Params) (agent.ToolResult, error) {
				return agent.ToolResult{Content: "deleted"}, nil
			}),
		),
		agent.WithApproval(agent.RequireApprovalForDestructive()),
	)

	result, err := ag.Run(context.Background(), []llm.Message{userMessage("clean up")})
	require.NoError(t, err, "nobody is asked to approve a call to no tool")
	assert.Contains(t, result.Messages[len(result.Messages)-2].Text(), "Did you mean delete_all?")
}

func TestRun_ToolPanic(t *testing.T) {
	t.Parallel()

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(
				llm.ToolCall{ID: "tc_ok", Function: llm.FunctionCall{Name: "ok", Arguments: `{}`}},
				llm.ToolCall{ID: "tc_panic", Function: llm.FunctionCall{Name: "faulty", Arguments: `{}`}},
			),
			llmtest.StopResponse("Done."),
		},
	}

	type Params struct{}

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(
			agent.FunctionTool[Params]("ok", "Works", func(context.Context, Params) (agent.ToolResult, error) {
				return agent.ToolResult{Content: "fine"}, nil
			}),
			agent.FunctionTool[Params]("faulty", "Panics", func(context.Context, Params) (agent.ToolResult, error) {
				panic("boom")
			}),
		),
	)

	result, err := ag.Run(context.Background(), []llm.Message{userMessage("go")})
	require.NoError(t, err)

	answer := result.Messages[len(result.Messages)-2]
	assert.Equal(t, "tc_panic", answer.ToolCallID)
	assert.True(t, answer.IsError)
	assert.Equal(t, `Error: cannot execute tool "faulty": tool panicked: boom`, answer.Text())
}

func TestRun_AbortRunError(t *testing.T) {
	t.Parallel()

	errUnlinked := errors.New("account not linked")

	type Params struct{}

	abort := agent.FunctionTool[Params]("read", "Reads", func(context.Context, Params) (agent.ToolResult, error) {
		return agent.ToolResult{}, &agent.AbortRunError{Err: errUnlinked}
	})
	ok := agent.FunctionTool[Params]("ok", "Works", func(context.Context, Params) (agent.ToolResult, error) {
		return agent.ToolResult{Content: "fine"}, nil
	})

	t.Run(
		"a tool ends the run",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(
						llm.ToolCall{ID: "tc_ok", Function: llm.FunctionCall{Name: "ok", Arguments: `{}`}},
						llm.ToolCall{ID: "tc_read", Function: llm.FunctionCall{Name: "read", Arguments: `{}`}},
					),
				},
			}

			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(ok, abort))

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("read")})

			var abortErr *agent.AbortRunError
			require.ErrorAs(t, err, &abortErr)
			assert.ErrorIs(t, err, errUnlinked)
			assert.Len(t, provider.Requests(), 1, "the model is not called again")
		},
	)

	t.Run(
		"a sub-agent's tool ends the outer run",
		func(t *testing.T) {
			t.Parallel()

			inner := agent.New(
				"inner",
				newTestClient(&llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{
						llmtest.ToolCallResponse(llm.ToolCall{ID: "in_1", Function: llm.FunctionCall{Name: "read", Arguments: `{}`}}),
					},
				}),
				agent.WithModel("test-model"),
				agent.WithTools(abort),
			)
			outer := agent.New(
				"outer",
				newTestClient(&llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{
						llmtest.ToolCallResponse(llm.ToolCall{ID: "out_1", Function: llm.FunctionCall{Name: "ask_inner", Arguments: `{"input":"read"}`}}),
					},
				}),
				agent.WithModel("test-model"),
				agent.WithTools(inner.AsTool("ask_inner", "Asks inner")),
			)

			_, err := outer.Run(context.Background(), []llm.Message{userMessage("read")})
			assert.ErrorIs(t, err, errUnlinked)
		},
	)
}

func TestRun_SessionLoadFailure(t *testing.T) {
	t.Parallel()

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.StopResponse("should not reach"),
		},
	}

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithSession(&errorLoadSession{}, "sess-1"),
	)

	_, err := ag.Run(
		context.Background(),
		[]llm.Message{userMessage("test")},
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot load session")
	assert.Equal(t, 0, provider.Calls())
}

func TestClone_WithApprovalConfig(t *testing.T) {
	t.Parallel()

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(llm.ToolCall{
				ID:       "tc1",
				Function: llm.FunctionCall{Name: "delete", Arguments: `{}`},
			}),
			llmtest.ToolCallResponse(llm.ToolCall{
				ID:       "tc2",
				Function: llm.FunctionCall{Name: "delete", Arguments: `{}`},
			}),
		},
	}

	deleteTool := agent.FunctionTool[struct{}](
		"delete",
		"Delete something",
		func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
			return agent.ToolResult{Content: "deleted"}, nil
		},
	)

	original := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(deleteTool),
		agent.WithApproval(agent.ApprovalConfig{
			ToolNames: []string{"delete"},
		}),
	)

	cloned := original.Clone()

	_, err := cloned.Run(
		context.Background(),
		[]llm.Message{userMessage("delete it")},
	)

	require.Error(t, err)

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)
	assert.Len(t, interrupted.PendingApprovals, 1)

	_, err = original.Run(
		context.Background(),
		[]llm.Message{userMessage("delete it")},
	)

	require.Error(t, err)
	require.ErrorAs(t, err, &interrupted)
	assert.Len(t, interrupted.PendingApprovals, 1)
}

func TestRun_HandoffWithPreHandoffTools(t *testing.T) {
	t.Parallel()

	t.Run(
		"tools before handoff are executed in order",
		func(t *testing.T) {
			t.Parallel()

			var executionOrder []string

			type Params struct{}

			tool1 := agent.FunctionTool[Params](
				"prepare",
				"Prepare data",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					executionOrder = append(executionOrder, "prepare")
					return agent.ToolResult{Content: "prepared"}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(
						llm.ToolCall{
							ID:       "tc_1",
							Function: llm.FunctionCall{Name: "prepare", Arguments: `{}`},
						},
						llm.ToolCall{
							ID:       "tc_2",
							Function: llm.FunctionCall{Name: "transfer_to_specialist", Arguments: `{}`},
						},
					),
					llmtest.StopResponse("Specialist here."),
				},
			}

			client := newTestClient(provider)

			specialist := agent.New(
				"specialist",
				client,
				agent.WithModel("test-model"),
			)

			router := agent.New(
				"router",
				client,
				agent.WithModel("test-model"),
				agent.WithTools(tool1),
				agent.WithHandoffs(specialist),
			)

			result, err := router.Run(
				context.Background(),
				[]llm.Message{userMessage("prepare and transfer")},
			)

			require.NoError(t, err)
			assert.Equal(t, []string{"prepare"}, executionOrder)
			assert.Equal(t, "Specialist here.", result.FinalMessage().Text())
			assert.Equal(t, "specialist", result.LastAgent.Name())
		},
	)

	t.Run(
		"tools after handoff get tool-result messages",
		func(t *testing.T) {
			t.Parallel()

			type Params struct{}

			tool1 := agent.FunctionTool[Params](
				"prepare",
				"Prepare data",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "prepared"}, nil
				},
			)
			tool2 := agent.FunctionTool[Params](
				"finalize",
				"Finalize data",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					t.Fatal("tool after handoff should not be executed")
					return agent.ToolResult{}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(
						llm.ToolCall{
							ID:       "tc_1",
							Function: llm.FunctionCall{Name: "prepare", Arguments: `{}`},
						},
						llm.ToolCall{
							ID:       "tc_2",
							Function: llm.FunctionCall{Name: "transfer_to_specialist", Arguments: `{}`},
						},
						llm.ToolCall{
							ID:       "tc_3",
							Function: llm.FunctionCall{Name: "finalize", Arguments: `{}`},
						},
					),
					llmtest.StopResponse("Specialist here."),
				},
			}

			client := newTestClient(provider)

			specialist := agent.New(
				"specialist",
				client,
				agent.WithModel("test-model"),
			)

			router := agent.New(
				"router",
				client,
				agent.WithModel("test-model"),
				agent.WithTools(tool1, tool2),
				agent.WithHandoffs(specialist),
			)

			result, err := router.Run(
				context.Background(),
				[]llm.Message{userMessage("prepare, transfer, and finalize")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Specialist here.", result.FinalMessage().Text())
			assert.Equal(t, "specialist", result.LastAgent.Name())

			var toolMsgs []llm.Message

			for _, m := range result.Messages {
				if m.Role == llm.RoleTool {
					toolMsgs = append(toolMsgs, m)
				}
			}

			require.Len(t, toolMsgs, 3)
			assert.Equal(t, "tc_1", toolMsgs[0].ToolCallID)
			assert.Equal(t, "prepared", toolMsgs[0].Text())
			assert.Equal(t, "tc_2", toolMsgs[1].ToolCallID)
			assert.Contains(t, toolMsgs[1].Text(), "Transferred to specialist")
			assert.Equal(t, "tc_3", toolMsgs[2].ToolCallID)
			assert.Contains(t, toolMsgs[2].Text(), "not executed")
		},
	)

	t.Run(
		"pre-handoff tool error answers its call",
		func(t *testing.T) {
			t.Parallel()

			type Params struct{}

			failingTool := agent.FunctionTool[Params](
				"prepare",
				"Prepare data",
				func(_ context.Context, _ Params) (agent.ToolResult, error) {
					return agent.ToolResult{}, errors.New("preparation failed")
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(
						llm.ToolCall{
							ID:       "tc_1",
							Function: llm.FunctionCall{Name: "prepare", Arguments: `{}`},
						},
						llm.ToolCall{
							ID:       "tc_2",
							Function: llm.FunctionCall{Name: "transfer_to_specialist", Arguments: `{}`},
						},
					),
					llmtest.StopResponse("Specialist here."),
				},
			}

			client := newTestClient(provider)

			specialist := agent.New(
				"specialist",
				client,
				agent.WithModel("test-model"),
			)

			router := agent.New(
				"router",
				client,
				agent.WithModel("test-model"),
				agent.WithTools(failingTool),
				agent.WithHandoffs(specialist),
			)

			result, err := router.Run(
				context.Background(),
				[]llm.Message{userMessage("prepare and transfer")},
			)
			require.NoError(t, err)
			assert.Equal(t, "specialist", result.LastAgent.Name())

			answer := result.Messages[2]
			assert.Equal(t, "tc_1", answer.ToolCallID)
			assert.True(t, answer.IsError)
			assert.Equal(t, `Error: cannot execute tool "prepare": preparation failed`, answer.Text())
		},
	)
}

func TestRunStreamed_StreamError(t *testing.T) {
	t.Parallel()

	errStream := &errorChatStream{err: errors.New("stream broke")}
	streamProvider := &errorStreamProvider{stream: errStream}

	ag := agent.New(
		"assistant",
		llm.NewClient(streamProvider, "test"),
		agent.WithModel("test-model"),
	)

	sr := ag.RunStreamed(
		context.Background(),
		[]llm.Message{userMessage("test")},
	)

	for range sr.Events {
	}

	_, err := sr.Wait()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "stream broke")
}

func TestRunStreamed_StreamProviderError(t *testing.T) {
	t.Parallel()

	errProvider := &errorStreamProvider{err: errors.New("connection refused")}

	ag := agent.New(
		"assistant",
		llm.NewClient(errProvider, "test"),
		agent.WithModel("test-model"),
	)

	sr := ag.RunStreamed(
		context.Background(),
		[]llm.Message{userMessage("test")},
	)

	for range sr.Events {
	}

	_, err := sr.Wait()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "connection refused")
}

func TestResume_HandoffWithInputFilter(t *testing.T) {
	t.Parallel()

	var receivedMessages int

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(llm.ToolCall{
				ID:       "tc1",
				Function: llm.FunctionCall{Name: "transfer_to_specialist", Arguments: `{}`},
			}),
			llmtest.StopResponse("Filtered specialist here."),
		},
	}

	client := newTestClient(provider)

	specialist := agent.New(
		"specialist",
		client,
		agent.WithModel("test-model"),
	)

	triage := agent.New(
		"triage",
		client,
		agent.WithModel("test-model"),
		agent.WithHandoffConfigs(
			agent.HandoffTo(
				specialist,
				agent.WithHandoffInputFilter(func(data agent.HandoffInputData) []llm.Message {
					receivedMessages = len(data.InputHistory) + len(data.NewItems)
					return data.NewItems
				}),
			),
		),
		agent.WithApproval(agent.ApprovalConfig{
			ToolNames: []string{"transfer_to_specialist"},
		}),
	)

	_, err := triage.Run(
		context.Background(),
		[]llm.Message{userMessage("Help me")},
	)

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	result, err := agent.Resume(
		context.Background(),
		interrupted,
		agent.ResumeInput{
			Approvals: map[string]agent.ApprovalResult{
				"tc1": {Approved: true},
			},
		},
	)

	require.NoError(t, err)
	assert.Greater(t, receivedMessages, 0)
	assert.Equal(t, "Filtered specialist here.", result.FinalMessage().Text())
	assert.Equal(t, "specialist", result.LastAgent.Name())
}

func TestRun_NilHandoffsAreSkipped(t *testing.T) {
	t.Parallel()

	t.Run(
		"nil agent in WithHandoffs",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("Hello."),
				},
			}

			client := newTestClient(provider)

			billing := agent.New(
				"billing",
				client,
				agent.WithModel("test-model"),
			)

			a := agent.New(
				"triage",
				client,
				agent.WithModel("test-model"),
				agent.WithHandoffs(nil, billing, nil),
			)

			result, err := a.Run(
				context.Background(),
				[]llm.Message{userMessage("hi")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Hello.", result.FinalMessage().Text())
		},
	)

	t.Run(
		"nil handoff in WithHandoffConfigs",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("Hello."),
				},
			}

			client := newTestClient(provider)

			billing := agent.New(
				"billing",
				client,
				agent.WithModel("test-model"),
			)

			a := agent.New(
				"triage",
				client,
				agent.WithModel("test-model"),
				agent.WithHandoffConfigs(
					nil,
					agent.HandoffTo(billing),
					nil,
				),
			)

			result, err := a.Run(
				context.Background(),
				[]llm.Message{userMessage("hi")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Hello.", result.FinalMessage().Text())
		},
	)

	t.Run(
		"HandoffTo with nil agent in WithHandoffConfigs",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("Hello."),
				},
			}

			client := newTestClient(provider)

			a := agent.New(
				"triage",
				client,
				agent.WithModel("test-model"),
				agent.WithHandoffConfigs(agent.HandoffTo(nil)),
			)

			result, err := a.Run(
				context.Background(),
				[]llm.Message{userMessage("hi")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Hello.", result.FinalMessage().Text())
		},
	)
}

func TestRun_RepairsAnInterruptedToolCall(t *testing.T) {
	t.Parallel()

	t.Run(
		"sends an interrupted result in every request and reports it once",
		func(t *testing.T) {
			t.Parallel()

			noopTool := agent.FunctionTool[struct{}](
				"noop",
				"Does nothing",
				func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "done"}, nil
				},
			)
			provider := &llmtest.Provider{
				Streams: [][]llm.ChatCompletionStreamEvent{
					{
						{
							Delta:        llm.MessageDelta{ToolCalls: []llm.ToolCallDelta{{Index: 0, ID: "tc_2", Name: "noop", Arguments: "{}"}}},
							FinishReason: new(llm.FinishReasonToolCalls),
						},
					},
					{{Delta: llm.MessageDelta{Content: "It did not."}, FinishReason: new(llm.FinishReasonStop)}},
				},
			}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(noopTool))

			// A crash left the call without a result.
			call := llm.ToolCall{ID: "tc_1", Function: llm.FunctionCall{Name: "send_email", Arguments: "{}"}}
			history := []llm.Message{
				userMessage("Email the auditor"),
				{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{call}},
				userMessage("Did it go out?"),
			}
			sr := ag.RunStreamed(context.Background(), history)

			var repairs []*agent.TranscriptRepair

			for ev := range sr.Events {
				if ev.Type == agent.StreamEventTranscriptRepaired {
					repairs = append(repairs, ev.Repair)
				}
			}

			result, err := sr.Wait()
			require.NoError(t, err)

			require.Len(t, repairs, 1)
			assert.Equal(t, []llm.ToolCall{call}, repairs[0].Interrupted)

			requests := provider.Requests()
			require.Len(t, requests, 2)

			for _, req := range requests {
				require.Greater(t, len(req.Messages), 3)
				assert.Equal(t, "tc_1", req.Messages[2].ToolCallID)
				assert.Contains(t, req.Messages[2].Text(), "may have run")
				assert.Equal(t, "Did it go out?", req.Messages[3].Text())
			}

			// The history keeps what happened.
			assert.Equal(t, history, result.Messages[:3])
		},
	)

	t.Run(
		"sends the real result of a call approved after a later message",
		func(t *testing.T) {
			t.Parallel()

			sendEmail := agent.FunctionTool[struct{}](
				"send_email",
				"Sends an email",
				func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "sent, id 123"}, nil
				},
			)
			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{ID: "tc_1", Function: llm.FunctionCall{Name: "send_email", Arguments: "{}"}}),
					llmtest.StopResponse("Sent, and Bob is in copy."),
				},
			}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(sendEmail),
				agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"send_email"}}),
			)

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("Email the auditor")})

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			// The user writes again while the call waits for approval.
			interrupted.Messages = append(interrupted.Messages, userMessage("Also cc Bob"))

			_, err = agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"tc_1": {Approved: true}}},
			)
			require.NoError(t, err)

			requests := provider.Requests()
			require.Len(t, requests, 2)

			sent := requests[1].Messages
			require.Len(t, sent, 4)
			assert.Equal(t, "tc_1", sent[2].ToolCallID)
			assert.Equal(t, "sent, id 123", sent[2].Text())
			assert.Equal(t, "Also cc Bob", sent[3].Text())
		},
	)

	t.Run(
		"keeps handoff filters working when the repair drops results",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{ID: "tc_1", Function: llm.FunctionCall{Name: "transfer_to_specialist", Arguments: "{}"}}),
					llmtest.StopResponse("Specialist here."),
				},
			}
			client := newTestClient(provider)
			specialist := agent.New("specialist", client, agent.WithModel("test-model"))
			triage := agent.New(
				"triage",
				client,
				agent.WithModel("test-model"),
				agent.WithHandoffConfigs(
					agent.HandoffTo(
						specialist,
						agent.WithHandoffInputFilter(func(data agent.HandoffInputData) []llm.Message { return data.NewItems }),
					),
				),
			)

			orphan := func(id string) llm.Message {
				return llm.Message{Role: llm.RoleTool, ToolCallID: id, Parts: []llm.Part{llm.TextPart{Text: "stale"}}}
			}

			result, err := triage.Run(
				context.Background(),
				[]llm.Message{userMessage("Help me"), orphan("x"), orphan("y"), orphan("z")},
			)

			require.NoError(t, err)
			assert.Equal(t, "Specialist here.", result.FinalMessage().Text())
			assert.Equal(t, "specialist", result.LastAgent.Name())

			// Neither the triage request nor the specialist's filtered one
			// carries the orphan results.
			requests := provider.Requests()
			require.Len(t, requests, 2)

			for _, req := range requests {
				for _, msg := range req.Messages {
					assert.NotEqual(t, "stale", msg.Text())
				}
			}
		},
	)
}

func TestResume_AnswersCallsAfterAHandoff(t *testing.T) {
	t.Parallel()

	noopTool := agent.FunctionTool[struct{}](
		"noop",
		"Does nothing",
		func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
			return agent.ToolResult{Content: "done"}, nil
		},
	)
	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(
				llm.ToolCall{ID: "tc_1", Function: llm.FunctionCall{Name: "transfer_to_specialist", Arguments: "{}"}},
				llm.ToolCall{ID: "tc_2", Function: llm.FunctionCall{Name: "noop", Arguments: "{}"}},
			),
			llmtest.StopResponse("Specialist here."),
		},
	}
	client := newTestClient(provider)
	specialist := agent.New("specialist", client, agent.WithModel("test-model"))
	triage := agent.New(
		"triage",
		client,
		agent.WithModel("test-model"),
		agent.WithTools(noopTool),
		agent.WithHandoffs(specialist),
		agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"transfer_to_specialist"}}),
	)

	_, err := triage.Run(context.Background(), []llm.Message{userMessage("Help me")})

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	result, err := agent.Resume(
		context.Background(),
		interrupted,
		agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"tc_1": {Approved: true}}},
	)
	require.NoError(t, err)
	assert.Equal(t, "specialist", result.LastAgent.Name())

	// The call after the handoff never ran, and its result says so.
	var skipped []string

	for _, msg := range result.Messages {
		if msg.Role == llm.RoleTool && msg.ToolCallID == "tc_2" {
			skipped = append(skipped, msg.Text())
		}
	}

	assert.Equal(t, []string{"Tool call was not executed because a handoff occurred."}, skipped)
}

func TestRun_StopReason(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		finishReason llm.FinishReason
		want         agent.StopReason
	}{
		{name: "a whole answer", finishReason: llm.FinishReasonStop, want: agent.StopReasonStop},
		{name: "an answer the output limit cut off", finishReason: llm.FinishReasonLength, want: agent.StopReasonLength},
		{name: "an answer the context window cut off", finishReason: llm.FinishReasonContextExceeded, want: agent.StopReasonContextExceeded},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			response := llmtest.StopResponse("Partial")
			response.FinishReason = tt.finishReason

			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{response}}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"))

			result, err := ag.Run(context.Background(), []llm.Message{userMessage("Write a policy")})
			require.NoError(t, err)
			assert.Equal(t, tt.want, result.StopReason)
			assert.Equal(t, "Partial", result.FinalMessage().Text())
		})
	}

	t.Run("a tool result made final", func(t *testing.T) {
		t.Parallel()

		type Params struct{}

		tool := agent.FunctionTool[Params](
			"compute",
			"Compute",
			func(_ context.Context, _ Params) (agent.ToolResult, error) {
				return agent.ToolResult{Content: "computed"}, nil
			},
		)

		provider := &llmtest.Provider{
			Responses: []*llm.ChatCompletionResponse{
				llmtest.ToolCallResponse(llm.ToolCall{ID: "tc_1", Function: llm.FunctionCall{Name: "compute", Arguments: `{}`}}),
			},
		}
		ag := agent.New(
			"assistant",
			newTestClient(provider),
			agent.WithModel("test-model"),
			agent.WithTools(tool),
			agent.WithToolUseBehavior(agent.StopOnFirstTool()),
		)

		result, err := ag.Run(context.Background(), []llm.Message{userMessage("compute")})
		require.NoError(t, err)
		assert.Equal(t, agent.StopReasonToolFinal, result.StopReason)
	})
}

func TestRun_ContextExceededEndsAStructuredRun(t *testing.T) {
	t.Parallel()

	type Info struct {
		Name string `json:"name"`
	}

	type Params struct{}

	tool := agent.FunctionTool[Params](
		"lookup",
		"Look up",
		func(_ context.Context, _ Params) (agent.ToolResult, error) {
			return agent.ToolResult{Content: "found"}, nil
		},
	)

	tests := []struct {
		name  string
		tools []agent.Tool
	}{
		{name: "without the synthesis turn", tools: []agent.Tool{tool}},
		{name: "without an empty-output retry"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			infoType, err := agent.NewOutputType[Info]("info")
			require.NoError(t, err)

			response := llmtest.StopResponse("")
			response.FinishReason = llm.FinishReasonContextExceeded

			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{response}}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithOutputType(infoType),
				agent.WithTools(tt.tools...),
			)

			result, err := ag.Run(context.Background(), []llm.Message{userMessage("Tell me about Probo")})
			require.NoError(t, err)
			assert.Equal(t, agent.StopReasonContextExceeded, result.StopReason)
			assert.Equal(t, 1, provider.Calls())
		})
	}
}

// overflowWarning is the warning a run logs when its next request may
// exceed the context window.
const overflowWarning = "request may exceed the context window"

// logBuffer returns a logger that writes to the returned buffer.
func logBuffer() (*log.Logger, *bytes.Buffer) {
	var buf bytes.Buffer

	return log.NewLogger(log.WithOutput(&buf)), &buf
}

func TestRun_WarnsBeforeExceedingTheContextWindow(t *testing.T) {
	t.Parallel()

	known, ok := llm.DefaultRegistry().Lookup("claude-haiku-4-5")
	require.True(t, ok)

	window := known.ContextLength

	tests := []struct {
		name     string
		model    string
		input    string
		reported int
		warns    bool
	}{
		{
			name:     "a request over the window is sent with a warning",
			model:    "claude-haiku-4-5",
			input:    "Look it up",
			reported: window,
			warns:    true,
		},
		{
			name:     "a model the registry does not know is not estimated",
			model:    "gateway-alias",
			input:    "Look it up",
			reported: window,
		},
		{
			name:     "the first request of a run is not estimated",
			model:    "claude-haiku-4-5",
			input:    strings.Repeat("a", 4*window+4),
			reported: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			first := llmtest.ToolCallResponse(llm.ToolCall{
				ID:       "tc1",
				Function: llm.FunctionCall{Name: "lookup", Arguments: `{}`},
			})
			first.Usage.InputTokens = tt.reported

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{first, llmtest.StopResponse("Done")},
			}

			lookup := agent.FunctionTool[struct{}](
				"lookup",
				"Look up",
				func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
					return agent.ToolResult{Content: strings.Repeat("a", 40)}, nil
				},
			)

			logger, logs := logBuffer()
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel(tt.model),
				agent.WithTools(lookup),
				agent.WithLogger(logger),
			)

			_, err := ag.Run(context.Background(), []llm.Message{userMessage(tt.input)})
			require.NoError(t, err)
			assert.Equal(t, 2, provider.Calls())
			assert.Equal(t, tt.warns, strings.Contains(logs.String(), overflowWarning), logs.String())
		})
	}
}

func TestRun_RetriesAnEmptyAnswerAtAFullWindow(t *testing.T) {
	t.Parallel()

	type Info struct {
		Name string `json:"name"`
	}

	known, ok := llm.DefaultRegistry().Lookup("claude-haiku-4-5")
	require.True(t, ok)

	empty := llmtest.StopResponse("")
	empty.Usage.InputTokens = known.ContextLength

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{empty, llmtest.StopResponse(`{"name":"Probo"}`)},
	}

	infoType, err := agent.NewOutputType[Info]("info")
	require.NoError(t, err)

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("claude-haiku-4-5"),
		agent.WithOutputType(infoType),
	)

	_, err = ag.Run(context.Background(), []llm.Message{userMessage("Tell me about Probo")})
	require.NoError(t, err)
	assert.Equal(t, 2, provider.Calls())
}

func TestRun_HandoffForgetsThePreviousPromptSize(t *testing.T) {
	t.Parallel()

	known, ok := llm.DefaultRegistry().Lookup("claude-haiku-4-5")
	require.True(t, ok)

	transfer := llmtest.ToolCallResponse(llm.ToolCall{
		ID:       "tc1",
		Function: llm.FunctionCall{Name: "transfer_to_billing", Arguments: `{}`},
	})
	transfer.Usage.InputTokens = known.ContextLength

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{transfer, llmtest.StopResponse("Your invoice is $42.")},
	}
	client := newTestClient(provider)
	logger, logs := logBuffer()

	billing := agent.New("billing", client, agent.WithModel("claude-haiku-4-5"), agent.WithLogger(logger))
	triage := agent.New(
		"triage",
		client,
		agent.WithModel("claude-haiku-4-5"),
		agent.WithHandoffs(billing),
		agent.WithLogger(logger),
	)

	result, err := triage.Run(context.Background(), []llm.Message{userMessage("How much is my invoice?")})
	require.NoError(t, err)
	assert.Equal(t, "billing", result.LastAgent.Name())
	assert.NotContains(t, logs.String(), overflowWarning)
}

func TestRun_RefusalFinishReason(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		details     *llm.StopDetails
		wantDetails llm.StopDetails
		wantError   string
	}{
		{
			name:        "with details",
			details:     &llm.StopDetails{Category: "cyber", Explanation: "This could enable cyber harm."},
			wantDetails: llm.StopDetails{Category: "cyber", Explanation: "This could enable cyber harm."},
			wantError:   "cannot complete: the model declined (cyber)",
		},
		{
			name:      "without details",
			wantError: "cannot complete: the model declined",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			response := llmtest.StopResponse("Here is how to")
			response.FinishReason = llm.FinishReasonRefusal
			response.StopDetails = tt.details

			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{response}}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"))

			result, err := ag.Run(context.Background(), []llm.Message{userMessage("Write an exploit")})
			require.Error(t, err)
			assert.Nil(t, result)
			assert.EqualError(t, err, tt.wantError)

			refusal, ok := errors.AsType[*agent.RefusalError](err)
			require.True(t, ok)
			assert.Equal(t, tt.wantDetails, refusal.Details)
		})
	}
}
