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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

func TestWithWrapUpAtMaxTurns(t *testing.T) {
	t.Parallel()

	newAgent := func(provider *llmtest.Provider, opts ...agent.Option) *agent.Agent {
		return agent.New(
			"assistant",
			newTestClient(provider),
			append(
				[]agent.Option{
					agent.WithModel("test-model"),
					agent.WithTools(&annotatedTool{name: "read", annotations: llm.ToolAnnotations{ReadOnly: true}}),
					agent.WithMaxTurns(2),
					agent.WithWrapUpAtMaxTurns(true),
				},
				opts...,
			)...,
		)
	}

	t.Run(
		"a text agent answers at its turn limit",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("tc1", "read")),
					llmtest.ToolCallResponse(call("tc2", "read")),
					llmtest.StopResponse("Read two controls; three are left."),
				},
			}

			result, err := newAgent(provider).Run(context.Background(), []llm.Message{userMessage("Prepare the audit")})
			require.NoError(t, err)
			assert.Equal(t, agent.StopReasonMaxTurns, result.StopReason)
			assert.Equal(t, 3, result.Turns)
			assert.Equal(t, "Read two controls; three are left.", result.FinalMessage().Text())

			requests := provider.Requests()
			require.Len(t, requests, 3)

			last := requests[2]
			require.NotNil(t, last.ToolChoice)
			assert.Equal(t, llm.ToolChoiceNone, last.ToolChoice.Type)
			assert.Len(t, last.Tools, 1, "the tools stay listed")
			assert.Equal(t, requests[1].Messages, last.Messages[:len(requests[1].Messages)], "the request only appends")
			assert.Equal(t, llm.RoleSystem, last.Messages[len(last.Messages)-1].Role, "the person did not write it")
		},
	)

	t.Run(
		"the session keeps the work and the next run has a fresh budget",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("tc1", "read")),
					llmtest.ToolCallResponse(call("tc2", "read")),
					llmtest.StopResponse("Three are left."),
					llmtest.ToolCallResponse(call("tc3", "read")),
					llmtest.StopResponse("All done."),
				},
			}

			ag := newAgent(provider, agent.WithSession(agent.NewMemorySession(), "thread"))

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("Prepare the audit")})
			require.NoError(t, err)

			result, err := ag.Run(context.Background(), []llm.Message{userMessage("Continue")})
			require.NoError(t, err)
			assert.Equal(t, agent.StopReasonStop, result.StopReason)
			assert.Equal(t, 2, result.Turns)

			first := provider.Requests()[3].Messages
			assert.Equal(t, "Three are left.", first[len(first)-2].Text())
			assert.Equal(t, "Continue", first[len(first)-1].Text())
		},
	)

	t.Run(
		"the extra turn is spent once",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("tc1", "read")),
					llmtest.ToolCallResponse(call("tc2", "read")),
					pausedResponse(),
				},
			}

			_, err := newAgent(provider).Run(context.Background(), []llm.Message{userMessage("Prepare the audit")})

			var maxTurns *agent.MaxTurnsExceededError
			require.ErrorAs(t, err, &maxTurns)
			assert.Equal(t, 3, provider.Calls())
		},
	)

	t.Run(
		"tool calls past the limit do not run",
		func(t *testing.T) {
			t.Parallel()

			read := &annotatedTool{name: "read", annotations: llm.ToolAnnotations{ReadOnly: true}}
			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("tc1", "read")),
					llmtest.ToolCallResponse(call("tc2", "read")),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(read),
				agent.WithMaxTurns(1),
				agent.WithWrapUpAtMaxTurns(true),
			)

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("Prepare the audit")})

			var maxTurns *agent.MaxTurnsExceededError
			require.ErrorAs(t, err, &maxTurns)
			assert.EqualValues(t, 1, read.runs.Load())
		},
	)

	for _, tt := range []struct {
		name   string
		finish llm.FinishReason
		want   agent.StopReason
	}{
		{"a cut-off answer still tells the limit", llm.FinishReasonLength, agent.StopReasonMaxTurns},
		{"a full context window says so instead", llm.FinishReasonContextExceeded, agent.StopReasonContextExceeded},
	} {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				answer := llmtest.StopResponse("Read one control.")
				answer.FinishReason = tt.finish

				provider := &llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("tc1", "read")), answer},
				}

				result, err := newAgent(provider, agent.WithMaxTurns(1)).Run(context.Background(), []llm.Message{userMessage("Prepare the audit")})
				require.NoError(t, err)
				assert.Equal(t, tt.want, result.StopReason)
			},
		)
	}

	t.Run(
		"a shutdown during the extra turn does not ask twice",
		func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			provider := &cancelOnCall{
				Provider: &llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("tc1", "read")), pausedResponse()},
				},
				call:   2,
				cancel: cancel,
			}

			store := newMemoryCheckpointer()
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(&annotatedTool{name: "read", annotations: llm.ToolAnnotations{ReadOnly: true}}),
				agent.WithMaxTurns(1),
				agent.WithWrapUpAtMaxTurns(true),
			)

			_, err := ag.Run(ctx, []llm.Message{userMessage("Prepare the audit")}, agent.WithCheckpointer(store, "run"))

			var maxTurns *agent.MaxTurnsExceededError
			require.ErrorAs(t, err, &maxTurns, "not suspended past the limit")

			cp, err := store.Load(context.Background(), "run")
			require.NoError(t, err)
			assert.Equal(t, 1, cp.Turns, "no turn past the limit is saved")
		},
	)

	t.Run(
		"a resumed approval at the limit wraps up",
		func(t *testing.T) {
			t.Parallel()

			_, updateTool, _ := tools()
			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("tc1", "update")),
					llmtest.StopResponse("Updated it; nothing is left."),
				},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(updateTool),
				agent.WithApproval(policy()),
				agent.WithMaxTurns(1),
				agent.WithWrapUpAtMaxTurns(true),
			)

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("Update it")})

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			result, err := agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"tc1": {Approved: true}}},
			)
			require.NoError(t, err)
			assert.True(t, updateTool.ran.Load())
			assert.Equal(t, agent.StopReasonMaxTurns, result.StopReason)
		},
	)

	t.Run(
		"a sub-agent's answer reaches its parent",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{ID: "p1", Function: llm.FunctionCall{Name: "research", Arguments: `{"input":"Find it"}`}}),
					llmtest.ToolCallResponse(call("c1", "read")),
					llmtest.StopResponse("Found half of it."),
					llmtest.StopResponse("Here is half."),
				},
			}

			child := newAgent(provider, agent.WithMaxTurns(1))
			parent := agent.New(
				"parent",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(child.AsTool("research", "Researches")),
			)

			result, err := parent.Run(context.Background(), []llm.Message{userMessage("Find it")})
			require.NoError(t, err)
			assert.Equal(t, agent.StopReasonStop, result.StopReason)

			requests := provider.Requests()
			assert.Equal(t, "Found half of it.", toolResultText(t, requests[3], "p1"))
		},
	)
}

func TestRun_ForcedSynthesisStopsAtMaxTurns(t *testing.T) {
	t.Parallel()

	done, err := agent.NewOutputType[struct{ Done bool }]("result")
	require.NoError(t, err)

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(call("tc1", "read")),
			llmtest.StopResponse(`{"Done":true}`),
		},
	}

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(&annotatedTool{name: "read", annotations: llm.ToolAnnotations{ReadOnly: true}}),
		agent.WithOutputType(done),
		agent.WithMaxTurns(1),
	)

	result, err := ag.Run(context.Background(), []llm.Message{userMessage("Check it")})
	require.NoError(t, err)
	assert.Equal(t, agent.StopReasonMaxTurns, result.StopReason)
}

func TestWithRunMaxTurns(t *testing.T) {
	t.Parallel()

	read := func() agent.Tool {
		return &annotatedTool{name: "read", annotations: llm.ToolAnnotations{ReadOnly: true}}
	}

	t.Run(
		"replaces the agent's limit",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("tc1", "read")),
					llmtest.ToolCallResponse(call("tc2", "read")),
				},
			}

			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(read()))

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithRunMaxTurns(2))

			var maxTurns *agent.MaxTurnsExceededError
			require.ErrorAs(t, err, &maxTurns)
			assert.Equal(t, 2, maxTurns.MaxTurns)
		},
	)

	t.Run(
		"on Restore, grants more turns",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("All five controls are read.")},
			}

			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(read()))

			store := newMemoryCheckpointer()
			require.NoError(t, store.Save(context.Background(), "run", &agent.Checkpoint{
				Status:    agent.AgentStatusSuspended,
				AgentName: "assistant",
				Config:    agent.AgentConfig{MaxTurns: 3},
				Messages:  []llm.Message{userMessage("Prepare the audit")},
				Turns:     3,
			}))

			result, err := agent.Restore(
				context.Background(),
				store,
				"run",
				&simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}},
				agent.WithRunMaxTurns(10),
			)
			require.NoError(t, err)
			assert.Equal(t, agent.StopReasonStop, result.StopReason)
			assert.Equal(t, 4, result.Turns)
		},
	)

	t.Run(
		"on Restore, wraps a suspended run up at once",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Read three controls; two are left.")},
			}

			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(read()),
				agent.WithWrapUpAtMaxTurns(true),
			)

			store := newMemoryCheckpointer()
			require.NoError(t, store.Save(context.Background(), "run", &agent.Checkpoint{
				Status:    agent.AgentStatusSuspended,
				AgentName: "assistant",
				Config:    agent.AgentConfig{MaxTurns: 60},
				Messages:  []llm.Message{userMessage("Prepare the audit")},
				Turns:     3,
			}))

			result, err := agent.Restore(
				context.Background(),
				store,
				"run",
				&simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}},
				agent.WithRunMaxTurns(3),
			)
			require.NoError(t, err)
			assert.Equal(t, agent.StopReasonMaxTurns, result.StopReason)
			assert.Equal(t, 1, provider.Calls())
			assert.Equal(t, llm.ToolChoiceNone, provider.Requests()[0].ToolChoice.Type)
		},
	)
}

func TestWithRunMaxTurns_HoldsAcrossHandoffs(t *testing.T) {
	t.Parallel()

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(call("h1", "transfer_to_specialist")),
			llmtest.ToolCallResponse(call("tc1", "read")),
			llmtest.StopResponse("Done."),
		},
	}

	// Alone, the specialist's limit of 1 would end the run at its first turn.
	specialist := agent.New(
		"specialist",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(&annotatedTool{name: "read", annotations: llm.ToolAnnotations{ReadOnly: true}}),
		agent.WithMaxTurns(1),
	)
	triage := agent.New("triage", newTestClient(provider), agent.WithModel("test-model"), agent.WithHandoffs(specialist))

	result, err := triage.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithRunMaxTurns(5))
	require.NoError(t, err)
	assert.Equal(t, agent.StopReasonStop, result.StopReason)
	assert.Equal(t, 3, result.Turns)
}

// cancelOnCall cancels the run's context when the model is called for
// the call-th time, as a shutdown would.
type cancelOnCall struct {
	*llmtest.Provider

	call   int
	cancel context.CancelFunc
}

func (p *cancelOnCall) ChatCompletion(ctx context.Context, req *llm.ChatCompletionRequest) (*llm.ChatCompletionResponse, error) {
	if p.Calls() == p.call-1 {
		p.cancel()
	}

	return p.Provider.ChatCompletion(ctx, req)
}

func TestRunTyped_AnswerInProseOnTheLastTurn(t *testing.T) {
	t.Parallel()

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(call("tc1", "read")),
			llmtest.StopResponse("Everything is checked."),
			llmtest.StopResponse(`{"Done":true}`),
		},
	}

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(&annotatedTool{name: "read", annotations: llm.ToolAnnotations{ReadOnly: true}}),
		agent.WithMaxTurns(2),
	)

	result, err := agent.RunTyped[struct{ Done bool }](context.Background(), ag, []llm.Message{userMessage("Check it")})
	require.NoError(t, err)
	assert.True(t, result.Output.Done)
	assert.Equal(t, agent.StopReasonMaxTurns, result.StopReason)

	requests := provider.Requests()
	require.Len(t, requests, 3, "the last turn still asks for the output")
	assert.Equal(t, llm.ToolChoiceNone, requests[2].ToolChoice.Type)
	assert.NotNil(t, requests[2].ResponseFormat)
}
