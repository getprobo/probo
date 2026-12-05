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

package agentexecution

import (
	"errors"
)

var (
	// ErrAgentExecutionNotFound is returned when the target agent execution does not
	// exist. It wraps coredata.ErrResourceNotFound so callers depend on the
	// agentexecution API rather than the underlying data layer.
	ErrAgentExecutionNotFound = errors.New("agent execution not found")

	// ErrNotAwaitingApproval is returned when an approval decision or a
	// steering input is submitted for a run that is not currently parked
	// in AWAITING_APPROVAL.
	ErrNotAwaitingApproval = errors.New("agent execution is not awaiting approval")

	// ErrInputNotPending is returned when a run is steered with an input
	// that is not its own, is processed or dead-lettered, is the input of
	// the turn parked on approval, or was queued after another pending
	// input that parked turn does not hold: steer with the oldest first.
	ErrInputNotPending = errors.New("agent input is not pending for this agent execution")

	// ErrInputIdentityMismatch is returned when a run is steered with an
	// input whose identity is not the parked turn's, or that has none: the
	// resumed turn runs as that turn's identity.
	ErrInputIdentityMismatch = errors.New("agent input identity does not match the parked turn")

	// ErrNotRunning is returned when a run is asked to stop with no turn
	// in flight, or after it failed for good.
	ErrNotRunning = errors.New("agent execution has no turn in flight")

	// ErrApprovalDecisionsMismatch is returned when the submitted decisions
	// do not cover exactly the run's pending approvals. It shields callers
	// from the agent package's internal mismatch error.
	ErrApprovalDecisionsMismatch = errors.New("approval decisions do not match the run's pending approvals")
)
