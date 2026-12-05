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
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/agentrunner"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

type (
	runnerExecution = agentrunner.Execution[*coredata.AgentExecution]
	runnerInput     = agentrunner.Input[*coredata.AgentInput]

	// store keeps the runner's state in agent_executions and agent_inputs.
	// Scopes come from the execution ID: the services scope and authorize
	// a run before it reaches the worker.
	store struct {
		pg *pg.Client
	}

	// preparer bridges ExecutionPreparer to the runner.
	preparer struct {
		registry agent.AgentRegistry
		preparer ExecutionPreparer
	}
)

var (
	_ agentrunner.Store[*coredata.AgentExecution, *coredata.AgentInput]    = (*store)(nil)
	_ agentrunner.Preparer[*coredata.AgentExecution, *coredata.AgentInput] = (*preparer)(nil)
)

func (p *preparer) Prepare(
	ctx context.Context,
	execution *runnerExecution,
	input *runnerInput,
) (context.Context, agent.AgentRegistry, []agent.RunOption, error) {
	if input.Row.Purpose != coredata.AgentInputPurposeUser {
		return nil, nil, nil, fmt.Errorf("agent execution received non-user input %q", input.Row.Purpose)
	}

	ctx, registry, err := p.preparer.Prepare(ctx, execution.Row, p.registry, input.Row)

	return ctx, registry, nil, err
}

func (s *store) Claim(ctx context.Context, owner string) (*runnerExecution, error) {
	var execution coredata.AgentExecution

	if err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := execution.ClaimNextForUpdateSkipLocked(
				ctx,
				tx,
				time.Now(),
				owner,
			); err != nil {
				return fmt.Errorf("cannot claim agent execution: %w", err)
			}

			return nil
		},
	); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &runnerExecution{
		ID:              execution.ID.String(),
		Owner:           *execution.ProcessingOwnerToken,
		StartAgentName:  execution.StartAgentName,
		SessionMessages: execution.SessionMessages,
		Checkpoint:      execution.Checkpoint,
		AttemptCount:    execution.AttemptCount,
		MaxAttempts:     execution.MaxAttempts,
		StopRequested:   execution.StopRequestedAt != nil,
		Row:             &execution,
	}, nil
}

func (s *store) Heartbeat(ctx context.Context, l agentrunner.Lease) (bool, error) {
	id, err := gid.ParseGID(l.ID)
	if err != nil {
		return false, fmt.Errorf("cannot parse agent execution id: %w", err)
	}

	lease := coredata.AgentExecution{ID: id}
	now := time.Now()

	err = leaseLost(
		s.pg.WithConn(
			ctx,
			func(ctx context.Context, conn pg.Querier) error {
				return lease.Heartbeat(
					ctx,
					conn,
					coredata.NewScopeFromObjectID(lease.ID),
					l.Owner,
					now,
				)
			},
		),
	)

	return lease.StopRequestedAt != nil, err
}

func (s *store) RecoverStale(ctx context.Context, staleAfter time.Duration) error {
	now := time.Now()

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			ids, err := coredata.LockStaleAgentExecutionIDs(ctx, tx, now, staleAfter)
			if err != nil {
				return fmt.Errorf("cannot recover stale agent executions: %w", err)
			}

			if err := coredata.DeadLetterAgentInputsForStaleExecutions(
				ctx,
				tx,
				ids,
				now,
				coredata.AgentExecutionStaleLeaseError,
			); err != nil {
				return fmt.Errorf("cannot recover stale agent execution inputs: %w", err)
			}

			return coredata.ResetStaleAgentExecutionLeases(ctx, tx, ids, now)
		},
	)
}

func (s *store) LoadInputs(
	ctx context.Context,
	e *runnerExecution,
	limit int,
) ([]*runnerInput, error) {
	var (
		execution = e.Row
		inputs    coredata.AgentInputs
	)

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			scope := coredata.NewScopeFromObjectID(execution.ID)
			if len(execution.ProcessingInputIDs) > 0 {
				if err := inputs.LoadPendingByIDs(
					ctx,
					tx,
					scope,
					execution.ID,
					e.Owner,
					execution.ProcessingInputIDs,
					limit,
				); err != nil {
					return fmt.Errorf("cannot load claimed inputs: %w", err)
				}

				if len(inputs) > 0 {
					return nil
				}

				if err := execution.ClearProcessingInputIDs(
					ctx,
					tx,
					scope,
					e.Owner,
					time.Now(),
				); err != nil {
					return fmt.Errorf("cannot clear stale input ids: %w", err)
				}
			}

			if err := inputs.LoadPendingByAgentExecutionID(
				ctx,
				tx,
				scope,
				execution.ID,
				e.Owner,
				time.Now(),
				limit,
			); err != nil {
				return fmt.Errorf("cannot load pending inputs: %w", err)
			}

			if len(inputs) == 0 {
				return errors.New("cannot process agent execution without pending inputs")
			}

			inputIDs := make([]string, len(inputs))
			for idx, input := range inputs {
				inputIDs[idx] = input.ID.String()
			}

			return execution.SetProcessingInputIDs(
				ctx,
				tx,
				scope,
				e.Owner,
				inputIDs,
				time.Now(),
			)
		},
	)
	if err != nil {
		return nil, err
	}

	in := make([]*runnerInput, len(inputs))
	for idx, input := range inputs {
		in[idx] = &runnerInput{
			ID:           input.ID.String(),
			Message:      input.Message,
			AttemptCount: input.AttemptCount,
			MaxAttempts:  input.MaxAttempts,
			Row:          input,
		}
	}

	return in, nil
}

func (s *store) SaveCheckpoint(
	ctx context.Context,
	e *runnerExecution,
	cp json.RawMessage,
) error {
	return leaseLost(
		s.pg.WithConn(
			ctx,
			func(ctx context.Context, conn pg.Querier) error {
				return e.Row.SaveCheckpoint(
					ctx,
					conn,
					coredata.NewScopeFromObjectID(e.Row.ID),
					e.Owner,
					cp,
					time.Now(),
				)
			},
		),
	)
}

func (s *store) Commit(
	ctx context.Context,
	e *runnerExecution,
	in []*runnerInput,
	session json.RawMessage,
) error {
	execution := e.Row
	execution.SessionMessages = session

	now := time.Now()

	return leaseLost(
		s.pg.WithTx(
			ctx,
			func(ctx context.Context, tx pg.Tx) error {
				scope := coredata.NewScopeFromObjectID(execution.ID)
				if err := lockAgentExecutionForLeaseWrite(
					ctx,
					tx,
					scope,
					execution.ID,
				); err != nil {
					return err
				}

				for _, input := range in {
					if err := input.Row.MarkProcessed(ctx, tx, scope, e.Owner, now); err != nil {
						return fmt.Errorf("cannot mark input processed: %w", err)
					}
				}

				return execution.CommitSuccess(ctx, tx, scope, e.Owner, now)
			},
		),
	)
}

func (s *store) RecordFailure(
	ctx context.Context,
	e *runnerExecution,
	in []*runnerInput,
	msg string,
	nextAttemptAt time.Time,
) error {
	execution := e.Row
	now := time.Now()
	scope := coredata.NewScopeFromObjectID(execution.ID)

	return leaseLost(
		s.pg.WithTx(
			ctx,
			func(ctx context.Context, tx pg.Tx) error {
				if err := lockAgentExecutionForLeaseWrite(
					ctx,
					tx,
					scope,
					execution.ID,
				); err != nil {
					return err
				}

				for _, input := range in {
					if err := input.Row.RecordFailure(
						ctx,
						tx,
						scope,
						e.Owner,
						msg,
						nextAttemptAt,
						now,
					); err != nil {
						return fmt.Errorf("cannot record input failure: %w", err)
					}
				}

				return execution.RecordFailure(
					ctx,
					tx,
					scope,
					e.Owner,
					msg,
					nextAttemptAt,
					now,
				)
			},
		),
	)
}

func (s *store) DeadLetter(
	ctx context.Context,
	e *runnerExecution,
	in []*runnerInput,
	msg string,
) error {
	execution := e.Row
	now := time.Now()
	scope := coredata.NewScopeFromObjectID(execution.ID)

	return leaseLost(
		s.pg.WithTx(
			ctx,
			func(ctx context.Context, tx pg.Tx) error {
				if err := lockAgentExecutionForLeaseWrite(
					ctx,
					tx,
					scope,
					execution.ID,
				); err != nil {
					return err
				}

				for _, input := range in {
					if err := input.Row.DeadLetter(ctx, tx, scope, e.Owner, msg, now); err != nil {
						return fmt.Errorf("cannot dead-letter input: %w", err)
					}
				}

				return execution.DeadLetter(ctx, tx, scope, e.Owner, msg, now)
			},
		),
	)
}

func (s *store) Release(
	ctx context.Context,
	e *runnerExecution,
	status agent.AgentStatus,
) error {
	rowStatus := coredata.AgentExecutionStatusSuspended
	if status == agent.AgentStatusAwaitingApproval {
		rowStatus = coredata.AgentExecutionStatusAwaitingApproval
	}

	now := time.Now()

	return leaseLost(
		s.pg.WithConn(
			ctx,
			func(ctx context.Context, conn pg.Querier) error {
				return e.Row.ReleaseToStatus(
					ctx,
					conn,
					coredata.NewScopeFromObjectID(e.Row.ID),
					e.Owner,
					rowStatus,
					now,
				)
			},
		),
	)
}

// leaseLost reports a lease write that matched no row: the owner token no
// longer holds the execution.
func leaseLost(err error) error {
	if errors.Is(err, coredata.ErrResourceNotFound) {
		return agentrunner.ErrLeaseLost
	}

	return err
}

func lockAgentExecutionForLeaseWrite(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	executionID gid.GID,
) error {
	var locked coredata.AgentExecution
	if err := locked.LoadByIDForUpdate(ctx, tx, scope, executionID); err != nil {
		return fmt.Errorf("cannot lock agent execution: %w", err)
	}

	return nil
}
