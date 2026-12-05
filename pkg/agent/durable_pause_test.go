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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

var errStoreDown = errors.New("store down")

// downStore keeps nothing and fails every save.
type downStore struct{}

func (downStore) Save(context.Context, string, *agent.Checkpoint) error { return errStoreDown }

func (downStore) Load(context.Context, string) (*agent.Checkpoint, error) { return nil, nil }

// outerAgent returns an agent whose model calls tool once, then answers.
func outerAgent(name string, tool agent.Tool, toolName string) *agent.Agent {
	return agent.New(
		name,
		newTestClient(&llmtest.Provider{
			Responses: []*llm.ChatCompletionResponse{
				llmtest.ToolCallResponse(llm.ToolCall{ID: name + "-call", Function: llm.FunctionCall{Name: toolName, Arguments: `{"input":"go"}`}}),
				llmtest.StopResponse("Done."),
			},
		}),
		agent.WithModel("test-model"),
		agent.WithTools(tool),
	)
}

func TestRun_UnsavedPauseFails(t *testing.T) {
	t.Parallel()

	// stops asks the run to stop and returns once its run sees it, so a
	// sub-agent that calls it suspends.
	stops := func(cancel context.CancelFunc) agent.Tool {
		return agent.FunctionTool("stops", "Stops the run", func(ctx context.Context, _ struct{}) (agent.ToolResult, error) {
			cancel()
			<-agent.SuspendSignalFrom(ctx).Done()

			return agent.ToolResult{Content: "stopped"}, nil
		})
	}

	tests := []struct {
		name string
		run  func(ctx context.Context, cancel context.CancelFunc, store agent.Checkpointer) error
		want string
	}{
		{
			name: "approval",
			run: func(ctx context.Context, _ context.CancelFunc, store agent.Checkpointer) error {
				ag := newWorker(&annotatedTool{name: "risky"}, llmtest.ToolCallResponse(call("in1", "risky")))
				_, err := ag.Run(ctx, []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

				return err
			},
			want: "cannot save approval checkpoint",
		},
		{
			name: "a sub-agent's approval",
			run: func(ctx context.Context, _ context.CancelFunc, store agent.Checkpointer) error {
				worker := newWorker(&annotatedTool{name: "risky"}, llmtest.ToolCallResponse(call("in1", "risky")))
				_, err := outerAgent("outer", worker.AsTool("worker", "Works"), "worker").Run(ctx, []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

				return err
			},
			want: "cannot save approval checkpoint",
		},
		{
			name: "suspension",
			run: func(ctx context.Context, cancel context.CancelFunc, store agent.Checkpointer) error {
				cancel()

				ag := agent.New("assistant", newTestClient(&llmtest.Provider{}), agent.WithModel("test-model"))
				_, err := ag.Run(ctx, []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

				return err
			},
			want: "cannot save suspension checkpoint",
		},
		{
			name: "a sub-agent's suspension",
			run: func(ctx context.Context, cancel context.CancelFunc, store agent.Checkpointer) error {
				worker := agent.New(
					"worker",
					newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("w1", "stops"))}}),
					agent.WithModel("test-model"),
					agent.WithTools(stops(cancel)),
				)
				_, err := outerAgent("outer", worker.AsTool("worker", "Works"), "worker").Run(ctx, []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

				return err
			},
			want: "cannot save suspension checkpoint",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()

				err := tt.run(ctx, cancel, downStore{})
				require.ErrorIs(t, err, errStoreDown)
				require.ErrorContains(t, err, tt.want)

				_, paused := errors.AsType[*agent.InterruptedError](err)
				_, suspended := errors.AsType[*agent.SuspendedError](err)
				assert.False(t, paused || suspended, "a pause nobody can resume is a failure")
			},
		)
	}

	t.Run(
		"without a store, a suspension keeps its checkpoint",
		func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			ag := agent.New("assistant", newTestClient(&llmtest.Provider{}), agent.WithModel("test-model"))
			_, err := ag.Run(ctx, []llm.Message{userMessage("go")})

			var suspended *agent.SuspendedError
			require.ErrorAs(t, err, &suspended)
			assert.NotNil(t, suspended.Checkpoint)
		},
	)
}

func TestRun_ApprovalTwoSubAgentsDeep(t *testing.T) {
	t.Parallel()

	newOuter := func() *agent.Agent {
		worker := newWorker(&annotatedTool{name: "risky"}, llmtest.ToolCallResponse(call("in1", "risky")))
		middle := outerAgent("middle", worker.AsTool("worker", "Works"), "worker")

		return outerAgent("outer", middle.AsTool("middle", "Delegates"), "middle")
	}

	t.Run(
		"fails with a store, which could not resume it",
		func(t *testing.T) {
			t.Parallel()

			store := newMemoryCheckpointer()
			_, err := newOuter().Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))
			require.ErrorContains(t, err, "cannot save an approval more than one sub-agent deep")

			_, paused := errors.AsType[*agent.InterruptedError](err)
			assert.False(t, paused)
		},
	)

	t.Run(
		"pauses without one",
		func(t *testing.T) {
			t.Parallel()

			_, err := newOuter().Run(context.Background(), []llm.Message{userMessage("go")})

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)
		},
	)
}

func TestRun_SubAgentApprovalKeepsItsCheckpoint(t *testing.T) {
	t.Parallel()

	worker := agent.New(
		"worker",
		newTestClient(&llmtest.Provider{
			Responses: []*llm.ChatCompletionResponse{
				llmtest.ToolCallResponse(call("in1", "risky")),
				llmtest.ToolCallResponse(call("in2", "risky")),
				llmtest.StopResponse("Cleaned up."),
			},
		}),
		agent.WithModel("test-model"),
		agent.WithMaxTurns(3),
		agent.WithTools(&annotatedTool{name: "risky"}),
		agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky"}}),
	)
	outer := outerAgent("assistant", worker.AsTool("worker", "Cleans up"), "worker")
	registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": worker}}
	store := newMemoryCheckpointer()

	_, err := outer.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	cp, err := store.Load(context.Background(), "run")
	require.NoError(t, err)

	inner := cp.InnerCheckpoints["assistant-call"]
	assert.Equal(t, 3, inner.Config.MaxTurns, "the sub-agent keeps its turn limit")
	assert.True(t, inner.ToolUsedInRun)

	// A feature's state, saved with the sub-agent, outlives its next pause.
	extensions := map[string]json.RawMessage{"notes": json.RawMessage(`{"seen":3}`)}
	inner.Extensions = extensions

	require.NoError(t, store.Save(context.Background(), "run", cp))

	approve(t, store, "run", "in1")

	_, err = agent.Restore(context.Background(), store, "run", registry)
	require.ErrorAs(t, err, &interrupted)

	cp, err = store.Load(context.Background(), "run")
	require.NoError(t, err)
	assert.Equal(t, "in2", cp.PendingApprovals[0].ID)
	assert.Equal(t, extensions, cp.InnerCheckpoints["assistant-call"].Extensions)
}

func TestRun_StopBeforeAHandoff(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// stops asks the run to stop, then gives the stop a moment to reach
	// the sub-agent running it. It must not: a sub-agent in a batch with a
	// handoff finishes, so the wait ends on the timer.
	stops := agent.FunctionTool("stops", "Stops the run", func(ctx context.Context, _ struct{}) (agent.ToolResult, error) {
		cancel()

		select {
		case <-agent.SuspendSignalFrom(ctx).Done():
		case <-time.After(100 * time.Millisecond):
		}

		return agent.ToolResult{Content: "stopped"}, nil
	})
	workerProvider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("w1", "stops")), llmtest.StopResponse("Cleaned up.")}}
	worker := agent.New("worker", newTestClient(workerProvider), agent.WithModel("test-model"), agent.WithTools(stops))
	billing := agent.New("billing", newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Billed.")}}), agent.WithModel("test-model"))
	router := agent.New(
		"router",
		newTestClient(&llmtest.Provider{
			Responses: []*llm.ChatCompletionResponse{
				llmtest.ToolCallResponse(callWorker("o1"), call("h1", "transfer_to_billing")),
			},
		}),
		agent.WithModel("test-model"),
		agent.WithTools(worker.AsTool("worker", "Cleans up")),
		agent.WithHandoffs(billing),
	)
	store := newMemoryCheckpointer()

	_, err := router.Run(ctx, []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run"))

	var suspended *agent.SuspendedError
	require.ErrorAs(t, err, &suspended)

	cp, err := store.Load(context.Background(), "run")
	require.NoError(t, err)
	assert.Equal(t, "billing", cp.AgentName, "the run suspends after the handoff")

	result, err := agent.Restore(
		context.Background(),
		store,
		"run",
		&simpleRegistry{agents: map[string]*agent.Agent{"router": router, "worker": worker, "billing": billing}},
	)
	require.NoError(t, err)
	assert.Equal(t, "Billed.", result.FinalMessage().Text())
	assert.Equal(t, 2, workerProvider.Calls(), "the sub-agent finished once")
}
