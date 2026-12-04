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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

// searchBlocks are a provider's tool search call and its result.
var searchBlocks = []llm.Part{
	llm.OpaquePart{Provider: "anthropic", Raw: json.RawMessage(`{"type":"server_tool_use","id":"srvtoolu_1","name":"tool_search_tool_regex","input":{"pattern":"update"}}`)},
	llm.OpaquePart{Provider: "anthropic", Raw: json.RawMessage(`{"type":"tool_search_tool_result","tool_use_id":"srvtoolu_1","content":{"type":"tool_search_tool_search_result","tool_references":[{"type":"tool_reference","tool_name":"update"}]}}`)},
}

func pausedResponse() *llm.ChatCompletionResponse {
	return &llm.ChatCompletionResponse{
		Message:      llm.Message{Role: llm.RoleAssistant, Parts: searchBlocks[:1]},
		FinishReason: llm.FinishReasonPaused,
	}
}

func deferred(req *llm.ChatCompletionRequest) map[string]bool {
	out := make(map[string]bool, len(req.Tools))
	for _, tool := range req.Tools {
		out[tool.Name] = tool.DeferLoading
	}

	return out
}

func TestRun_ContinuesAPausedTurn(t *testing.T) {
	t.Parallel()

	t.Run(
		"the turn goes back last",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{pausedResponse(), llmtest.StopResponse("Done.")},
			}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"))

			result, err := ag.Run(context.Background(), []llm.Message{userMessage("Update it")})
			require.NoError(t, err)
			assert.Equal(t, "Done.", result.FinalMessage().Text())
			assert.Equal(t, 2, result.Turns)

			requests := provider.Requests()
			require.Len(t, requests, 2)

			last := requests[1].Messages[len(requests[1].Messages)-1]
			assert.Equal(t, llm.RoleAssistant, last.Role)
			assert.Equal(t, searchBlocks[:1], last.Parts)
		},
	)

	t.Run(
		"the turn stays one message",
		func(t *testing.T) {
			t.Parallel()

			paused := pausedResponse()
			paused.Message.Parts = append([]llm.Part{llm.TextPart{Text: "Part one. "}}, paused.Message.Parts...)
			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{paused, llmtest.StopResponse("Part two.")}}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"))

			result, err := ag.Run(context.Background(), []llm.Message{userMessage("Update it")})
			require.NoError(t, err)
			assert.Equal(t, "Part one. Part two.", result.FinalMessage().Text())
			require.Len(t, result.Messages, 2)
		},
	)

	t.Run(
		"each continuation is a turn",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{pausedResponse(), llmtest.StopResponse("Done.")},
			}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithMaxTurns(1))

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("Update it")})

			var maxTurns *agent.MaxTurnsExceededError
			require.ErrorAs(t, err, &maxTurns)
		},
	)
}

func TestWithToolSearch_DefersAllButCoreToolsAndHandoffs(t *testing.T) {
	t.Parallel()

	setup := func(opts ...agent.Option) *llmtest.Provider {
		provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Done.")}}
		billing := agent.New("billing", newTestClient(provider), agent.WithModel("test-model"))
		ag := agent.New(
			"assistant",
			newTestClient(provider),
			append(
				[]agent.Option{
					agent.WithModel("test-model"),
					agent.WithTools(&annotatedTool{name: "search"}, &annotatedTool{name: "update"}),
					agent.WithHandoffs(billing),
				},
				opts...,
			)...,
		)

		_, err := ag.Run(context.Background(), []llm.Message{userMessage("Update it")})
		require.NoError(t, err)

		return provider
	}

	t.Run(
		"with tool search",
		func(t *testing.T) {
			t.Parallel()

			requests := setup(agent.WithToolSearch("search")).Requests()
			require.Len(t, requests, 1)
			assert.Equal(
				t,
				map[string]bool{"search": false, "update": true, "transfer_to_billing": false},
				deferred(requests[0]),
			)
		},
	)

	t.Run(
		"without",
		func(t *testing.T) {
			t.Parallel()

			requests := setup().Requests()
			require.Len(t, requests, 1)
			assert.Equal(
				t,
				map[string]bool{"search": false, "update": false, "transfer_to_billing": false},
				deferred(requests[0]),
			)
		},
	)
}

func TestWithToolSearch_FoundToolThroughApprovalAndRestore(t *testing.T) {
	t.Parallel()

	_, update, _ := tools()

	// The model finds the deferred tool and calls it in one turn.
	found := llmtest.ToolCallResponse(call("tc1", "update"))

	found.Message.Parts = append(append([]llm.Part{}, searchBlocks...), llm.ToolCallPart{ID: "tc1"})

	provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{found, llmtest.StopResponse("Done.")}}
	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(&annotatedTool{name: "search"}, update),
		agent.WithToolSearch("search"),
		agent.WithApproval(policy()),
	)
	store := newMemoryCheckpointer()

	_, err := ag.Run(context.Background(), []llm.Message{userMessage("Update it")}, agent.WithCheckpointer(store, "run-1"))

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)
	assert.False(t, update.ran.Load(), "the policy asks before the found tool runs")

	// The checkpoint goes through JSON, as a database would store it.
	cp, err := store.Load(context.Background(), "run-1")
	require.NoError(t, err)

	data, err := json.Marshal(cp)
	require.NoError(t, err)

	var stored agent.Checkpoint
	require.NoError(t, json.Unmarshal(data, &stored))

	stored.ApprovalInput = map[string]agent.ApprovalResult{"tc1": {Approved: true}}
	require.NoError(t, store.Save(context.Background(), "run-1", &stored))

	result, err := agent.Restore(
		context.Background(),
		store,
		"run-1",
		&simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}},
	)
	require.NoError(t, err)
	assert.Equal(t, "Done.", result.FinalMessage().Text())
	assert.True(t, update.ran.Load())

	requests := provider.Requests()
	require.Len(t, requests, 2)
	assert.Equal(t, requests[0].Tools, requests[1].Tools, "the tools sent never change")
	assert.Equal(t, map[string]bool{"search": false, "update": true}, deferred(requests[1]))

	// The search blocks go back in place, before the call.
	turn := requests[1].Messages[1]
	require.Equal(t, llm.RoleAssistant, turn.Role)
	require.Len(t, turn.Parts, 3)
	assert.Equal(t, searchBlocks[0], turn.Parts[0])
	assert.Equal(t, searchBlocks[1], turn.Parts[1])
	assert.Equal(t, llm.ToolCallPart{ID: "tc1"}, turn.Parts[2])
	assert.Equal(t, "update done", toolResultText(t, requests[1], "tc1"))
}

func TestRun_PausedTurnBeforeStructuredOutput(t *testing.T) {
	t.Parallel()

	done, err := agent.NewOutputType[struct{ Done bool }]("result")
	require.NoError(t, err)

	newAgent := func(provider *llmtest.Provider, opts ...agent.Option) *agent.Agent {
		return agent.New(
			"assistant",
			newTestClient(provider),
			append(
				[]agent.Option{
					agent.WithModel("test-model"),
					agent.WithTools(&annotatedTool{name: "update"}),
					agent.WithOutputType(done),
				},
				opts...,
			)...,
		)
	}

	// The synthesis request may hold neither a paused turn nor a search
	// call without its result.
	assertSynthesis := func(t *testing.T, req *llm.ChatCompletionRequest) {
		t.Helper()

		require.NotNil(t, req.ResponseFormat)

		for _, m := range req.Messages {
			assert.NotEqual(t, llm.RoleAssistant, m.Role, "the paused turn is left out")
		}

		assert.Equal(t, llm.RoleUser, req.Messages[len(req.Messages)-1].Role)
	}

	t.Run(
		"at the turn limit",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{pausedResponse(), llmtest.StopResponse(`{"Done":true}`)},
			}

			result, err := newAgent(provider, agent.WithMaxTurns(1)).Run(context.Background(), []llm.Message{userMessage("Update it")})
			require.NoError(t, err)
			assert.Equal(t, `{"Done":true}`, result.FinalMessage().Text())

			requests := provider.Requests()
			require.Len(t, requests, 2)
			assertSynthesis(t, requests[1])
		},
	)

	t.Run(
		"after a continuation without text",
		func(t *testing.T) {
			t.Parallel()

			// The search result comes in the continuation, with no text.
			continuation := llmtest.StopResponse("")
			continuation.Message.Parts = searchBlocks[1:]

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{pausedResponse(), continuation, llmtest.StopResponse(`{"Done":true}`)},
			}

			result, err := newAgent(provider).Run(context.Background(), []llm.Message{userMessage("Update it")})
			require.NoError(t, err)
			assert.Equal(t, `{"Done":true}`, result.FinalMessage().Text())

			requests := provider.Requests()
			require.Len(t, requests, 3)
			assertSynthesis(t, requests[2])
		},
	)
}

func TestWithToolSearch_UnknownToolPointsToSearch(t *testing.T) {
	t.Parallel()

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(llm.ToolCall{ID: "tc_1", Function: llm.FunctionCall{Name: "lookup", Arguments: `{}`}}),
			llmtest.StopResponse("Sorry."),
		},
	}

	type Params struct{}

	noop := func(context.Context, Params) (agent.ToolResult, error) { return agent.ToolResult{Content: "ok"}, nil }

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(
			agent.FunctionTool[Params]("look", "Looks", noop),
			agent.FunctionTool[Params]("deferred", "Deferred", noop),
		),
		agent.WithToolSearch("look"),
	)

	result, err := ag.Run(context.Background(), []llm.Message{userMessage("hi")})
	require.NoError(t, err)

	answer := result.Messages[len(result.Messages)-2]
	assert.True(t, answer.IsError)
	assert.Equal(t, `Error: there is no tool named "lookup". Did you mean look, deferred? Search the tools to find one by what it does.`, answer.Text())
}
