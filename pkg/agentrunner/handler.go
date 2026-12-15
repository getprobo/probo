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

package agentrunner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
	"unicode/utf8"

	"go.gearno.de/crypto/uuid"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/worker"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
)

type (
	handler[E, I any] struct {
		store             Store[E, I]
		preparer          Preparer[E, I]
		logger            *log.Logger
		heartbeatInterval time.Duration
		staleAfter        time.Duration
		retryBase         time.Duration
		retryMax          time.Duration
		shutdownCh        chan struct{}
		shutdownOnce      sync.Once
	}

	leaseCheckpointer[E, I any] struct {
		store     Store[E, I]
		execution *Execution[E]
	}
)

const (
	errorMessageMaxLen = 512
	userInputBatch     = 1
	stoppedCallReason  = "The run was stopped before this call ran."
)

// MaxCheckpointBytes is the largest checkpoint the runner saves or
// loads. A store that writes a checkpoint itself, to steer a parked run
// for instance, must refuse a larger one.
const MaxCheckpointBytes = 10 * 1024 * 1024

var (
	_ worker.Handler[*Execution[struct{}]] = (*handler[struct{}, struct{}])(nil)
	_ worker.StaleRecoverer                = (*handler[struct{}, struct{}])(nil)
	_ agent.Checkpointer                   = (*leaseCheckpointer[struct{}, struct{}])(nil)

	errAgentExecutionFailed = errors.New("agent execution failed")
	errStopRequested        = errors.New("agent execution stop requested")
)

func (h *handler[E, I]) Claim(ctx context.Context) (*Execution[E], error) {
	execution, err := h.store.Claim(ctx, uuid.MustNewV7().String())
	if err != nil {
		return nil, err
	}

	if execution == nil {
		return nil, worker.ErrNoTask
	}

	return execution, nil
}

func (h *handler[E, I]) Process(ctx context.Context, execution *Execution[E]) error {
	runCtx, cancelRun := context.WithCancelCause(ctx)
	defer cancelRun(nil)

	heartbeatStop := make(chan struct{})

	heartbeatExited := make(chan struct{})

	go h.maintainLease(
		runCtx,
		cancelRun,
		execution.Lease,
		heartbeatStop,
		heartbeatExited,
	)

	var stopHeartbeatOnce sync.Once

	stopHeartbeat := func() {
		stopHeartbeatOnce.Do(
			func() {
				close(heartbeatStop)
				<-heartbeatExited
			},
		)
	}
	// The beat ends only here: after a panic, it would keep the lease
	// forever.
	defer stopHeartbeat()

	runErr := h.processConversation(
		runCtx,
		cancelRun,
		ctx,
		execution,
		stopHeartbeat,
	)

	stopHeartbeat()

	if errors.Is(context.Cause(runCtx), ErrLeaseLost) {
		return ErrLeaseLost
	}

	return runErr
}

func (h *handler[E, I]) RecoverStale(ctx context.Context) error {
	return h.store.RecoverStale(ctx, h.staleAfter)
}

// maintainLease takes the lease by value: the run goroutine mutates the
// execution while this one beats.
func (h *handler[E, I]) maintainLease(
	ctx context.Context,
	cancel context.CancelCauseFunc,
	lease Lease,
	stop <-chan struct{},
	exited chan<- struct{},
) {
	defer close(exited)

	ticker := time.NewTicker(h.heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-h.shutdownCh:
			cancel(agent.ErrSuspendForCheckpoint)

			return
		case <-ticker.C:
			stopRequested, err := h.store.Heartbeat(context.WithoutCancel(ctx), lease)
			if err != nil {
				select {
				case <-stop:
					return
				default:
				}

				if errors.Is(err, ErrLeaseLost) {
					cancel(ErrLeaseLost)
				} else {
					cancel(fmt.Errorf("cannot heartbeat agent execution: %w", err))
				}

				return
			}

			// The run ends at its next turn boundary. The beats go on, so a
			// long call is not taken for a dead worker meanwhile.
			if stopRequested {
				cancel(errStopRequested)
			}
		}
	}
}

func (h *handler[E, I]) processConversation(
	runCtx context.Context,
	cancelRun context.CancelCauseFunc,
	commitCtx context.Context,
	execution *Execution[E],
	stopHeartbeat func(),
) error {
	inputs, err := h.store.LoadInputs(context.WithoutCancel(commitCtx), execution, userInputBatch)
	if err != nil {
		stopHeartbeat()

		return h.handleFailure(
			commitCtx,
			execution,
			nil,
			fmt.Errorf("cannot prepare input batch: %w", err),
		)
	}

	if len(inputs) == 0 {
		stopHeartbeat()

		return h.handleFailure(
			commitCtx,
			execution,
			nil,
			errors.New("cannot process agent execution without pending inputs"),
		)
	}

	// Without a checkpoint there is nothing to restore, so nothing runs
	// and the inputs are consumed unread.
	if execution.StopRequested && execution.Checkpoint == nil {
		stopHeartbeat()

		return h.commitStopped(commitCtx, execution, inputs)
	}

	preparedCtx, registry, opts, err := h.preparer.Prepare(runCtx, execution, inputs[0])
	if err != nil {
		stopHeartbeat()

		// A stop seen while preparing cancelled its reads.
		if errors.Is(context.Cause(runCtx), errStopRequested) {
			return h.commitStopped(commitCtx, execution, inputs)
		}

		return h.handleFailure(
			commitCtx,
			execution,
			inputs,
			fmt.Errorf("cannot prepare agent execution: %w", err),
		)
	}

	messages, err := decodeConversationMessages(execution.SessionMessages, inputs)
	if err != nil {
		stopHeartbeat()

		return h.handleFailure(commitCtx, execution, inputs, err)
	}

	checkpointer := &leaseCheckpointer[E, I]{
		store:     h.store,
		execution: execution,
	}

	// Cancelled after Prepare, whose reads need a live ctx: the restored
	// run stops at its first turn boundary.
	if execution.StopRequested {
		cancelRun(errStopRequested)
	}

	result, runErr := h.runAgent(preparedCtx, registry, execution, checkpointer, messages, opts)

	stopped := errors.Is(context.Cause(runCtx), errStopRequested)

	// A run parked on approval is stopped too: each undecided call is
	// denied, and the restore, still cancelled, records the denials and
	// suspends with no model call.
	if _, ok := errors.AsType[*agent.InterruptedError](runErr); ok && stopped {
		cp, err := agent.SteerCheckpoint(execution.Checkpoint, stoppedCallReason)
		if err == nil {
			err = h.store.SaveCheckpoint(context.WithoutCancel(commitCtx), execution, cp)
		}

		if err != nil {
			stopHeartbeat()

			return h.handleFailure(
				commitCtx,
				execution,
				inputs,
				fmt.Errorf("cannot deny calls of stopped agent execution: %w", err),
			)
		}

		execution.Checkpoint = cp
		result, runErr = h.runAgent(preparedCtx, registry, execution, checkpointer, messages, opts)
	}

	stopHeartbeat()

	// A stopped turn ends here, unless it finished before its next
	// boundary: that one commits as usual. A message the input guardrails
	// rejected fails the turn as without a stop, so it never reaches the
	// session.
	_, tripped := errors.AsType[*agent.InputGuardrailTrippedError](runErr)
	if stopped && result == nil && !tripped {
		return h.commitStopped(commitCtx, execution, inputs)
	}

	if cause := context.Cause(runCtx); cause != nil &&
		!errors.Is(cause, agent.ErrSuspendForCheckpoint) &&
		!errors.Is(cause, errStopRequested) {
		return cause
	}

	if _, ok := errors.AsType[*agent.InterruptedError](runErr); ok {
		return h.releaseResting(
			commitCtx,
			execution,
			agent.AgentStatusAwaitingApproval,
		)
	}

	if _, ok := errors.AsType[*agent.SuspendedError](runErr); ok {
		return h.releaseResting(
			commitCtx,
			execution,
			agent.AgentStatusSuspended,
		)
	}

	if runErr != nil {
		return h.handleFailure(commitCtx, execution, inputs, runErr)
	}

	if result == nil {
		return h.handleFailure(
			commitCtx,
			execution,
			inputs,
			errors.New("agent execution returned no result"),
		)
	}

	encodedSession, err := json.Marshal(result.Messages)
	if err != nil {
		return h.handleFailure(
			commitCtx,
			execution,
			inputs,
			fmt.Errorf("cannot marshal session messages: %w", err),
		)
	}

	err = h.store.Commit(
		context.WithoutCancel(commitCtx),
		execution,
		inputs,
		encodedSession,
	)
	if err != nil {
		return mapLeaseWriteError("cannot commit agent execution", err)
	}

	return nil
}

// commitStopped ends a stopped turn: its inputs are processed and the run
// goes idle with what the turn did up to its last checkpoint, so nothing
// resumes it.
func (h *handler[E, I]) commitStopped(
	ctx context.Context,
	execution *Execution[E],
	inputs []*Input[I],
) error {
	session, err := stoppedSession(execution)
	if err != nil {
		return h.handleFailure(ctx, execution, inputs, err)
	}

	h.logger.InfoCtx(ctx, "stopping agent execution", log.String("run_id", execution.ID))

	err = h.store.Commit(context.WithoutCancel(ctx), execution, inputs, session)
	if err != nil {
		return mapLeaseWriteError("cannot commit stopped agent execution", err)
	}

	return nil
}

func (h *handler[E, I]) runAgent(
	ctx context.Context,
	registry agent.AgentRegistry,
	execution *Execution[E],
	checkpointer agent.Checkpointer,
	inputMessages json.RawMessage,
	opts []agent.RunOption,
) (*agent.Result, error) {
	runID := execution.ID
	if execution.Checkpoint != nil {
		h.logger.InfoCtx(ctx, "resuming agent execution", log.String("run_id", runID))

		return agent.Restore(ctx, checkpointer, runID, registry, opts...)
	}

	h.logger.InfoCtx(ctx, "starting agent execution", log.String("run_id", runID))

	a, err := registry.Agent(execution.StartAgentName)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve agent %q: %w", execution.StartAgentName, err)
	}

	var messages []llm.Message
	if err := json.Unmarshal(inputMessages, &messages); err != nil {
		return nil, fmt.Errorf("cannot unmarshal input messages: %w", err)
	}

	// The lease checkpointer goes last so a preparer's cannot replace it.
	// Clip so the append never writes into a slice the preparer shares.
	return a.Run(
		ctx,
		messages,
		append(slices.Clip(opts), agent.WithCheckpointer(checkpointer, runID))...,
	)
}

func (h *handler[E, I]) handleFailure(
	ctx context.Context,
	execution *Execution[E],
	inputs []*Input[I],
	runErr error,
) error {
	h.logger.ErrorCtx(
		context.WithoutCancel(ctx),
		"agent execution failed",
		log.String("run_id", execution.ID),
		log.String("error_type", fmt.Sprintf("%T", runErr)),
	)

	message := sanitizeError(runErr)

	terminal := execution.AttemptCount >= execution.MaxAttempts
	for _, input := range inputs {
		if input.AttemptCount+1 >= input.MaxAttempts {
			terminal = true
			break
		}
	}

	var persistErr error
	if terminal {
		persistErr = h.store.DeadLetter(
			context.WithoutCancel(ctx),
			execution,
			inputs,
			message,
		)
	} else {
		nextAttemptAt := time.Now().Add(h.retryDelay(execution.AttemptCount))
		persistErr = h.store.RecordFailure(
			context.WithoutCancel(ctx),
			execution,
			inputs,
			message,
			nextAttemptAt,
		)
	}

	if persistErr != nil {
		return mapLeaseWriteError(
			fmt.Sprintf("cannot persist agent execution failure after %v", runErr),
			persistErr,
		)
	}

	return errAgentExecutionFailed
}

func (h *handler[E, I]) releaseResting(
	ctx context.Context,
	execution *Execution[E],
	status agent.AgentStatus,
) error {
	err := h.store.Release(context.WithoutCancel(ctx), execution, status)
	if err != nil {
		return mapLeaseWriteError("cannot release resting agent execution", err)
	}

	return nil
}

func (h *handler[E, I]) retryDelay(attempt int) time.Duration {
	return exponentialRetryDelay(attempt, h.retryBase, h.retryMax)
}

func exponentialRetryDelay(attempt int, base, max time.Duration) time.Duration {
	delay := base
	for idx := 1; idx < attempt && delay < max; idx++ {
		if delay > max/2 {
			return max
		}

		delay *= 2
	}

	if delay > max {
		return max
	}

	return delay
}

func mapLeaseWriteError(action string, err error) error {
	if errors.Is(err, ErrLeaseLost) {
		return fmt.Errorf("%s: %w", action, ErrLeaseLost)
	}

	return fmt.Errorf("%s: %w", action, err)
}

func (h *handler[E, I]) signalShutdown() {
	h.shutdownOnce.Do(func() { close(h.shutdownCh) })
}

func (s *leaseCheckpointer[E, I]) Save(ctx context.Context, runID string, cp *agent.Checkpoint) error {
	if runID != s.execution.ID {
		return fmt.Errorf("cannot save agent execution checkpoint: run ID mismatch")
	}

	data, err := json.Marshal(cp)
	if err != nil {
		return fmt.Errorf("cannot marshal agent execution checkpoint: %w", err)
	}

	if len(data) > MaxCheckpointBytes {
		return fmt.Errorf(
			"cannot marshal agent execution checkpoint: size %d exceeds limit %d",
			len(data),
			MaxCheckpointBytes,
		)
	}

	err = s.store.SaveCheckpoint(context.WithoutCancel(ctx), s.execution, data)
	if err != nil {
		if errors.Is(err, ErrLeaseLost) {
			return ErrLeaseLost
		}

		return fmt.Errorf("cannot persist agent execution checkpoint: %w", err)
	}

	s.execution.Checkpoint = data

	return nil
}

func (s *leaseCheckpointer[E, I]) Load(ctx context.Context, runID string) (*agent.Checkpoint, error) {
	if runID != s.execution.ID {
		return nil, fmt.Errorf("cannot load agent execution checkpoint: run ID mismatch")
	}

	if len(s.execution.Checkpoint) == 0 {
		return nil, nil
	}

	if len(s.execution.Checkpoint) > MaxCheckpointBytes {
		return nil, fmt.Errorf(
			"cannot load agent execution checkpoint: size %d exceeds limit %d",
			len(s.execution.Checkpoint),
			MaxCheckpointBytes,
		)
	}

	_, err := s.store.Heartbeat(context.WithoutCancel(ctx), s.execution.Lease)
	if err != nil {
		if errors.Is(err, ErrLeaseLost) {
			return nil, ErrLeaseLost
		}

		return nil, fmt.Errorf("cannot verify agent execution lease: %w", err)
	}

	cp := new(agent.Checkpoint)
	if err := json.Unmarshal(s.execution.Checkpoint, cp); err != nil {
		return nil, fmt.Errorf("cannot unmarshal agent execution checkpoint: %w", err)
	}

	return cp, nil
}

// stoppedSession is the session of a stopped turn: its checkpoint's
// history, or the session as it was when it has none. The next run
// answers a call the turn left without a result.
func stoppedSession[E any](execution *Execution[E]) (json.RawMessage, error) {
	// The inputs never reached the model, nor perhaps the input
	// guardrails: the session stays as it was.
	if execution.Checkpoint == nil {
		return execution.SessionMessages, nil
	}

	var cp agent.Checkpoint
	if err := json.Unmarshal(execution.Checkpoint, &cp); err != nil {
		return nil, fmt.Errorf("cannot unmarshal agent execution checkpoint: %w", err)
	}

	// Pending messages have not passed the input guardrails yet: a stop
	// drops them, as it drops the inputs of a turn with no checkpoint.
	data, err := json.Marshal(cp.Messages)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal session messages: %w", err)
	}

	return data, nil
}

func decodeConversationMessages[I any](
	sessionMessages json.RawMessage,
	inputs []*Input[I],
) (json.RawMessage, error) {
	var messages []llm.Message
	if len(sessionMessages) > 0 {
		if err := json.Unmarshal(sessionMessages, &messages); err != nil {
			return nil, fmt.Errorf("cannot unmarshal session messages: %w", err)
		}
	}

	for _, input := range inputs {
		var message llm.Message
		if err := json.Unmarshal(input.Message, &message); err != nil {
			return nil, fmt.Errorf("cannot unmarshal input %s: %w", input.ID, err)
		}

		messages = append(messages, message)
	}

	data, err := json.Marshal(messages)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal input messages: %w", err)
	}

	return data, nil
}

func sanitizeError(err error) string {
	msg := err.Error()
	if len(msg) <= errorMessageMaxLen {
		return msg
	}

	cut := errorMessageMaxLen
	for cut > 0 && !utf8.RuneStart(msg[cut]) {
		cut--
	}

	return msg[:cut] + "…"
}
