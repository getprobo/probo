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
	"errors"
	"fmt"
	"maps"

	"go.probo.inc/probo/pkg/llm"
)

// ErrApprovalDecisionsMismatch is returned by MergeApprovalDecisions when
// the supplied decisions do not cover exactly the checkpoint's pending
// approvals. A missing decision would resume as an implicit denial, so
// partial submissions are rejected.
var ErrApprovalDecisionsMismatch = errors.New("approval decisions do not match the checkpoint's pending approvals")

type (
	// ApprovalConfig decides which tool calls a person must approve. The
	// first of ShouldApproveTool, ShouldApprove and ToolNames that is set
	// decides.
	ApprovalConfig struct {
		ToolNames     []string
		ShouldApprove func(ctx context.Context, toolCall llm.ToolCall) bool
		// ShouldApproveTool decides from the tool's definition, its
		// annotations included, as well as the call.
		ShouldApproveTool func(ctx context.Context, def llm.Tool, call llm.ToolCall) ApprovalRequirement

		toolNameSet map[string]struct{}
	}

	// ApprovalRequirement is the decision for one tool call. The zero
	// value runs the call.
	ApprovalRequirement struct {
		// Required pauses the run until a person approves or denies the
		// call.
		Required bool
		// Deny, when not empty, refuses the call without asking anyone,
		// and becomes the call's result. An empty Deny refuses nothing.
		// Use it where no person can answer, such as a scheduled run. It
		// takes precedence over Required.
		Deny string
	}

	ApprovalResult struct {
		Approved bool
		Message  string
	}

	ResumeInput struct {
		Approvals map[string]ApprovalResult
	}
)

// MergeApprovalDecisions decodes an awaiting-approval checkpoint, records
// the human decisions into its ApprovalInput, and returns the re-encoded
// checkpoint ready to be persisted. decisions is keyed by pending
// tool-call ID and must cover exactly the checkpoint's pending approvals;
// otherwise ErrApprovalDecisionsMismatch is returned.
func MergeApprovalDecisions(
	raw json.RawMessage,
	decisions map[string]ApprovalResult,
) (json.RawMessage, error) {
	var cp Checkpoint
	if err := json.Unmarshal(raw, &cp); err != nil {
		return nil, fmt.Errorf("cannot unmarshal checkpoint: %w", err)
	}

	// Saving it again would drop what a newer engine added.
	if err := checkVersion(&cp); err != nil {
		return nil, fmt.Errorf("cannot merge approval decisions: %w", err)
	}

	pending := make(map[string]struct{}, len(cp.PendingApprovals))
	for _, toolCall := range cp.PendingApprovals {
		pending[toolCall.ID] = struct{}{}
	}

	if len(decisions) != len(pending) {
		return nil, ErrApprovalDecisionsMismatch
	}

	for id := range decisions {
		if _, ok := pending[id]; !ok {
			return nil, ErrApprovalDecisionsMismatch
		}
	}

	if cp.ApprovalInput == nil {
		cp.ApprovalInput = make(map[string]ApprovalResult, len(decisions))
	}

	maps.Copy(cp.ApprovalInput, decisions)

	data, err := json.Marshal(&cp)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal checkpoint: %w", err)
	}

	return data, nil
}

func buildToolNameSet(names []string) map[string]struct{} {
	if len(names) == 0 {
		return nil
	}

	set := make(map[string]struct{}, len(names))
	for _, name := range names {
		set[name] = struct{}{}
	}

	return set
}

// RequireApprovalForDestructive asks a person before each call to a tool
// whose annotations do not say it leaves data intact. As in MCP, a tool
// without annotations is treated as destructive: today that includes every
// FunctionTool, agent tool and handoff. The hints are the MCP server's own
// claim, which MCP says to trust only from a trusted server.
func RequireApprovalForDestructive() ApprovalConfig {
	return ApprovalConfig{
		ShouldApproveTool: func(_ context.Context, def llm.Tool, _ llm.ToolCall) ApprovalRequirement {
			return ApprovalRequirement{Required: def.Annotations.IsDestructive()}
		},
	}
}

func (c *ApprovalConfig) requirement(ctx context.Context, def llm.Tool, tc llm.ToolCall) ApprovalRequirement {
	switch {
	case c == nil:
		return ApprovalRequirement{}
	case c.ShouldApproveTool != nil:
		return c.ShouldApproveTool(ctx, def, tc)
	case c.ShouldApprove != nil:
		return ApprovalRequirement{Required: c.ShouldApprove(ctx, tc)}
	}

	_, ok := c.toolNameSet[tc.Function.Name]

	return ApprovalRequirement{Required: ok}
}
