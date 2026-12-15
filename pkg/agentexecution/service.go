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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/agentrunner"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/page"
)

type Service struct {
	pg *pg.Client
}

func NewService(pgClient *pg.Client) *Service {
	return &Service{pg: pgClient}
}

func (s *Service) Get(
	ctx context.Context,
	scope coredata.Scoper,
	agentExecutionID gid.GID,
) (*coredata.AgentExecution, error) {
	run := &coredata.AgentExecution{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := run.LoadByID(ctx, conn, scope, agentExecutionID); err != nil {
				return fmt.Errorf("cannot load agent execution: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return run, nil
}

func (s *Service) ListForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[coredata.AgentExecutionOrderField],
) (*page.Page[*coredata.AgentExecution, coredata.AgentExecutionOrderField], error) {
	var runs coredata.AgentExecutions

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, conn, scope, organizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			if err := runs.LoadByOrganizationID(ctx, conn, scope, organization.ID, cursor); err != nil {
				return fmt.Errorf("cannot load agent executions: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(runs, cursor), nil
}

// SubmitApproval records human approval decisions for a run parked in
// AWAITING_APPROVAL and requeues it to IDLE so a worker resumes it.
// decisions is keyed by pending tool-call ID and must cover exactly the
// run's pending approvals (a missing decision would be treated as an
// implicit denial on resume, so partial submissions are rejected). The
// refreshed run is returned.
func (s *Service) SubmitApproval(
	ctx context.Context,
	scope coredata.Scoper,
	agentExecutionID gid.GID,
	decisions map[string]agent.ApprovalResult,
) (*coredata.AgentExecution, error) {
	run := &coredata.AgentExecution{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := run.LoadByIDForUpdate(ctx, tx, scope, agentExecutionID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrAgentExecutionNotFound
				}

				return fmt.Errorf("cannot load agent execution: %w", err)
			}

			if run.Status != coredata.AgentExecutionStatusAwaitingApproval {
				return ErrNotAwaitingApproval
			}

			if run.Checkpoint == nil {
				return fmt.Errorf("agent execution %s has no checkpoint", agentExecutionID)
			}

			checkpoint, err := agent.MergeApprovalDecisions(run.Checkpoint, decisions)
			if err != nil {
				if errors.Is(err, agent.ErrApprovalDecisionsMismatch) {
					return ErrApprovalDecisionsMismatch
				}

				return fmt.Errorf("cannot merge approval decisions: %w", err)
			}

			run.Checkpoint = checkpoint
			run.Status = coredata.AgentExecutionStatusIdle
			run.StartedAt = nil
			run.UpdatedAt = time.Now()

			if err := run.RequeueForApprovalResume(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot requeue agent execution for approval resume: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return run, nil
}

// Steer answers a run parked in AWAITING_APPROVAL with one of its queued
// inputs instead of decisions: each undecided call is denied with reason,
// and the input's message reaches the model before its next call. The
// input is marked processed and the run requeued to IDLE in one
// transaction. If the resumed turn then fails, an input guardrail trip
// on that message included, the failure is recorded on the parked turn's
// input and the run, not on the steering input.
func (s *Service) Steer(
	ctx context.Context,
	scope coredata.Scoper,
	agentExecutionID gid.GID,
	agentInputID gid.GID,
	reason string,
) error {
	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			run := &coredata.AgentExecution{}
			if err := run.LoadByIDForUpdate(ctx, tx, scope, agentExecutionID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrAgentExecutionNotFound
				}

				return fmt.Errorf("cannot load agent execution: %w", err)
			}

			if run.Status != coredata.AgentExecutionStatusAwaitingApproval {
				return ErrNotAwaitingApproval
			}

			if run.Checkpoint == nil {
				return fmt.Errorf("agent execution %s has no checkpoint", agentExecutionID)
			}

			input := &coredata.AgentInput{}
			if err := input.LoadByID(ctx, tx, scope, agentInputID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrInputNotPending
				}

				return fmt.Errorf("cannot load agent input: %w", err)
			}

			// The parked turn commits its own input when it resumes:
			// steering with it would add it twice.
			if input.AgentExecutionID != run.ID ||
				input.ProcessedAt != nil ||
				input.DeadLetteredAt != nil ||
				slices.Contains(run.ProcessingInputIDs, input.ID.String()) {
				return ErrInputNotPending
			}

			if len(run.ProcessingInputIDs) == 0 {
				return fmt.Errorf("agent execution %s has no parked input", agentExecutionID)
			}

			// The resumed turn runs as the parked turn's identity: a
			// message from anyone else would act under it.
			for _, id := range run.ProcessingInputIDs {
				parkedID, err := gid.ParseGID(id)
				if err != nil {
					return fmt.Errorf("cannot parse parked agent input id: %w", err)
				}

				parked := &coredata.AgentInput{}
				if err := parked.LoadByID(ctx, tx, scope, parkedID); err != nil {
					return fmt.Errorf("cannot load parked agent input: %w", err)
				}

				if !sameIdentity(parked.IdentityID, input.IdentityID) {
					return ErrInputIdentityMismatch
				}
			}

			var message llm.Message
			if err := json.Unmarshal(input.Message, &message); err != nil {
				return fmt.Errorf("cannot unmarshal input %s: %w", input.ID, err)
			}

			checkpoint, err := agent.SteerCheckpoint(run.Checkpoint, reason, message)
			if err != nil {
				return fmt.Errorf("cannot steer agent execution: %w", err)
			}

			// The runner would refuse to load it.
			if len(checkpoint) > agentrunner.MaxCheckpointBytes {
				return fmt.Errorf(
					"cannot steer agent execution: checkpoint size %d exceeds limit %d",
					len(checkpoint),
					agentrunner.MaxCheckpointBytes,
				)
			}

			now := time.Now()

			if err := input.MarkSteered(ctx, tx, scope, now); err != nil {
				// An older input is still queued: it goes first.
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrInputNotPending
				}

				return fmt.Errorf("cannot mark agent input steered: %w", err)
			}

			run.Checkpoint = checkpoint
			run.Status = coredata.AgentExecutionStatusIdle
			run.StartedAt = nil
			run.UpdatedAt = now

			if err := run.RequeueForApprovalResume(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot requeue agent execution for approval resume: %w", err)
			}

			return nil
		},
	)
}

// Stop asks the run's turn in flight to stop. Its worker sees the request
// within one heartbeat interval and ends the turn at its next turn
// boundary, once the model call in flight and the tool calls it asks for
// return, or the input guardrails of a turn that has just started: the
// turn's input is processed and the run goes idle, not failed, with no
// checkpoint; an input the input guardrails reject still fails
// the turn. A run parked on approval goes back to a worker,
// which denies its undecided calls and ends it with no model call; the
// calls of that batch that needed no approval, or were approved before
// the stop, still run. The next queued input then runs as usual, unless
// hold is set: the inputs queued until now then wait for a newer input,
// and all run, oldest first, once it arrives.
func (s *Service) Stop(
	ctx context.Context,
	scope coredata.Scoper,
	agentExecutionID gid.GID,
	hold bool,
) error {
	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			run := &coredata.AgentExecution{}
			if err := run.LoadByIDForUpdate(ctx, tx, scope, agentExecutionID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrAgentExecutionNotFound
				}

				return fmt.Errorf("cannot load agent execution: %w", err)
			}

			inFlight := run.ProcessingOwnerToken != nil ||
				run.Checkpoint != nil ||
				len(run.ProcessingInputIDs) > 0
			if !inFlight || run.DeadLetteredAt != nil {
				return ErrNotRunning
			}

			if err := run.RequestStop(ctx, tx, scope, hold, time.Now()); err != nil {
				return fmt.Errorf("cannot request agent execution stop: %w", err)
			}

			return nil
		},
	)
}

func (s *Service) CountForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			runs := &coredata.AgentExecutions{}

			count, err = runs.CountByOrganizationID(ctx, conn, scope, organizationID)
			if err != nil {
				return fmt.Errorf("cannot count agent executions: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// sameIdentity reports whether two inputs come from one known identity:
// an input without one proves nothing.
func sameIdentity(a, b *gid.GID) bool {
	return a != nil && b != nil && *a == *b
}
