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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.opentelemetry.io/otel/trace"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

// customerText stands for what a customer wrote, or a tool answered about
// them: it must reach no log line and no span without content logging.
const customerText = "Acme's unreleased audit finding"

type (
	contentParams struct {
		Q string `json:"q"`
	}

	contentInputGuardrail struct{}
	contentSession        struct{}
	contentCheckpointer   struct{ store *memoryCheckpointer }
)

func (contentInputGuardrail) Name() string { return "input" }

func (contentInputGuardrail) Check(context.Context, []llm.Message) (*agent.GuardrailResult, error) {
	return &agent.GuardrailResult{Tripwire: true, Message: customerText}, nil
}

func (contentSession) Load(context.Context, string) ([]llm.Message, error) { return nil, nil }

func (contentSession) Save(context.Context, string, []llm.Message) error {
	return errors.New(customerText)
}

// Save keeps the checkpoint, so the run can be restored, and still fails.
func (c contentCheckpointer) Save(ctx context.Context, runID string, cp *agent.Checkpoint) error {
	_ = c.store.Save(ctx, runID, cp)

	return errors.New(customerText)
}

func (c contentCheckpointer) Load(ctx context.Context, runID string) (*agent.Checkpoint, error) {
	return c.store.Load(ctx, runID)
}

func contentCall(id, name string) llm.ToolCall {
	return llm.ToolCall{ID: id, Function: llm.FunctionCall{Name: name, Arguments: `{"q":"` + customerText + `"}`}}
}

func contentClient(responses ...*llm.ChatCompletionResponse) *llm.Client {
	return newTestClient(&llmtest.Provider{Responses: responses})
}

func contentTools() []agent.Tool {
	return []agent.Tool{
		agent.FunctionTool("fails", "Fails", func(context.Context, contentParams) (agent.ToolResult, error) {
			return agent.ToolResult{}, errors.New(customerText)
		}),
		agent.FunctionTool("answers_error", "Answers an error", func(context.Context, contentParams) (agent.ToolResult, error) {
			return agent.ToolResult{Content: customerText, IsError: true}, nil
		}),
		agent.FunctionTool("panics", "Panics", func(context.Context, contentParams) (agent.ToolResult, error) {
			panic(customerText)
		}),
		agent.FunctionTool("denied", "Denied by the policy", func(context.Context, contentParams) (agent.ToolResult, error) {
			return agent.ToolResult{Content: "done"}, nil
		}),
		agent.FunctionTool("risky", "Needs a person", func(context.Context, contentParams) (agent.ToolResult, error) {
			return agent.ToolResult{Content: "done"}, nil
		}),
	}
}

// contentPolicy refuses "denied" with a reason that quotes the customer, and
// asks a person about "risky".
var contentPolicy = agent.ApprovalConfig{
	ShouldApproveTool: func(_ context.Context, def llm.Tool, _ llm.ToolCall) agent.ApprovalRequirement {
		switch def.Name {
		case "denied":
			return agent.ApprovalRequirement{Deny: customerText}
		case "risky":
			return agent.ApprovalRequirement{Required: true}
		}

		return agent.ApprovalRequirement{}
	},
}

// denyWithCustomerText resumes the run that err paused, a person denying
// each pending call in the customer's words.
func denyWithCustomerText(t *testing.T, ctx context.Context, err error) {
	t.Helper()

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	approvals := make(map[string]agent.ApprovalResult)
	for _, tc := range interrupted.PendingApprovals {
		approvals[tc.ID] = agent.ApprovalResult{Message: customerText}
	}

	_, err = agent.Resume(ctx, interrupted, agent.ResumeInput{Approvals: approvals})
	require.NoError(t, err)
}

// TestRun_WithoutContentLogging runs each path that logs or traces content,
// with content logging and without. With it, the customer's text shows,
// which proves the path was taken; without it, it shows nowhere.
func TestRun_WithoutContentLogging(t *testing.T) {
	t.Parallel()

	user := []llm.Message{userMessage(customerText)}

	tests := []struct {
		name string
		run  func(t *testing.T, ctx context.Context, logger *log.Logger)
	}{
		{
			name: "a batch whose tools fail, panic and are refused",
			run: func(t *testing.T, ctx context.Context, logger *log.Logger) {
				ag := agent.New(
					"assistant",
					contentClient(
						llmtest.ToolCallResponse(contentCall("t1", "fails"), contentCall("t2", "answers_error"), contentCall("t3", "panics"), contentCall("t4", "denied")),
						llmtest.StopResponse(customerText),
					),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithTools(contentTools()...),
					agent.WithApproval(contentPolicy),
				)

				_, _ = ag.Run(ctx, user, agent.WithCheckpointer(contentCheckpointer{newMemoryCheckpointer()}, "run"))
			},
		},
		{
			name: "a tool the model made up",
			run: func(t *testing.T, ctx context.Context, logger *log.Logger) {
				ag := agent.New(
					"assistant",
					contentClient(llmtest.ToolCallResponse(llm.ToolCall{ID: "t1", Function: llm.FunctionCall{Name: customerText, Arguments: `{}`}}), llmtest.StopResponse("done")),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithTools(contentTools()...),
				)

				_, _ = ag.Run(ctx, []llm.Message{userMessage("go")})
			},
		},
		{
			name: "a model call that fails",
			run: func(t *testing.T, ctx context.Context, logger *log.Logger) {
				ag := agent.New(
					"assistant",
					newTestClient(&llmtest.Provider{Errors: []error{errors.New(customerText)}}),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
				)

				_, _ = ag.Run(ctx, user)
			},
		},
		{
			name: "a stream that fails",
			run: func(t *testing.T, ctx context.Context, logger *log.Logger) {
				ag := agent.New(
					"assistant",
					newTestClient(&errorStreamProvider{stream: &errorChatStream{err: errors.New(customerText)}}),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
				)

				_, _ = ag.RunStreamed(ctx, user).Wait()
			},
		},
		{
			name: "an input guardrail that trips",
			run: func(t *testing.T, ctx context.Context, logger *log.Logger) {
				ag := agent.New(
					"assistant",
					contentClient(),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithInputGuardrails(contentInputGuardrail{}),
				)

				_, _ = ag.Run(ctx, user)
			},
		},
		{
			name: "a session that cannot save",
			run: func(t *testing.T, ctx context.Context, logger *log.Logger) {
				ag := agent.New(
					"assistant",
					contentClient(llmtest.StopResponse(customerText)),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithSession(contentSession{}, "session"),
				)

				_, _ = ag.Run(ctx, user)
			},
		},
		{
			name: "an approval pause, then a denial on resume",
			run: func(t *testing.T, ctx context.Context, logger *log.Logger) {
				ag := agent.New(
					"assistant",
					contentClient(llmtest.ToolCallResponse(contentCall("t1", "risky")), llmtest.StopResponse(customerText)),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithTools(contentTools()...),
					agent.WithApproval(contentPolicy),
				)

				_, err := ag.Run(ctx, user, agent.WithCheckpointer(newMemoryCheckpointer(), "run"))
				denyWithCustomerText(t, ctx, err)
			},
		},
		{
			name: "a sub-agent's failure and pause, then a denial on resume",
			run: func(t *testing.T, ctx context.Context, logger *log.Logger) {
				worker := agent.New(
					"worker",
					contentClient(
						llmtest.ToolCallResponse(contentCall("w1", "fails")),
						llmtest.ToolCallResponse(contentCall("w2", "risky")),
						llmtest.StopResponse(customerText),
					),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithTools(contentTools()...),
					agent.WithApproval(contentPolicy),
				)
				ag := agent.New(
					"assistant",
					contentClient(
						llmtest.ToolCallResponse(llm.ToolCall{ID: "t1", Function: llm.FunctionCall{Name: "worker", Arguments: `{"input":"` + customerText + `"}`}}),
						llmtest.StopResponse(customerText),
					),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithTools(worker.AsTool("worker", "Works")),
				)

				_, err := ag.Run(ctx, user, agent.WithCheckpointer(newMemoryCheckpointer(), "run"))
				denyWithCustomerText(t, ctx, err)
			},
		},
		{
			name: "a sub-agent's suspension whose checkpoint cannot be saved",
			run: func(t *testing.T, ctx context.Context, logger *log.Logger) {
				ctx, cancel := context.WithCancel(ctx)
				defer cancel()

				// The call asks the run to stop, and returns once the
				// sub-agent sees it, so the sub-agent suspends.
				stops := agent.FunctionTool("stops", "Stops the run", func(ctx context.Context, _ contentParams) (agent.ToolResult, error) {
					cancel()
					<-agent.SuspendSignalFrom(ctx).Done()

					return agent.ToolResult{Content: "done"}, nil
				})
				worker := agent.New(
					"worker",
					contentClient(llmtest.ToolCallResponse(contentCall("w1", "stops"))),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithTools(stops),
				)
				ag := agent.New(
					"assistant",
					contentClient(llmtest.ToolCallResponse(llm.ToolCall{ID: "t1", Function: llm.FunctionCall{Name: "worker", Arguments: `{"input":"go"}`}})),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithTools(worker.AsTool("worker", "Works")),
				)

				_, _ = ag.Run(ctx, user, agent.WithCheckpointer(contentCheckpointer{newMemoryCheckpointer()}, "run"))
			},
		},
		{
			name: "a restored approval, then a denial",
			run: func(t *testing.T, ctx context.Context, logger *log.Logger) {
				ag := agent.New(
					"assistant",
					contentClient(llmtest.ToolCallResponse(contentCall("t1", "risky")), llmtest.StopResponse(customerText)),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithTools(contentTools()...),
					agent.WithApproval(contentPolicy),
				)
				store := newMemoryCheckpointer()

				_, _ = ag.Run(ctx, user, agent.WithCheckpointer(store, "run"))

				cp, err := store.Load(ctx, "run")
				if err != nil || cp == nil {
					return
				}

				cp.ApprovalInput = map[string]agent.ApprovalResult{"t1": {Message: customerText}}
				_ = store.Save(ctx, "run", cp)

				_, _ = agent.Restore(ctx, store, "run", &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}})
			},
		},
		{
			name: "a steered approval",
			run: func(t *testing.T, ctx context.Context, logger *log.Logger) {
				ag := agent.New(
					"assistant",
					contentClient(llmtest.ToolCallResponse(contentCall("t1", "risky")), llmtest.StopResponse("Noted.")),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithTools(contentTools()...),
					agent.WithApproval(contentPolicy),
				)
				store := &jsonCheckpointer{raw: map[string][]byte{}}

				_, _ = ag.Run(ctx, []llm.Message{userMessage("Tidy up")}, agent.WithCheckpointer(store, "run"))

				raw, err := agent.SteerCheckpoint(store.raw["run"], customerText, userMessage(customerText))
				require.NoError(t, err)

				store.raw["run"] = raw

				result, err := agent.Restore(ctx, store, "run", &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}})
				require.NoError(t, err)
				assert.Contains(t, result.Messages, userMessage(customerText), "the run took the message")
			},
		},
		{
			name: "an approval pause whose checkpoint cannot be saved",
			run: func(t *testing.T, ctx context.Context, logger *log.Logger) {
				ag := agent.New(
					"assistant",
					contentClient(llmtest.ToolCallResponse(contentCall("t1", "risky"))),
					agent.WithModel("test-model"),
					agent.WithLogger(logger),
					agent.WithTools(contentTools()...),
					agent.WithApproval(contentPolicy),
				)

				_, err := ag.Run(ctx, user, agent.WithCheckpointer(contentCheckpointer{newMemoryCheckpointer()}, "run"))
				require.ErrorContains(t, err, "cannot save approval checkpoint")
			},
		},
		{
			name: "a suspension whose checkpoint cannot be saved",
			run: func(t *testing.T, ctx context.Context, logger *log.Logger) {
				ag := agent.New("assistant", contentClient(), agent.WithModel("test-model"), agent.WithLogger(logger))

				ctx, cancel := context.WithCancel(ctx)
				cancel()

				_, _ = ag.Run(ctx, user, agent.WithCheckpointer(contentCheckpointer{newMemoryCheckpointer()}, "run"))
			},
		},
	}

	for _, tt := range tests {
		for _, content := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, content %t", tt.name, content), func(t *testing.T) {
				t.Parallel()

				logger, logs := logBuffer()

				ctx, end := traced(t)
				if !content {
					ctx = llm.WithoutContentLogging(ctx)
				}

				tt.run(t, ctx, logger)
				end()

				telemetry := logs.String() + traceText(trace.SpanContextFromContext(ctx).TraceID())
				if content {
					assert.Contains(t, telemetry, customerText, "the path must log or trace content")

					return
				}

				assert.NotContains(t, telemetry, customerText)
			})
		}
	}
}

// traceText renders every span of trace: names, attributes, events and
// status.
func traceText(id trace.TraceID) string {
	var b strings.Builder

	for _, s := range spans.Ended() {
		if s.SpanContext().TraceID() != id {
			continue
		}

		fmt.Fprintln(&b, s.Name(), s.Attributes(), s.Status().Description)

		for _, e := range s.Events() {
			fmt.Fprintln(&b, e.Name, e.Attributes)
		}
	}

	return b.String()
}

func TestRun_PanicStackWithoutContentLogging(t *testing.T) {
	t.Parallel()

	for _, content := range []bool{true, false} {
		t.Run(fmt.Sprintf("content %t", content), func(t *testing.T) {
			t.Parallel()

			logger, logs := logBuffer()
			ag := agent.New(
				"assistant",
				contentClient(llmtest.ToolCallResponse(contentCall("t1", "panics")), llmtest.StopResponse("done")),
				agent.WithModel("test-model"),
				agent.WithLogger(logger),
				agent.WithTools(contentTools()...),
			)

			ctx := context.Background()
			if !content {
				ctx = llm.WithoutContentLogging(ctx)
			}

			_, err := ag.Run(ctx, []llm.Message{userMessage("go")})
			require.NoError(t, err)

			var stack string

			for line := range strings.Lines(logs.String()) {
				var record struct{ Msg, Stack string }
				if json.Unmarshal([]byte(line), &record) == nil && record.Msg == "tool panicked" {
					stack = record.Stack
				}
			}

			assert.Contains(t, stack, "content_logging_test.go", "the stack keeps the panicking frame")

			// debug.Stack prints the words each frame was called with, which
			// can be the call's decoded arguments.
			if content {
				assert.Contains(t, stack, "0x")

				return
			}

			assert.NotContains(t, stack, "0x")
		})
	}
}
