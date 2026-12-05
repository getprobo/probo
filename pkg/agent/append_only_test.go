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
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

// rebound is the provider's refusal of thinking bound to another
// conversation.
var rebound = &llm.ErrThinkingBinding{Err: errors.New("invalid signature in thinking block")}

// llmCalls records the model calls its hooks see, and which were refused
// for their thinking.
type llmCalls struct {
	agent.NoOpHooks

	calls []string
	// sent keeps each request's messages as the engine holds them, so a
	// test sees an edit made after the call.
	sent [][]llm.Message
}

func (h *llmCalls) OnLLMStart(_ context.Context, _ *agent.Agent, messages []llm.Message) {
	h.calls = append(h.calls, "start")
	h.sent = append(h.sent, messages)
}

func (h *llmCalls) OnLLMEnd(_ context.Context, _ *agent.Agent, _ *llm.ChatCompletionResponse, err error) {
	if _, ok := errors.AsType[*llm.ErrThinkingBinding](err); ok {
		h.calls = append(h.calls, "refused")

		return
	}

	h.calls = append(h.calls, fmt.Sprintf("end %v", err))
}

// thought puts a thinking block signed sig before resp's parts.
func thought(sig string, resp *llm.ChatCompletionResponse) *llm.ChatCompletionResponse {
	resp.Message.Parts = append([]llm.Part{llm.ThinkingPart{Text: "plan", Signature: sig, Provider: "anthropic"}}, resp.Message.Parts...)

	return resp
}

// thinkingIn returns the signatures of the thinking blocks in messages.
func thinkingIn(messages []llm.Message) []string {
	var sigs []string

	for _, m := range messages {
		for _, p := range m.Parts {
			if tp, ok := p.(llm.ThinkingPart); ok {
				sigs = append(sigs, tp.Signature)
			}
		}
	}

	return sigs
}

// stored returns messages through JSON, as the agent execution worker
// stores a conversation between turns.
func stored(t *testing.T, messages []llm.Message) []llm.Message {
	t.Helper()

	data, err := json.Marshal(messages)
	require.NoError(t, err)

	var out []llm.Message
	require.NoError(t, json.Unmarshal(data, &out))

	return out
}

func TestRun_AppendOnly(t *testing.T) {
	t.Parallel()

	t.Run(
		"through an approval, a steer, a restore and a wrap-up",
		func(t *testing.T) {
			t.Parallel()

			_, updateTool, readTool := tools()
			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					thought("t1", llmtest.ToolCallResponse(call("a", "read"))),
					thought("t2", llmtest.ToolCallResponse(call("b", "update"))),
					thought("t3", llmtest.ToolCallResponse(call("c", "update"))),
					thought("t4", llmtest.StopResponse("Updated.")),
					thought("t5", llmtest.ToolCallResponse(call("d", "read"))),
					thought("t6", llmtest.StopResponse("Out of turns.")),
				},
			}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithInstructions("Be brief."),
				agent.WithTools(readTool, updateTool),
				agent.WithApproval(policy()),
				agent.WithWrapUpAtMaxTurns(true),
			)
			registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}}
			store := newJSONCheckpointer()

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("Fix it")}, agent.WithCheckpointer(store, "run"))
			_, ok := errors.AsType[*agent.InterruptedError](err)
			require.True(t, ok, "got %v", err)

			store.raw["run"], err = agent.MergeApprovalDecisions(store.raw["run"], map[string]agent.ApprovalResult{"b": {Approved: true}})
			require.NoError(t, err)

			_, err = agent.Restore(context.Background(), store, "run", registry)
			_, ok = errors.AsType[*agent.InterruptedError](err)
			require.True(t, ok, "got %v", err)

			result, err := agent.Restore(context.Background(), steered(t, store.raw["run"], steer), "run", registry)
			require.NoError(t, err)

			// The next turn of the conversation, as the worker runs it.
			result, err = ag.Run(context.Background(), append(stored(t, result.Messages), userMessage("And the rest?")), agent.WithRunMaxTurns(1))
			require.NoError(t, err)
			assert.Equal(t, agent.StopReasonMaxTurns, result.StopReason)

			requests := provider.Requests()
			require.Len(t, requests, 6)
			assert.Equal(t, int32(1), updateTool.runs.Load())
			lastIsSteer(t, requests[3].Messages)
			assert.Equal(t, []string{"t1", "t2", "t3", "t4", "t5"}, thinkingIn(requests[5].Messages))
			assert.NoError(t, llmtest.CheckAppendOnly(requests))
		},
	)

	t.Run(
		"through a structured output synthesis",
		func(t *testing.T) {
			t.Parallel()

			type Info struct {
				Name string `json:"name"`
			}

			infoType, err := agent.NewOutputType[Info]("info")
			require.NoError(t, err)

			thinkingOnly := llmtest.StopResponse("")
			thinkingOnly.Message.Parts = nil

			_, _, readTool := tools()
			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					thought("t1", llmtest.ToolCallResponse(call("a", "read"))),
					thought("t2", thinkingOnly),
					thought("t3", llmtest.StopResponse(`{"name":"x"}`)),
				},
			}
			ag := agent.New("typed", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(readTool), agent.WithOutputType(infoType))

			result, err := agent.RunTyped[Info](context.Background(), ag, []llm.Message{userMessage("Go")})
			require.NoError(t, err)
			assert.Equal(t, "x", result.Output.Name)

			require.Equal(t, 3, provider.Calls())
			assert.NoError(t, llmtest.CheckAppendOnly(provider.Requests()))
		},
	)

	t.Run(
		"reports new instructions",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					thought("t1", llmtest.StopResponse("Hi.")),
					thought("t2", llmtest.StopResponse("Hi again.")),
				},
			}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithInstructions("Be brief."))

			result, err := ag.Run(context.Background(), []llm.Message{userMessage("Hi")})
			require.NoError(t, err)

			_, err = ag.Clone(agent.WithInstructions("Be long.")).Run(context.Background(), append(stored(t, result.Messages), userMessage("Hi")))
			require.NoError(t, err)

			assert.EqualError(t, llmtest.CheckAppendOnly(provider.Requests()), "request 1 does not extend request 0: system messages changed")
		},
	)
}

func TestRun_StripsRefusedThinking(t *testing.T) {
	t.Parallel()

	stop := llm.FinishReasonStop
	answer := func(sig, text string) []llm.ChatCompletionStreamEvent {
		return []llm.ChatCompletionStreamEvent{
			{Delta: llm.MessageDelta{Thinking: "plan", ThinkingSignature: sig, ThinkingProvider: "anthropic"}},
			{Delta: llm.MessageDelta{BlockIndex: 1, Content: text}},
			{FinishReason: &stop, Usage: &llm.Usage{InputTokens: 10, OutputTokens: 5}},
		}
	}

	for _, streamed := range []bool{false, true} {
		t.Run(
			fmt.Sprintf("streamed %t", streamed),
			func(t *testing.T) {
				t.Parallel()

				// The first call is refused: the instructions changed since
				// the stored conversation's thinking was produced.
				provider := &llmtest.Provider{
					Errors:    []error{rebound},
					Responses: []*llm.ChatCompletionResponse{thought("t3", llmtest.StopResponse("Done.")), thought("t4", llmtest.StopResponse("Again."))},
					Streams:   [][]llm.ChatCompletionStreamEvent{answer("t3", "Done."), answer("t4", "Again.")},
				}
				_, _, readTool := tools()
				ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithInstructions("v2"), agent.WithTools(readTool))
				history := []llm.Message{
					userMessage("Fix it"),
					thought("t1", llmtest.ToolCallResponse(call("a", "read"))).Message,
					{Role: llm.RoleTool, ToolCallID: "a", Parts: []llm.Part{llm.TextPart{Text: "read done"}}},
					thought("t2", llmtest.StopResponse("Fixed.")).Message,
					userMessage("Again"),
				}
				hooks := &llmCalls{}

				run := func(messages []llm.Message, opts ...agent.RunOption) *agent.Result {
					if !streamed {
						result, err := ag.Run(context.Background(), messages, opts...)
						require.NoError(t, err)

						return result
					}

					sr := ag.RunStreamed(context.Background(), messages, opts...)

					var deltas []string

					for ev := range sr.Events {
						if ev.Type == agent.StreamEventLLMDelta {
							deltas = append(deltas, ev.Delta)
						}
					}

					result, err := sr.Wait()
					require.NoError(t, err)
					assert.Len(t, deltas, 1, "the refused call streams nothing")

					return result
				}

				result := run(history, agent.WithRunHooks(hooks))
				assert.Equal(t, "Done.", result.FinalMessage().Text())
				assert.Equal(t, []string{"t3"}, thinkingIn(result.Messages), "the history keeps the strip")
				assert.Equal(t, []string{"t1", "t2"}, thinkingIn(history), "the caller's messages are left as they were")
				assert.Equal(t, []string{"start", "refused", "start", "end <nil>"}, hooks.calls)
				assert.Equal(t, 1, result.Turns)
				assert.Equal(t, llm.Usage{InputTokens: 10, OutputTokens: 5}, result.Usage)

				run(append(stored(t, result.Messages), userMessage("Once more")))

				requests := provider.Requests()
				require.Len(t, requests, 3)
				assert.Equal(t, []string{"t1", "t2"}, thinkingIn(hooks.sent[0]), "the refused request is left as it was sent")
				assert.Empty(t, thinkingIn(requests[1].Messages))
				assert.Equal(t, []string{"t3"}, thinkingIn(requests[2].Messages))
				assert.NoError(t, llmtest.CheckAppendOnly(requests[1:]))
			},
		)
	}
}

func TestRun_RefusedThinkingFails(t *testing.T) {
	t.Parallel()

	t.Run(
		"on a second refusal",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{Errors: []error{rebound, rebound}}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"))

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("Hi"), thought("t1", llmtest.StopResponse("Hello.")).Message, userMessage("Hi")})

			_, ok := errors.AsType[*llm.ErrThinkingBinding](err)
			assert.True(t, ok, "got %v", err)
			assert.Equal(t, 2, provider.Calls())
		},
	)

	t.Run(
		"with no thinking to remove",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{Errors: []error{rebound}}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"))

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("Hi")})

			_, ok := errors.AsType[*llm.ErrThinkingBinding](err)
			assert.True(t, ok, "got %v", err)
			assert.Equal(t, 1, provider.Calls())
		},
	)
}

func TestRestore_StripsRefusedThinkingAfterApproval(t *testing.T) {
	t.Parallel()

	var updates atomic.Int32

	_, _, readTool := tools()
	provider := &llmtest.Provider{
		// A deploy changed the update tool while the call waited for a
		// person, so the first call after the restore is refused.
		Errors: []error{nil, rebound},
		Responses: []*llm.ChatCompletionResponse{
			thought("t1", llmtest.ToolCallResponse(call("a", "update"))),
			thought("t2", llmtest.ToolCallResponse(call("b", "read"))),
			thought("t3", llmtest.StopResponse("Done.")),
		},
	}
	newAgent := func(description string) *agent.Agent {
		update := agent.FunctionTool(
			"update",
			description,
			func(context.Context, struct{}) (agent.ToolResult, error) {
				updates.Add(1)

				return agent.ToolResult{Content: "updated"}, nil
			},
		)

		return agent.New(
			"assistant",
			newTestClient(provider),
			agent.WithModel("test-model"),
			agent.WithTools(update, readTool),
			agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"update"}}),
		)
	}
	store := newJSONCheckpointer()

	_, err := newAgent("Updates the record.").Run(context.Background(), []llm.Message{userMessage("Fix it")}, agent.WithCheckpointer(store, "run"))
	_, ok := errors.AsType[*agent.InterruptedError](err)
	require.True(t, ok, "got %v", err)

	approve(t, store, "run", "a")

	registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": newAgent("Updates one record.")}}
	result, err := agent.Restore(context.Background(), store, "run", registry)
	require.NoError(t, err)
	assert.Equal(t, "Done.", result.FinalMessage().Text())
	assert.Equal(t, int32(1), updates.Load())
	assert.Equal(t, []string{"t2", "t3"}, thinkingIn(result.Messages))

	// The last checkpoint was saved after the read, past the strip.
	cp, err := store.Load(context.Background(), "run")
	require.NoError(t, err)
	assert.Equal(t, []string{"t2"}, thinkingIn(cp.Messages))

	requests := provider.Requests()
	require.Len(t, requests, 4)
	assert.Equal(t, []string{"t1"}, thinkingIn(requests[1].Messages))
	assert.NoError(t, llmtest.CheckAppendOnly(requests[2:]))
}

func TestRestore_SubAgentStripsOnlyItsOwnThinking(t *testing.T) {
	t.Parallel()

	risky := &annotatedTool{name: "risky"}
	innerProvider := &llmtest.Provider{
		Errors: []error{nil, rebound},
		Responses: []*llm.ChatCompletionResponse{
			thought("i1", llmtest.ToolCallResponse(call("in1", "risky"))),
			thought("i2", llmtest.StopResponse("inner done")),
		},
	}
	inner := agent.New(
		"worker",
		newTestClient(innerProvider),
		agent.WithModel("test-model"),
		agent.WithInstructions("v1"),
		agent.WithTools(risky),
		agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky"}}),
	)
	outerProvider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			thought("o1", llmtest.ToolCallResponse(callWorker("w1"))),
			thought("o2", llmtest.StopResponse("outer done")),
		},
	}
	outer := agent.New("assistant", newTestClient(outerProvider), agent.WithModel("test-model"), agent.WithTools(inner.AsTool("worker", "Cleans up")))
	store := newMemoryCheckpointer()

	_, err := outer.Run(context.Background(), []llm.Message{userMessage("Go")}, agent.WithCheckpointer(store, "run"))
	_, ok := errors.AsType[*agent.InterruptedError](err)
	require.True(t, ok, "got %v", err)

	approve(t, store, "run", "in1")

	registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": inner.Clone(agent.WithInstructions("v2"))}}
	result, err := agent.Restore(context.Background(), store, "run", registry)
	require.NoError(t, err)
	assert.Equal(t, "outer done", result.FinalMessage().Text())
	assert.Equal(t, []string{"o1", "o2"}, thinkingIn(result.Messages))

	innerRequests := innerProvider.Requests()
	require.Len(t, innerRequests, 3)
	assert.Equal(t, []string{"i1"}, thinkingIn(innerRequests[1].Messages))
	assert.Empty(t, thinkingIn(innerRequests[2].Messages))
	assert.NoError(t, llmtest.CheckAppendOnly(outerProvider.Requests()))
}

func TestHandoff_RefusalStripsInputHistory(t *testing.T) {
	t.Parallel()

	provider := &llmtest.Provider{
		// The billing agent's prompt and tools are not triage's, so its
		// first call is refused.
		Errors: []error{nil, rebound},
		Responses: []*llm.ChatCompletionResponse{
			thought("t2", llmtest.ToolCallResponse(call("h1", "transfer_to_billing"))),
			thought("t3", llmtest.ToolCallResponse(call("h2", "transfer_to_support"))),
			thought("t4", llmtest.StopResponse("Done.")),
		},
	}
	client := newTestClient(provider)

	var inputHistory []llm.Message

	support := agent.New("support", client, agent.WithModel("test-model"))
	billing := agent.New(
		"billing",
		client,
		agent.WithModel("test-model"),
		agent.WithHandoffConfigs(
			agent.HandoffTo(
				support,
				agent.WithHandoffInputFilter(func(data agent.HandoffInputData) []llm.Message {
					inputHistory = data.InputHistory

					return slices.Concat(data.InputHistory, data.NewItems)
				}),
			),
		),
	)
	triage := agent.New("triage", client, agent.WithModel("test-model"), agent.WithHandoffs(billing))
	history := []llm.Message{userMessage("Hi"), thought("t1", llmtest.StopResponse("Hello.")).Message, userMessage("My invoice?")}

	result, err := triage.Run(context.Background(), history)
	require.NoError(t, err)
	assert.Equal(t, "support", result.LastAgent.Name())
	assert.Equal(t, 4, provider.Calls())
	assert.Equal(t, []string{"t1"}, thinkingIn(history))
	require.Len(t, inputHistory, len(history))
	assert.Empty(t, thinkingIn(inputHistory), "the filter does not get the removed thinking back")
	assert.Equal(t, []string{"t3", "t4"}, thinkingIn(result.Messages))
}
