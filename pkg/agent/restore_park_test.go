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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

// suspendedAt returns the checkpoint of a run suspended while the
// sub-agent each call asked was running, from its start. The sub-agent of
// a call to "ask_x" is named x.
func suspendedAt(calls ...llm.ToolCall) *agent.Checkpoint {
	cp := &agent.Checkpoint{
		Status:           agent.AgentStatusSuspended,
		AgentName:        "assistant",
		Messages:         []llm.Message{userMessage("go"), {Role: llm.RoleAssistant, ToolCalls: calls}},
		Turns:            1,
		AllToolCalls:     calls,
		InnerCheckpoints: make(map[string]*agent.Checkpoint, len(calls)),
	}

	for _, tc := range calls {
		cp.InnerCheckpoints[tc.ID] = &agent.Checkpoint{
			Status:    agent.AgentStatusSuspended,
			AgentName: strings.TrimPrefix(tc.Function.Name, "ask_"),
			Messages:  []llm.Message{userMessage("go")},
		}
	}

	return cp
}

func askCall(id, tool string) llm.ToolCall {
	return llm.ToolCall{ID: id, Function: llm.FunctionCall{Name: tool, Arguments: `{"input":"go"}`}}
}

func TestRestore_SubAgentPausedForApprovalParks(t *testing.T) {
	t.Parallel()

	risky := &annotatedTool{name: "risky"}
	worker := newWorker(risky, llmtest.ToolCallResponse(call("in1", "risky")), llmtest.StopResponse("Cleaned up."))
	provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Done.")}}
	outer := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(worker.AsTool("worker", "Cleans up")))
	registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": worker}}

	// The sub-agent was saved with its turn limit and a feature's state.
	extensions := map[string]json.RawMessage{"notes": json.RawMessage(`{"seen":3}`)}
	suspended := suspendedAt(askCall("o1", "worker"))
	suspended.InnerCheckpoints["o1"].Config.MaxTurns = 4
	suspended.InnerCheckpoints["o1"].Extensions = extensions

	store := newMemoryCheckpointer()
	require.NoError(t, store.Save(context.Background(), "run", suspended))

	_, err := agent.Restore(context.Background(), store, "run", registry)

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)
	assert.Equal(t, "in1", interrupted.PendingApprovals[0].ID)

	cp, err := store.Load(context.Background(), "run")
	require.NoError(t, err)
	assert.Equal(t, agent.AgentStatusAwaitingApproval, cp.Status, "the run waits on the approval")

	inner := cp.InnerCheckpoints["o1"]
	assert.Equal(t, agent.AgentStatusAwaitingApproval, inner.Status)
	assert.Equal(t, 4, inner.Config.MaxTurns, "the sub-agent keeps its turn limit")
	assert.Equal(t, extensions, inner.Extensions)

	raw, err := json.Marshal(cp)
	require.NoError(t, err)

	_, err = agent.MergeApprovalDecisions(raw, map[string]agent.ApprovalResult{"in1": {Approved: true}})
	require.NoError(t, err, "a decision can be merged")

	approve(t, store, "run", "in1")

	result, err := agent.Restore(context.Background(), store, "run", registry)
	require.NoError(t, err)
	assert.Equal(t, "Done.", result.FinalMessage().Text())
	assert.EqualValues(t, 1, risky.runs.Load())
	assert.Equal(t, "Cleaned up.", toolResultText(t, provider.Requests()[0], "o1"))
}

func TestRestore_TwoSubAgentsPause(t *testing.T) {
	t.Parallel()

	worker := func(name, id string) *agent.Agent {
		return agent.New(
			name,
			newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call(id, "risky")), llmtest.StopResponse(name + " is done.")}}),
			agent.WithModel("test-model"),
			agent.WithTools(&annotatedTool{name: "risky"}),
			agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky"}}),
		)
	}

	a, b := worker("a", "a1"), worker("b", "b1")
	provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Done.")}}
	outer := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(a.AsTool("ask_a", "A"), b.AsTool("ask_b", "B")))
	registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "a": a, "b": b}}

	store := newMemoryCheckpointer()
	require.NoError(t, store.Save(context.Background(), "run", suspendedAt(askCall("oa", "ask_a"), askCall("ob", "ask_b"))))

	_, err := agent.Restore(context.Background(), store, "run", registry)

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)
	assert.Equal(t, "a1", interrupted.PendingApprovals[0].ID, "the run waits on the first")

	approve(t, store, "run", "a1")

	result, err := agent.Restore(context.Background(), store, "run", registry)
	require.NoError(t, err)
	assert.Equal(t, "Done.", result.FinalMessage().Text())
	assert.Equal(t, "a is done.", toolResultText(t, provider.Requests()[0], "oa"))
	assert.Contains(t, toolResultText(t, provider.Requests()[0], "ob"), "Error: ", "the second is answered as Run answers it")
}

// answers closes answered once its model has answered.
type answers struct {
	*llmtest.Provider

	once     sync.Once
	answered chan struct{}
}

func (p *answers) ChatCompletion(ctx context.Context, req *llm.ChatCompletionRequest) (*llm.ChatCompletionResponse, error) {
	defer p.once.Do(func() { close(p.answered) })

	return p.Provider.ChatCompletion(ctx, req)
}

// waits holds its model's answers until ready closes.
type waits struct {
	*cancelOnCall

	ready <-chan struct{}
}

func (p *waits) ChatCompletion(ctx context.Context, req *llm.ChatCompletionRequest) (*llm.ChatCompletionResponse, error) {
	<-p.ready

	return p.cancelOnCall.ChatCompletion(ctx, req)
}

func TestRestore_PauseBesideASuspension(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	aProvider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("a1", "risky")), llmtest.StopResponse("a is done.")}}
	answered := make(chan struct{})
	a := agent.New(
		"a",
		newTestClient(&answers{Provider: aProvider, answered: answered}),
		agent.WithModel("test-model"),
		agent.WithTools(&annotatedTool{name: "risky"}),
		agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky"}}),
	)

	// b asks the run to stop before its first answer, so it suspends,
	// once a's model asked for the call a pauses on.
	bProvider := &waits{
		cancelOnCall: &cancelOnCall{
			Provider: &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("b0", "read")), llmtest.StopResponse("b is done.")}},
			call:     1,
			cancel:   cancel,
		},
		ready: answered,
	}
	b := agent.New("b", newTestClient(bProvider), agent.WithModel("test-model"), agent.WithTools(&annotatedTool{name: "read"}))

	provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Done.")}}
	outer := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(a.AsTool("ask_a", "A"), b.AsTool("ask_b", "B")))
	registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "a": a, "b": b}}

	store := newMemoryCheckpointer()
	require.NoError(t, store.Save(context.Background(), "run", suspendedAt(askCall("oa", "ask_a"), askCall("ob", "ask_b"))))

	_, err := agent.Restore(ctx, store, "run", registry)

	var suspended *agent.SuspendedError
	require.ErrorAs(t, err, &suspended, "b is not done")

	cp, err := store.Load(context.Background(), "run")
	require.NoError(t, err)
	assert.Equal(t, agent.AgentStatusAwaitingApproval, cp.InnerCheckpoints["oa"].Status, "a keeps its pause")

	_, err = agent.Restore(context.Background(), store, "run", registry)

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)
	assert.Equal(t, 1, aProvider.Calls(), "a's pause is restored without calling its model")

	approve(t, store, "run", "a1")

	result, err := agent.Restore(context.Background(), store, "run", registry)
	require.NoError(t, err)
	assert.Equal(t, "Done.", result.FinalMessage().Text())
	assert.Equal(t, "a is done.", toolResultText(t, provider.Requests()[0], "oa"))
	assert.Equal(t, "b is done.", toolResultText(t, provider.Requests()[0], "ob"))
}

func TestRestore_ApprovalTwoSubAgentsDeepFails(t *testing.T) {
	t.Parallel()

	worker := newWorker(&annotatedTool{name: "risky"}, llmtest.ToolCallResponse(call("in1", "risky")))
	middle := outerAgent("middle", worker.AsTool("worker", "Works"), "worker")
	outer := agent.New("assistant", newTestClient(&llmtest.Provider{}), agent.WithModel("test-model"), agent.WithTools(middle.AsTool("ask_middle", "Delegates")))
	registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "middle": middle, "worker": worker}}

	store := newMemoryCheckpointer()
	require.NoError(t, store.Save(context.Background(), "run", suspendedAt(askCall("om", "ask_middle"))))

	_, err := agent.Restore(context.Background(), store, "run", registry)
	require.ErrorContains(t, err, "cannot save an approval more than one sub-agent deep")

	cp, err := store.Load(context.Background(), "run")
	require.NoError(t, err)
	assert.Equal(t, agent.AgentStatusSuspended, cp.InnerCheckpoints["om"].Status, "the sub-agent's checkpoint is kept")
}
