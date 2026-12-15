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
	"maps"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

// jsonCheckpointer stores checkpoints as JSON, as a database would.
type jsonCheckpointer struct {
	mu  sync.Mutex
	raw map[string][]byte
}

func (s *jsonCheckpointer) Save(_ context.Context, runID string, cp *agent.Checkpoint) error {
	data, err := json.Marshal(cp)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.raw[runID] = data

	return nil
}

func (s *jsonCheckpointer) Load(_ context.Context, runID string) (*agent.Checkpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cp := new(agent.Checkpoint)

	return cp, json.Unmarshal(s.raw[runID], cp)
}

// storedCheckpoint reads a checkpoint saved before checkpoints had a
// version, in the JSON this package wrote then.
func storedCheckpoint(t *testing.T, name string) []byte {
	t.Helper()

	data, err := os.ReadFile("testdata/checkpoint_v0_" + name + ".json")
	require.NoError(t, err)

	return data
}

func TestCheckpoint_StoredBeforeVersions(t *testing.T) {
	t.Parallel()

	t.Run(
		"keeps every field through a load and a save",
		func(t *testing.T) {
			t.Parallel()

			for _, name := range []string{"suspended", "approval", "approval_decided", "nested_approval"} {
				stored := storedCheckpoint(t, name)

				var cp agent.Checkpoint
				require.NoError(t, json.Unmarshal(stored, &cp))

				saved, err := json.Marshal(&cp)
				require.NoError(t, err)

				var before, after any
				require.NoError(t, json.Unmarshal(stored, &before))
				require.NoError(t, json.Unmarshal(saved, &after))
				assert.Equal(t, before, withoutNewFields(after), name)
			}
		},
	)

	t.Run(
		"restores a suspended run",
		func(t *testing.T) {
			t.Parallel()

			_, _, readTool := tools()
			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Nothing is left.")}}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(readTool))
			store := &jsonCheckpointer{raw: map[string][]byte{"run": storedCheckpoint(t, "suspended")}}

			result, err := agent.Restore(context.Background(), store, "run", &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}})
			require.NoError(t, err)
			assert.Equal(t, "Nothing is left.", result.FinalMessage().Text())
			assert.Equal(t, 2, result.Turns)
			assert.Equal(t, "read done", toolResultText(t, provider.Requests()[0], "tc0"))
		},
	)

	t.Run(
		"restores a run that already used its tools",
		func(t *testing.T) {
			t.Parallel()

			_, _, readTool := tools()
			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Nothing is left.")}}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(readTool),
				agent.WithToolChoice(llm.ToolChoice{Type: llm.ToolChoiceRequired}),
				agent.WithResetToolChoice(true),
			)
			store := &jsonCheckpointer{raw: map[string][]byte{"run": storedCheckpoint(t, "suspended")}}

			_, err := agent.Restore(context.Background(), store, "run", &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}})
			require.NoError(t, err)
			assert.Nil(t, provider.Requests()[0].ToolChoice, "the required tool choice was spent before the suspension")
		},
	)

	t.Run(
		"restores a decided approval",
		func(t *testing.T) {
			t.Parallel()

			deleteTool, updateTool, readTool := tools()
			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Tidied.")}}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(deleteTool, updateTool, readTool),
				agent.WithApproval(policy()),
			)
			store := &jsonCheckpointer{raw: map[string][]byte{"run": storedCheckpoint(t, "approval_decided")}}

			result, err := agent.Restore(context.Background(), store, "run", &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}})
			require.NoError(t, err)
			assert.Equal(t, "Tidied.", result.FinalMessage().Text())
			assert.True(t, updateTool.ran.Load(), "the approved call ran")
			assert.False(t, deleteTool.ran.Load(), "the denied call did not")

			request := provider.Requests()[0]
			assert.Equal(t, "update done", toolResultText(t, request, "tc1"))
			assert.Equal(t, refusal, toolResultText(t, request, "tc2"))
			assert.Equal(t, "read done", toolResultText(t, request, "tc0"))
		},
	)

	t.Run(
		"takes approval decisions for a sub-agent",
		func(t *testing.T) {
			t.Parallel()

			stored := storedCheckpoint(t, "nested_approval")

			merged, err := agent.MergeApprovalDecisions(stored, map[string]agent.ApprovalResult{"in1": {Approved: true}})
			require.NoError(t, err)

			var before, after agent.Checkpoint
			require.NoError(t, json.Unmarshal(stored, &before))
			require.NoError(t, json.Unmarshal(merged, &after))
			assert.Equal(t, map[string]agent.ApprovalResult{"in1": {Approved: true}}, after.ApprovalInput)

			after.ApprovalInput = nil
			assert.Equal(t, before, after, "nothing else changes")
		},
	)
}

// withoutNewFields drops, at every level, the checkpoint fields added
// since the stored checkpoints were written.
func withoutNewFields(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))

		for k, e := range v {
			switch k {
			case "Version", "Synthesis", "EmptyOutputRetries", "Extensions", "PendingMessages":
				continue
			}

			out[k] = withoutNewFields(e)
		}

		return out

	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = withoutNewFields(e)
		}

		return out

	default:
		return v
	}
}

func TestCheckpoint_Version(t *testing.T) {
	t.Parallel()

	t.Run(
		"is written",
		func(t *testing.T) {
			t.Parallel()

			_, _, readTool := tools()
			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("tc1", "read")), llmtest.StopResponse("Done.")}}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(readTool))
			store := newMemoryCheckpointer()

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("Read it")}, agent.WithCheckpointer(store, "run"))
			require.NoError(t, err)

			cp, err := store.Load(context.Background(), "run")
			require.NoError(t, err)
			assert.Equal(t, 1, cp.Version)
		},
	)

	t.Run(
		"newer than the engine's is refused",
		func(t *testing.T) {
			t.Parallel()

			store := newMemoryCheckpointer()
			require.NoError(t, store.Save(context.Background(), "run", &agent.Checkpoint{Version: 2, Status: agent.AgentStatusSuspended, AgentName: "assistant"}))

			ag := agent.New("assistant", newTestClient(&llmtest.Provider{}), agent.WithModel("test-model"))
			_, err := agent.Restore(context.Background(), store, "run", &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}})
			require.ErrorContains(t, err, "checkpoint version 2 is newer than 1")

			_, err = agent.MergeApprovalDecisions(json.RawMessage(`{"Version":2}`), nil)
			require.ErrorContains(t, err, "checkpoint version 2 is newer than 1")
		},
	)
}

func TestRestore_KeepsExtensions(t *testing.T) {
	t.Parallel()

	extensions := map[string]json.RawMessage{"notes": json.RawMessage(`{"seen":3}`)}

	// resume restores the run and, when it pauses, decides the pending
	// approval in process.
	resume := func(t *testing.T, store agent.Checkpointer, registry agent.AgentRegistry, pauses bool) {
		t.Helper()

		_, err := agent.Restore(context.Background(), store, "run", registry)
		if !pauses {
			require.NoError(t, err)

			return
		}

		var interrupted *agent.InterruptedError
		require.ErrorAs(t, err, &interrupted)

		approvals := make(map[string]agent.ApprovalResult)
		for _, tc := range interrupted.PendingApprovals {
			approvals[tc.ID] = agent.ApprovalResult{Approved: true}
		}

		_, err = agent.Resume(context.Background(), interrupted, agent.ResumeInput{Approvals: approvals}, agent.WithCheckpointer(store, "run"))
		require.NoError(t, err)
	}

	tests := []struct {
		name    string
		fixture string
		// next is the model's answer once the run goes on.
		next *llm.ChatCompletionResponse
		// pauses is whether the restore stops for an approval.
		pauses bool
	}{
		{name: "suspended", fixture: "suspended", next: llmtest.ToolCallResponse(call("tc9", "read"))},
		{name: "decided approval", fixture: "approval_decided", next: llmtest.ToolCallResponse(call("tc9", "read"))},
		{name: "approval decided in process", fixture: "approval", next: llmtest.ToolCallResponse(call("tc9", "read")), pauses: true},
		{name: "a pause after the restore", fixture: "suspended", next: llmtest.ToolCallResponse(call("tc9", "update")), pauses: true},
		{name: "a sub-agent's pause after the restore", fixture: "suspended", next: llmtest.ToolCallResponse(callWorker("tc9")), pauses: true},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				var cp agent.Checkpoint
				require.NoError(t, json.Unmarshal(storedCheckpoint(t, tt.fixture), &cp))

				cp.Extensions = extensions

				store := newMemoryCheckpointer()
				require.NoError(t, store.Save(context.Background(), "run", &cp))

				deleteTool, updateTool, readTool := tools()
				worker := newWorker(&annotatedTool{name: "risky"}, llmtest.ToolCallResponse(call("in1", "risky")), llmtest.StopResponse("Cleaned up."))
				provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{tt.next, llmtest.StopResponse("Done.")}}
				ag := agent.New(
					"assistant",
					newTestClient(provider),
					agent.WithModel("test-model"),
					agent.WithTools(deleteTool, updateTool, readTool, worker.AsTool("worker", "Cleans up")),
					agent.WithApproval(agent.ApprovalConfig{
						ShouldApproveTool: func(ctx context.Context, def llm.Tool, tc llm.ToolCall) agent.ApprovalRequirement {
							// The worker asks before its own calls.
							if def.Name == "worker" {
								return agent.ApprovalRequirement{}
							}

							return policy().ShouldApproveTool(ctx, def, tc)
						},
					}),
				)

				resume(t, store, &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag, "worker": worker}}, tt.pauses)

				saved, err := store.Load(context.Background(), "run")
				require.NoError(t, err)
				assert.Equal(t, 1, saved.Version)
				assert.Equal(t, extensions, saved.Extensions)
			},
		)
	}
}

// scribbler writes into the extensions of the checkpoints it is given: of
// each snapshot at once, and of the restored one once the run goes on.
type scribbler struct {
	agent.NoOpHooks

	mu       sync.Mutex
	restored *agent.Checkpoint
}

func (h *scribbler) OnRunRestore(_ context.Context, _ *agent.Agent, cp *agent.Checkpoint) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.restored = cp
}

func (h *scribbler) OnLLMStart(context.Context, *agent.Agent, []llm.Message) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.restored.Extensions["restored"] = json.RawMessage(`true`)
}

func (h *scribbler) OnRunSnapshot(_ context.Context, _ *agent.Agent, cp *agent.Checkpoint) {
	cp.Extensions["snapshot"] = json.RawMessage(`true`)
}

func TestRestore_CheckpointsDoNotShareExtensions(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// stops asks the run to stop and waits for the worker's run to see it.
	stops := agent.FunctionTool("stops", "Stops the run", func(ctx context.Context, _ struct{}) (agent.ToolResult, error) {
		cancel()

		select {
		case <-agent.SuspendSignalFrom(ctx).Done():
		case <-time.After(5 * time.Second):
		}

		return agent.ToolResult{Content: "stopped"}, nil
	})
	_, _, readTool := tools()
	worker := agent.New(
		"worker",
		newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("w1", "stops")), llmtest.StopResponse("Cleaned up.")}}),
		agent.WithModel("test-model"),
		agent.WithTools(stops),
	)
	outer := agent.New(
		"outer",
		newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(callWorker("o1")),
			llmtest.ToolCallResponse(call("r1", "read")),
			llmtest.StopResponse("Done."),
		}}),
		agent.WithModel("test-model"),
		agent.WithTools(worker.AsTool("worker", "Cleans up"), readTool),
	)
	store := &jsonCheckpointer{raw: map[string][]byte{}}

	_, err := outer.Run(ctx, []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

	var suspended *agent.SuspendedError
	require.ErrorAs(t, err, &suspended)

	cp, err := store.Load(context.Background(), "run")
	require.NoError(t, err)
	require.Contains(t, cp.InnerCheckpoints, "o1", "the worker suspended")

	extensions := map[string]json.RawMessage{"notes": json.RawMessage(`{"seen":3}`)}
	cp.Extensions = maps.Clone(extensions)
	require.NoError(t, store.Save(context.Background(), "run", cp))

	_, err = agent.Restore(
		context.Background(),
		store,
		"run",
		&simpleRegistry{agents: map[string]*agent.Agent{"outer": outer, "worker": worker}},
		agent.WithRunHooks(&scribbler{}),
	)
	require.NoError(t, err)

	saved, err := store.Load(context.Background(), "run")
	require.NoError(t, err)
	assert.Equal(t, extensions, saved.Extensions, "no write into a checkpoint it was given reaches a later one")
}

// suspendAfter asks the run to suspend once the model answered n times.
type suspendAfter struct {
	agent.NoOpHooks

	mu     sync.Mutex
	n      int
	cancel context.CancelFunc
}

func (h *suspendAfter) OnLLMEnd(context.Context, *agent.Agent, *llm.ChatCompletionResponse, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.n--; h.n == 0 {
		h.cancel()
	}
}

func TestRestore_KeepsTheSynthesisPhase(t *testing.T) {
	t.Parallel()

	done, err := agent.NewOutputType[struct{ Done bool }]("result")
	require.NoError(t, err)

	newAgent := func(provider *llmtest.Provider) *agent.Agent {
		return agent.New(
			"assistant",
			newTestClient(provider),
			agent.WithModel("test-model"),
			agent.WithTools(&annotatedTool{name: "read", annotations: llm.ToolAnnotations{ReadOnly: true}}),
			agent.WithOutputType(done),
		)
	}

	empty := func() *llm.ChatCompletionResponse {
		return &llm.ChatCompletionResponse{Message: llm.Message{Role: llm.RoleAssistant}, FinishReason: llm.FinishReasonStop}
	}

	// suspend runs the agent until the model answered len(responses)
	// times, then suspends it.
	suspend := func(t *testing.T, responses ...*llm.ChatCompletionResponse) *memoryCheckpointer {
		t.Helper()

		store := newMemoryCheckpointer()

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		_, err := newAgent(&llmtest.Provider{Responses: responses}).Run(
			ctx,
			[]llm.Message{userMessage("Check it")},
			agent.WithCheckpointer(store, "run"),
			agent.WithRunHooks(&suspendAfter{n: len(responses), cancel: cancel}),
		)

		var suspended *agent.SuspendedError
		require.ErrorAs(t, err, &suspended)

		return store
	}

	t.Run(
		"after the request for the output",
		func(t *testing.T) {
			t.Parallel()

			store := suspend(t, llmtest.StopResponse("It is done."))

			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse(`{"Done":true}`)}}
			result, err := agent.Restore(context.Background(), store, "run", &simpleRegistry{agents: map[string]*agent.Agent{"assistant": newAgent(provider)}})
			require.NoError(t, err)
			assert.JSONEq(t, `{"Done":true}`, result.FinalMessage().Text())

			request := provider.Requests()[0]
			assert.NotNil(t, request.ResponseFormat, "the schema is enforced")
			require.NotNil(t, request.ToolChoice)
			assert.Equal(t, llm.ToolChoiceNone, request.ToolChoice.Type)
			assert.Equal(t, 2, countRole(request.Messages, llm.RoleUser), "the input and one request for the output")
		},
	)

	t.Run(
		"at the turn limit",
		func(t *testing.T) {
			t.Parallel()

			store := suspend(t, llmtest.StopResponse("It is done."))

			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse(`{"Done":true}`)}}
			result, err := agent.Restore(
				context.Background(),
				store,
				"run",
				&simpleRegistry{agents: map[string]*agent.Agent{"assistant": newAgent(provider)}},
				agent.WithRunMaxTurns(1),
			)
			require.NoError(t, err, "the output it owes gets a last turn")
			assert.JSONEq(t, `{"Done":true}`, result.FinalMessage().Text())
			assert.Equal(t, agent.StopReasonMaxTurns, result.StopReason)
			assert.Equal(t, 1, provider.Calls())
		},
	)

	t.Run(
		"after empty answers",
		func(t *testing.T) {
			t.Parallel()

			store := suspend(t, llmtest.StopResponse("It is done."), empty())

			// One retry is left of the default two.
			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{empty(), empty(), llmtest.StopResponse(`{"Done":true}`)}}
			_, _ = agent.Restore(context.Background(), store, "run", &simpleRegistry{agents: map[string]*agent.Agent{"assistant": newAgent(provider)}})
			assert.Equal(t, 2, provider.Calls())
		},
	)
}

func countRole(messages []llm.Message, role llm.Role) int {
	n := 0

	for _, m := range messages {
		if m.Role == role {
			n++
		}
	}

	return n
}

func TestRun_HandoffLeavesTheSynthesisPhase(t *testing.T) {
	t.Parallel()

	done, err := agent.NewOutputType[struct{ Done bool }]("result")
	require.NoError(t, err)

	agents := func(provider *llmtest.Provider) *simpleRegistry {
		read := func() agent.Tool {
			return &annotatedTool{name: "read", annotations: llm.ToolAnnotations{ReadOnly: true}}
		}

		specialist := agent.New("specialist", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(read()), agent.WithOutputType(done))
		triage := agent.New(
			"triage",
			newTestClient(provider),
			agent.WithModel("test-model"),
			agent.WithTools(read()),
			agent.WithOutputType(done),
			agent.WithHandoffs(specialist),
		)

		return &simpleRegistry{agents: map[string]*agent.Agent{"triage": triage, "specialist": specialist}}
	}

	// The model hands off on the turn that asks for the output, as a
	// provider that ignores the tool choice lets it, and the run stops
	// there.
	store := newMemoryCheckpointer()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_, err = agents(&llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.StopResponse("It is done."),
			llmtest.ToolCallResponse(call("h1", "transfer_to_specialist")),
		},
	}).agents["triage"].Run(
		ctx,
		[]llm.Message{userMessage("Check it")},
		agent.WithCheckpointer(store, "run"),
		agent.WithRunHooks(&suspendAfter{n: 2, cancel: cancel}),
	)

	var suspended *agent.SuspendedError
	require.ErrorAs(t, err, &suspended)

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(call("tc1", "read")),
			llmtest.StopResponse("It is done."),
			llmtest.StopResponse(`{"Done":true}`),
		},
	}
	_, err = agent.Restore(context.Background(), store, "run", agents(provider))
	require.NoError(t, err)
	assert.Nil(t, provider.Requests()[0].ToolChoice, "the specialist explores with its tools")
}
