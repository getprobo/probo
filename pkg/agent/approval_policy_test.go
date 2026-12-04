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
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

const refusal = "Deleting needs a person."

// annotatedTool records whether and how often it ran.
type annotatedTool struct {
	name        string
	annotations llm.ToolAnnotations
	ran         atomic.Bool
	runs        atomic.Int32
}

func (t *annotatedTool) Name() string { return t.name }

func (t *annotatedTool) Definition() llm.Tool {
	return llm.Tool{Name: t.name, Parameters: json.RawMessage(`{"type":"object"}`), Annotations: t.annotations}
}

func (t *annotatedTool) Execute(context.Context, string) (agent.ToolResult, error) {
	t.ran.Store(true)
	t.runs.Add(1)

	return agent.ToolResult{Content: t.name + " done"}, nil
}

// tools returns a tool with no annotations, so destructive by default, a
// write that is not destructive, and a read-only tool.
func tools() (deleteTool, updateTool, readTool *annotatedTool) {
	return &annotatedTool{name: "delete"},
		&annotatedTool{name: "update", annotations: llm.ToolAnnotations{Destructive: new(false)}},
		&annotatedTool{name: "read", annotations: llm.ToolAnnotations{ReadOnly: true}}
}

// policy denies destructive tools, asks before other writes and runs
// read-only tools.
func policy() agent.ApprovalConfig {
	return agent.ApprovalConfig{
		ShouldApproveTool: func(_ context.Context, def llm.Tool, _ llm.ToolCall) agent.ApprovalRequirement {
			switch {
			case def.Annotations.IsDestructive():
				return agent.ApprovalRequirement{Deny: refusal}
			case !def.Annotations.ReadOnly:
				return agent.ApprovalRequirement{Required: true}
			}

			return agent.ApprovalRequirement{}
		},
	}
}

func call(id, name string) llm.ToolCall {
	return llm.ToolCall{ID: id, Function: llm.FunctionCall{Name: name, Arguments: `{}`}}
}

func toolResultText(t *testing.T, req *llm.ChatCompletionRequest, id string) string {
	t.Helper()

	for _, m := range req.Messages {
		if m.Role == llm.RoleTool && m.ToolCallID == id {
			return m.Text()
		}
	}

	require.Failf(t, "no result", "no result for tool call %s", id)

	return ""
}

func TestRun_DeniedCallAnswersWithItsRefusal(t *testing.T) {
	t.Parallel()

	deleteTool, _, readTool := tools()
	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(call("tc1", "delete"), call("tc2", "read")),
			llmtest.StopResponse("Done."),
		},
	}
	hook := &recordingHook{}

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(deleteTool, readTool),
		agent.WithApproval(policy()),
		agent.WithHooks(hook),
	)

	_, err := ag.Run(context.Background(), []llm.Message{userMessage("Clean up")})
	require.NoError(t, err)

	assert.False(t, deleteTool.ran.Load())
	assert.True(t, readTool.ran.Load())

	// As with a person's denial, observers see no tool run for a refusal.
	assert.Equal(t, []string{"read"}, hook.toolStartNames)
	assert.Equal(t, []string{"read"}, hook.toolNames)

	requests := provider.Requests()
	require.Len(t, requests, 2)
	assert.Equal(t, refusal, toolResultText(t, requests[1], "tc1"))
	assert.Equal(t, "read done", toolResultText(t, requests[1], "tc2"))
}

func TestRun_RefusedCallIsNoToolOutput(t *testing.T) {
	t.Parallel()

	deleteTool, _, readTool := tools()
	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(call("tc1", "delete"), call("tc2", "read")),
			llmtest.StopResponse("Done."),
		},
	}

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(deleteTool, readTool),
		agent.WithApproval(policy()),
		agent.WithToolUseBehavior(agent.StopAtTools("delete")),
	)

	result, err := ag.Run(context.Background(), []llm.Message{userMessage("Clean up")})
	require.NoError(t, err)

	// The refused delete never ran, so it does not stop the run.
	assert.Equal(t, "Done.", result.FinalMessage().Text())
	assert.Len(t, provider.Requests(), 2)
}

func TestRun_DeniedCallStaysDeniedAcrossAnApproval(t *testing.T) {
	t.Parallel()

	setup := func() (*agent.Agent, *llmtest.Provider, [3]*annotatedTool) {
		deleteTool, updateTool, readTool := tools()
		provider := &llmtest.Provider{
			Responses: []*llm.ChatCompletionResponse{
				llmtest.ToolCallResponse(call("tc1", "delete"), call("tc2", "update"), call("tc3", "read")),
				llmtest.StopResponse("Done."),
			},
		}

		ag := agent.New(
			"assistant",
			newTestClient(provider),
			agent.WithModel("test-model"),
			agent.WithTools(deleteTool, updateTool, readTool),
			agent.WithApproval(policy()),
		)

		return ag, provider, [3]*annotatedTool{deleteTool, updateTool, readTool}
	}

	assertResumed := func(t *testing.T, provider *llmtest.Provider, tools [3]*annotatedTool) {
		t.Helper()

		assert.False(t, tools[0].ran.Load(), "the denied call never runs")
		assert.True(t, tools[1].ran.Load())
		assert.True(t, tools[2].ran.Load())

		requests := provider.Requests()
		require.Len(t, requests, 2)
		assert.Equal(t, refusal, toolResultText(t, requests[1], "tc1"))
		assert.Equal(t, "update done", toolResultText(t, requests[1], "tc2"))
	}

	t.Run(
		"resume",
		func(t *testing.T) {
			t.Parallel()

			ag, provider, tools := setup()

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("Clean up")})

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)
			require.Len(t, interrupted.PendingApprovals, 1)
			assert.Equal(t, "tc2", interrupted.PendingApprovals[0].ID)
			assert.Equal(t, map[string]string{"tc1": refusal}, interrupted.Denied)

			for _, tool := range tools {
				assert.False(t, tool.ran.Load(), "nothing runs before the approval")
			}

			_, err = agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"tc2": {Approved: true}}},
			)
			require.NoError(t, err)

			assertResumed(t, provider, tools)
		},
	)

	t.Run(
		"restore",
		func(t *testing.T) {
			t.Parallel()

			ag, provider, tools := setup()
			store := newMemoryCheckpointer()

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("Clean up")},
				agent.WithCheckpointer(store, "run-1"),
			)

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			cp, err := store.Load(context.Background(), "run-1")
			require.NoError(t, err)
			assert.Equal(t, map[string]string{"tc1": refusal}, cp.Denied)

			cp.ApprovalInput = map[string]agent.ApprovalResult{"tc2": {Approved: true}}
			require.NoError(t, store.Save(context.Background(), "run-1", cp))

			_, err = agent.Restore(
				context.Background(),
				store,
				"run-1",
				&simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}},
			)
			require.NoError(t, err)

			assertResumed(t, provider, tools)
		},
	)
}

func TestRun_DeniedCallInANestedAgentStaysDenied(t *testing.T) {
	t.Parallel()

	setup := func() (outer, inner *agent.Agent, innerProvider *llmtest.Provider, all [3]*annotatedTool) {
		deleteTool, updateTool, readTool := tools()
		innerProvider = &llmtest.Provider{
			Responses: []*llm.ChatCompletionResponse{
				llmtest.ToolCallResponse(call("tc1", "delete"), call("tc2", "update"), call("tc3", "read")),
				llmtest.StopResponse("Cleaned up."),
			},
		}

		inner = agent.New(
			"worker",
			newTestClient(innerProvider),
			agent.WithModel("test-model"),
			agent.WithTools(deleteTool, updateTool, readTool),
			agent.WithApproval(policy()),
		)

		outer = agent.New(
			"assistant",
			newTestClient(
				&llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{
						llmtest.ToolCallResponse(
							llm.ToolCall{
								ID:       "outer_tc1",
								Function: llm.FunctionCall{Name: "worker", Arguments: `{"input":"clean up"}`},
							},
						),
						llmtest.StopResponse("Done."),
					},
				},
			),
			agent.WithModel("test-model"),
			agent.WithTools(inner.AsTool("worker", "Cleans up")),
		)

		return outer, inner, innerProvider, [3]*annotatedTool{deleteTool, updateTool, readTool}
	}

	assertResumed := func(t *testing.T, innerProvider *llmtest.Provider, tools [3]*annotatedTool) {
		t.Helper()

		assert.False(t, tools[0].ran.Load(), "the denied call never runs")
		assert.True(t, tools[1].ran.Load())
		assert.True(t, tools[2].ran.Load())

		requests := innerProvider.Requests()
		require.Len(t, requests, 2)
		assert.Equal(t, refusal, toolResultText(t, requests[1], "tc1"))
	}

	t.Run(
		"resume",
		func(t *testing.T) {
			t.Parallel()

			outer, _, innerProvider, tools := setup()

			_, err := outer.Run(context.Background(), []llm.Message{userMessage("Clean up")})

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)
			assert.Equal(t, map[string]string{"tc1": refusal}, interrupted.Denied)

			_, err = agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"tc2": {Approved: true}}},
			)
			require.NoError(t, err)

			assertResumed(t, innerProvider, tools)
		},
	)

	t.Run(
		"restore",
		func(t *testing.T) {
			t.Parallel()

			outer, inner, innerProvider, tools := setup()
			store := newMemoryCheckpointer()

			_, err := outer.Run(
				context.Background(),
				[]llm.Message{userMessage("Clean up")},
				agent.WithCheckpointer(store, "run-nested"),
			)

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			cp, err := store.Load(context.Background(), "run-nested")
			require.NoError(t, err)
			require.Contains(t, cp.InnerCheckpoints, "outer_tc1")
			assert.Equal(t, map[string]string{"tc1": refusal}, cp.InnerCheckpoints["outer_tc1"].Denied)
			assert.Equal(t, map[string]string{"tc1": refusal}, cp.Denied, "the top level shows the refusals, as it shows the pending calls")

			registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": inner}}

			// Without decisions, the restored interruption shows the
			// refusals as Run did.
			_, err = agent.Restore(context.Background(), store, "run-nested", registry)
			require.ErrorAs(t, err, &interrupted)
			assert.Equal(t, map[string]string{"tc1": refusal}, interrupted.Denied)

			cp.ApprovalInput = map[string]agent.ApprovalResult{"tc2": {Approved: true}}
			require.NoError(t, store.Save(context.Background(), "run-nested", cp))

			_, err = agent.Restore(context.Background(), store, "run-nested", registry)
			require.NoError(t, err)

			assertResumed(t, innerProvider, tools)
		},
	)

	t.Run(
		"a second pause keeps its own refusals",
		func(t *testing.T) {
			t.Parallel()

			deleteTool, updateTool, _ := tools()
			inner := agent.New(
				"worker",
				newTestClient(
					&llmtest.Provider{
						Responses: []*llm.ChatCompletionResponse{
							llmtest.ToolCallResponse(call("tc1", "delete"), call("tc2", "update")),
							llmtest.ToolCallResponse(call("tc3", "delete"), call("tc4", "update")),
						},
					},
				),
				agent.WithModel("test-model"),
				agent.WithTools(deleteTool, updateTool),
				agent.WithApproval(policy()),
			)

			outer := agent.New(
				"assistant",
				newTestClient(
					&llmtest.Provider{
						Responses: []*llm.ChatCompletionResponse{
							llmtest.ToolCallResponse(
								llm.ToolCall{
									ID:       "outer_tc1",
									Function: llm.FunctionCall{Name: "worker", Arguments: `{"input":"clean up"}`},
								},
							),
						},
					},
				),
				agent.WithModel("test-model"),
				agent.WithTools(inner.AsTool("worker", "Cleans up")),
			)

			_, err := outer.Run(context.Background(), []llm.Message{userMessage("Clean up")})

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			_, err = agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"tc2": {Approved: true}}},
			)
			require.ErrorAs(t, err, &interrupted)
			assert.Equal(t, map[string]string{"tc3": refusal}, interrupted.Denied)
			assert.False(t, deleteTool.ran.Load())
		},
	)
}

func TestResume_UnknownCallStaysAnsweredWhenTheToolAppears(t *testing.T) {
	t.Parallel()

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(call("tc1", "update"), call("tc2", "delete_record")),
			llmtest.StopResponse("Done."),
		},
	}
	update := &annotatedTool{name: "update"}
	deleteRecord := &annotatedTool{name: "delete_record"}

	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(update),
		agent.WithApproval(agent.RequireApprovalForDestructive()),
	)

	_, err := ag.Run(context.Background(), []llm.Message{userMessage("Update, then delete")})

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)
	assert.Equal(t, []llm.ToolCall{call("tc1", "update")}, interrupted.PendingApprovals)

	// A deploy adds delete_record before the person answers, as Restore
	// would load the live agent.
	interrupted.Agent = agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithTools(update, deleteRecord),
		agent.WithApproval(agent.RequireApprovalForDestructive()),
	)

	_, err = agent.Resume(
		context.Background(),
		interrupted,
		agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"tc1": {Approved: true}}},
	)
	require.NoError(t, err)

	assert.EqualValues(t, 1, update.runs.Load())
	assert.EqualValues(t, 0, deleteRecord.runs.Load(), "a call nobody judged never runs")
	assert.Contains(t, toolResultText(t, provider.Requests()[1], "tc2"), `there is no tool named "delete_record"`)
}
