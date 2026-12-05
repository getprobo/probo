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
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

// eventLog records hook calls as "<prefix><event> <agent or tool>". Tools
// of one batch run concurrently, so it locks.
type eventLog struct {
	agent.NoOpHooks

	prefix string
	mu     *sync.Mutex
	events *[]string
}

func newEventLog() *eventLog {
	return &eventLog{mu: &sync.Mutex{}, events: &[]string{}}
}

// as returns a hook writing to the same log with prefix.
func (l *eventLog) as(prefix string) *eventLog {
	return &eventLog{prefix: prefix, mu: l.mu, events: l.events}
}

func (l *eventLog) add(event string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	*l.events = append(*l.events, l.prefix+event)
}

func (l *eventLog) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()

	return append([]string(nil), *l.events...)
}

func (l *eventLog) OnRunStart(_ context.Context, a *agent.Agent, _ []llm.Message) {
	l.add("start " + a.Name())
}

func (l *eventLog) OnRunEnd(_ context.Context, a *agent.Agent, _ *agent.Result, _ error) {
	l.add("end " + a.Name())
}

func (l *eventLog) OnRunRestore(_ context.Context, a *agent.Agent, _ *agent.Checkpoint) {
	l.add("restore " + a.Name())
}

func (l *eventLog) OnRunSnapshot(_ context.Context, a *agent.Agent, _ *agent.Checkpoint) {
	l.add("snapshot " + a.Name())
}

func (l *eventLog) OnLLMStart(_ context.Context, a *agent.Agent, _ []llm.Message) {
	l.add("llm " + a.Name())
}

func (l *eventLog) OnToolStart(_ context.Context, _ *agent.Agent, tool agent.Tool, _ string) {
	l.add("tool " + tool.Name())
}

func (l *eventLog) OnHandoff(_ context.Context, from *agent.Agent, to *agent.Agent) {
	l.add("handoff " + from.Name() + ">" + to.Name())
}

func TestWithRunHooks_FollowTheRunThroughAHandoff(t *testing.T) {
	t.Parallel()

	log := newEventLog()
	client := newTestClient(
		&llmtest.Provider{
			Responses: []*llm.ChatCompletionResponse{
				llmtest.ToolCallResponse(call("t1", "transfer_to_billing")),
				llmtest.ToolCallResponse(call("t2", "read")),
				llmtest.StopResponse("Done."),
			},
		},
	)
	_, _, read := tools()
	billing := agent.New("billing", client, agent.WithModel("test-model"), agent.WithTools(read))
	triage := agent.New(
		"triage",
		client,
		agent.WithModel("test-model"),
		agent.WithHandoffs(billing),
		agent.WithHooks(log.as("agent: ")),
	)

	result, err := triage.Run(
		context.Background(),
		[]llm.Message{userMessage("invoice?")},
		agent.WithRunHooks(log.as("run: ")),
	)
	require.NoError(t, err)
	assert.Equal(t, "billing", result.LastAgent.Name())

	// The agent's own hooks fire first, and stop at the handoff.
	assert.Equal(
		t,
		[]string{
			"agent: start triage", "run: start triage",
			"agent: llm triage", "run: llm triage",
			"agent: handoff triage>billing", "run: handoff triage>billing",
			"run: llm billing",
			"run: tool read",
			"run: llm billing",
			"run: end billing",
		},
		log.all(),
	)
}

func TestWithRunHooks_StayOutOfSubAgents(t *testing.T) {
	t.Parallel()

	log := newEventLog()
	_, _, read := tools()
	inner := agent.New(
		"worker",
		newTestClient(
			&llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("in1", "read")),
					llmtest.StopResponse("inner done"),
				},
			},
		),
		agent.WithModel("test-model"),
		agent.WithTools(read),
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
		agent.WithRunHooks(log),
	)
	require.NoError(t, err)

	assert.Equal(
		t,
		[]string{"start assistant", "llm assistant", "tool worker", "llm assistant", "end assistant"},
		log.all(),
	)
}

func TestWithRunHooks_GivenAgainOnResumeAndRestore(t *testing.T) {
	t.Parallel()

	// The approved call ends its run, so each path shows the same events.
	resumed := []string{"start assistant", "tool risky", "llm assistant", "end assistant"}

	newAssistant := func(risky *annotatedTool) *agent.Agent {
		return agent.New(
			"assistant",
			newTestClient(
				&llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{
						llmtest.ToolCallResponse(call("t1", "risky")),
						llmtest.StopResponse("Done."),
					},
				},
			),
			agent.WithModel("test-model"),
			agent.WithTools(risky),
			agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky"}}),
		)
	}

	t.Run(
		"resume",
		func(t *testing.T) {
			t.Parallel()

			first, second := newEventLog(), newEventLog()
			ag := newAssistant(&annotatedTool{name: "risky"})

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithRunHooks(first))

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			_, err = agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"t1": {Approved: true}}},
				agent.WithRunHooks(second),
			)
			require.NoError(t, err)

			assert.Equal(t, []string{"start assistant", "llm assistant", "end assistant"}, first.all(), "the first run's hooks are not kept")
			assert.Equal(t, resumed, second.all())
		},
	)

	t.Run(
		"restore after approval",
		func(t *testing.T) {
			t.Parallel()

			log := newEventLog()
			store := newMemoryCheckpointer()
			ag := newAssistant(&annotatedTool{name: "risky"})

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithCheckpointer(store, "run-1"))

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			approve(t, store, "run-1", "t1")

			_, err = agent.Restore(
				context.Background(),
				store,
				"run-1",
				&simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}},
				agent.WithRunHooks(log),
			)
			require.NoError(t, err)

			assert.Equal(
				t,
				// The call is saved as it ends, then the turn.
				[]string{"restore assistant", "start assistant", "tool risky", "snapshot assistant", "snapshot assistant", "llm assistant", "end assistant"},
				log.all(),
			)
		},
	)

	t.Run(
		"restore after a sub-agent's approval",
		func(t *testing.T) {
			t.Parallel()

			log := newEventLog()
			store := newMemoryCheckpointer()
			inner := newWorker(
				&annotatedTool{name: "risky"},
				llmtest.ToolCallResponse(call("in1", "risky")),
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

			_, err := outer.Run(context.Background(), []llm.Message{userMessage("Clean up")}, agent.WithCheckpointer(store, "run-1"))

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			approve(t, store, "run-1", "in1")

			result, err := agent.Restore(
				context.Background(),
				store,
				"run-1",
				&simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": inner}},
				agent.WithRunHooks(log),
			)
			require.NoError(t, err)
			assert.Equal(t, "outer done", result.FinalMessage().Text())

			assert.Equal(
				t,
				// The sub-agent's call is saved, then the outer call, then the turn.
				[]string{"restore assistant", "start assistant", "tool worker", "snapshot assistant", "snapshot assistant", "snapshot assistant", "llm assistant", "end assistant"},
				log.all(),
			)
		},
	)

	t.Run(
		"restore of a suspended sub-agent",
		func(t *testing.T) {
			t.Parallel()

			log := newEventLog()
			store := newMemoryCheckpointer()
			inner := newWorker(&annotatedTool{name: "risky"}, llmtest.StopResponse("inner done"))
			outer := agent.New(
				"assistant",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("outer done")}}),
				agent.WithModel("test-model"),
				agent.WithTools(inner.AsTool("worker", "Cleans up")),
			)

			require.NoError(
				t,
				store.Save(
					context.Background(),
					"run-1",
					&agent.Checkpoint{
						Status:    agent.AgentStatusSuspended,
						AgentName: "assistant",
						Messages: []llm.Message{
							userMessage("Clean up"),
							{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{callWorker("o1")}},
						},
						Turns:        1,
						AllToolCalls: []llm.ToolCall{callWorker("o1")},
						InnerCheckpoints: map[string]*agent.Checkpoint{
							"o1": {
								Status:    agent.AgentStatusSuspended,
								AgentName: "worker",
								Messages:  []llm.Message{userMessage("clean up")},
							},
						},
					},
				),
			)

			result, err := agent.Restore(
				context.Background(),
				store,
				"run-1",
				&simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": inner}},
				agent.WithRunHooks(log),
			)
			require.NoError(t, err)
			assert.Equal(t, "outer done", result.FinalMessage().Text())

			assert.Equal(t, []string{"restore assistant", "start assistant", "llm assistant", "end assistant"}, log.all())
		},
	)

	t.Run(
		"restore of a sub-agent that suspends again",
		func(t *testing.T) {
			t.Parallel()

			log := newEventLog()
			store := newMemoryCheckpointer()
			inner := newWorker(&annotatedTool{name: "risky"}, llmtest.StopResponse("inner done"))
			outer := agent.New(
				"assistant",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("outer done")}}),
				agent.WithModel("test-model"),
				agent.WithTools(inner.AsTool("worker", "Cleans up")),
			)

			require.NoError(
				t,
				store.Save(
					context.Background(),
					"run-1",
					&agent.Checkpoint{
						Status:    agent.AgentStatusSuspended,
						AgentName: "assistant",
						Messages: []llm.Message{
							userMessage("Clean up"),
							{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{callWorker("o1")}},
						},
						Turns:        1,
						AllToolCalls: []llm.ToolCall{callWorker("o1")},
						InnerCheckpoints: map[string]*agent.Checkpoint{
							"o1": {
								Status:    agent.AgentStatusSuspended,
								AgentName: "worker",
								Messages:  []llm.Message{userMessage("clean up")},
							},
						},
					},
				),
			)

			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			_, err := agent.Restore(
				ctx,
				store,
				"run-1",
				&simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": inner}},
				agent.WithRunHooks(log),
			)

			var suspended *agent.SuspendedError
			require.ErrorAs(t, err, &suspended)

			assert.Equal(t, []string{"restore assistant", "snapshot assistant"}, log.all())
		},
	)
}

func TestRestore_SavesToItsStoreWhateverTheOptions(t *testing.T) {
	t.Parallel()

	store, other := newMemoryCheckpointer(), newMemoryCheckpointer()
	_, _, read := tools()
	ag := agent.New(
		"assistant",
		newTestClient(
			&llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(call("t1", "read")),
					llmtest.StopResponse("Done."),
				},
			},
		),
		agent.WithModel("test-model"),
		agent.WithTools(read),
	)

	require.NoError(
		t,
		store.Save(
			context.Background(),
			"run-1",
			&agent.Checkpoint{Status: agent.AgentStatusSuspended, AgentName: "assistant", Messages: []llm.Message{userMessage("go")}},
		),
	)

	_, err := agent.Restore(
		context.Background(),
		store,
		"run-1",
		&simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}},
		agent.WithCheckpointer(other, "elsewhere"),
	)
	require.NoError(t, err)

	cp, err := store.Load(context.Background(), "run-1")
	require.NoError(t, err)
	assert.Equal(t, 1, cp.Turns, "the tool turn saved its progress to the restored run")

	cp, err = other.Load(context.Background(), "elsewhere")
	require.NoError(t, err)
	assert.Nil(t, cp)
}

func TestRunTyped_TakesRunOptions(t *testing.T) {
	t.Parallel()

	type answer struct {
		Name string `json:"name"`
	}

	log := newEventLog()
	ag := agent.New(
		"assistant",
		newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse(`{"name":"Acme"}`)}}),
		agent.WithModel("test-model"),
	)

	result, err := agent.RunTyped[answer](context.Background(), ag, []llm.Message{userMessage("who?")}, agent.WithRunHooks(log))
	require.NoError(t, err)
	assert.Equal(t, "Acme", result.Output.Name)
	assert.Equal(t, []string{"start assistant", "llm assistant", "end assistant"}, log.all())
}
