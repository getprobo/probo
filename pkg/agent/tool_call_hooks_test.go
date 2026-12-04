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
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

// statusLog records what a status line needs: "start <id> <title>
// <arguments>", "end <id> <ok|error|waiting>" and "waiting <ids>".
type statusLog struct {
	agent.NoOpHooks

	mu     sync.Mutex
	events []string
}

func (l *statusLog) add(event string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.events = append(l.events, event)
}

func (l *statusLog) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()

	return slices.Clone(l.events)
}

func (l *statusLog) OnToolStart(ctx context.Context, _ *agent.Agent, tool agent.Tool, arguments string) {
	id, _ := agent.ToolCallIDFrom(ctx)
	l.add("start " + id + " " + tool.Definition().Annotations.Title + " " + arguments)
}

func (l *statusLog) OnToolEnd(ctx context.Context, _ *agent.Agent, _ agent.Tool, result agent.ToolResult, err error) {
	id, _ := agent.ToolCallIDFrom(ctx)

	outcome := "ok"
	if _, ok := errors.AsType[*agent.InterruptedError](err); ok {
		outcome = "waiting"
	} else if err != nil || result.IsError {
		outcome = "error"
	}

	l.add("end " + id + " " + outcome)
}

func (l *statusLog) OnRunEnd(_ context.Context, _ *agent.Agent, _ *agent.Result, err error) {
	if ie, ok := errors.AsType[*agent.InterruptedError](err); ok {
		ids := make([]string, len(ie.PendingApprovals))
		for i, tc := range ie.PendingApprovals {
			ids[i] = tc.ID
		}

		l.add("waiting " + strings.Join(ids, ","))
	}
}

// idTool answers with the call ID it sees.
type idTool struct{ name, title string }

func (t idTool) Name() string { return t.name }

func (t idTool) Definition() llm.Tool {
	return llm.Tool{Name: t.name, Parameters: json.RawMessage(`{"type":"object"}`), Annotations: llm.ToolAnnotations{Title: t.title, ReadOnly: true}}
}

func (t idTool) Execute(ctx context.Context, _ string) (agent.ToolResult, error) {
	id, _ := agent.ToolCallIDFrom(ctx)

	return agent.ToolResult{Content: "ran as " + id}, nil
}

func TestToolHooks_SeeTheirCall(t *testing.T) {
	t.Parallel()

	t.Run(
		"parallel batch",
		func(t *testing.T) {
			t.Parallel()

			log := &statusLog{}
			ag := agent.New(
				"assistant",
				newTestClient(
					&llmtest.Provider{
						Responses: []*llm.ChatCompletionResponse{
							llmtest.ToolCallResponse(
								llm.ToolCall{ID: "t1", Function: llm.FunctionCall{Name: "controls", Arguments: `{"framework":"soc2"}`}},
								llm.ToolCall{ID: "t2", Function: llm.FunctionCall{Name: "vendors", Arguments: `{}`}},
							),
							llmtest.StopResponse("Done."),
						},
					},
				),
				agent.WithModel("test-model"),
				agent.WithTools(idTool{"controls", "List controls"}, idTool{"vendors", "List vendors"}),
			)

			result, err := ag.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithRunHooks(log))
			require.NoError(t, err)

			// The tools still see their own call's ID.
			assert.Equal(t, "ran as t1", result.Messages[2].Text())
			assert.Equal(t, "ran as t2", result.Messages[3].Text())

			events := log.all()
			assert.ElementsMatch(
				t,
				[]string{`start t1 List controls {"framework":"soc2"}`, "end t1 ok", "start t2 List vendors {}", "end t2 ok"},
				events,
			)
			// The calls run concurrently, but each ends after it starts.
			assert.Less(t, slices.Index(events, `start t1 List controls {"framework":"soc2"}`), slices.Index(events, "end t1 ok"))
			assert.Less(t, slices.Index(events, "start t2 List vendors {}"), slices.Index(events, "end t2 ok"))
		},
	)

	t.Run(
		"batch with a handoff",
		func(t *testing.T) {
			t.Parallel()

			log := &statusLog{}
			client := newTestClient(
				&llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{
						llmtest.ToolCallResponse(call("t1", "controls"), call("t2", "transfer_to_billing"), call("t3", "controls")),
						llmtest.StopResponse("Done."),
					},
				},
			)
			billing := agent.New("billing", client, agent.WithModel("test-model"))
			triage := agent.New(
				"triage",
				client,
				agent.WithModel("test-model"),
				agent.WithTools(idTool{"controls", "List controls"}),
				agent.WithHandoffs(billing),
			)

			_, err := triage.Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithRunHooks(log))
			require.NoError(t, err)

			// The handoff is no tool call, and the call after it never runs.
			assert.Equal(t, []string{"start t1 List controls {}", "end t1 ok"}, log.all())
		},
	)

	t.Run(
		"sub-agent's own tool hooks",
		func(t *testing.T) {
			t.Parallel()

			log := &statusLog{}
			inner := agent.New(
				"worker",
				newTestClient(
					&llmtest.Provider{
						Responses: []*llm.ChatCompletionResponse{
							llmtest.ToolCallResponse(call("in1", "controls")),
							llmtest.StopResponse("inner done"),
						},
					},
				),
				agent.WithModel("test-model"),
				agent.WithTools(idTool{"controls", "List controls"}),
				agent.WithHooks(log),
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

			_, err := outer.Run(context.Background(), []llm.Message{userMessage("Clean up")})
			require.NoError(t, err)

			// Inside the sub-agent, its hooks see its own call, not the parent's.
			assert.Equal(t, []string{"start in1 List controls {}", "end in1 ok"}, log.all())
		},
	)

	t.Run(
		"sub-agent call paused and resumed",
		func(t *testing.T) {
			t.Parallel()

			first, second := &statusLog{}, &statusLog{}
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

			_, err := outer.Run(context.Background(), []llm.Message{userMessage("Clean up")}, agent.WithRunHooks(first))

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			_, err = agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"in1": {Approved: true}}},
				agent.WithRunHooks(second),
			)
			require.NoError(t, err)

			// The parent sees its own call, which ends waiting on the
			// sub-agent's approval, then runs again on Resume.
			assert.Equal(t, []string{`start o1  {"input":"clean up"}`, "end o1 waiting", "waiting in1"}, first.all())
			assert.Equal(t, []string{`start o1  {"input":"clean up"}`, "end o1 ok"}, second.all())
		},
	)
}

func TestToolHooks_FollowTheApprovedCall(t *testing.T) {
	t.Parallel()

	newAssistant := func() *agent.Agent {
		return agent.New(
			"assistant",
			newTestClient(
				&llmtest.Provider{
					Responses: []*llm.ChatCompletionResponse{
						llmtest.ToolCallResponse(call("t1", "delete_vendor")),
						llmtest.StopResponse("Done."),
					},
				},
			),
			agent.WithModel("test-model"),
			agent.WithTools(&annotatedTool{name: "delete_vendor", annotations: llm.ToolAnnotations{Title: "Delete vendor"}}),
			agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"delete_vendor"}}),
		)
	}

	t.Run(
		"resume",
		func(t *testing.T) {
			t.Parallel()

			first, second := &statusLog{}, &statusLog{}

			_, err := newAssistant().Run(context.Background(), []llm.Message{userMessage("go")}, agent.WithRunHooks(first))

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			_, err = agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"t1": {Approved: true}}},
				agent.WithRunHooks(second),
			)
			require.NoError(t, err)

			assert.Equal(t, []string{"waiting t1"}, first.all())
			assert.Equal(t, []string{"start t1 Delete vendor {}", "end t1 ok"}, second.all())
		},
	)

	t.Run(
		"restore",
		func(t *testing.T) {
			t.Parallel()

			first, second := &statusLog{}, &statusLog{}
			store := newMemoryCheckpointer()
			ag := newAssistant()

			_, err := ag.Run(
				context.Background(),
				[]llm.Message{userMessage("go")},
				agent.WithCheckpointer(store, "run-1"),
				agent.WithRunHooks(first),
			)
			require.ErrorAs(t, err, new(*agent.InterruptedError))

			approve(t, store, "run-1", "t1")

			_, err = agent.Restore(
				context.Background(),
				store,
				"run-1",
				&simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}},
				agent.WithRunHooks(second),
			)
			require.NoError(t, err)

			assert.Equal(t, []string{"waiting t1"}, first.all())
			assert.Equal(t, []string{"start t1 Delete vendor {}", "end t1 ok"}, second.all())
		},
	)
}

func TestRun_ApprovalPauseIsNotAFailure(t *testing.T) {
	t.Parallel()

	// toolCallStream scripts one streamed turn that calls name.
	toolCallStream := func(id, name, arguments string) *llm.Client {
		return newTestClient(
			&llmtest.Provider{
				Streams: [][]llm.ChatCompletionStreamEvent{
					{
						{
							Delta:        llm.MessageDelta{ToolCalls: []llm.ToolCallDelta{{Index: 0, ID: id, Name: name, Arguments: arguments}}},
							FinishReason: new(llm.FinishReasonToolCalls),
						},
					},
				},
			},
		)
	}

	assertInterrupted := func(t *testing.T, ag *agent.Agent, logs interface{ String() string }) {
		t.Helper()

		ctx, runSpans := traced(t)
		sr := ag.RunStreamed(ctx, []llm.Message{userMessage("go")})

		var events []agent.StreamEvent
		for ev := range sr.Events {
			events = append(events, ev)
		}

		_, err := sr.Wait()

		var interrupted *agent.InterruptedError
		require.ErrorAs(t, err, &interrupted)

		last := events[len(events)-1]
		assert.Equal(t, agent.StreamEventInterrupted, last.Type)
		assert.ErrorAs(t, last.Err, &interrupted)

		for _, ev := range events {
			assert.NotEqual(t, agent.StreamEventError, ev.Type)
		}

		assert.NotContains(t, logs.String(), "agent run failed")

		// The top run, and a paused sub-agent's own, are traced as paused.
		runs := runSpans()
		require.NotEmpty(t, runs)

		for _, s := range runs {
			assert.NotEqual(t, codes.Error, s.Status().Code, s.Name())
			assert.Contains(t, s.Attributes(), attribute.Bool("agent.interrupted", true), s.Name())
			assert.Empty(t, s.Events(), "no error is recorded on %s", s.Name())
		}
	}

	t.Run(
		"own call",
		func(t *testing.T) {
			t.Parallel()

			logger, logs := logBuffer()

			assertInterrupted(
				t,
				agent.New(
					"assistant",
					toolCallStream("t1", "risky", `{}`),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithTools(&annotatedTool{name: "risky"}),
					agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky"}}),
				),
				logs,
			)
		},
	)

	t.Run(
		"abort that wraps a sub-agent's pause",
		func(t *testing.T) {
			t.Parallel()

			type params struct{}

			logger, logs := logBuffer()
			ag := agent.New(
				"assistant",
				toolCallStream("t1", "delegate", `{}`),
				agent.WithModel("test-model"),
				agent.WithLogger(logger),
				agent.WithTools(
					agent.FunctionTool[params]("delegate", "Delegates", func(context.Context, params) (agent.ToolResult, error) {
						return agent.ToolResult{}, &agent.AbortRunError{Err: &agent.InterruptedError{}}
					}),
				),
			)

			ctx, runSpans := traced(t)
			sr := ag.RunStreamed(ctx, []llm.Message{userMessage("go")})

			var last agent.StreamEvent
			for ev := range sr.Events {
				last = ev
			}

			_, err := sr.Wait()

			var aborted *agent.AbortRunError
			require.ErrorAs(t, err, &aborted)
			assert.Equal(t, agent.StreamEventError, last.Type, "a fatal error stays a failure")
			assert.Contains(t, logs.String(), "agent run failed")

			runs := runSpans()
			require.Len(t, runs, 1)
			assert.Equal(t, codes.Error, runs[0].Status().Code)
			assert.NotContains(t, runs[0].Attributes(), attribute.Bool("agent.interrupted", true))
		},
	)

	t.Run(
		"sub-agent call",
		func(t *testing.T) {
			t.Parallel()

			logger, logs := logBuffer()
			inner := agent.New(
				"worker",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.ToolCallResponse(call("in1", "risky"))}}),
				agent.WithModel("test-model"),
				agent.WithLogger(logger),
				agent.WithTools(&annotatedTool{name: "risky"}),
				agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky"}}),
			)

			assertInterrupted(
				t,
				agent.New(
					"assistant",
					toolCallStream("o1", "worker", `{"input":"clean up"}`),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithTools(inner.AsTool("worker", "Cleans up")),
				),
				logs,
			)
		},
	)
}
