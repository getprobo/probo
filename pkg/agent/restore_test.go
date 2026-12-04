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
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

type memoryCheckpointer struct {
	mu          sync.Mutex
	checkpoints map[string]*agent.Checkpoint
}

func newMemoryCheckpointer() *memoryCheckpointer {
	return &memoryCheckpointer{
		checkpoints: make(map[string]*agent.Checkpoint),
	}
}

func (s *memoryCheckpointer) Save(_ context.Context, runID string, cp *agent.Checkpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	clone := *cp
	s.checkpoints[runID] = &clone

	return nil
}

func (s *memoryCheckpointer) Load(_ context.Context, runID string) (*agent.Checkpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cp, ok := s.checkpoints[runID]
	if !ok {
		return nil, nil
	}

	clone := *cp

	return &clone, nil
}

type simpleRegistry struct {
	agents map[string]*agent.Agent
}

func (r *simpleRegistry) Agent(name string) (*agent.Agent, error) {
	a, ok := r.agents[name]
	if !ok {
		return nil, fmt.Errorf("agent %q not found", name)
	}

	return a, nil
}

type saveFailCheckpointer struct {
	cp *agent.Checkpoint
}

func (s *saveFailCheckpointer) Save(_ context.Context, _ string, _ *agent.Checkpoint) error {
	return errors.New("save exploded")
}

func (s *saveFailCheckpointer) Load(_ context.Context, _ string) (*agent.Checkpoint, error) {
	clone := *s.cp

	return &clone, nil
}

func TestRestore(t *testing.T) {
	t.Parallel()

	t.Run(
		"no checkpoint returns error",
		func(t *testing.T) {
			t.Parallel()

			store := newMemoryCheckpointer()
			registry := &simpleRegistry{agents: map[string]*agent.Agent{}}

			_, err := agent.Restore(
				context.Background(),
				store,
				"nonexistent-run",
				registry,
			)

			require.Error(t, err)
			assert.Contains(t, err.Error(), "no checkpoint")
		},
	)

	t.Run(
		"suspended checkpoint restores and completes",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("Restored successfully."),
				},
			}

			ag := agent.New(
				"test-agent",
				newTestClient(provider),
				agent.WithInstructions("You are a test agent."),
				agent.WithModel("test-model"),
			)

			store := newMemoryCheckpointer()
			err := store.Save(context.Background(), "run-suspended", &agent.Checkpoint{
				Status:    agent.AgentStatusSuspended,
				AgentName: "test-agent",
				Messages: []llm.Message{
					{
						Role:  llm.RoleUser,
						Parts: []llm.Part{llm.TextPart{Text: "Hello"}},
					},
					{
						Role:  llm.RoleAssistant,
						Parts: []llm.Part{llm.TextPart{Text: "Working on it..."}},
					},
				},
				Usage: llm.Usage{InputTokens: 20, OutputTokens: 10},
				Turns: 1,
			})
			require.NoError(t, err)

			registry := &simpleRegistry{
				agents: map[string]*agent.Agent{
					"test-agent": ag,
				},
			}

			result, err := agent.Restore(
				context.Background(),
				store,
				"run-suspended",
				registry,
			)

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Equal(t, "Restored successfully.", result.FinalMessage().Text())
			assert.Equal(t, 2, result.Turns, "turns should include initial plus restored")
			assert.Equal(t, 30, result.Usage.InputTokens, "usage should accumulate")
			assert.Equal(t, 15, result.Usage.OutputTokens, "usage should accumulate")
		},
	)

	t.Run(
		"awaiting approval without input returns InterruptedError",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("Done."),
				},
			}

			ag := agent.New(
				"test-agent",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithApproval(agent.ApprovalConfig{
					ToolNames: []string{"dangerous_tool"},
				}),
			)

			store := newMemoryCheckpointer()
			err := store.Save(context.Background(), "run-approval", &agent.Checkpoint{
				Status:    agent.AgentStatusAwaitingApproval,
				AgentName: "test-agent",
				Messages: []llm.Message{
					{
						Role:  llm.RoleUser,
						Parts: []llm.Part{llm.TextPart{Text: "Do the thing"}},
					},
				},
				PendingToolCalls: []llm.ToolCall{
					{
						ID: "tc_1",
						Function: llm.FunctionCall{
							Name:      "dangerous_tool",
							Arguments: `{}`,
						},
					},
				},
				PendingApprovals: []llm.ToolCall{
					{
						ID: "tc_1",
						Function: llm.FunctionCall{
							Name:      "dangerous_tool",
							Arguments: `{}`,
						},
					},
				},
				Usage: llm.Usage{InputTokens: 10, OutputTokens: 5},
				Turns: 1,
			})
			require.NoError(t, err)

			registry := &simpleRegistry{
				agents: map[string]*agent.Agent{
					"test-agent": ag,
				},
			}

			_, err = agent.Restore(
				context.Background(),
				store,
				"run-approval",
				registry,
			)

			require.Error(t, err)

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)
			assert.Len(t, interrupted.PendingApprovals, 1)
			assert.Equal(t, "dangerous_tool", interrupted.PendingApprovals[0].Function.Name)
			assert.Equal(t, 1, interrupted.Turns)
			assert.Equal(t, 10, interrupted.Usage.InputTokens)
		},
	)

	t.Run(
		"awaiting approval with input resumes execution",
		func(t *testing.T) {
			t.Parallel()

			dangerousTool := agent.FunctionTool[struct{}](
				"dangerous_tool",
				"A dangerous operation",
				func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "executed"}, nil
				},
			)

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("Operation approved and completed."),
				},
			}

			ag := agent.New(
				"test-agent",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(dangerousTool),
				agent.WithApproval(agent.ApprovalConfig{
					ToolNames: []string{"dangerous_tool"},
				}),
			)

			store := newMemoryCheckpointer()
			err := store.Save(context.Background(), "run-approved", &agent.Checkpoint{
				Status:    agent.AgentStatusAwaitingApproval,
				AgentName: "test-agent",
				Messages: []llm.Message{
					{
						Role:  llm.RoleUser,
						Parts: []llm.Part{llm.TextPart{Text: "Do the thing"}},
					},
				},
				PendingToolCalls: []llm.ToolCall{
					{
						ID: "tc_1",
						Function: llm.FunctionCall{
							Name:      "dangerous_tool",
							Arguments: `{}`,
						},
					},
				},
				PendingApprovals: []llm.ToolCall{
					{
						ID: "tc_1",
						Function: llm.FunctionCall{
							Name:      "dangerous_tool",
							Arguments: `{}`,
						},
					},
				},
				ApprovalInput: map[string]agent.ApprovalResult{
					"tc_1": {Approved: true},
				},
				Usage: llm.Usage{InputTokens: 10, OutputTokens: 5},
				Turns: 1,
			})
			require.NoError(t, err)

			registry := &simpleRegistry{
				agents: map[string]*agent.Agent{
					"test-agent": ag,
				},
			}

			result, err := agent.Restore(
				context.Background(),
				store,
				"run-approved",
				registry,
			)

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Equal(t, "Operation approved and completed.", result.FinalMessage().Text())
		},
	)

	t.Run(
		"nested approval rejects multiple inner checkpoints",
		func(t *testing.T) {
			t.Parallel()

			ag := agent.New(
				"test-agent",
				newTestClient(&llmtest.Provider{}),
				agent.WithModel("test-model"),
			)

			store := newMemoryCheckpointer()
			err := store.Save(context.Background(), "run-nested", &agent.Checkpoint{
				Status:    agent.AgentStatusAwaitingApproval,
				AgentName: "test-agent",
				Messages: []llm.Message{
					{
						Role:  llm.RoleUser,
						Parts: []llm.Part{llm.TextPart{Text: "Do things"}},
					},
				},
				PendingToolCalls: []llm.ToolCall{
					{
						ID: "tc_1",
						Function: llm.FunctionCall{
							Name:      "inner_tool",
							Arguments: `{}`,
						},
					},
				},
				PendingApprovals: []llm.ToolCall{
					{
						ID: "tc_1",
						Function: llm.FunctionCall{
							Name:      "inner_tool",
							Arguments: `{}`,
						},
					},
				},
				InnerCheckpoints: map[string]*agent.Checkpoint{
					"tc_inner_1": {
						Status:    agent.AgentStatusAwaitingApproval,
						AgentName: "inner-agent-1",
					},
					"tc_inner_2": {
						Status:    agent.AgentStatusAwaitingApproval,
						AgentName: "inner-agent-2",
					},
				},
				Usage: llm.Usage{InputTokens: 10, OutputTokens: 5},
				Turns: 1,
			})
			require.NoError(t, err)

			innerAgent1 := agent.New(
				"inner-agent-1",
				newTestClient(&llmtest.Provider{}),
				agent.WithModel("test-model"),
			)
			innerAgent2 := agent.New(
				"inner-agent-2",
				newTestClient(&llmtest.Provider{}),
				agent.WithModel("test-model"),
			)

			registry := &simpleRegistry{
				agents: map[string]*agent.Agent{
					"test-agent":    ag,
					"inner-agent-1": innerAgent1,
					"inner-agent-2": innerAgent2,
				},
			}

			_, err = agent.Restore(
				context.Background(),
				store,
				"run-nested",
				registry,
			)

			require.Error(t, err)
			assert.Contains(t, err.Error(), "expected one inner checkpoint")
		},
	)

	t.Run(
		"unknown agent name returns error",
		func(t *testing.T) {
			t.Parallel()

			store := newMemoryCheckpointer()
			err := store.Save(context.Background(), "run-unknown", &agent.Checkpoint{
				Status:    agent.AgentStatusSuspended,
				AgentName: "missing-agent",
			})
			require.NoError(t, err)

			registry := &simpleRegistry{
				agents: map[string]*agent.Agent{},
			}

			_, err = agent.Restore(
				context.Background(),
				store,
				"run-unknown",
				registry,
			)

			require.Error(t, err)
			assert.Contains(t, err.Error(), "cannot resolve agent")
		},
	)

	t.Run(
		"unknown checkpoint status returns error",
		func(t *testing.T) {
			t.Parallel()

			ag := agent.New(
				"test-agent",
				newTestClient(&llmtest.Provider{}),
				agent.WithModel("test-model"),
			)

			store := newMemoryCheckpointer()
			err := store.Save(context.Background(), "run-bad-status", &agent.Checkpoint{
				Status:    agent.AgentStatus("bogus"),
				AgentName: "test-agent",
			})
			require.NoError(t, err)

			registry := &simpleRegistry{
				agents: map[string]*agent.Agent{
					"test-agent": ag,
				},
			}

			_, err = agent.Restore(
				context.Background(),
				store,
				"run-bad-status",
				registry,
			)

			require.Error(t, err)
			assert.Contains(t, err.Error(), "unknown checkpoint status")
		},
	)

	t.Run(
		"buildCheckpoint captures MaxTurns in config snapshot",
		func(t *testing.T) {
			t.Parallel()

			ag := agent.New(
				"producer-agent",
				newTestClient(&llmtest.Provider{}),
				agent.WithModel("test-model"),
				agent.WithMaxTurns(7),
			)

			store := newMemoryCheckpointer()

			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			_, err := ag.Run(
				ctx,
				[]llm.Message{
					{
						Role:  llm.RoleUser,
						Parts: []llm.Part{llm.TextPart{Text: "begin"}},
					},
				},
				agent.WithCheckpointer(store, "run-save-side"),
			)

			var se *agent.SuspendedError
			require.ErrorAs(t, err, &se)

			cp, loadErr := store.Load(context.Background(), "run-save-side")
			require.NoError(t, loadErr)
			require.NotNil(t, cp)
			assert.Equal(t, 7, cp.Config.MaxTurns)
		},
	)

	t.Run(
		"checkpoint config supersedes live agent config on restore",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.StopResponse("Completed after resume."),
				},
			}

			// Agent registered at restore time has a bound tighter
			// than the count of turns already taken. Without the
			// checkpoint config snapshot, coreLoop would immediately
			// trip MaxTurnsExceededError on its first iteration.
			restoreAgent := agent.New(
				"test-agent",
				newTestClient(provider),
				agent.WithInstructions("Test."),
				agent.WithModel("test-model"),
				agent.WithMaxTurns(5),
			)

			store := newMemoryCheckpointer()
			err := store.Save(context.Background(), "run-config", &agent.Checkpoint{
				Status:    agent.AgentStatusSuspended,
				AgentName: "test-agent",
				Config:    agent.AgentConfig{MaxTurns: 20},
				Messages: []llm.Message{
					{
						Role:  llm.RoleUser,
						Parts: []llm.Part{llm.TextPart{Text: "hi"}},
					},
				},
				Turns: 15,
			})
			require.NoError(t, err)

			registry := &simpleRegistry{
				agents: map[string]*agent.Agent{
					"test-agent": restoreAgent,
				},
			}

			result, err := agent.Restore(
				context.Background(),
				store,
				"run-config",
				registry,
			)

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Equal(t, "Completed after resume.", result.FinalMessage().Text())
		},
	)

	t.Run(
		"nested suspended restore persists progress when one inner agent missing",
		func(t *testing.T) {
			t.Parallel()

			outerAgent := agent.New(
				"outer-agent",
				newTestClient(&llmtest.Provider{}),
				agent.WithModel("test-model"),
			)
			// done-agent resolves and completes on restore; its
			// progress must be persisted even though inner-agent
			// (below) cannot be resolved.
			doneAgent := agent.New(
				"done-agent",
				newTestClient(
					&llmtest.Provider{
						Responses: []*llm.ChatCompletionResponse{
							llmtest.StopResponse("inner done"),
						},
					},
				),
				agent.WithModel("test-model"),
			)

			store := newMemoryCheckpointer()
			err := store.Save(context.Background(), "run-nested-missing-inner", &agent.Checkpoint{
				Status:    agent.AgentStatusSuspended,
				AgentName: "outer-agent",
				Messages: []llm.Message{
					{
						Role:  llm.RoleUser,
						Parts: []llm.Part{llm.TextPart{Text: "continue"}},
					},
				},
				AllToolCalls: []llm.ToolCall{
					{
						ID: "tc_done",
						Function: llm.FunctionCall{
							Name:      "call_done",
							Arguments: `{"input":"go"}`,
						},
					},
					{
						ID: "tc_missing",
						Function: llm.FunctionCall{
							Name:      "call_inner",
							Arguments: `{"input":"go"}`,
						},
					},
				},
				InnerCheckpoints: map[string]*agent.Checkpoint{
					"tc_done": {
						Status:    agent.AgentStatusSuspended,
						AgentName: "done-agent",
						Messages: []llm.Message{
							{
								Role:  llm.RoleUser,
								Parts: []llm.Part{llm.TextPart{Text: "go"}},
							},
						},
					},
					"tc_missing": {
						Status:    agent.AgentStatusSuspended,
						AgentName: "inner-agent",
					},
				},
			})
			require.NoError(t, err)

			registry := &simpleRegistry{
				agents: map[string]*agent.Agent{
					"outer-agent": outerAgent,
					"done-agent":  doneAgent,
				},
			}

			_, err = agent.Restore(
				context.Background(),
				store,
				"run-nested-missing-inner",
				registry,
			)
			require.Error(t, err)
			assert.Contains(t, err.Error(), `cannot resolve inner agent "inner-agent"`)

			cp, loadErr := store.Load(context.Background(), "run-nested-missing-inner")
			require.NoError(t, loadErr)
			require.NotNil(t, cp)

			// The unresolved tool call is retained for a future retry.
			require.Contains(t, cp.InnerCheckpoints, "tc_missing")

			// The resolved tool call's progress was persisted: its
			// inner checkpoint is dropped and its result recorded as a
			// completed call, so a later retry does not re-run it.
			require.NotContains(t, cp.InnerCheckpoints, "tc_done")
			require.Len(t, cp.CompletedCalls, 1)
			require.Equal(t, "tc_done", cp.CompletedCalls[0].ToolCallID)
			require.Equal(t, "inner done", cp.CompletedCalls[0].Result.Content)
		},
	)

	t.Run(
		"nested suspended restore returns suspended when inner stays suspended",
		func(t *testing.T) {
			t.Parallel()

			outerAgent := agent.New(
				"outer-agent",
				newTestClient(&llmtest.Provider{}),
				agent.WithModel("test-model"),
			)
			innerAgent := agent.New(
				"inner-agent",
				newTestClient(&llmtest.Provider{}),
				agent.WithModel("test-model"),
			)

			store := newMemoryCheckpointer()
			err := store.Save(context.Background(), "run-nested-still-suspended", &agent.Checkpoint{
				Status:    agent.AgentStatusSuspended,
				AgentName: "outer-agent",
				Messages: []llm.Message{
					{
						Role:  llm.RoleUser,
						Parts: []llm.Part{llm.TextPart{Text: "continue"}},
					},
				},
				AllToolCalls: []llm.ToolCall{
					{
						ID: "tc_inner",
						Function: llm.FunctionCall{
							Name:      "call_inner",
							Arguments: `{"input":"go"}`,
						},
					},
				},
				InnerCheckpoints: map[string]*agent.Checkpoint{
					"tc_inner": {
						Status:    agent.AgentStatusSuspended,
						AgentName: "inner-agent",
					},
				},
			})
			require.NoError(t, err)

			registry := &simpleRegistry{
				agents: map[string]*agent.Agent{
					"outer-agent": outerAgent,
					"inner-agent": innerAgent,
				},
			}

			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			_, err = agent.Restore(
				ctx,
				store,
				"run-nested-still-suspended",
				registry,
			)

			var se *agent.SuspendedError
			require.ErrorAs(t, err, &se)
			require.NotNil(t, se.Checkpoint)
			require.Contains(t, se.Checkpoint.InnerCheckpoints, "tc_inner")
		},
	)

	t.Run(
		"nested suspended restore joins save failure with restore error",
		func(t *testing.T) {
			t.Parallel()

			outerAgent := agent.New(
				"outer-agent",
				newTestClient(&llmtest.Provider{}),
				agent.WithModel("test-model"),
			)

			store := &saveFailCheckpointer{
				cp: &agent.Checkpoint{
					Status:    agent.AgentStatusSuspended,
					AgentName: "outer-agent",
					AllToolCalls: []llm.ToolCall{
						{
							ID: "tc_missing",
							Function: llm.FunctionCall{
								Name:      "call_inner",
								Arguments: `{"input":"go"}`,
							},
						},
					},
					InnerCheckpoints: map[string]*agent.Checkpoint{
						"tc_missing": {
							Status:    agent.AgentStatusSuspended,
							AgentName: "inner-agent",
						},
					},
				},
			}

			registry := &simpleRegistry{
				agents: map[string]*agent.Agent{
					"outer-agent": outerAgent,
				},
			}

			_, err := agent.Restore(
				context.Background(),
				store,
				"run-nested-save-fail",
				registry,
			)
			require.Error(t, err)
			assert.Contains(t, err.Error(), `cannot resolve inner agent "inner-agent"`)
			assert.Contains(t, err.Error(), "cannot save nested restore progress")
		},
	)

	t.Run(
		"nested awaiting approval with unknown inner agent returns error",
		func(t *testing.T) {
			t.Parallel()

			outerAgent := agent.New(
				"outer-agent",
				newTestClient(&llmtest.Provider{}),
				agent.WithModel("test-model"),
			)

			store := newMemoryCheckpointer()
			err := store.Save(context.Background(), "run-awaiting-missing-inner", &agent.Checkpoint{
				Status:    agent.AgentStatusAwaitingApproval,
				AgentName: "outer-agent",
				InnerCheckpoints: map[string]*agent.Checkpoint{
					"tc_inner": {
						Status:    agent.AgentStatusAwaitingApproval,
						AgentName: "inner-agent",
					},
				},
			})
			require.NoError(t, err)

			registry := &simpleRegistry{
				agents: map[string]*agent.Agent{
					"outer-agent": outerAgent,
				},
			}

			_, err = agent.Restore(
				context.Background(),
				store,
				"run-awaiting-missing-inner",
				registry,
			)
			require.Error(t, err)
			assert.Contains(t, err.Error(), `cannot resolve inner agent "inner-agent"`)
		},
	)
}

func TestRestore_NestedApprovalToolChanged(t *testing.T) {
	t.Parallel()

	// restore parks a sub-agent's approval under a call to toolName, then
	// restores it on an outer agent that no longer has that tool.
	restore := func(t *testing.T, toolName string, outerOpts ...agent.Option) (*agent.Result, error) {
		t.Helper()

		call := llm.ToolCall{ID: "tc_inner", Function: llm.FunctionCall{Name: toolName, Arguments: `{"input":"go"}`}}
		provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("done")}}

		outerAgent := agent.New("outer-agent", newTestClient(provider), append([]agent.Option{agent.WithModel("test-model")}, outerOpts...)...)
		innerAgent := agent.New("inner-agent", newTestClient(&llmtest.Provider{}), agent.WithModel("test-model"))

		pending := llm.ToolCall{ID: "in1", Function: llm.FunctionCall{Name: "danger", Arguments: `{}`}}

		store := newMemoryCheckpointer()
		require.NoError(t, store.Save(context.Background(), "run-tool-changed", &agent.Checkpoint{
			Status:    agent.AgentStatusAwaitingApproval,
			AgentName: "outer-agent",
			Messages: []llm.Message{
				{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "go"}}},
				{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{call}},
			},
			AllToolCalls: []llm.ToolCall{call},
			InnerCheckpoints: map[string]*agent.Checkpoint{
				"tc_inner": {
					Status:           agent.AgentStatusAwaitingApproval,
					AgentName:        "inner-agent",
					PendingToolCalls: []llm.ToolCall{pending},
					PendingApprovals: []llm.ToolCall{pending},
				},
			},
			ApprovalInput: map[string]agent.ApprovalResult{"in1": {Approved: true}},
		}))

		registry := &simpleRegistry{agents: map[string]*agent.Agent{"outer-agent": outerAgent, "inner-agent": innerAgent}}

		return agent.Restore(context.Background(), store, "run-tool-changed", registry)
	}

	t.Run(
		"a removed tool answers the call as unknown",
		func(t *testing.T) {
			t.Parallel()

			result, err := restore(t, "call_inner")
			require.NoError(t, err)

			answer := result.Messages[2]
			assert.Equal(t, "tc_inner", answer.ToolCallID)
			assert.True(t, answer.IsError)
			assert.Contains(t, answer.Text(), `there is no tool named "call_inner"`)
		},
	)

	t.Run(
		"a name now taken by a handoff fails the restore",
		func(t *testing.T) {
			t.Parallel()

			specialist := agent.New("specialist", newTestClient(&llmtest.Provider{}), agent.WithModel("test-model"))

			_, err := restore(t, "transfer_to_specialist", agent.WithHandoffs(specialist))
			require.Error(t, err)
			assert.Contains(t, err.Error(), `cannot resume call to "transfer_to_specialist": not a tool`)
		},
	)
}

func TestRestore_NestedSuspendedKeepsFailedFlag(t *testing.T) {
	t.Parallel()

	failed := llm.ToolCall{ID: "tc_failed", Function: llm.FunctionCall{Name: "call_failed", Arguments: `{"input":"go"}`}}
	inner := llm.ToolCall{ID: "tc_inner", Function: llm.FunctionCall{Name: "call_inner", Arguments: `{"input":"go"}`}}

	outerAgent := agent.New(
		"outer-agent",
		newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("all done")}}),
		agent.WithModel("test-model"),
	)
	innerAgent := agent.New(
		"inner-agent",
		newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("inner done")}}),
		agent.WithModel("test-model"),
	)

	store := newMemoryCheckpointer()
	require.NoError(t, store.Save(context.Background(), "run-failed-flag", &agent.Checkpoint{
		Status:    agent.AgentStatusSuspended,
		AgentName: "outer-agent",
		Messages: []llm.Message{
			{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "go"}}},
			{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{failed, inner}},
		},
		AllToolCalls: []llm.ToolCall{failed, inner},
		CompletedCalls: []agent.CompletedCall{
			{ToolCallID: "tc_failed", Result: agent.ToolResult{Content: "Error: timeout", IsError: true}},
		},
		InnerCheckpoints: map[string]*agent.Checkpoint{
			"tc_inner": {
				Status:    agent.AgentStatusSuspended,
				AgentName: "inner-agent",
				Messages:  []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "go"}}}},
			},
		},
	}))

	registry := &simpleRegistry{agents: map[string]*agent.Agent{"outer-agent": outerAgent, "inner-agent": innerAgent}}

	result, err := agent.Restore(context.Background(), store, "run-failed-flag", registry)
	require.NoError(t, err)

	assert.Equal(t, "tc_failed", result.Messages[2].ToolCallID)
	assert.True(t, result.Messages[2].IsError)
	assert.Equal(t, "tc_inner", result.Messages[3].ToolCallID)
	assert.False(t, result.Messages[3].IsError)
}

func TestRestore_AbortWinsOverAPause(t *testing.T) {
	t.Parallel()

	type Params struct{}

	errUnlinked := errors.New("account not linked")
	read := agent.FunctionTool[Params]("read", "Reads", func(context.Context, Params) (agent.ToolResult, error) {
		return agent.ToolResult{}, &agent.AbortRunError{Err: errUnlinked}
	})

	callA := llm.ToolCall{ID: "tc_a", Function: llm.FunctionCall{Name: "ask_a", Arguments: `{"input":"go"}`}}
	callB := llm.ToolCall{ID: "tc_b", Function: llm.FunctionCall{Name: "ask_b", Arguments: `{"input":"go"}`}}

	for _, order := range [][]llm.ToolCall{{callA, callB}, {callB, callA}} {
		t.Run(order[0].ID+" first", func(t *testing.T) {
			t.Parallel()

			// inner-a pauses for approval, inner-b aborts.
			innerA := agent.New(
				"inner-a",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{ID: "a1", Function: llm.FunctionCall{Name: "risky", Arguments: `{}`}}),
				}}),
				agent.WithModel("test-model"),
				agent.WithTools(&annotatedTool{name: "risky"}),
				agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"risky"}}),
			)
			innerB := agent.New(
				"inner-b",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{ID: "b1", Function: llm.FunctionCall{Name: "read", Arguments: `{}`}}),
				}}),
				agent.WithModel("test-model"),
				agent.WithTools(read),
			)
			outer := agent.New("outer", newTestClient(&llmtest.Provider{}), agent.WithModel("test-model"))

			started := []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "go"}}}}
			store := newMemoryCheckpointer()
			require.NoError(t, store.Save(context.Background(), "run-abort", &agent.Checkpoint{
				Status:    agent.AgentStatusSuspended,
				AgentName: "outer",
				Messages: []llm.Message{
					{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "go"}}},
					{Role: llm.RoleAssistant, ToolCalls: order},
				},
				AllToolCalls: order,
				InnerCheckpoints: map[string]*agent.Checkpoint{
					"tc_a": {Status: agent.AgentStatusSuspended, AgentName: "inner-a", Messages: started},
					"tc_b": {Status: agent.AgentStatusSuspended, AgentName: "inner-b", Messages: started},
				},
			}))

			registry := &simpleRegistry{agents: map[string]*agent.Agent{"outer": outer, "inner-a": innerA, "inner-b": innerB}}

			_, err := agent.Restore(context.Background(), store, "run-abort", registry)

			var abortErr *agent.AbortRunError
			require.ErrorAs(t, err, &abortErr)
			assert.ErrorIs(t, err, errUnlinked)
		})
	}
}

func TestRestore_SubAgentKeepsItsDepth(t *testing.T) {
	t.Parallel()

	deepProvider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("deep done")}}
	// The worker already runs one level down, which is as deep as this
	// agent may be called.
	deep := agent.New("deep", newTestClient(deepProvider), agent.WithModel("test-model"), agent.WithMaxToolDepth(1))
	innerProvider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(llm.ToolCall{ID: "in1", Function: llm.FunctionCall{Name: "deep", Arguments: `{"input":"go deeper"}`}}),
			llmtest.StopResponse("inner done"),
		},
	}
	inner := agent.New("worker", newTestClient(innerProvider), agent.WithModel("test-model"), agent.WithTools(deep.AsTool("deep", "Goes deeper")))
	outer := agent.New(
		"assistant",
		newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("outer done")}}),
		agent.WithModel("test-model"),
		agent.WithTools(inner.AsTool("worker", "Cleans up")),
	)
	store := newMemoryCheckpointer()
	o1 := callWorker("o1")
	require.NoError(
		t,
		store.Save(
			context.Background(),
			"run-1",
			&agent.Checkpoint{
				Status:       agent.AgentStatusSuspended,
				AgentName:    "assistant",
				Messages:     []llm.Message{userMessage("Clean up"), {Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{o1}}},
				Turns:        1,
				AllToolCalls: []llm.ToolCall{o1},
				InnerCheckpoints: map[string]*agent.Checkpoint{
					"o1": {Status: agent.AgentStatusSuspended, AgentName: "worker", Messages: []llm.Message{userMessage("clean up")}},
				},
			},
		),
	)

	_, err := agent.Restore(
		context.Background(),
		store,
		"run-1",
		&simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": inner}},
	)
	require.NoError(t, err)

	assert.Empty(t, deepProvider.Requests(), "the depth limit holds after a restore")
	requests := innerProvider.Requests()
	require.Len(t, requests, 2)
	assert.Contains(t, toolResultText(t, requests[1], "in1"), "Error:")
}

func TestRestore_SubAgentPausedForApprovalFails(t *testing.T) {
	t.Parallel()

	inner := newWorker(&annotatedTool{name: "risky"}, llmtest.ToolCallResponse(call("in1", "risky")))
	outer := agent.New(
		"assistant",
		newTestClient(&llmtest.Provider{}),
		agent.WithModel("test-model"),
		agent.WithTools(inner.AsTool("worker", "Cleans up")),
	)
	store := newMemoryCheckpointer()
	o1 := callWorker("o1")
	require.NoError(
		t,
		store.Save(
			context.Background(),
			"run-1",
			&agent.Checkpoint{
				Status:       agent.AgentStatusSuspended,
				AgentName:    "assistant",
				Messages:     []llm.Message{userMessage("Clean up"), {Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{o1}}},
				Turns:        1,
				AllToolCalls: []llm.ToolCall{o1},
				InnerCheckpoints: map[string]*agent.Checkpoint{
					"o1": {Status: agent.AgentStatusSuspended, AgentName: "worker", Messages: []llm.Message{userMessage("clean up")}},
				},
			},
		),
	)

	_, err := agent.Restore(
		context.Background(),
		store,
		"run-1",
		&simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": inner}},
	)
	require.Error(t, err)

	// No approval checkpoint was saved, so the run must not look paused.
	_, ok := errors.AsType[*agent.InterruptedError](err)
	assert.False(t, ok, "a pause nobody can approve is a failure")
	assert.ErrorContains(t, err, "sub-agent paused for approval")

	cp, err := store.Load(context.Background(), "run-1")
	require.NoError(t, err)
	assert.Equal(t, agent.AgentStatusSuspended, cp.Status)
	assert.Contains(t, cp.InnerCheckpoints, "o1", "the call can be restored again")
}

// customWorker is a caller's suspendable tool that runs a sub-agent
// itself, at its own depth.
type customWorker struct{ child *agent.Agent }

func (*customWorker) Name() string { return "worker" }

func (*customWorker) Suspendable() {}

func (*customWorker) Definition() llm.Tool {
	return llm.Tool{Name: "worker", Parameters: json.RawMessage(`{"type":"object"}`)}
}

func (w *customWorker) Execute(ctx context.Context, _ string) (agent.ToolResult, error) {
	result, err := w.child.Run(ctx, []llm.Message{userMessage("clean up")})
	if err != nil {
		return agent.ToolResult{}, err
	}

	return agent.ToolResult{Content: result.FinalMessage().Text()}, nil
}

func TestRestore_CustomToolSubAgentKeepsItsDepth(t *testing.T) {
	t.Parallel()

	deepProvider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("deep done")}}
	// The custom tool keeps the worker at the top level, so it may still
	// call an agent limited to one level.
	deep := agent.New("deep", newTestClient(deepProvider), agent.WithModel("test-model"), agent.WithMaxToolDepth(1))
	inner := agent.New(
		"worker",
		newTestClient(
			&llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{ID: "in1", Function: llm.FunctionCall{Name: "deep", Arguments: `{"input":"go deeper"}`}}),
					llmtest.StopResponse("inner done"),
				},
			},
		),
		agent.WithModel("test-model"),
		agent.WithTools(deep.AsTool("deep", "Goes deeper")),
	)
	outer := agent.New(
		"assistant",
		newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("outer done")}}),
		agent.WithModel("test-model"),
		agent.WithTools(&customWorker{child: inner}),
	)
	store := newMemoryCheckpointer()
	o1 := callWorker("o1")
	require.NoError(
		t,
		store.Save(
			context.Background(),
			"run-1",
			&agent.Checkpoint{
				Status:       agent.AgentStatusSuspended,
				AgentName:    "assistant",
				Messages:     []llm.Message{userMessage("Clean up"), {Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{o1}}},
				Turns:        1,
				AllToolCalls: []llm.ToolCall{o1},
				InnerCheckpoints: map[string]*agent.Checkpoint{
					"o1": {Status: agent.AgentStatusSuspended, AgentName: "worker", Messages: []llm.Message{userMessage("clean up")}},
				},
			},
		),
	)

	_, err := agent.Restore(
		context.Background(),
		store,
		"run-1",
		&simpleRegistry{agents: map[string]*agent.Agent{"assistant": outer, "worker": inner}},
	)
	require.NoError(t, err)

	assert.Len(t, deepProvider.Requests(), 1, "the restore keeps the depth the run had")
}
