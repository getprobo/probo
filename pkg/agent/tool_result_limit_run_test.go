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
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

// bigTool answers every call with 5,000 characters, as a failure when
// isError is set.
type bigTool struct {
	name    string
	isError bool
}

var bigResult = strings.Repeat("x", 5000)

func (t *bigTool) Name() string { return t.name }

func (t *bigTool) Definition() llm.Tool {
	return llm.Tool{Name: t.name, Parameters: json.RawMessage(`{"type":"object"}`)}
}

func (t *bigTool) Execute(context.Context, string) (agent.ToolResult, error) {
	return agent.ToolResult{Content: bigResult, IsError: t.isError}, nil
}

// toolEndRecorder records the result each tool's call ended with.
type toolEndRecorder struct {
	agent.NoOpHooks

	mu      sync.Mutex
	results map[string]string
}

func (r *toolEndRecorder) OnToolEnd(_ context.Context, _ *agent.Agent, tool agent.Tool, result agent.ToolResult, _ error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.results[tool.Name()] = result.Content
}

func toolMessage(t *testing.T, req *llm.ChatCompletionRequest, id string) llm.Message {
	t.Helper()

	for _, m := range req.Messages {
		if m.Role == llm.RoleTool && m.ToolCallID == id {
			return m
		}
	}

	t.Fatalf("no tool message for %q", id)

	return llm.Message{}
}

func assertCut(t *testing.T, text string) {
	t.Helper()

	assert.True(t, strings.HasPrefix(text, "[Result truncated"), text)
	assert.Equal(t, 400, utf8.RuneCountInString(text))
}

func TestRun_ToolResultLimit(t *testing.T) {
	t.Parallel()

	t.Run(
		"the model gets the cut result and hooks the whole one",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("c1", "list"), call("c2", "read")),
					llmtest.StopResponse("done"),
				},
			}
			hooks := &toolEndRecorder{results: map[string]string{}}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(&bigTool{name: "list"}, &bigTool{name: "read"}),
				agent.WithToolResultLimit(agent.ToolResultLimit{MaxChars: 400, PerTool: map[string]int{"read": 0}}),
				agent.WithHooks(hooks),
			)

			result, err := ag.Run(context.Background(), []llm.Message{userMessage("List")})
			require.NoError(t, err)

			requests := provider.Requests()
			require.Len(t, requests, 2)
			assertCut(t, toolResultText(t, requests[1], "c1"))
			assert.Equal(t, bigResult, toolResultText(t, requests[1], "c2"))
			assert.Equal(t, bigResult, hooks.results["list"])
			assert.Equal(t, toolResultText(t, requests[1], "c1"), result.Messages[2].Text())
		},
	)

	t.Run(
		"results are whole by default",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("c1", "list")),
					llmtest.StopResponse("done"),
				},
			}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(&bigTool{name: "list"}),
			)

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("List")})
			require.NoError(t, err)

			assert.Equal(t, bigResult, toolResultText(t, provider.Requests()[1], "c1"))
		},
	)

	t.Run(
		"a typed sub-agent answers in full",
		func(t *testing.T) {
			t.Parallel()

			type items struct {
				Items []string `json:"items"`
			}

			outputType, err := agent.NewOutputType[items]("items")
			require.NoError(t, err)

			answer := `{"items":["` + strings.Repeat("x", 5000) + `"]}`
			extractor := agent.New(
				"extractor",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse(answer)}}),
				agent.WithModel("test-model"),
				agent.WithOutputType(outputType),
			)
			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{ID: "c1", Function: llm.FunctionCall{Name: "extract", Arguments: `{"input":"go"}`}}),
					llmtest.StopResponse("done"),
				},
			}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(extractor.AsTool("extract", "Extracts")),
				agent.WithToolResultLimit(agent.ToolResultLimit{MaxChars: 400}),
			)

			_, err = ag.Run(context.Background(), []llm.Message{userMessage("Extract")})
			require.NoError(t, err)

			assert.Equal(t, answer, toolResultText(t, provider.Requests()[1], "c1"))
		},
	)

	t.Run(
		"a batch that hands off cuts the results before the handoff",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(
						call("c1", "list"),
						call("c2", "broken"),
						call("c3", "transfer_to_billing"),
						call("c4", "list"),
					),
					llmtest.StopResponse("done"),
				},
			}
			client := newTestClient(provider)
			billing := agent.New("billing", client, agent.WithModel("test-model"))
			triage := agent.New(
				"triage",
				client,
				agent.WithModel("test-model"),
				agent.WithTools(&bigTool{name: "list"}, &bigTool{name: "broken", isError: true}),
				agent.WithHandoffs(billing),
				agent.WithToolResultLimit(agent.ToolResultLimit{MaxChars: 400}),
			)

			_, err := triage.Run(context.Background(), []llm.Message{userMessage("Bill me")})
			require.NoError(t, err)

			requests := provider.Requests()
			require.Len(t, requests, 2)
			assertCut(t, toolResultText(t, requests[1], "c1"))
			assertCut(t, toolResultText(t, requests[1], "c2"))
			assert.True(t, toolMessage(t, requests[1], "c2").IsError)
			assert.Equal(t, "Transferred to billing", toolResultText(t, requests[1], "c3"))
			assert.Equal(t, "Tool call was not executed because a handoff occurred.", toolResultText(t, requests[1], "c4"))
		},
	)

	t.Run(
		"a typed sub-agent behind wrappers answers in full",
		func(t *testing.T) {
			t.Parallel()

			type items struct {
				Items []string `json:"items"`
			}

			outputType, err := agent.NewOutputType[items]("items")
			require.NoError(t, err)

			answer := `{"items":["` + strings.Repeat("x", 5000) + `"]}`
			extractor := agent.New(
				"extractor",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse(answer)}}),
				agent.WithModel("test-model"),
				agent.WithOutputType(outputType),
			)
			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{ID: "c1", Function: llm.FunctionCall{Name: "extract", Arguments: `{"input":"go"}`}}),
					llmtest.StopResponse("done"),
				},
			}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				passThrough(extractor.AsTool("extract", "Extracts")),
				agent.WithToolResultLimit(agent.ToolResultLimit{MaxChars: 400}),
			)

			_, err = ag.Run(context.Background(), []llm.Message{userMessage("Extract")})
			require.NoError(t, err)

			assert.Equal(t, answer, toolResultText(t, provider.Requests()[1], "c1"))
		},
	)

	t.Run(
		"a call done before a sub-agent's pause is cut once, after the resume",
		func(t *testing.T) {
			t.Parallel()

			for _, via := range []string{"resume", "restore"} {
				t.Run(via, func(t *testing.T) {
					t.Parallel()

					inner := newWorker(
						&annotatedTool{name: "risky"},
						llmtest.ToolCallResponse(call("in1", "risky")),
						llmtest.StopResponse("inner done"),
					)
					provider := &llmtest.Provider{
						Responses: []*llm.ChatCompletionResponse{
							llmtest.ToolCallResponse(callWorker("o1"), call("o2", "list")),
							llmtest.StopResponse("outer done"),
						},
					}
					outer := agent.New(
						"assistant",
						newTestClient(provider),
						agent.WithModel("test-model"),
						agent.WithTools(inner.AsTool("worker", "Cleans up"), &bigTool{name: "list"}),
						agent.WithToolResultLimit(agent.ToolResultLimit{MaxChars: 400}),
					)
					store := newMemoryCheckpointer()

					_, err := outer.Run(
						context.Background(),
						[]llm.Message{userMessage("Clean up")},
						agent.WithCheckpointer(store, "run-1"),
					)

					var interrupted *agent.InterruptedError
					require.ErrorAs(t, err, &interrupted)

					cp, err := store.Load(context.Background(), "run-1")
					require.NoError(t, err)
					require.Len(t, cp.CompletedCalls, 1)
					assert.Equal(t, bigResult, cp.CompletedCalls[0].Result.Content)

					var result *agent.Result
					if via == "resume" {
						result, err = agent.Resume(
							context.Background(),
							interrupted,
							agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"in1": {Approved: true}}},
						)
					} else {
						approve(t, store, "run-1", "in1")

						registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": inner}}
						result, err = agent.Restore(context.Background(), store, "run-1", registry)
					}

					require.NoError(t, err)
					assert.Equal(t, "outer done", result.FinalMessage().Text())

					requests := provider.Requests()
					require.Len(t, requests, 2)
					assert.Equal(t, 1, toolResults(requests[1], "o2"))
					assertCut(t, toolResultText(t, requests[1], "o2"))
					assert.Equal(t, "inner done", toolResultText(t, requests[1], "o1"))
				})
			}
		},
	)

	t.Run(
		"a restore after a nested suspension cuts the results it adds",
		func(t *testing.T) {
			t.Parallel()

			type items struct {
				Items []string `json:"items"`
			}

			outputType, err := agent.NewOutputType[items]("items")
			require.NoError(t, err)

			answer := `{"items":["` + strings.Repeat("x", 5000) + `"]}`
			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("outer done")}}
			worker := agent.New(
				"worker",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse(answer)}}),
				agent.WithModel("test-model"),
				agent.WithOutputType(outputType),
			)
			outer := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(worker.AsTool("worker", "Works")),
				agent.WithToolResultLimit(agent.ToolResultLimit{MaxChars: 400}),
			)
			calls := []llm.ToolCall{call("o1", "list"), callWorker("o2")}
			store := newMemoryCheckpointer()
			require.NoError(t, store.Save(context.Background(), "run-1", &agent.Checkpoint{
				Status:    agent.AgentStatusSuspended,
				AgentName: "assistant",
				Messages: []llm.Message{
					userMessage("Clean up"),
					{Role: llm.RoleAssistant, ToolCalls: calls},
				},
				AllToolCalls:   calls,
				CompletedCalls: []agent.CompletedCall{{ToolCallID: "o1", Result: agent.ToolResult{Content: bigResult}}},
				InnerCheckpoints: map[string]*agent.Checkpoint{
					"o2": {Status: agent.AgentStatusSuspended, AgentName: "worker", Messages: []llm.Message{userMessage("go")}},
				},
			}))

			registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": worker}}
			result, err := agent.Restore(context.Background(), store, "run-1", registry)
			require.NoError(t, err)
			assert.Equal(t, "outer done", result.FinalMessage().Text())

			request := provider.Requests()[0]
			assertCut(t, toolResultText(t, request, "o1"))
			assert.Equal(t, answer, toolResultText(t, request, "o2"))
		},
	)
}
