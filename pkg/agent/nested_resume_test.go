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

func callWorker(id string) llm.ToolCall {
	return llm.ToolCall{ID: id, Function: llm.FunctionCall{Name: "worker", Arguments: `{"input":"clean up"}`}}
}

// askAndDeny asks before the tool named ask and denies the one named deny.
func askAndDeny(ask, deny string) agent.ApprovalConfig {
	return agent.ApprovalConfig{
		ShouldApproveTool: func(_ context.Context, def llm.Tool, _ llm.ToolCall) agent.ApprovalRequirement {
			switch def.Name {
			case ask:
				return agent.ApprovalRequirement{Required: true}
			case deny:
				return agent.ApprovalRequirement{Deny: refusal}
			}

			return agent.ApprovalRequirement{}
		},
	}
}

// newWorker returns a sub-agent that asks before each call to risky.
func newWorker(risky *annotatedTool, responses ...*llm.ChatCompletionResponse) *agent.Agent {
	return agent.New(
		"worker",
		newTestClient(&llmtest.Provider{Responses: responses}),
		agent.WithModel("test-model"),
		agent.WithTools(risky),
		agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky"}}),
	)
}

func approve(t *testing.T, store agent.Checkpointer, runID string, ids ...string) {
	t.Helper()

	cp, err := store.Load(context.Background(), runID)
	require.NoError(t, err)

	cp.ApprovalInput = make(map[string]agent.ApprovalResult, len(ids))
	for _, id := range ids {
		cp.ApprovalInput[id] = agent.ApprovalResult{Approved: true}
	}

	require.NoError(t, store.Save(context.Background(), runID, cp))
}

func toolResults(req *llm.ChatCompletionRequest, id string) int {
	n := 0

	for _, m := range req.Messages {
		if m.Role == llm.RoleTool && m.ToolCallID == id {
			n++
		}
	}

	return n
}

func TestResume_SubAgentPausingInAResumedBatch(t *testing.T) {
	t.Parallel()

	type fixture struct {
		outer, inner          *agent.Agent
		outerProvider         *llmtest.Provider
		update, risky, delete *annotatedTool
	}

	setup := func() fixture {
		f := fixture{
			risky:  &annotatedTool{name: "risky"},
			update: &annotatedTool{name: "update"},
			delete: &annotatedTool{name: "delete"},
			outerProvider: &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(callWorker("o1"), call("o2", "update"), call("o3", "delete")),
					llmtest.StopResponse("outer done"),
				},
			},
		}
		f.inner = newWorker(
			f.risky,
			llmtest.ToolCallResponse(call("in1", "risky")),
			llmtest.StopResponse("inner done"),
		)
		f.outer = agent.New(
			"assistant",
			newTestClient(f.outerProvider),
			agent.WithModel("test-model"),
			agent.WithTools(f.inner.AsTool("worker", "Cleans up"), f.update, f.delete),
			agent.WithApproval(askAndDeny("update", "delete")),
		)

		return f
	}

	assertDone := func(t *testing.T, f fixture, result *agent.Result) {
		t.Helper()

		assert.Equal(t, "outer done", result.FinalMessage().Text())
		assert.Equal(t, "assistant", result.LastAgent.Name())
		assert.EqualValues(t, 1, f.update.runs.Load())
		assert.EqualValues(t, 1, f.risky.runs.Load())
		assert.EqualValues(t, 0, f.delete.runs.Load())

		requests := f.outerProvider.Requests()
		require.Len(t, requests, 2)
		assert.Equal(t, "inner done", toolResultText(t, requests[1], "o1"))
		assert.Equal(t, "update done", toolResultText(t, requests[1], "o2"))
		assert.Equal(t, refusal, toolResultText(t, requests[1], "o3"))
	}

	t.Run(
		"resume",
		func(t *testing.T) {
			t.Parallel()

			f := setup()

			_, err := f.outer.Run(context.Background(), []llm.Message{userMessage("Clean up")})

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			_, err = agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"o2": {Approved: true}}},
			)
			require.ErrorAs(t, err, &interrupted)
			assert.Equal(t, "worker", interrupted.Agent.Name())
			require.Len(t, interrupted.PendingApprovals, 1)
			assert.Equal(t, "in1", interrupted.PendingApprovals[0].ID)

			result, err := agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"in1": {Approved: true}}},
			)
			require.NoError(t, err)

			assertDone(t, f, result)
		},
	)

	t.Run(
		"restore",
		func(t *testing.T) {
			t.Parallel()

			f := setup()
			store := newMemoryCheckpointer()
			registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": f.outer, "worker": f.inner}}

			_, err := f.outer.Run(
				context.Background(),
				[]llm.Message{userMessage("Clean up")},
				agent.WithCheckpointer(store, "run-1"),
			)

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			approve(t, store, "run-1", "o2")

			_, err = agent.Restore(context.Background(), store, "run-1", registry)
			require.ErrorAs(t, err, &interrupted)

			cp, err := store.Load(context.Background(), "run-1")
			require.NoError(t, err)
			assert.Equal(t, "assistant", cp.AgentName, "the stored run is still the outer one")
			require.Contains(t, cp.InnerCheckpoints, "o1")
			assert.Equal(t, "worker", cp.InnerCheckpoints["o1"].AgentName)

			approve(t, store, "run-1", "in1")

			result, err := agent.Restore(context.Background(), store, "run-1", registry)
			require.NoError(t, err)

			assertDone(t, f, result)
		},
	)
}

func TestRestore_SecondPauseInASubAgentKeepsTheOuterRun(t *testing.T) {
	t.Parallel()

	risky := &annotatedTool{name: "risky"}
	inner := newWorker(
		risky,
		llmtest.ToolCallResponse(call("in1", "risky")),
		llmtest.ToolCallResponse(call("in2", "risky")),
		llmtest.StopResponse("inner done"),
	)
	outer := agent.New(
		"assistant",
		newTestClient(
			&llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(callWorker("o1")),
					llmtest.StopResponse("outer done"),
				},
			},
		),
		agent.WithModel("test-model"),
		agent.WithTools(inner.AsTool("worker", "Cleans up")),
	)
	store := newMemoryCheckpointer()
	registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": inner}}

	_, err := outer.Run(
		context.Background(),
		[]llm.Message{userMessage("Clean up")},
		agent.WithCheckpointer(store, "run-1"),
	)

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	approve(t, store, "run-1", "in1")

	_, err = agent.Restore(context.Background(), store, "run-1", registry)
	require.ErrorAs(t, err, &interrupted)

	cp, err := store.Load(context.Background(), "run-1")
	require.NoError(t, err)
	assert.Equal(t, "assistant", cp.AgentName, "the stored run is still the outer one")
	require.Contains(t, cp.InnerCheckpoints, "o1")
	require.Len(t, cp.InnerCheckpoints["o1"].PendingApprovals, 1)
	assert.Equal(t, "in2", cp.InnerCheckpoints["o1"].PendingApprovals[0].ID)

	approve(t, store, "run-1", "in2")

	result, err := agent.Restore(context.Background(), store, "run-1", registry)
	require.NoError(t, err)
	assert.Equal(t, "outer done", result.FinalMessage().Text())
	assert.EqualValues(t, 2, risky.runs.Load())
}

func TestRestore_SubAgentSavesNothingUnderTheOuterRun(t *testing.T) {
	t.Parallel()

	store := newMemoryCheckpointer()

	var seen string

	peek := agent.FunctionTool[struct{}](
		"peek",
		"Reads the stored run",
		func(ctx context.Context, _ struct{}) (agent.ToolResult, error) {
			cp, err := store.Load(ctx, "run-1")
			if err != nil {
				return agent.ToolResult{}, err
			}

			seen = cp.AgentName

			return agent.ToolResult{Content: "peeked"}, nil
		},
	)

	risky := &annotatedTool{name: "risky"}
	read := &annotatedTool{name: "read"}
	// The read turn ends inside the sub-agent's loop, where a turn's end
	// saves the run's progress.
	inner := agent.New(
		"worker",
		newTestClient(
			&llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("in1", "risky")),
					llmtest.ToolCallResponse(call("in2", "read")),
					llmtest.ToolCallResponse(call("in3", "peek")),
					llmtest.StopResponse("inner done"),
				},
			},
		),
		agent.WithModel("test-model"),
		agent.WithTools(risky, read, peek),
		agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky"}}),
	)
	outer := agent.New(
		"assistant",
		newTestClient(
			&llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(callWorker("o1")),
					llmtest.StopResponse("outer done"),
				},
			},
		),
		agent.WithModel("test-model"),
		agent.WithTools(inner.AsTool("worker", "Cleans up")),
	)

	_, err := outer.Run(
		context.Background(),
		[]llm.Message{userMessage("Clean up")},
		agent.WithCheckpointer(store, "run-1"),
	)

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	approve(t, store, "run-1", "in1")

	result, err := agent.Restore(
		context.Background(),
		store,
		"run-1",
		&simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": inner}},
	)
	require.NoError(t, err)
	assert.Equal(t, "outer done", result.FinalMessage().Text())
	assert.Equal(t, "assistant", seen, "the sub-agent's progress never replaces the outer run's checkpoint")
}

func TestResume_HandoffAfterAPausedSubAgentStillHappens(t *testing.T) {
	t.Parallel()

	read := &annotatedTool{name: "read", annotations: llm.ToolAnnotations{ReadOnly: true}}
	risky := &annotatedTool{name: "risky"}
	inner := newWorker(
		risky,
		llmtest.ToolCallResponse(call("in1", "risky")),
		llmtest.StopResponse("inner done"),
	)
	billingProvider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("billing done")},
	}
	billing := agent.New("billing", newTestClient(billingProvider), agent.WithModel("test-model"))
	outer := agent.New(
		"assistant",
		newTestClient(
			&llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("o0", "read"), callWorker("o1"), call("o2", "transfer_to_billing")),
				},
			},
		),
		agent.WithModel("test-model"),
		agent.WithTools(read, inner.AsTool("worker", "Cleans up")),
		agent.WithHandoffs(billing),
	)

	_, err := outer.Run(context.Background(), []llm.Message{userMessage("Clean up, then bill")})

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	result, err := agent.Resume(
		context.Background(),
		interrupted,
		agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"in1": {Approved: true}}},
	)
	require.NoError(t, err)
	assert.Equal(t, "billing", result.LastAgent.Name())
	assert.Equal(t, "billing done", result.FinalMessage().Text())
	assert.EqualValues(t, 1, read.runs.Load(), "a call that completed before the pause does not run again")

	// The history, not only the repaired request, holds one result per
	// call.
	history := &llm.ChatCompletionRequest{Messages: result.Messages}
	for _, id := range []string{"o0", "o1", "o2"} {
		assert.Equal(t, 1, toolResults(history, id), "one result for %s", id)
	}

	requests := billingProvider.Requests()
	require.Len(t, requests, 1)
	assert.Equal(t, "inner done", toolResultText(t, requests[0], "o1"))
}

func TestResume_ResumedSubAgentKeepsItsDepth(t *testing.T) {
	t.Parallel()

	// A wrapped worker is resumed as the worker itself.
	for name, withWorker := range map[string]func(...agent.Tool) agent.Option{"plain": agent.WithTools, "wrapped": passThrough} {
		t.Run(
			name,
			func(t *testing.T) {
				t.Parallel()

				deepProvider := &llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("deep done")},
				}
				// The worker already runs one level down, which is as deep as this
				// agent may be called.
				deep := agent.New("deep", newTestClient(deepProvider), agent.WithModel("test-model"), agent.WithMaxToolDepth(1))

				risky := &annotatedTool{name: "risky"}
				innerProvider := &llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{
						llmtest.ToolCallResponse(call("in1", "risky")),
						llmtest.ToolCallResponse(
							llm.ToolCall{ID: "in2", Function: llm.FunctionCall{Name: "deep", Arguments: `{"input":"go deeper"}`}},
						),
						llmtest.StopResponse("inner done"),
					},
				}
				inner := agent.New(
					"worker",
					newTestClient(innerProvider),
					agent.WithModel("test-model"),
					agent.WithTools(risky, deep.AsTool("deep", "Goes deeper")),
					agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky"}}),
				)
				outer := agent.New(
					"assistant",
					newTestClient(
						&llmtest.Provider{
							Responses: []*llm.ChatCompletionResponse{
								llmtest.ToolCallResponse(callWorker("o1")),
								llmtest.StopResponse("outer done"),
							},
						},
					),
					agent.WithModel("test-model"),
					withWorker(inner.AsTool("worker", "Cleans up")),
				)

				_, err := outer.Run(context.Background(), []llm.Message{userMessage("Clean up")})

				var interrupted *agent.InterruptedError
				require.ErrorAs(t, err, &interrupted)

				_, err = agent.Resume(
					context.Background(),
					interrupted,
					agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"in1": {Approved: true}}},
				)
				require.NoError(t, err)

				assert.Empty(t, deepProvider.Requests(), "the depth limit holds after a resume")

				requests := innerProvider.Requests()
				require.Len(t, requests, 3)
				assert.Contains(t, toolResultText(t, requests[2], "in2"), "Error:")
			},
		)
	}
}

func TestResume_ResumedBatchCountsAsToolUse(t *testing.T) {
	t.Parallel()

	update := &annotatedTool{name: "update"}
	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(call("tc1", "update")),
			llmtest.StopResponse("Done."),
		},
	}
	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(update),
		agent.WithToolChoice(llm.ToolChoice{Type: llm.ToolChoiceRequired}),
		agent.WithResetToolChoice(true),
		agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"update"}}),
	)

	_, err := ag.Run(context.Background(), []llm.Message{userMessage("Update it")})

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	_, err = agent.Resume(
		context.Background(),
		interrupted,
		agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"tc1": {Approved: true}}},
	)
	require.NoError(t, err)

	requests := provider.Requests()
	require.Len(t, requests, 2)
	assert.NotNil(t, requests[0].ToolChoice)
	assert.Nil(t, requests[1].ToolChoice, "as after a tool call in Run, the forced tool choice resets")
}

func TestResume_DenialMessageBecomesTheResult(t *testing.T) {
	t.Parallel()

	update := &annotatedTool{name: "update"}
	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(call("tc1", "update")),
			llmtest.StopResponse("Done."),
		},
	}
	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(update),
		agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"update"}}),
	)

	_, err := ag.Run(context.Background(), []llm.Message{userMessage("Update it")})

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	_, err = agent.Resume(
		context.Background(),
		interrupted,
		agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"tc1": {Message: "Not before Monday."}}},
	)
	require.NoError(t, err)

	assert.False(t, update.ran.Load())

	requests := provider.Requests()
	require.Len(t, requests, 2)
	assert.Equal(t, "Not before Monday.", toolResultText(t, requests[1], "tc1"))
}

func TestResume_ResumedSubAgentAnswerIsChecked(t *testing.T) {
	t.Parallel()

	// A wrapped worker is resumed as the worker itself.
	for name, withWorker := range map[string]func(...agent.Tool) agent.Option{"plain": agent.WithTools, "wrapped": passThrough} {
		t.Run(
			name,
			func(t *testing.T) {
				t.Parallel()

				done, err := agent.NewOutputType[struct{ Done bool }]("result")
				require.NoError(t, err)

				risky := &annotatedTool{name: "risky"}
				inner := agent.New(
					"worker",
					newTestClient(
						&llmtest.Provider{
							Responses: []*llm.ChatCompletionResponse{
								llmtest.ToolCallResponse(call("in1", "risky")),
								llmtest.StopResponse("Cleaned up."),
								llmtest.StopResponse("Still not JSON."),
							},
						},
					),
					agent.WithModel("test-model"),
					agent.WithTools(risky),
					agent.WithOutputType(done),
					agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky"}}),
				)
				outerProvider := &llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{
						llmtest.ToolCallResponse(callWorker("o1")),
						llmtest.StopResponse("outer done"),
					},
				}
				outer := agent.New(
					"assistant",
					newTestClient(outerProvider),
					agent.WithModel("test-model"),
					withWorker(inner.AsTool("worker", "Cleans up")),
				)

				_, err = outer.Run(context.Background(), []llm.Message{userMessage("Clean up")})

				var interrupted *agent.InterruptedError
				require.ErrorAs(t, err, &interrupted)

				_, err = agent.Resume(
					context.Background(),
					interrupted,
					agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"in1": {Approved: true}}},
				)
				require.NoError(t, err)

				// As when the sub-agent answers without pausing.
				requests := outerProvider.Requests()
				require.Len(t, requests, 2)
				assert.Contains(t, toolResultText(t, requests[1], "o1"), `Sub-agent "worker" returned invalid JSON`)
			},
		)
	}
}

func TestResume_DeniedCallAfterAPausedSubAgentStaysDenied(t *testing.T) {
	t.Parallel()

	type fixture struct {
		outer, inner    *agent.Agent
		delete          *annotatedTool
		billingProvider *llmtest.Provider
	}

	// The handoff makes the batch run in order, so the sub-agent pauses
	// before the batch reaches the delete.
	setup := func(policy agent.ApprovalConfig) fixture {
		f := fixture{
			delete: &annotatedTool{name: "delete"},
			billingProvider: &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("billing done")},
			},
		}
		f.inner = newWorker(
			&annotatedTool{name: "risky"},
			llmtest.ToolCallResponse(call("in1", "risky")),
			llmtest.StopResponse("inner done"),
		)
		f.outer = agent.New(
			"assistant",
			newTestClient(
				&llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{
						llmtest.ToolCallResponse(callWorker("o1"), call("o2", "delete"), call("o3", "transfer_to_billing")),
					},
				},
			),
			agent.WithModel("test-model"),
			agent.WithTools(f.inner.AsTool("worker", "Cleans up"), f.delete),
			agent.WithHandoffs(agent.New("billing", newTestClient(f.billingProvider), agent.WithModel("test-model"))),
			agent.WithApproval(policy),
		)

		return f
	}

	assertDenied := func(t *testing.T, f fixture, result *agent.Result, answer string) {
		t.Helper()

		assert.Equal(t, "billing done", result.FinalMessage().Text())
		assert.EqualValues(t, 0, f.delete.runs.Load(), "the denied call never runs")

		requests := f.billingProvider.Requests()
		require.Len(t, requests, 1)
		assert.Equal(t, answer, toolResultText(t, requests[0], "o2"))
	}

	approveIn1 := agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"in1": {Approved: true}}}

	t.Run(
		"a policy refusal through Resume",
		func(t *testing.T) {
			t.Parallel()

			f := setup(askAndDeny("", "delete"))

			_, err := f.outer.Run(context.Background(), []llm.Message{userMessage("Clean up")})

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			result, err := agent.Resume(context.Background(), interrupted, approveIn1)
			require.NoError(t, err)

			assertDenied(t, f, result, refusal)
		},
	)

	t.Run(
		"a policy refusal through Restore",
		func(t *testing.T) {
			t.Parallel()

			f := setup(askAndDeny("", "delete"))
			store := newMemoryCheckpointer()

			_, err := f.outer.Run(
				context.Background(),
				[]llm.Message{userMessage("Clean up")},
				agent.WithCheckpointer(store, "run-1"),
			)

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			approve(t, store, "run-1", "in1")

			result, err := agent.Restore(
				context.Background(),
				store,
				"run-1",
				&simpleRegistry{agents: map[string]*agent.Agent{"assistant": f.outer, "worker": f.inner}},
			)
			require.NoError(t, err)

			assertDenied(t, f, result, refusal)
		},
	)

	t.Run(
		"a person's denial",
		func(t *testing.T) {
			t.Parallel()

			f := setup(askAndDeny("delete", ""))

			_, err := f.outer.Run(context.Background(), []llm.Message{userMessage("Clean up")})

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			_, err = agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"o2": {Message: "Not this one."}}},
			)
			require.ErrorAs(t, err, &interrupted)

			result, err := agent.Resume(context.Background(), interrupted, approveIn1)
			require.NoError(t, err)

			assertDenied(t, f, result, "Not this one.")
		},
	)
}

func TestResume_ChainedHandoffFilters(t *testing.T) {
	t.Parallel()

	var closerInput agent.HandoffInputData

	closer := agent.New(
		"closer",
		newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("closed")}}),
		agent.WithModel("test-model"),
	)
	specialist := agent.New(
		"specialist",
		newTestClient(
			&llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("tc2", "transfer_to_closer"))},
			},
		),
		agent.WithModel("test-model"),
		agent.WithHandoffConfigs(
			agent.HandoffTo(
				closer,
				agent.WithHandoffInputFilter(func(data agent.HandoffInputData) []llm.Message {
					closerInput = data

					return data.NewItems
				}),
			),
		),
	)
	triage := agent.New(
		"triage",
		newTestClient(
			&llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("tc1", "transfer_to_specialist"))},
			},
		),
		agent.WithModel("test-model"),
		agent.WithHandoffConfigs(
			agent.HandoffTo(
				specialist,
				agent.WithHandoffInputFilter(func(data agent.HandoffInputData) []llm.Message { return data.NewItems }),
			),
		),
		agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"transfer_to_specialist"}}),
	)

	// A long history, which the first filter drops.
	_, err := triage.Run(
		context.Background(),
		[]llm.Message{userMessage("One"), userMessage("Two"), userMessage("Three"), userMessage("Help me")},
	)

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	result, err := agent.Resume(
		context.Background(),
		interrupted,
		agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"tc1": {Approved: true}}},
	)
	require.NoError(t, err)
	assert.Equal(t, "closed", result.FinalMessage().Text())
	assert.Equal(t, "closer", result.LastAgent.Name())

	// The second filter sees the specialist's filtered history as input,
	// and the specialist's turn as new.
	require.Len(t, closerInput.InputHistory, 1)
	assert.Equal(t, "tc1", closerInput.InputHistory[0].ToolCallID)
	require.Len(t, closerInput.NewItems, 2)
	assert.Equal(t, "tc2", closerInput.NewItems[1].ToolCallID)
}

func TestHandoff_TargetOutputSchemaApplies(t *testing.T) {
	t.Parallel()

	done, err := agent.NewOutputType[struct{ Done bool }]("result")
	require.NoError(t, err)

	setup := func(opts ...agent.Option) (*agent.Agent, *llmtest.Provider) {
		reporterProvider := &llmtest.Provider{
			Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse(`{"Done":true}`)},
		}
		reporter := agent.New(
			"reporter",
			newTestClient(reporterProvider),
			agent.WithModel("test-model"),
			agent.WithOutputType(done),
		)
		triage := agent.New(
			"triage",
			newTestClient(
				&llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("tc1", "transfer_to_reporter"))},
				},
			),
			append([]agent.Option{agent.WithModel("test-model"), agent.WithHandoffs(reporter)}, opts...)...,
		)

		return triage, reporterProvider
	}

	assertSchema := func(t *testing.T, reporterProvider *llmtest.Provider, result *agent.Result) {
		t.Helper()

		assert.Equal(t, "reporter", result.LastAgent.Name())

		requests := reporterProvider.Requests()
		require.Len(t, requests, 1)
		assert.NotNil(t, requests[0].ResponseFormat, "the agent handed to asks for its own output")
	}

	t.Run(
		"run",
		func(t *testing.T) {
			t.Parallel()

			triage, reporterProvider := setup()

			result, err := triage.Run(context.Background(), []llm.Message{userMessage("Report")})
			require.NoError(t, err)

			assertSchema(t, reporterProvider, result)
		},
	)

	t.Run(
		"resume",
		func(t *testing.T) {
			t.Parallel()

			triage, reporterProvider := setup(
				agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"transfer_to_reporter"}}),
			)

			_, err := triage.Run(context.Background(), []llm.Message{userMessage("Report")})

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			result, err := agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"tc1": {Approved: true}}},
			)
			require.NoError(t, err)

			assertSchema(t, reporterProvider, result)
		},
	)
}

func TestResume_DeniedStopToolDoesNotEndTheRun(t *testing.T) {
	t.Parallel()

	update := &annotatedTool{name: "update"}
	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(call("tc1", "update")),
			llmtest.StopResponse("Done."),
		},
	}
	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(update),
		agent.WithToolUseBehavior(agent.StopAtTools("update")),
		agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"update"}}),
	)

	_, err := ag.Run(context.Background(), []llm.Message{userMessage("Update it")})

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	result, err := agent.Resume(
		context.Background(),
		interrupted,
		agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"tc1": {}}},
	)
	require.NoError(t, err)
	assert.Equal(t, "Done.", result.FinalMessage().Text())
	assert.Len(t, provider.Requests(), 2)
}

func TestHandoff_TargetWithToolsExploresBeforeItsOutput(t *testing.T) {
	t.Parallel()

	done, err := agent.NewOutputType[struct{ Done bool }]("result")
	require.NoError(t, err)

	reporterProvider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.StopResponse("I have what I need."),
			llmtest.StopResponse(`{"Done":true}`),
		},
	}
	reporter := agent.New(
		"reporter",
		newTestClient(reporterProvider),
		agent.WithModel("test-model"),
		agent.WithTools(&annotatedTool{name: "read"}),
		agent.WithOutputType(done),
	)
	triage := agent.New(
		"triage",
		newTestClient(
			&llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("tc1", "transfer_to_reporter"))},
			},
		),
		agent.WithModel("test-model"),
		agent.WithHandoffs(reporter),
	)

	result, err := triage.Run(context.Background(), []llm.Message{userMessage("Report")})
	require.NoError(t, err)
	assert.Equal(t, `{"Done":true}`, result.FinalMessage().Text())

	// As when it runs on its own: tools first, then the schema.
	requests := reporterProvider.Requests()
	require.Len(t, requests, 2)
	assert.Nil(t, requests[0].ResponseFormat)
	assert.NotNil(t, requests[1].ResponseFormat)
}

func TestResume_CallThatNeverRanStaysUnusedAfterAPausedSubAgent(t *testing.T) {
	t.Parallel()

	transfer := call("o3", "transfer_to_billing")

	tests := []struct {
		name     string
		calls    []llm.ToolCall
		behavior agent.ToolUseBehavior
		want     string
	}{
		{
			name:     "unknown",
			calls:    []llm.ToolCall{call("o1", "nope"), callWorker("o2")},
			behavior: agent.StopOnFirstTool(),
			want:     "inner done",
		},
		{
			name:     "denied",
			calls:    []llm.ToolCall{call("o1", "delete"), callWorker("o2")},
			behavior: agent.StopOnFirstTool(),
			want:     "inner done",
		},
		{
			name:     "unknown before the sub-agent, with a handoff",
			calls:    []llm.ToolCall{call("o1", "nope"), callWorker("o2"), transfer},
			behavior: agent.StopOnFirstTool(),
			want:     "inner done",
		},
		{
			name:     "unknown after the sub-agent, with a handoff",
			calls:    []llm.ToolCall{callWorker("o2"), call("o1", "nope"), transfer},
			behavior: agent.StopAtTools("nope"),
			want:     "billing done",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			inner := newWorker(
				&annotatedTool{name: "risky"},
				llmtest.ToolCallResponse(call("in1", "risky")),
				llmtest.StopResponse("inner done"),
			)
			billing := agent.New(
				"billing",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("billing done")}}),
				agent.WithModel("test-model"),
			)
			outer := agent.New(
				"assistant",
				newTestClient(&llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(tt.calls...)},
				}),
				agent.WithModel("test-model"),
				agent.WithTools(inner.AsTool("worker", "Cleans up"), &annotatedTool{name: "delete"}),
				agent.WithHandoffs(billing),
				agent.WithApproval(askAndDeny("", "delete")),
				agent.WithToolUseBehavior(tt.behavior),
			)

			_, err := outer.Run(context.Background(), []llm.Message{userMessage("clean up")})

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			result, err := agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"in1": {Approved: true}}},
			)
			require.NoError(t, err)
			assert.Equal(t, tt.want, result.FinalMessage().Text(), "a call that never ran is not a tool use")
		})
	}
}
