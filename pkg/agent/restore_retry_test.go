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
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

// failsOnce returns a tool that aborts the run the first time it is
// called, as a lost connection would, and counts its calls in runs.
func failsOnce(name string, runs *atomic.Int32) agent.Tool {
	return agent.FunctionTool(name, name, func(context.Context, struct{}) (agent.ToolResult, error) {
		if runs.Add(1) == 1 {
			return agent.ToolResult{}, &agent.AbortRunError{Err: errors.New("connection lost")}
		}

		return agent.ToolResult{Content: name + " done"}, nil
	})
}

// turnsUnsaved stores every checkpoint but a suspended one, such as the
// checkpoint after a tool turn.
type turnsUnsaved struct{ *jsonCheckpointer }

func (s turnsUnsaved) Save(ctx context.Context, runID string, cp *agent.Checkpoint) error {
	if cp.Status == agent.AgentStatusSuspended {
		return errStoreDown
	}

	return s.jsonCheckpointer.Save(ctx, runID, cp)
}

// firstCallUnsaved fails the save of the first call a restore records.
type firstCallUnsaved struct{ *jsonCheckpointer }

func (s firstCallUnsaved) Save(ctx context.Context, runID string, cp *agent.Checkpoint) error {
	if cp.Status == agent.AgentStatusAwaitingApproval && len(cp.CompletedCalls) == 1 {
		return errStoreDown
	}

	return s.jsonCheckpointer.Save(ctx, runID, cp)
}

// liveOnly refuses a save on a canceled context, as a database driver
// does, and counts the refusals.
type liveOnly struct {
	*jsonCheckpointer
	refused atomic.Int32
}

func (s *liveOnly) Save(ctx context.Context, runID string, cp *agent.Checkpoint) error {
	if err := ctx.Err(); err != nil {
		s.refused.Add(1)

		return err
	}

	return s.jsonCheckpointer.Save(ctx, runID, cp)
}

func newJSONCheckpointer() *jsonCheckpointer {
	return &jsonCheckpointer{raw: map[string][]byte{}}
}

func TestRestore_RetriedApprovalSkipsCallsThatRan(t *testing.T) {
	t.Parallel()

	t.Run(
		"the run's own calls",
		func(t *testing.T) {
			t.Parallel()

			create := &annotatedTool{name: "create"}

			var links atomic.Int32

			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{
				llmtest.ToolCallResponse(call("c1", "create"), call("l1", "link")),
				llmtest.StopResponse("Created and linked."),
			}}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(create, failsOnce("link", &links)),
				agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"create", "link"}}),
			)
			registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}}
			store := newJSONCheckpointer()

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			approve(t, store, "run", "c1", "l1")

			_, err = agent.Restore(context.Background(), store, "run", registry)

			var aborted *agent.AbortRunError
			require.ErrorAs(t, err, &aborted)

			cp, err := store.Load(context.Background(), "run")
			require.NoError(t, err)
			assert.Equal(t, agent.AgentStatusAwaitingApproval, cp.Status, "the decisions still stand")
			require.Len(t, cp.CompletedCalls, 1)
			assert.Equal(t, "c1", cp.CompletedCalls[0].ToolCallID)

			result, err := agent.Restore(context.Background(), store, "run", registry)
			require.NoError(t, err)
			assert.Equal(t, "Created and linked.", result.FinalMessage().Text())
			assert.EqualValues(t, 1, create.runs.Load(), "the call that ran is not run again")
			assert.EqualValues(t, 2, links.Load())
			assert.Equal(t, "create done", toolResultText(t, provider.Requests()[1], "c1"))
		},
	)

	t.Run(
		"a stored checkpoint from before versions",
		func(t *testing.T) {
			t.Parallel()

			deleteTool, updateTool, readTool := tools()

			// The model fails once the approved call ran, before the turn
			// is saved.
			provider := &llmtest.Provider{
				Errors:    []error{errors.New("model unavailable")},
				Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Tidied.")},
			}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(deleteTool, updateTool, readTool),
				agent.WithApproval(policy()),
			)
			registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}}
			store := turnsUnsaved{&jsonCheckpointer{raw: map[string][]byte{"run": storedCheckpoint(t, "approval_decided")}}}

			_, err := agent.Restore(context.Background(), store, "run", registry)
			require.ErrorContains(t, err, "model unavailable")

			cp, err := store.Load(context.Background(), "run")
			require.NoError(t, err)
			assert.Equal(t, 1, cp.Version, "saved in this engine's format")
			require.Len(t, cp.CompletedCalls, 1, "the denied call never ran")
			assert.Equal(t, "tc1", cp.CompletedCalls[0].ToolCallID)

			result, err := agent.Restore(context.Background(), store, "run", registry)
			require.NoError(t, err)
			assert.Equal(t, "Tidied.", result.FinalMessage().Text())
			assert.EqualValues(t, 1, updateTool.runs.Load(), "the call that ran is not run again")
			assert.Equal(t, refusal, toolResultText(t, provider.Requests()[1], "tc2"))
		},
	)

	t.Run(
		"a sub-agent's calls",
		func(t *testing.T) {
			t.Parallel()

			risky := &annotatedTool{name: "risky"}

			var links atomic.Int32

			worker := agent.New(
				"worker",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("in1", "risky"), call("in2", "link")),
					llmtest.StopResponse("Cleaned up."),
				}}),
				agent.WithModel("test-model"),
				agent.WithTools(risky, failsOnce("link", &links)),
				agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky", "link"}}),
			)
			outer := outerAgent("assistant", worker.AsTool("worker", "Cleans up"), "worker")
			registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": worker}}
			store := newJSONCheckpointer()

			_, err := outer.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			approve(t, store, "run", "in1", "in2")

			_, err = agent.Restore(context.Background(), store, "run", registry)

			var aborted *agent.AbortRunError
			require.ErrorAs(t, err, &aborted)

			cp, err := store.Load(context.Background(), "run")
			require.NoError(t, err)
			require.Len(t, cp.InnerCheckpoints["assistant-call"].CompletedCalls, 1)
			assert.Equal(t, "in1", cp.InnerCheckpoints["assistant-call"].CompletedCalls[0].ToolCallID)

			result, err := agent.Restore(context.Background(), store, "run", registry)
			require.NoError(t, err)
			assert.Equal(t, "Done.", result.FinalMessage().Text())
			assert.EqualValues(t, 1, risky.runs.Load(), "the call that ran is not run again")
			assert.EqualValues(t, 2, links.Load())
		},
	)

	t.Run(
		"a sub-agent that finished",
		func(t *testing.T) {
			t.Parallel()

			risky := &annotatedTool{name: "risky"}
			workerProvider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{
				llmtest.ToolCallResponse(call("in1", "risky")),
				llmtest.StopResponse("Cleaned up."),
			}}
			worker := agent.New(
				"worker",
				newTestClient(workerProvider),
				agent.WithModel("test-model"),
				agent.WithTools(risky),
				agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky"}}),
			)

			// The outer model fails once the sub-agent is done, before the
			// turn is saved.
			provider := &llmtest.Provider{
				Errors: []error{nil, errors.New("model unavailable")},
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(callWorker("o1")),
					llmtest.StopResponse("Done."),
				},
			}
			outer := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(worker.AsTool("worker", "Cleans up")))
			registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": worker}}
			store := turnsUnsaved{newJSONCheckpointer()}

			_, err := outer.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			approve(t, store, "run", "in1")

			_, err = agent.Restore(context.Background(), store, "run", registry)
			require.ErrorContains(t, err, "model unavailable")

			result, err := agent.Restore(context.Background(), store, "run", registry)
			require.NoError(t, err)
			assert.Equal(t, "Done.", result.FinalMessage().Text())
			assert.Equal(t, 2, workerProvider.Calls(), "the sub-agent is not resumed again")
			assert.Equal(t, "Cleaned up.", toolResultText(t, provider.Requests()[2], "o1"))
		},
	)

	t.Run(
		"calls before a handoff",
		func(t *testing.T) {
			t.Parallel()

			create := &annotatedTool{name: "create"}
			billing := agent.New("billing", newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Billed.")}}), agent.WithModel("test-model"))

			// The handoff fails once, after the call before it ran.
			var handoffs atomic.Int32

			ag := agent.New(
				"assistant",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("c1", "create"), call("h1", "transfer_to_billing")),
				}}),
				agent.WithModel("test-model"),
				agent.WithTools(create),
				agent.WithHandoffConfigs(agent.HandoffTo(billing, agent.WithOnHandoff(func(context.Context) error {
					if handoffs.Add(1) == 1 {
						return errors.New("billing unavailable")
					}

					return nil
				}))),
				agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"create"}}),
			)
			registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag, "billing": billing}}
			store := newJSONCheckpointer()

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			approve(t, store, "run", "c1")

			_, err = agent.Restore(context.Background(), store, "run", registry)
			require.ErrorContains(t, err, "billing unavailable")

			result, err := agent.Restore(context.Background(), store, "run", registry)
			require.NoError(t, err)
			assert.Equal(t, "Billed.", result.FinalMessage().Text())
			assert.EqualValues(t, 1, create.runs.Load(), "the call that ran is not run again")
		},
	)

	t.Run(
		"a call whose save failed",
		func(t *testing.T) {
			t.Parallel()

			create := &annotatedTool{name: "create"}
			billing := agent.New("billing", newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Billed.")}}), agent.WithModel("test-model"))

			var handoffs atomic.Int32

			// The calls before a handoff run one at a time, and the handoff
			// fails once.
			ag := agent.New(
				"assistant",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("c1", "create"), call("c2", "create"), call("h1", "transfer_to_billing")),
				}}),
				agent.WithModel("test-model"),
				agent.WithTools(create),
				agent.WithHandoffConfigs(agent.HandoffTo(billing, agent.WithOnHandoff(func(context.Context) error {
					if handoffs.Add(1) == 1 {
						return errors.New("billing unavailable")
					}

					return nil
				}))),
				agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"create"}}),
			)
			registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag, "billing": billing}}
			store := firstCallUnsaved{newJSONCheckpointer()}

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			approve(t, store, "run", "c1", "c2")

			_, err = agent.Restore(context.Background(), store, "run", registry)
			require.ErrorContains(t, err, "billing unavailable")

			cp, err := store.Load(context.Background(), "run")
			require.NoError(t, err)
			assert.Len(t, cp.CompletedCalls, 2, "the next save holds the call whose save failed")

			_, err = agent.Restore(context.Background(), store, "run", registry)
			require.NoError(t, err)
			assert.EqualValues(t, 2, create.runs.Load(), "each call ran once")
		},
	)

	t.Run(
		"a call that ends as the run is asked to stop",
		func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			stops := agent.FunctionTool("stops", "Stops the run", func(context.Context, struct{}) (agent.ToolResult, error) {
				cancel()

				return agent.ToolResult{Content: "stopped"}, nil
			})
			ag := agent.New(
				"assistant",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("s1", "stops"))}}),
				agent.WithModel("test-model"),
				agent.WithTools(stops),
				agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"stops"}}),
			)
			store := &liveOnly{jsonCheckpointer: newJSONCheckpointer()}

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			approve(t, store, "run", "s1")

			_, err = agent.Restore(ctx, store, "run", &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}})

			var suspended *agent.SuspendedError
			require.ErrorAs(t, err, &suspended)
			assert.Zero(t, store.refused.Load(), "the call's result is saved")
		},
	)
}

func TestRestore_UnsavedProgressDoesNotStopTheRun(t *testing.T) {
	t.Parallel()

	create := &annotatedTool{name: "create"}
	ag := agent.New(
		"assistant",
		newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(call("c1", "create")),
			llmtest.StopResponse("Created."),
		}}),
		agent.WithModel("test-model"),
		agent.WithTools(create),
		agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"create"}}),
	)
	store := newJSONCheckpointer()

	_, err := ag.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	approve(t, store, "run", "c1")

	// Only the decided approval loads: every save fails.
	log := newEventLog()
	result, err := agent.Restore(context.Background(), readOnly{store}, "run", &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}}, agent.WithRunHooks(log))
	require.NoError(t, err)
	assert.Equal(t, "Created.", result.FinalMessage().Text())
	assert.NotContains(t, log.all(), "snapshot assistant", "a checkpoint that was not saved is not reported")
}

// readOnly loads checkpoints and saves none.
type readOnly struct{ agent.Checkpointer }

func (readOnly) Save(context.Context, string, *agent.Checkpoint) error { return errStoreDown }

// keepsCheckpoints reads each checkpoint it is given once the hook has
// returned, as a hook that stores it elsewhere would.
type keepsCheckpoints struct {
	agent.NoOpHooks

	wg sync.WaitGroup
}

func (h *keepsCheckpoints) OnRunRestore(_ context.Context, _ *agent.Agent, cp *agent.Checkpoint) {
	h.wg.Go(func() { _, _ = json.Marshal(cp) })
}

func (h *keepsCheckpoints) OnRunSnapshot(_ context.Context, _ *agent.Agent, cp *agent.Checkpoint) {
	h.wg.Go(func() { _, _ = json.Marshal(cp) })
}

func TestRestore_SavesLeaveTheHooksCheckpointsAlone(t *testing.T) {
	t.Parallel()

	ag := agent.New(
		"assistant",
		newTestClient(&llmtest.Provider{
			Responses: []*llm.ChatCompletionResponse{
				llmtest.ToolCallResponse(call("a1", "a"), call("b1", "b"), call("c1", "c")),
				llmtest.StopResponse("Done."),
			},
		}),
		agent.WithModel("test-model"),
		agent.WithTools(&annotatedTool{name: "a"}, &annotatedTool{name: "b"}, &annotatedTool{name: "c"}),
		agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"a", "b", "c"}}),
	)
	store := newJSONCheckpointer()

	_, err := ag.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	approve(t, store, "run", "a1", "b1", "c1")

	hooks := &keepsCheckpoints{}
	_, err = agent.Restore(context.Background(), store, "run", &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}}, agent.WithRunHooks(hooks))
	require.NoError(t, err)

	hooks.wg.Wait()
}
