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
	"encoding/json"
	"fmt"

	"go.probo.inc/probo/pkg/llm"
)

// checkpointVersion is the format of the checkpoints this engine saves.
// Raise it for a change an older engine would misread; a field whose zero
// value keeps the old behavior does not need it.
const checkpointVersion = 1

type (
	AgentStatus string

	// AgentConfig captures the subset of agent options that must remain
	// stable across a suspend/restore cycle to keep the run coherent.
	// Currently that is only MaxTurns, because Checkpoint.Turns is a
	// counter compared against it — if the live agent's bound were
	// lowered below the saved counter we would either short-circuit the
	// restored run or fail the warning at restoreSuspended. Other loop
	// bounds (maxEmptyOutputRetries, maxToolDepth) are read live: the
	// checkpoint keeps the retries used, not their bound. Live
	// references (tools, handoffs, hooks, LLM client, approval
	// callbacks, guardrails) are intentionally not snapshotted so
	// deploys can update behavior while runs are paused.
	AgentConfig struct {
		MaxTurns int
	}

	// Checkpoint is stored as JSON under its Go field names: checkpoints
	// saved before Version existed use them, so fields get no JSON tags.
	Checkpoint struct {
		// Version is the format the checkpoint was saved in. One saved
		// before formats were numbered has 0 and reads as it is. Restore
		// refuses a newer one.
		Version       int
		Status        AgentStatus
		AgentName     string
		Config        AgentConfig
		Messages      []llm.Message
		Usage         llm.Usage
		Turns         int
		ToolUsedInRun bool
		// Synthesis records that the agent was asked for its structured
		// output after exploring with tools, and EmptyOutputRetries the
		// empty answers retried since its last tool call, so a restored
		// run goes on in that phase.
		Synthesis          bool
		EmptyOutputRetries int

		// Approval-interrupted checkpoints carry pending tool calls.
		PendingToolCalls []llm.ToolCall
		PendingApprovals []llm.ToolCall
		Denied           map[string]string         // refusal by tool call ID
		ApprovalInput    map[string]ApprovalResult // keyed by tool call ID

		// PendingMessages were added while the run was stopped, by
		// SteerCheckpoint or ResumeInput.Messages. The run puts them after
		// the results of the batch it resumes, or after Messages when there
		// is none, before its next model call; a checkpoint saved before
		// then keeps them here.
		PendingMessages []llm.Message

		// Nested agent-as-tool suspension: one entry per suspended inner agent.
		AllToolCalls     []llm.ToolCall
		InnerCheckpoints map[string]*Checkpoint
		CompletedCalls   []CompletedCall

		// Extensions holds the state of features outside the loop, by
		// feature name. A restored run keeps it in the checkpoints it
		// saves, even when this engine does not know the feature, and so
		// does a run resumed from one of its pauses. Each checkpoint has
		// its own map, but they share the payloads: replace a payload
		// instead of writing into it.
		Extensions map[string]json.RawMessage
	}

	CompletedCall struct {
		ToolCallID string
		Result     ToolResult
		// Refused marks a call that never ran: it was denied, or named no
		// tool. The tool-use behavior does not see it.
		Refused bool
	}

	// Checkpointer is worker-internal. Implementations may use raw
	// run IDs because public API/service methods perform tenant scoping and
	// authorization before a run reaches the worker. While Restore runs the
	// calls of a decided approval, it saves after each call that completes,
	// one save at a time.
	Checkpointer interface {
		Save(ctx context.Context, runID string, cp *Checkpoint) error
		Load(ctx context.Context, runID string) (*Checkpoint, error)
	}

	AgentRegistry interface {
		Agent(name string) (*Agent, error)
	}

	SuspendedError struct {
		RunID      string      // Set when the outer loop has a store+runID (worker-managed).
		Checkpoint *Checkpoint // Set when returning from an inner agent-as-tool (no store).
	}
)

const (
	AgentStatusSuspended        AgentStatus = "suspended"
	AgentStatusAwaitingApproval AgentStatus = "awaiting_approval"
)

func (e *SuspendedError) Error() string {
	return "agent run suspended"
}

// checkVersion refuses a checkpoint saved by a newer engine, which this
// one could misread.
func checkVersion(cp *Checkpoint) error {
	if cp.Version > checkpointVersion {
		return fmt.Errorf("checkpoint version %d is newer than %d", cp.Version, checkpointVersion)
	}

	return nil
}
