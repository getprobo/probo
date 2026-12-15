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

// Package agentrunner runs agent conversations from a durable queue. A
// worker leases one execution at a time, runs its oldest input under a
// heartbeat, retries or dead-letters it on failure, parks it when it
// awaits approval or suspends at shutdown, and ends the turn when the
// heartbeat reports a stop. The consumer's Store keeps the state.
package agentrunner

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"go.probo.inc/probo/pkg/agent"
)

type (
	// Lease names a claimed execution and the owner token holding it.
	Lease struct {
		ID    string
		Owner string
	}

	// Execution is a claimed execution. Row is the consumer's own record,
	// passed through to its Store and Preparer.
	Execution[E any] struct {
		Lease
		StartAgentName string
		// SessionMessages is the conversation so far, as JSON
		// []llm.Message.
		SessionMessages json.RawMessage
		// Checkpoint is the run to restore, or nil to start a new one.
		Checkpoint   json.RawMessage
		AttemptCount int
		MaxAttempts  int
		// StopRequested reports whether, at the claim, a stop was asked
		// and no commit had cleared it yet.
		StopRequested bool
		Row           E
	}

	// Input is a queued input. Message is one llm.Message as JSON.
	Input[I any] struct {
		ID           string
		Message      json.RawMessage
		AttemptCount int
		MaxAttempts  int
		Row          I
	}

	// Store keeps executions and their inputs. Heartbeat, SaveCheckpoint,
	// Commit, RecordFailure, DeadLetter and Release write only while the
	// owner token holds the lease, and return an error wrapping
	// ErrLeaseLost otherwise. Methods that write several rows do it in one
	// transaction and lock the execution before its inputs.
	Store[E, I any] interface {
		// Claim leases the next runnable execution to owner and counts an
		// attempt. It returns nil, nil when there is none.
		Claim(ctx context.Context, owner string) (*Execution[E], error)
		// Heartbeat extends the lease and reports whether a stop is asked.
		Heartbeat(ctx context.Context, l Lease) (stopRequested bool, err error)
		// RecoverStale releases the leases whose heartbeat is older than
		// staleAfter.
		RecoverStale(ctx context.Context, staleAfter time.Duration) error
		// LoadInputs returns the inputs pinned to the execution while they
		// are pending, or else pins and returns up to limit pending
		// inputs, oldest first.
		LoadInputs(ctx context.Context, e *Execution[E], limit int) ([]*Input[I], error)
		SaveCheckpoint(ctx context.Context, e *Execution[E], cp json.RawMessage) error
		// Commit marks the inputs processed, stores the session and
		// releases the execution idle, without its checkpoint or stop
		// request: a stop left set would end every later turn unread.
		Commit(ctx context.Context, e *Execution[E], in []*Input[I], session json.RawMessage) error
		// RecordFailure counts a failed attempt and releases the execution
		// until nextAttemptAt, keeping its checkpoint and stop request. When
		// a stop is asked, it sets no delay: the next claim ends the turn.
		RecordFailure(ctx context.Context, e *Execution[E], in []*Input[I], msg string, nextAttemptAt time.Time) error
		// DeadLetter fails the execution and its inputs for good.
		DeadLetter(ctx context.Context, e *Execution[E], in []*Input[I], msg string) error
		// Release parks the execution in status with its checkpoint. When a
		// stop is asked, it leaves the execution claimable instead, so the
		// next claim ends it.
		Release(ctx context.Context, e *Execution[E], status agent.AgentStatus) error
	}

	// Preparer attaches what a run needs before each run, a restored one
	// included: trusted context, the agent registry and run options such
	// as hooks. Restore does not keep options, so they are passed again.
	Preparer[E, I any] interface {
		Prepare(
			ctx context.Context,
			e *Execution[E],
			in *Input[I],
		) (context.Context, agent.AgentRegistry, []agent.RunOption, error)
	}
)

var ErrLeaseLost = errors.New("agent execution lease lost")
