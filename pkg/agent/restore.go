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

package agent

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/llm"
)

// Restore continues a previously suspended or approval-interrupted agent run
// from its last persisted checkpoint. The registry must contain all agents
// that may have been active (including handoff targets). ctx follows Run's
// graceful-suspend contract. The run's options are not in the checkpoint:
// pass them again. The run keeps saving to store under runID, whatever
// WithCheckpointer says. The checkpoint's PendingMessages, which
// SteerCheckpoint adds, go where ResumeInput.Messages go, or after the
// history of a suspended run, once the input guardrails pass them.
func Restore(
	ctx context.Context,
	store Checkpointer,
	runID string,
	registry AgentRegistry,
	opts ...RunOption,
) (*Result, error) {
	ro := newRunOpts(opts)

	ro.checkpointer, ro.runID = store, runID

	cp, err := store.Load(ctx, runID)
	if err != nil {
		return nil, fmt.Errorf("cannot load checkpoint: %w", err)
	}

	if cp == nil {
		return nil, fmt.Errorf("cannot restore: no checkpoint for run %s", runID)
	}

	if err := checkVersion(cp); err != nil {
		return nil, fmt.Errorf("cannot restore: %w", err)
	}

	agent, err := registry.Agent(cp.AgentName)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve agent %q: %w", cp.AgentName, err)
	}

	agent = applyCheckpointConfig(agent, cp.Config)

	return restoreCheckpoint(ctx, agent, cp, registry, ro)
}

// applyCheckpointConfig returns a clone of agent with the bounds from
// the checkpoint snapshot overriding the live values. Zero values in
// cfg fall through to the live agent so older checkpoints written
// before the Config field existed, or test-constructed Checkpoint
// literals that omit Config, still resume correctly.
func applyCheckpointConfig(agent *Agent, cfg AgentConfig) *Agent {
	if cfg.MaxTurns <= 0 {
		return agent
	}

	return agent.Clone(WithMaxTurns(cfg.MaxTurns))
}

func restoreCheckpoint(
	ctx context.Context,
	agent *Agent,
	cp *Checkpoint,
	registry AgentRegistry,
	ro runOpts,
) (*Result, error) {
	ctx = withRunHooks(ctx, ro.hooks)

	emitHook(ctx, agent, func(h RunHooks) { h.OnRunRestore(ctx, agent, cp) })

	switch cp.Status {
	case AgentStatusSuspended:
		return restoreSuspended(ctx, agent, cp, registry, ro)

	case AgentStatusAwaitingApproval:
		return restoreAwaitingApproval(ctx, agent, cp, registry, ro)

	default:
		return nil, fmt.Errorf("cannot restore: unknown checkpoint status %q", cp.Status)
	}
}

func restoreSuspended(
	ctx context.Context,
	agent *Agent,
	cp *Checkpoint,
	registry AgentRegistry,
	ro runOpts,
) (*Result, error) {
	if len(cp.InnerCheckpoints) > 0 {
		return restoreNestedSuspended(ctx, agent, cp, registry, ro)
	}

	return continueFromMessages(ctx, agent, cp.Messages, cp, ro)
}

func continueFromMessages(
	ctx context.Context,
	agent *Agent,
	messages []llm.Message,
	cp *Checkpoint,
	ro runOpts,
) (*Result, error) {
	messagesCopy := make([]llm.Message, len(messages))
	copy(messagesCopy, messages)

	ro = ro.continued(cp.Usage, cp.Turns)
	ro.restored = cp

	return coreLoop(ctx, agent, messagesCopy, ro)
}

func restoreNestedSuspended(
	ctx context.Context,
	agent *Agent,
	cp *Checkpoint,
	registry AgentRegistry,
	ro runOpts,
) (*Result, error) {
	// saveCtx survives an outer cancel so partial restore progress
	// is persisted before SuspendedError surfaces.
	saveCtx := context.WithoutCancel(ctx)

	// Messages added to the run are checked before any sub-agent works for
	// them, as they are before a resumed batch.
	if len(cp.PendingMessages) > 0 {
		if err := runInputGuardrails(ctx, agent, append(slices.Clip(cp.Messages), cp.PendingMessages...)); err != nil {
			ro.onEvent(ctx, StreamEvent{Type: StreamEventError, Agent: agent, Err: err})
			agent.logger.ErrorCtx(ctx, "input guardrail tripped", llm.ErrorAttr(ctx, err))

			return nil, err
		}

		ro.pendingChecked = true
	}

	type nestedRestoreEntry struct {
		toolCall            llm.ToolCall
		originalCheckpoint  *Checkpoint
		suspendedCheckpoint *Checkpoint
		paused              *InterruptedError
		result              ToolResult
		completed           bool
		err                 error
	}

	// The tools tell an AsTool sub-agent from a custom tool's, and spare
	// typed sub-agents the result limit. Resolved before any sub-agent
	// runs, so a failure leaves the checkpoint as saved, for a later
	// Restore: the run cannot finish without its tools anyway.
	_, toolMap, err := agent.resolveTools(saveCtx)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve tools for restore: %w", err)
	}

	completedByID := make(map[string]ToolResult, len(cp.CompletedCalls))
	for _, cc := range cp.CompletedCalls {
		completedByID[cc.ToolCallID] = cc.Result
	}

	entries := make([]nestedRestoreEntry, len(cp.AllToolCalls))

	var wg sync.WaitGroup

	for i, tc := range cp.AllToolCalls {
		entries[i].toolCall = tc

		result, ok := completedByID[tc.ID]
		if ok {
			entries[i].result = result
			entries[i].completed = true

			continue
		}

		innerCP, ok := cp.InnerCheckpoints[tc.ID]
		if !ok {
			entries[i].err = fmt.Errorf("cannot restore nested tool call %q: missing inner checkpoint", tc.ID)
			continue
		}

		entries[i].originalCheckpoint = innerCP

		innerAgent, err := registry.Agent(innerCP.AgentName)
		if err != nil {
			entries[i].err = fmt.Errorf("cannot resolve inner agent %q: %w", innerCP.AgentName, err)
			continue
		}

		innerAgent = applyCheckpointConfig(innerAgent, innerCP.Config)

		wg.Add(1)

		go func(i int, tc llm.ToolCall, innerAgent *Agent, innerCP *Checkpoint) {
			defer wg.Done()

			// As in Run, the sub-agent saves nothing and fires none of the
			// run's hooks, and an AsTool sub-agent runs one level down.
			innerCtx := ctx

			if t, ok := toolMap[tc.Function.Name].(Tool); ok {
				if _, ok := unwrapTool(t).(*agentTool); ok {
					innerCtx = context.WithValue(ctx, agentToolDepthKey{}, agentToolDepth(ctx)+1)
				}
			}

			result, err := restoreCheckpoint(innerCtx, innerAgent, innerCP, registry, runOpts{callLLM: ro.callLLM, onEvent: ro.onEvent})
			if err != nil {
				if se, ok := errors.AsType[*SuspendedError](err); ok {
					if se.Checkpoint == nil {
						entries[i].err = fmt.Errorf("cannot restore nested tool call %q: missing suspension checkpoint", tc.ID)
						return
					}

					entries[i].suspendedCheckpoint = se.Checkpoint

					return
				}

				// The sub-agent's own pause, not an error that wraps one.
				if ie, ok := err.(*InterruptedError); ok {
					entries[i].paused = ie

					return
				}

				entries[i].err = fmt.Errorf("cannot restore nested tool call %q: %w", tc.ID, err)

				return
			}

			// shortcut: the restored answer skips the outer tool, its wrappers
			// and output check; finish through it if a wrapper reshapes answers.
			entries[i].result = ToolResult{Content: result.FinalMessage().Text()}
			entries[i].completed = true
		}(i, tc, innerAgent, innerCP)
	}

	wg.Wait()

	messages := make([]llm.Message, len(cp.Messages))
	copy(messages, cp.Messages)

	completedCalls := make([]CompletedCall, 0, len(cp.AllToolCalls))
	remainingInner := make(map[string]*Checkpoint)

	var (
		restoreErr error
		paused     *InterruptedError
	)

	for _, entry := range entries {
		if entry.paused != nil && paused == nil {
			// Kept as the pause it reached, so restoring it again waits on
			// the same approvals without calling the sub-agent's model.
			inner, err := approvalCheckpoint(entry.paused)
			if err != nil {
				entry.err = fmt.Errorf("cannot restore nested tool call %q: %w", entry.toolCall.ID, err)
			} else {
				paused = entry.paused
				remainingInner[entry.toolCall.ID] = inner

				continue
			}
		} else if entry.paused != nil {
			// A run waits on one sub-agent: the others are answered as Run
			// answers them.
			entry.result = ToolResult{Content: fmt.Sprintf("Error: %s", entry.paused.Error()), IsError: true}
			entry.completed = true
		}

		switch {
		case entry.err != nil:
			if entry.originalCheckpoint != nil {
				remainingInner[entry.toolCall.ID] = entry.originalCheckpoint
			}

			if restoreErr == nil {
				restoreErr = entry.err
			}

			continue

		case entry.suspendedCheckpoint != nil:
			remainingInner[entry.toolCall.ID] = entry.suspendedCheckpoint
			continue

		case !entry.completed:
			if restoreErr == nil {
				restoreErr = fmt.Errorf("cannot restore nested tool call %q: no result", entry.toolCall.ID)
			}

			continue
		}

		completedCalls = append(
			completedCalls,
			CompletedCall{
				ToolCallID: entry.toolCall.ID,
				Result:     entry.result,
			},
		)
		messages = append(
			messages,
			llm.Message{
				Role:       llm.RoleTool,
				ToolCallID: entry.toolCall.ID,
				Parts:      []llm.Part{llm.TextPart{Text: clampToolResult(entry.result.Content, agent.toolResultCap(entry.toolCall.Function.Name, toolMap))}},
				IsError:    entry.result.IsError,
			},
		)
	}

	// A fatal error ends the run, whatever the other calls did.
	for _, entry := range entries {
		if _, ok := errors.AsType[*AbortRunError](entry.err); ok {
			restoreErr = entry.err

			break
		}
	}

	saveProgress := func() (*Checkpoint, error) {
		next := *cp
		next.Version = checkpointVersion
		next.InnerCheckpoints = remainingInner
		next.Extensions = maps.Clone(cp.Extensions)
		next.CompletedCalls = completedCalls

		// Only the paused call is left: the run waits on its approvals.
		if paused != nil && restoreErr == nil && len(remainingInner) == 1 {
			next.Status = AgentStatusAwaitingApproval
			next.PendingToolCalls = paused.ToolCalls
			next.PendingApprovals = paused.PendingApprovals
			next.Denied = paused.Denied
			next.ApprovalInput = nil
		}

		if ro.checkpointer != nil && ro.runID != "" {
			if err := ro.checkpointer.Save(saveCtx, ro.runID, &next); err != nil {
				return nil, fmt.Errorf("cannot save nested restore progress: %w", err)
			}

			emitHook(saveCtx, agent, func(h RunHooks) { h.OnRunSnapshot(saveCtx, agent, &next) })
		}

		return &next, nil
	}

	if restoreErr != nil {
		if _, err := saveProgress(); err != nil {
			return nil, errors.Join(restoreErr, err)
		}

		return nil, restoreErr
	}

	if len(remainingInner) > 0 {
		next, err := saveProgress()
		if err != nil {
			return nil, err
		}

		if next.Status == AgentStatusAwaitingApproval {
			return restoreAwaitingApproval(ctx, agent, next, registry, ro)
		}

		return nil, &SuspendedError{RunID: ro.runID, Checkpoint: next}
	}

	return continueFromMessages(ctx, agent, messages, cp, ro)
}

func restoreAwaitingApproval(
	ctx context.Context,
	agent *Agent,
	cp *Checkpoint,
	registry AgentRegistry,
	ro runOpts,
) (*Result, error) {
	// Reconstruct an InterruptedError from the checkpoint.
	ie := &InterruptedError{
		ToolCalls:        cp.PendingToolCalls,
		PendingApprovals: cp.PendingApprovals,
		Denied:           cp.Denied,
		Agent:            agent,
		Messages:         cp.Messages,
		Usage:            cp.Usage,
		Turns:            cp.Turns,
		state:            cp,
	}

	// Reconstruct outerState if this was a nested interruption.
	if len(cp.InnerCheckpoints) > 0 {
		if len(cp.InnerCheckpoints) > 1 {
			return nil, fmt.Errorf("cannot restore approval checkpoint: expected one inner checkpoint, got %d", len(cp.InnerCheckpoints))
		}

		for toolCallID, innerCP := range cp.InnerCheckpoints {
			innerAgent, err := registry.Agent(innerCP.AgentName)
			if err != nil {
				return nil, fmt.Errorf("cannot resolve inner agent %q: %w", innerCP.AgentName, err)
			}

			innerAgent = applyCheckpointConfig(innerAgent, innerCP.Config)

			innerIE := &InterruptedError{
				ToolCalls:        innerCP.PendingToolCalls,
				PendingApprovals: innerCP.PendingApprovals,
				Denied:           innerCP.Denied,
				Agent:            innerAgent,
				Messages:         innerCP.Messages,
				Usage:            innerCP.Usage,
				Turns:            innerCP.Turns,
				state:            innerCP,
			}

			ie.Agent = innerAgent
			ie.Messages = innerCP.Messages
			ie.Usage = innerCP.Usage
			ie.Turns = innerCP.Turns
			ie.ToolCalls = innerCP.PendingToolCalls
			ie.PendingApprovals = innerCP.PendingApprovals
			ie.Denied = innerCP.Denied

			ie.outerState = &outerLoopState{
				agent:          agent,
				messages:       cp.Messages,
				usage:          cp.Usage,
				turns:          cp.Turns,
				allToolCalls:   cp.AllToolCalls,
				toolCallID:     toolCallID,
				completedCalls: cp.CompletedCalls,
				innerInterrupt: innerIE,
			}

			break
		}
	}

	if len(cp.ApprovalInput) > 0 {
		if ro.checkpointer != nil {
			record := recorder(ctx, agent, cp, ro)
			ie.record = record("")

			// A sub-agent's approved calls run in the sub-agent, and the
			// call that resumes it in the outer batch.
			if outer := ie.outerState; outer != nil {
				outer.record = ie.record
				outer.innerInterrupt.record = record(outer.toolCallID)
			}
		}

		return resumeWithOpts(ctx, ie, ResumeInput{Approvals: cp.ApprovalInput}, ro)
	}

	return nil, ie
}

// recorder returns a function that makes, for the calls of cp's batch or,
// given its call ID, of the sub-agent cp holds, the function that adds a
// call that ran to them and saves cp with it. A retried restore then
// answers the call with its result instead of running it again.
func recorder(ctx context.Context, agent *Agent, cp *Checkpoint, ro runOpts) func(innerID string) func(CompletedCall) {
	var mu sync.Mutex

	// The run's hooks may keep each checkpoint they are given, so a save
	// never changes one: it makes the next.
	last := cp

	// A call that ran is saved even when the run is asked to stop.
	ctx = context.WithoutCancel(ctx)

	return func(innerID string) func(CompletedCall) {
		return func(cc CompletedCall) {
			mu.Lock()
			defer mu.Unlock()

			next := *last
			next.Version = checkpointVersion
			next.Extensions = maps.Clone(last.Extensions)

			if innerID == "" {
				next.CompletedCalls = append(slices.Clip(last.CompletedCalls), cc)
			} else {
				inner := *last.InnerCheckpoints[innerID]
				inner.CompletedCalls = append(slices.Clip(inner.CompletedCalls), cc)
				next.InnerCheckpoints = maps.Clone(last.InnerCheckpoints)
				next.InnerCheckpoints[innerID] = &inner
			}

			// Kept even when the save fails, so the next save holds it.
			last = &next

			// shortcut: best effort, like the checkpoint after a tool turn;
			// fail the run instead if a store must keep every call.
			if err := ro.checkpointer.Save(ctx, ro.runID, &next); err != nil {
				agent.logger.ErrorCtx(ctx, "cannot save the result of a resumed tool call", log.String("tool_call_id", cc.ToolCallID), llm.ErrorAttr(ctx, err))

				return
			}

			emitHook(ctx, agent, func(h RunHooks) { h.OnRunSnapshot(ctx, agent, &next) })
		}
	}
}
