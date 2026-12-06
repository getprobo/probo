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
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync"

	"github.com/agnivade/levenshtein"
	"go.gearno.de/kit/log"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.probo.inc/probo/pkg/llm"
)

const (
	tracerName = "go.probo.inc/probo/pkg/agent"

	// synthesisNudge is the static user message appended after tool
	// exploration completes, asking the model to produce the final
	// structured output on the next (synthesis) turn.
	synthesisNudge = "Based on everything you have gathered, produce the final structured output now."

	// wrapUpNudge asks a run at its turn limit for its answer.
	wrapUpNudge = "You have reached the turn limit for this request and cannot call tools anymore. Answer now: say what you did, what you found, and what is left to do."
)

type (
	CallLLMFunc func(ctx context.Context, agent *Agent, req *llm.ChatCompletionRequest) (*llm.ChatCompletionResponse, error)

	RunOption func(*runOpts)

	runOpts struct {
		callLLM             CallLLMFunc
		onEvent             func(ctx context.Context, ev StreamEvent)
		skipInputGuardrails bool
		skipSessionLoad     bool
		initialUsage        llm.Usage
		initialTurns        int
		maxTurns            int
		checkpointer        Checkpointer
		runID               string
		hooks               []RunHooks
		// restored is the checkpoint the run goes on from, whose loop
		// state it takes up.
		restored *Checkpoint
		// resumed is the interrupted turn's batch, which a resumed run
		// executes before its first model call.
		resumed *resumeBatch
		// appended are the messages Resume adds after that batch.
		appended []llm.Message
		// pendingChecked records that the restored messages to add passed
		// the input guardrails before the run started.
		pendingChecked bool
	}

	// resumeBatch is a batch of tool calls whose approvals are decided.
	// A stand-in in substitutes answers its call instead of the tool.
	resumeBatch struct {
		toolCalls   []llm.ToolCall
		substitutes map[string]Tool
		// record, when set, saves each call that runs.
		record func(CompletedCall)
	}

	loopState struct {
		agent         *Agent
		toolMap       map[string]ToolDescriptor
		toolDefs      []llm.Tool
		messages      []llm.Message
		inputMessages []llm.Message
		systemPrompt  string
		totalUsage    llm.Usage
		turns         int
		toolUsedInRun bool
		// synthesis is set once the agent is asked for its structured
		// output, and emptyOutputRetries counts the empty answers retried
		// since its last tool call.
		synthesis          bool
		emptyOutputRetries int
		// extensions is the restored checkpoint's, kept in each save.
		extensions map[string]json.RawMessage
		// pending are the caller's messages still to follow the resumed
		// batch's results; each save keeps them until then.
		pending []llm.Message
		// repairReported records that the run reported its transcript
		// repair, which every later request repeats.
		repairReported bool
		// promptTokens is the prompt size the provider reported for the
		// agent's last request, and promptMessages the length of messages
		// that request was built from. A zero promptTokens turns the
		// overflow estimate off. Code that shrinks messages below
		// promptMessages must reset both, as applyHandoff does.
		promptTokens   int
		promptMessages int

		tracer  trace.Tracer
		runSpan trace.Span
		opts    runOpts
		logger  *log.Logger
	}

	parallelToolEntry struct {
		result ToolResult
		err    error
	}

	suspendSignalKey struct{}
	runHooksKey      struct{}
)

func WithCheckpointer(cp Checkpointer, runID string) RunOption {
	return func(o *runOpts) {
		o.checkpointer = cp
		o.runID = runID
	}
}

// WithRunMaxTurns limits the run to n turns, in place of each agent's
// own limit, through handoffs. Pass it again to Resume and Restore, as
// every run option. On Restore it replaces the limit the checkpoint kept,
// so a limit at or below the turns already taken ends the run at its next
// model call, with its wrap-up answer when the agent asks for one: tool
// calls in progress finish first, and an AsTool sub-agent among them runs
// under its own limit. AsTool sub-agents keep their own limit. n < 1
// changes nothing.
func WithRunMaxTurns(n int) RunOption {
	return func(o *runOpts) {
		o.maxTurns = n
	}
}

// WithRunHooks adds hooks that see the whole run, whichever agent it is on:
// after a handoff they keep firing, up to OnRunEnd. They fire after the
// current agent's own hooks. A sub-agent run through AsTool does not fire
// them; its call shows as the parent's OnToolStart and OnToolEnd. Resume
// and Restore do not keep them: pass them again.
//
// OnToolStart and OnToolEnd fire concurrently for the calls of one batch,
// so the hooks must be safe for concurrent use. OnRunEnd follows every
// OnRunStart. A Restore that stops before the run goes on (an error, a
// sub-agent still suspended, or an approval with no decision yet) fires
// only OnRunRestore, and OnRunSnapshot if it saved.
func WithRunHooks(hooks ...RunHooks) RunOption {
	return func(o *runOpts) {
		o.hooks = append(o.hooks, hooks...)
	}
}

// withRunHooks sets the hooks of the run ctx belongs to, replacing those of
// any run around it, so a sub-agent's run does not fire its parent's.
func withRunHooks(ctx context.Context, hooks []RunHooks) context.Context {
	return context.WithValue(ctx, runHooksKey{}, hooks)
}

func noopEvent(_ context.Context, _ StreamEvent) {}

// newRunOpts returns the options of a blocking run with no events, then
// opts.
func newRunOpts(opts []RunOption) runOpts {
	ro := runOpts{callLLM: blockingCallLLM, onEvent: noopEvent}
	for _, opt := range opts {
		opt(&ro)
	}

	return ro
}

func withSuspendSignal(ctx context.Context, signal context.Context) context.Context {
	return context.WithValue(ctx, suspendSignalKey{}, signal)
}

func suspendSignalFrom(ctx context.Context) context.Context {
	signal, _ := ctx.Value(suspendSignalKey{}).(context.Context)

	return signal
}

func withSuspendableToolContext(ctx context.Context, tool Tool) (context.Context, func()) {
	if _, ok := unwrapTool(tool).(SuspendableTool); !ok {
		return ctx, func() {}
	}

	signal := suspendSignalFrom(ctx)
	if signal == nil {
		return ctx, func() {}
	}

	execCtx, cancel := context.WithCancelCause(ctx)
	stop := context.AfterFunc(
		signal,
		func() {
			cancel(context.Cause(signal))
		},
	)

	return execCtx, func() {
		stop()
		cancel(nil)
	}
}

func blockingCallLLM(ctx context.Context, agent *Agent, req *llm.ChatCompletionRequest) (*llm.ChatCompletionResponse, error) {
	resp, err := agent.client.ChatCompletion(ctx, req)
	if err == nil {
		return resp, nil
	}

	// Some providers (e.g. Anthropic) require streaming for large
	// max_tokens or when thinking is enabled. Fall back to streaming
	// transparently when the blocking call returns ErrStreamingRequired.
	if _, ok := errors.AsType[*llm.ErrStreamingRequired](err); !ok {
		return nil, fmt.Errorf("cannot complete chat: %w", err)
	}

	// The streaming error is the real failure: return it so its type
	// (rate limit, overload) reaches the caller.
	stream, err := agent.client.ChatCompletionStream(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cannot open streaming fallback: %w", err)
	}

	defer func() { _ = stream.Close() }()

	acc := llm.NewStreamAccumulator(stream)
	for acc.Next() {
	}

	if err := acc.Err(); err != nil {
		return nil, fmt.Errorf("cannot read streaming fallback: %w", err)
	}

	return acc.Response(), nil
}

// Run executes the agent loop. Cancelling ctx triggers a graceful
// suspend: the loop checkpoints at the next safe boundary and returns
// *SuspendedError. There is no in-process hard-abort path.
func (a *Agent) Run(ctx context.Context, messages []llm.Message, opts ...RunOption) (*Result, error) {
	ro := newRunOpts(opts)

	return coreLoop(ctx, a, messages, ro)
}

func (s *loopState) resolveAgentTools(ctx context.Context) error {
	tools, toolMap, err := s.agent.resolveTools(ctx)
	if err != nil {
		return err
	}

	toolDefs := make([]llm.Tool, len(tools))
	for i, t := range tools {
		toolDefs[i] = t.Definition()

		// The system prompt names the handoffs, so they stay loaded.
		if _, handoff := t.(*handoffToolAdapter); s.agent.coreTools != nil && !handoff {
			toolDefs[i].DeferLoading = !s.agent.coreTools[toolDefs[i].Name]
		}
	}

	s.toolMap = toolMap
	s.toolDefs = toolDefs

	return nil
}

// maxTurns is the run's turn limit.
func (s *loopState) maxTurns() int {
	if s.opts.maxTurns > 0 {
		return s.opts.maxTurns
	}

	return s.agent.maxTurns
}

func (s *loopState) finishRun(ctx context.Context, result *Result, err error) (*Result, error) {
	defer s.runSpan.End()
	defer func() {
		emitHook(ctx, s.agent, func(h RunHooks) { h.OnRunEnd(ctx, s.agent, result, err) })
	}()

	if err != nil {
		if _, ok := errors.AsType[*SuspendedError](err); ok {
			s.runSpan.SetAttributes(attribute.Bool("agent.suspended", true))
			s.opts.onEvent(ctx, StreamEvent{Type: StreamEventSuspended, Agent: s.agent})

			s.logger.InfoCtx(
				ctx,
				"agent run suspended",
				log.String("agent", s.agent.name),
				log.Int("turns", s.turns),
			)

			return result, err
		}

		// A run waiting on a person did not fail; where it paused logs it.
		// Only the run's own pause counts: a fatal error may wrap one.
		if _, ok := err.(*InterruptedError); ok {
			s.runSpan.SetAttributes(attribute.Bool("agent.interrupted", true))
			s.opts.onEvent(ctx, StreamEvent{Type: StreamEventInterrupted, Agent: s.agent, Err: err})

			return result, err
		}

		llm.SetSpanError(ctx, s.runSpan, err)
		s.opts.onEvent(ctx, StreamEvent{Type: StreamEventError, Agent: s.agent, Err: err})

		s.logger.ErrorCtx(
			ctx,
			"agent run failed",
			log.String("agent", s.agent.name),
			log.Int("turns", s.turns),
			llm.ErrorAttr(ctx, err),
		)

		return result, err
	}

	if s.agent.session != nil {
		if saveErr := s.agent.session.Save(ctx, s.agent.sessionID, result.Messages); saveErr != nil {
			err = fmt.Errorf("cannot save session: %w", saveErr)
			result = nil

			llm.SetSpanError(ctx, s.runSpan, err)
			s.opts.onEvent(ctx, StreamEvent{Type: StreamEventError, Agent: s.agent, Err: err})

			s.logger.ErrorCtx(
				ctx,
				"cannot save session",
				log.String("agent", s.agent.name),
				llm.ErrorAttr(ctx, err),
			)

			return result, err
		}
	}

	s.runSpan.SetAttributes(
		attribute.Int("agent.turns", result.Turns),
		attribute.Int("agent.usage.input_tokens", result.Usage.InputTokens),
		attribute.Int("agent.usage.output_tokens", result.Usage.OutputTokens),
		attribute.Int("agent.usage.cache_read_input_tokens", result.Usage.CacheReadInputTokens),
		attribute.Int("agent.usage.cache_write_input_tokens", result.Usage.CacheWriteInputTokens),
	)

	s.logger.InfoCtx(
		ctx,
		"agent run completed",
		log.String("agent", s.agent.name),
		log.Int("turns", result.Turns),
		log.Int("input_tokens", result.Usage.InputTokens),
		log.Int("output_tokens", result.Usage.OutputTokens),
		log.Int("cache_read_input_tokens", result.Usage.CacheReadInputTokens),
		log.Int("cache_write_input_tokens", result.Usage.CacheWriteInputTokens),
	)

	s.opts.onEvent(ctx, StreamEvent{Type: StreamEventComplete, Agent: s.agent, Result: result})

	return result, err
}

func (s *loopState) buildCheckpoint(status AgentStatus) *Checkpoint {
	msgsCopy := make([]llm.Message, len(s.messages))
	copy(msgsCopy, s.messages)

	return &Checkpoint{
		Version:   checkpointVersion,
		Status:    status,
		AgentName: s.agent.name,
		Config: AgentConfig{
			MaxTurns: s.agent.maxTurns,
		},
		Messages:           msgsCopy,
		Usage:              s.totalUsage,
		Turns:              s.turns,
		ToolUsedInRun:      s.toolUsedInRun,
		Synthesis:          s.synthesis,
		EmptyOutputRetries: s.emptyOutputRetries,
		Extensions:         maps.Clone(s.extensions),
		PendingMessages:    s.pending,
	}
}

func (s *loopState) applyHandoff(ctx context.Context, handoffTarget *Handoff) error {
	emitHook(ctx, s.agent, func(h RunHooks) { h.OnHandoff(ctx, s.agent, handoffTarget.Agent) })
	emitAgentHook(handoffTarget.Agent, func(h AgentHooks) { h.OnHandoff(ctx, handoffTarget.Agent, s.agent) })

	s.opts.onEvent(ctx, StreamEvent{Type: StreamEventHandoff, Agent: handoffTarget.Agent})

	s.logger.InfoCtx(
		ctx,
		"agent handoff",
		log.String("from", s.agent.name),
		log.String("to", handoffTarget.Agent.name),
	)

	if handoffTarget.InputFilter != nil {
		s.messages = handoffTarget.InputFilter(
			HandoffInputData{
				InputHistory: s.inputMessages,
				NewItems:     s.messages[len(s.inputMessages):],
			},
		)
		// The filtered history is what the new agent starts from, and what
		// a later handoff's filter sees as its input. The capacity keeps a
		// filter that appends to it from writing into s.messages.
		s.inputMessages = s.messages[:len(s.messages):len(s.messages)]
	}

	s.agent = handoffTarget.Agent
	s.logger = s.agent.logger
	// The new agent's model, prompt, tools and filtered history make the
	// last reported prompt size meaningless.
	s.promptTokens, s.promptMessages = 0, 0

	if err := s.resolveAgentTools(ctx); err != nil {
		return err
	}

	emitAgentHook(s.agent, func(h AgentHooks) { h.OnStart(ctx, s.agent) })

	s.opts.onEvent(ctx, StreamEvent{Type: StreamEventAgentStart, Agent: s.agent})

	s.systemPrompt = s.agent.buildSystemPrompt(ctx)
	s.toolUsedInRun, s.synthesis = false, false

	return nil
}

// stripThinking removes every thinking block from the run's history after
// the provider refused them, and reports whether there was any. The
// history keeps the change, so later requests, checkpoints and the
// session send the same messages, and a later handoff's filter does not
// get the blocks back.
func (s *loopState) stripThinking(ctx context.Context, err error) bool {
	messages, n := withoutThinking(s.messages)
	if n == 0 {
		return false
	}

	s.messages = messages
	s.inputMessages, _ = withoutThinking(s.inputMessages)

	s.logger.WarnCtx(
		ctx,
		"provider refused replayed thinking, removed it from the history",
		log.Int("stripped_thinking", n),
		llm.ErrorAttr(ctx, err),
	)

	return true
}

// save stores cp under the run's ID and reports it to the run's hooks.
func (s *loopState) save(ctx context.Context, cp *Checkpoint) error {
	if err := s.opts.checkpointer.Save(ctx, s.opts.runID, cp); err != nil {
		return err
	}

	emitHook(ctx, s.agent, func(h RunHooks) { h.OnRunSnapshot(ctx, s.agent, cp) })

	return nil
}

// approvalCheckpoint returns the checkpoint of a sub-agent paused for
// approval, which its parent's checkpoint holds under the call.
func approvalCheckpoint(ie *InterruptedError) (*Checkpoint, error) {
	// shortcut: one sub-agent level; save the chain of outer states when
	// a deeper durable approval is needed.
	if ie.outerState != nil {
		return nil, errors.New("cannot save an approval more than one sub-agent deep")
	}

	// A pause the engine made carries it; a tool's own may not.
	if ie.state == nil {
		return nil, errors.New("cannot save an approval without its checkpoint")
	}

	// The sub-agent's own checkpoint keeps its turn limit, loop state and
	// extensions.
	return ie.state, nil
}

// awaitApproval ends the run at a batch whose calls wait for a person.
func (s *loopState) awaitApproval(ctx context.Context, nae *needsApprovalError) (*Result, error) {
	s.logger.InfoCtx(
		ctx,
		"run interrupted, approval required",
		log.Int("pending_count", len(nae.pendingApprovals)),
	)

	msgsCopy := make([]llm.Message, len(s.messages))
	copy(msgsCopy, s.messages)

	cp := s.buildCheckpoint(AgentStatusAwaitingApproval)
	cp.PendingToolCalls = nae.allToolCalls
	cp.PendingApprovals = nae.pendingApprovals
	cp.Denied = nae.denied

	if s.opts.checkpointer != nil {
		// A pause nobody can resume must not look like one.
		if err := s.save(ctx, cp); err != nil {
			return s.finishRun(ctx, nil, fmt.Errorf("cannot save approval checkpoint: %w", err))
		}
	}

	return s.finishRun(
		ctx,
		nil,
		&InterruptedError{
			ToolCalls:        nae.allToolCalls,
			PendingApprovals: nae.pendingApprovals,
			Denied:           nae.denied,
			Agent:            s.agent,
			Messages:         msgsCopy,
			Usage:            s.totalUsage,
			Turns:            s.turns,
			state:            cp,
		},
	)
}

// runToolCalls runs a batch of tool calls, each stand-in in substitutes
// answering its call, and applies the outcome. It returns nil, nil when
// the loop goes on.
func (s *loopState) runToolCalls(ctx context.Context, toolCalls []llm.ToolCall, substitutes map[string]Tool, record func(CompletedCall)) (*Result, error) {
	handoffTarget, toolResults, toolMsgs, err := executeToolCalls(
		ctx,
		s.tracer,
		s.agent,
		toolCalls,
		s.toolMap,
		substitutes,
		record,
		s.opts.onEvent,
		s.logger,
	)
	s.messages = append(s.messages, toolMsgs...)

	if err != nil {
		if se, ok := errors.AsType[*SuspendedError](err); ok {
			outerCP := s.buildCheckpoint(AgentStatusSuspended)
			if se.Checkpoint != nil {
				outerCP.AllToolCalls = se.Checkpoint.AllToolCalls
				outerCP.InnerCheckpoints = se.Checkpoint.InnerCheckpoints
				outerCP.CompletedCalls = se.Checkpoint.CompletedCalls
			}

			if s.opts.checkpointer != nil {
				if err := s.save(ctx, outerCP); err != nil {
					return s.finishRun(ctx, nil, fmt.Errorf("cannot save suspension checkpoint: %w", err))
				}
			}

			return s.finishRun(ctx, nil, &SuspendedError{RunID: s.opts.runID, Checkpoint: outerCP})
		}

		if nie, ok := errors.AsType[*nestedInterruptionError](err); ok {
			s.logger.InfoCtx(
				ctx,
				"nested agent interrupted, approval required",
				log.Int("pending_count", len(nie.inner.PendingApprovals)),
				log.String("nested_agent", nie.inner.Agent.name),
			)

			msgsCopy := make([]llm.Message, len(s.messages))
			copy(msgsCopy, s.messages)

			cp := s.buildCheckpoint(AgentStatusAwaitingApproval)
			cp.PendingToolCalls = nie.inner.ToolCalls
			cp.PendingApprovals = nie.inner.PendingApprovals
			cp.Denied = nie.inner.Denied
			cp.AllToolCalls = nie.allToolCalls
			cp.CompletedCalls = nie.completedCalls

			if s.opts.checkpointer != nil {
				inner, err := approvalCheckpoint(nie.inner)
				if err != nil {
					return s.finishRun(ctx, nil, err)
				}

				cp.InnerCheckpoints = map[string]*Checkpoint{nie.toolCallID: inner}

				if err := s.save(ctx, cp); err != nil {
					return s.finishRun(ctx, nil, fmt.Errorf("cannot save approval checkpoint: %w", err))
				}
			}

			return s.finishRun(
				ctx,
				nil,
				&InterruptedError{
					ToolCalls:        nie.inner.ToolCalls,
					PendingApprovals: nie.inner.PendingApprovals,
					Denied:           nie.inner.Denied,
					Agent:            nie.inner.Agent,
					Messages:         nie.inner.Messages,
					Usage:            nie.inner.Usage,
					Turns:            nie.inner.Turns,
					state:            cp,
					outerState: &outerLoopState{
						agent:          s.agent,
						messages:       msgsCopy,
						usage:          s.totalUsage,
						turns:          s.turns,
						allToolCalls:   nie.allToolCalls,
						toolCallID:     nie.toolCallID,
						completedCalls: nie.completedCalls,
						innerInterrupt: nie.inner,
					},
				},
			)
		}

		return s.finishRun(ctx, nil, err)
	}

	// Every call has its result, so the caller's messages come next, kept
	// even when the batch ends the run or hands it off.
	s.messages, s.pending = append(s.messages, s.pending...), nil

	finalOutput, isFinal, behaviorErr := s.agent.toolUseBehavior(ctx, toolResults)
	if behaviorErr != nil {
		return s.finishRun(ctx, nil, fmt.Errorf("cannot evaluate tool use behavior: %w", behaviorErr))
	}

	if isFinal {
		s.messages = append(
			s.messages,
			llm.Message{
				Role:  llm.RoleAssistant,
				Parts: []llm.Part{llm.TextPart{Text: finalOutput}},
			},
		)

		result := &Result{
			Messages:   s.messages,
			Usage:      s.totalUsage,
			Turns:      s.turns,
			StopReason: StopReasonToolFinal,
			LastAgent:  s.agent,
		}

		emitAgentHook(s.agent, func(h AgentHooks) { h.OnEnd(ctx, s.agent, finalOutput) })

		s.opts.onEvent(ctx, StreamEvent{Type: StreamEventAgentEnd, Agent: s.agent})

		return s.finishRun(ctx, result, nil)
	}

	if handoffTarget != nil {
		if handoffErr := s.applyHandoff(ctx, handoffTarget); handoffErr != nil {
			return s.finishRun(ctx, nil, handoffErr)
		}
	}

	// Save incremental checkpoint after completed tool-call turn. The run
	// can go on without it: the next pause saves or fails.
	if s.opts.checkpointer != nil {
		if err := s.save(ctx, s.buildCheckpoint(AgentStatusSuspended)); err != nil {
			s.logger.ErrorCtx(ctx, "cannot save checkpoint", llm.ErrorAttr(ctx, err))
		}
	}

	return nil, nil
}

func coreLoop(ctx context.Context, startAgent *Agent, inputMessages []llm.Message, opts runOpts) (*Result, error) {
	// outerCtx keeps the cancel signal for turn-boundary checkpointing;
	// ctx survives cancellation so every downstream call (LLM, tools,
	// hooks, save) carries through to completion once a checkpoint is
	// requested.
	outerCtx, ctx := ctx, context.WithoutCancel(ctx)
	ctx = withSuspendSignal(ctx, outerCtx)
	ctx = withRunHooks(ctx, opts.hooks)

	s := &loopState{
		agent:         startAgent,
		inputMessages: inputMessages,
		systemPrompt:  startAgent.buildSystemPrompt(ctx),
		totalUsage:    opts.initialUsage,
		turns:         opts.initialTurns,
		tracer:        otel.GetTracerProvider().Tracer(tracerName),
		opts:          opts,
		logger:        startAgent.logger,
	}

	if cp := opts.restored; cp != nil {
		s.toolUsedInRun, s.extensions = cp.ToolUsedInRun, maps.Clone(cp.Extensions)
		s.synthesis, s.emptyOutputRetries = cp.Synthesis, cp.EmptyOutputRetries
		s.pending = cp.PendingMessages
	}

	s.pending = append(slices.Clip(s.pending), opts.appended...)

	s.messages = make([]llm.Message, 0, len(inputMessages))

	if !opts.skipSessionLoad && s.agent.session != nil {
		prev, err := s.agent.session.Load(ctx, s.agent.sessionID)
		if err != nil {
			return nil, fmt.Errorf("cannot load session: %w", err)
		}

		s.logger.InfoCtx(
			ctx,
			"session loaded",
			log.String("session_id", s.agent.sessionID),
			log.Int("message_count", len(prev)),
		)

		s.messages = append(s.messages, prev...)
	}

	s.messages = append(s.messages, inputMessages...)

	// A run that goes on was checked when it started: what it adds is new.
	if !opts.skipInputGuardrails || len(s.pending) > 0 && !opts.pendingChecked {
		if err := runInputGuardrails(ctx, s.agent, append(slices.Clip(s.messages), s.pending...)); err != nil {
			opts.onEvent(ctx, StreamEvent{Type: StreamEventError, Agent: s.agent, Err: err})

			s.logger.ErrorCtx(
				ctx,
				"input guardrail tripped",
				llm.ErrorAttr(ctx, err),
			)

			return nil, err
		}
	}

	emitHook(ctx, s.agent, func(h RunHooks) { h.OnRunStart(ctx, s.agent, s.messages) })
	emitAgentHook(s.agent, func(h AgentHooks) { h.OnStart(ctx, s.agent) })

	opts.onEvent(ctx, StreamEvent{Type: StreamEventAgentStart, Agent: s.agent})

	ctx, s.runSpan = s.tracer.Start(
		ctx,
		fmt.Sprintf("agent.run %s", s.agent.name),
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.String("agent.name", s.agent.name),
			attribute.String("agent.model", s.agent.model),
		),
	)

	if err := s.resolveAgentTools(ctx); err != nil {
		return s.finishRun(ctx, nil, err)
	}

	s.logger.InfoCtx(
		ctx,
		"agent run started",
		log.String("model", s.agent.model),
		log.Int("max_turns", s.maxTurns()),
		log.Int("tool_count", len(s.toolDefs)),
	)

	// wrappingUp records that the turn limit was reached and the run is
	// on its one extra turn, without tools. It guards against looping past
	// the cap more than once.
	wrappingUp := false
	// paused is set while the last turn waits for its continuation.
	// shortcut: a run restored just after a pause does not know it paused;
	// record it in the checkpoint if restores mid-pause turn up.
	paused := false

	structuredFormat := resolveStructuredFormat(s.agent)
	// formatAgent is the agent whose output schema structuredFormat holds.
	formatAgent := s.agent

	// FTR: When the agent has both tools and a structured output request,
	// we delay structured output enforcement until a dedicated
	// synthesis turn. Enforcing the schema during tool exploration
	// causes models with extended thinking to stuff planning prose
	// into the first text field of the schema as a scratchpad,
	// burning the entire max_tokens budget on thinking-inside-JSON
	// before ever producing a valid object. Instead, we let the
	// model freely call tools without a schema, then force one final
	// synthesis turn with ToolChoice=none + schema enforced once the
	// model signals it has enough information (finish_reason=stop).
	// Agents without tools or without a structured output request
	// do not need this dance and enforce the schema immediately.
	exploring := structuredFormat != nil && len(s.toolDefs) > 0 && !s.synthesis

	if batch := opts.resumed; batch != nil {
		s.toolUsedInRun = true

		if result, err := s.runToolCalls(ctx, batch.toolCalls, batch.substitutes, batch.record); result != nil || err != nil {
			return result, err
		}
	}

	// With no batch to resume, they follow the history. shortcut: after a
	// paused turn they end it, which a provider may refuse; record the
	// pause in the checkpoint if restores mid-pause turn up.
	s.messages, s.pending = append(s.messages, s.pending...), nil

	for {
		// A handoff changes the agent, and with it the output schema.
		if s.agent != formatAgent {
			formatAgent = s.agent
			structuredFormat = resolveStructuredFormat(s.agent)
			exploring = structuredFormat != nil && len(s.toolDefs) > 0
		}

		select {
		case <-outerCtx.Done():
			cp := s.buildCheckpoint(AgentStatusSuspended)
			se := &SuspendedError{RunID: s.opts.runID}

			if s.opts.checkpointer == nil {
				se.Checkpoint = cp
			} else if err := s.save(ctx, cp); err != nil {
				return s.finishRun(ctx, nil, fmt.Errorf("cannot save suspension checkpoint: %w", err))
			}

			return s.finishRun(ctx, nil, se)
		default:
		}

		if s.turns >= s.maxTurns() {
			// The turn limit is reached. An agent that owes a structured
			// output, still exploring with tools or asked for it and not
			// yet given it, or one that wraps up at the limit, spends one
			// more turn without tools on the best answer it can give from
			// what it has gathered, rather than failing with nothing. This
			// runs at most once; the next iteration falls through to the
			// error below.
			if wrappingUp || !exploring && !s.synthesis && !s.agent.wrapUpAtMaxTurns {
				return s.finishRun(ctx, nil, &MaxTurnsExceededError{MaxTurns: s.maxTurns()})
			}

			// The wrap-up request is the engine's, not the person's, and it
			// stays in the history a later run continues.
			nudge := llm.Message{Role: llm.RoleSystem, Parts: []llm.Part{llm.TextPart{Text: wrapUpNudge}}}
			if structuredFormat != nil {
				nudge = llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: synthesisNudge}}}
			}

			wrappingUp = true
			exploring = false

			// Nothing may follow a paused turn but its continuation, so
			// the last turn does without it.
			if paused {
				s.messages = s.messages[:len(s.messages)-1]
				paused = false
			}

			s.messages = append(s.messages, nudge)

			s.logger.WarnCtx(
				ctx,
				"max turns reached: asking for the answer without tools",
				log.Int("turn", s.turns),
				log.Int("max_turns", s.maxTurns()),
			)
		}

		// A restored history can hold a tool call without a result, which
		// providers reject on every later request. The repair applies to
		// the request only: the history keeps what happened, and handoff
		// filters keep their bounds. The same history gets the same
		// repair, so every request sends the same bytes.
		messages, repair := repairTranscript(s.messages)
		if repair != nil && !s.repairReported {
			s.repairReported = true

			s.logger.WarnCtx(
				ctx,
				"repaired transcript before calling the model",
				log.Any("interrupted_calls", repair.interruptedCalls()),
				log.Any("moved_results", repair.MovedResults),
				log.Any("dropped_results", repair.DroppedResults),
			)

			opts.onEvent(ctx, StreamEvent{Type: StreamEventTranscriptRepaired, Agent: s.agent, Repair: repair})
		}

		fullMessages := buildFullMessages(s.systemPrompt, messages)

		var responseFormat *llm.ResponseFormat
		if !exploring {
			responseFormat = structuredFormat
		}

		toolChoice := s.agent.modelSettings.ToolChoice
		if s.toolUsedInRun && s.agent.resetToolChoice && toolChoice != nil {
			toolChoice = nil
		}

		if (wrappingUp || !exploring && structuredFormat != nil) && len(s.toolDefs) > 0 {
			// On the synthesis turn and the turn past the limit, forbid
			// tool calls. The tools stay listed where the provider allows
			// it: the history holds calls to them, and the prompt cache and
			// thinking are bound to them.
			none := llm.ToolChoice{Type: llm.ToolChoiceNone}
			toolChoice = &none
		}

		req := &llm.ChatCompletionRequest{
			Model:             s.agent.model,
			Messages:          fullMessages,
			Tools:             s.toolDefs,
			Temperature:       s.agent.modelSettings.Temperature,
			TopP:              s.agent.modelSettings.TopP,
			FrequencyPenalty:  s.agent.modelSettings.FrequencyPenalty,
			PresencePenalty:   s.agent.modelSettings.PresencePenalty,
			MaxTokens:         s.agent.modelSettings.MaxTokens,
			ToolChoice:        toolChoice,
			ParallelToolCalls: s.agent.modelSettings.ParallelToolCalls,
			ResponseFormat:    responseFormat,
			Thinking:          s.agent.modelSettings.Thinking,
			Effort:            s.agent.modelSettings.Effort,
			AutoCache:         s.agent.modelSettings.AutoCache,
			ProviderOptions:   s.agent.modelSettings.ProviderOptions,
		}

		// The window is 0 for a model the registry does not know.
		model, _ := llm.DefaultRegistry().Lookup(req.Model)
		if estimate := overflowEstimate(model.ContextLength, s.promptTokens, s.messages[s.promptMessages:]); estimate > 0 {
			// The estimate can overcount, so the request is still sent: the
			// provider's ErrContextLength is what ends the run.
			s.logger.WarnCtx(
				ctx,
				"request may exceed the context window",
				log.Int("estimated_input_tokens", estimate),
				log.Int("context_window", model.ContextLength),
			)
		}

		s.logger.InfoCtx(
			ctx,
			"calling LLM",
			log.Int("turn", s.turns+1),
			log.Int("message_count", len(fullMessages)),
			log.Int("context_window", model.ContextLength),
		)

		resp, err := callLLMWithHooks(ctx, s.agent, req, opts)
		// The provider refused thinking produced before the system prompt,
		// the tools or an earlier message changed. It accepts the history
		// without any, so the call goes once more without that reasoning.
		if _, ok := errors.AsType[*llm.ErrThinkingBinding](err); ok && s.stripThinking(ctx, err) {
			// A new request: hooks and providers may keep the refused one.
			retry := *req
			retry.Messages, _ = withoutThinking(req.Messages)

			resp, err = callLLMWithHooks(ctx, s.agent, &retry, opts)
		}

		if err != nil {
			return s.finishRun(ctx, nil, fmt.Errorf("cannot call LLM: %w", err))
		}

		s.totalUsage = s.totalUsage.Add(resp.Usage)
		s.turns++
		// Recorded even when the provider reports nothing, so a missing
		// report turns the estimate off instead of leaving a stale one.
		s.promptTokens, s.promptMessages = resp.Usage.InputTokens, len(s.messages)

		// The answer continues a paused turn: one turn stays one
		// message, so what reads or drops the turn gets all of it.
		if paused {
			s.promptMessages--
			resp.Message = continueTurn(s.messages[s.promptMessages], resp.Message)
			s.messages = s.messages[:s.promptMessages]
		}

		paused = resp.FinishReason == llm.FinishReasonPaused

		s.logger.InfoCtx(
			ctx,
			"LLM response received",
			log.Int("turn", s.turns),
			log.String("finish_reason", string(resp.FinishReason)),
			log.Int("input_tokens", resp.Usage.InputTokens),
			log.Int("output_tokens", resp.Usage.OutputTokens),
			log.Int("cache_read_input_tokens", resp.Usage.CacheReadInputTokens),
			log.Int("cache_write_input_tokens", resp.Usage.CacheWriteInputTokens),
		)

		s.messages = append(s.messages, resp.Message)

		switch resp.FinishReason {
		case llm.FinishReasonStop, llm.FinishReasonLength, llm.FinishReasonContextExceeded:
			// Model signalled it has nothing more to do with tools.
			// If we have a structured output request but haven't
			// enforced the schema yet, promote this turn to the
			// synthesis turn: the next iteration runs with
			// ToolChoice=none and the schema enforced, so the model
			// converts what it has gathered into JSON in one shot.
			//
			// Anthropic requires the last message in the conversation
			// to be a user message, so we cannot simply continue after
			// an assistant stop turn. Drop empty (thinking-only) turns
			// from history and append a user nudge that asks for the
			// final structured output. Non-empty assistant turns stay
			// in history so the model can reference its own
			// conclusions during synthesis.
			// A full context window leaves no room for another call, so the
			// cut-off answer ends the run as it is.
			contextFull := resp.FinishReason == llm.FinishReasonContextExceeded

			if exploring && !contextFull {
				if resp.Message.Text() == "" {
					s.messages = s.messages[:len(s.messages)-1]
				}

				// At the limit, the limit check asks for the output on the
				// extra turn.
				if s.turns >= s.maxTurns() {
					continue
				}

				exploring, s.synthesis = false, true

				s.messages = append(
					s.messages,
					llm.Message{
						Role:  llm.RoleUser,
						Parts: []llm.Part{llm.TextPart{Text: synthesisNudge}},
					},
				)
				s.logger.DebugCtx(
					ctx,
					"entering synthesis turn: forcing structured output with tool_choice=none",
					log.Int("turn", s.turns),
					log.Int("output_tokens", resp.Usage.OutputTokens),
				)

				continue
			}

			// Anthropic extended-thinking models can return a synthesis turn
			// that contains only thinking blocks and no text part, leaving us
			// with no structured output to validate. Retry the same turn a
			// bounded number of times so the model gets another chance to
			// emit the required JSON output. The empty assistant turn must be
			// dropped from history because Anthropic rejects requests where
			// the last message is a thinking-only assistant turn.
			if structuredFormat != nil && !contextFull && resp.Message.Text() == "" && s.emptyOutputRetries < s.agent.maxEmptyOutputRetries && s.turns < s.maxTurns() {
				s.emptyOutputRetries++
				s.messages = s.messages[:len(s.messages)-1]
				s.logger.WarnCtx(
					ctx,
					"retrying turn: structured output expected but got empty text",
					log.Int("turn", s.turns),
					log.Int("retry", s.emptyOutputRetries),
					log.Int("output_tokens", resp.Usage.OutputTokens),
				)

				continue
			}

			if err := runOutputGuardrails(ctx, s.agent, resp.Message); err != nil {
				return s.finishRun(ctx, nil, err)
			}

			result := &Result{
				Messages: s.messages,
				Usage:    s.totalUsage,
				Turns:    s.turns,
				// Each finish reason here has a stop reason of the same
				// name.
				StopReason: StopReason(resp.FinishReason),
				LastAgent:  s.agent,
			}

			// A full context window says more than the limit: going on
			// would not fit.
			if wrappingUp && !contextFull {
				result.StopReason = StopReasonMaxTurns
			}

			emitAgentHook(s.agent, func(h AgentHooks) { h.OnEnd(ctx, s.agent, resp.Message.Text()) })

			opts.onEvent(ctx, StreamEvent{Type: StreamEventAgentEnd, Agent: s.agent})

			return s.finishRun(ctx, result, nil)

		case llm.FinishReasonToolCalls:
			// Calls a provider let through past the limit do not run.
			if wrappingUp {
				return s.finishRun(ctx, nil, &MaxTurnsExceededError{MaxTurns: s.maxTurns()})
			}

			s.toolUsedInRun = true
			s.emptyOutputRetries = 0

			s.logger.InfoCtx(
				ctx,
				"dispatching tool calls",
				log.Int("count", len(resp.Message.ToolCalls)),
			)

			denied, pause := checkApproval(ctx, s.agent, resp.Message.ToolCalls, s.toolMap)
			if pause != nil {
				return s.awaitApproval(ctx, pause)
			}

			if result, err := s.runToolCalls(ctx, resp.Message.ToolCalls, refusals(resp.Message.ToolCalls, denied), nil); result != nil || err != nil {
				return result, err
			}

		case llm.FinishReasonPaused:
			// The turn past the limit does not go on, so no checkpoint or
			// restore can ask for the answer twice.
			if wrappingUp {
				return s.finishRun(ctx, nil, &MaxTurnsExceededError{MaxTurns: s.maxTurns()})
			}

			// The provider paused its own tool loop. Sending the turn
			// back last, with nothing after it, continues it; each
			// continuation counts as a turn.
			continue

		case llm.FinishReasonRefusal:
			refusal := &RefusalError{}
			if resp.StopDetails != nil {
				refusal.Details = *resp.StopDetails
			}

			return s.finishRun(ctx, nil, refusal)

		case llm.FinishReasonContentFilter:
			return s.finishRun(ctx, nil, fmt.Errorf("cannot complete: content was filtered by the provider"))

		default:
			return s.finishRun(ctx, nil, fmt.Errorf("cannot complete: unexpected finish reason %q", resp.FinishReason))
		}
	}
}

// continueTurn returns the paused turn with its continuation appended.
func continueTurn(turn, next llm.Message) llm.Message {
	turn.Parts = append(slices.Clip(turn.Parts), next.Parts...)
	turn.ToolCalls = append(slices.Clip(turn.ToolCalls), next.ToolCalls...)

	return turn
}

func buildFullMessages(systemPrompt string, messages []llm.Message) []llm.Message {
	fullMessages := make([]llm.Message, 0, len(messages)+1)
	if systemPrompt != "" {
		fullMessages = append(
			fullMessages,
			llm.Message{
				Role:  llm.RoleSystem,
				Parts: []llm.Part{llm.TextPart{Text: systemPrompt}},
			},
		)
	}

	return append(fullMessages, messages...)
}

func callLLMWithHooks(
	ctx context.Context,
	agent *Agent,
	req *llm.ChatCompletionRequest,
	opts runOpts,
) (*llm.ChatCompletionResponse, error) {
	emitHook(ctx, agent, func(h RunHooks) { h.OnLLMStart(ctx, agent, req.Messages) })
	emitAgentHook(agent, func(h AgentHooks) { h.OnLLMStart(ctx, agent, req.Messages) })

	resp, err := opts.callLLM(ctx, agent, req)
	if err != nil {
		emitHook(ctx, agent, func(h RunHooks) { h.OnLLMEnd(ctx, agent, nil, err) })
		emitAgentHook(agent, func(h AgentHooks) { h.OnLLMEnd(ctx, agent, nil, err) })

		return nil, err
	}

	emitHook(ctx, agent, func(h RunHooks) { h.OnLLMEnd(ctx, agent, resp, nil) })
	emitAgentHook(agent, func(h AgentHooks) { h.OnLLMEnd(ctx, agent, resp, nil) })

	return resp, nil
}

// refusals returns stand-ins that answer each denied call with its
// refusal.
func refusals(toolCalls []llm.ToolCall, denied map[string]string) map[string]Tool {
	substitutes := make(map[string]Tool, len(denied))

	for _, tc := range toolCalls {
		if refusal, ok := denied[tc.ID]; ok {
			substitutes[tc.ID] = &presetTool{name: tc.Function.Name, result: ToolResult{Content: refusal}, refused: true}
		}
	}

	return substitutes
}

// executeToolCalls runs the calls, each stand-in in substitutes answering
// its call instead of the tool. record, when set, gets each call that ran.
func executeToolCalls(
	ctx context.Context,
	tracer trace.Tracer,
	agent *Agent,
	toolCalls []llm.ToolCall,
	toolMap map[string]ToolDescriptor,
	substitutes map[string]Tool,
	record func(CompletedCall),
	onEvent func(context.Context, StreamEvent),
	logger *log.Logger,
) (*Handoff, []ToolCallResult, []llm.Message, error) {
	descriptors := make([]ToolDescriptor, len(toolCalls))
	handoffIdx := -1

	for i, tc := range toolCalls {
		desc, ok := toolMap[tc.Function.Name]
		if substitute, isSubstituted := substitutes[tc.ID]; isSubstituted {
			desc, ok = substitute, true
		}

		if !ok {
			// The model made the name up, so it can hold anything.
			nameAttr := log.String("tool", tc.Function.Name)
			if !llm.ContentLogging(ctx) {
				nameAttr = log.String("tool_call_id", tc.ID)
			}

			logger.WarnCtx(ctx, "model called an unknown tool", nameAttr)

			// Like a refused call, it never runs.
			desc = &presetTool{name: tc.Function.Name, result: unknownTool(tc.Function.Name, toolMap, agent.coreTools != nil), refused: true}
		}

		descriptors[i] = desc
		if _, isHandoff := desc.(*handoffToolAdapter); isHandoff && handoffIdx == -1 {
			handoffIdx = i
		}
	}

	var (
		handoff *Handoff
		results []ToolCallResult
		msgs    []llm.Message
		err     error
	)

	if handoffIdx >= 0 {
		handoff, results, msgs, err = executeWithHandoff(ctx, tracer, agent, toolCalls, descriptors, handoffIdx, record, onEvent, logger)
	} else {
		tools := make([]Tool, len(descriptors))
		for i, d := range descriptors {
			tools[i] = d.(Tool)
		}

		results, msgs, err = executeParallel(ctx, tracer, agent, toolCalls, tools, record, onEvent, logger)
	}

	// The model sees each result cut to its tool's cap; results, hooks and
	// events keep it whole. Messages line up with the calls they answer.
	for i := range msgs {
		limit := agent.toolResultCap(toolCalls[i].Function.Name, toolMap)
		if tp, ok := msgs[i].Parts[0].(llm.TextPart); ok && len(msgs[i].Parts) == 1 && limit > 0 {
			msgs[i].Parts = []llm.Part{llm.TextPart{Text: clampToolResult(tp.Text, limit)}}
		}
	}

	// A refused call never ran, so the tool-use behavior does not see it.
	// Results line up with the calls they answer, up to a handoff.
	var ran []ToolCallResult

	for i, r := range results {
		if preset, ok := descriptors[i].(*presetTool); !ok || !preset.refused {
			ran = append(ran, r)
		}
	}

	return handoff, ran, msgs, err
}

func executeWithHandoff(
	ctx context.Context,
	tracer trace.Tracer,
	agent *Agent,
	toolCalls []llm.ToolCall,
	descriptors []ToolDescriptor,
	handoffIdx int,
	record func(CompletedCall),
	onEvent func(context.Context, StreamEvent),
	logger *log.Logger,
) (*Handoff, []ToolCallResult, []llm.Message, error) {
	// shortcut: a checkpoint cannot hold a sub-agent suspended before a
	// handoff, so the calls before it finish and the run suspends at its
	// next turn; save the batch if long sub-agents before handoffs appear.
	ctx = withSuspendSignal(ctx, nil)

	var (
		results []ToolCallResult
		msgs    []llm.Message
	)

	for i := range handoffIdx {
		logger.InfoCtx(
			ctx,
			"executing tool before handoff",
			log.String("tool", toolCalls[i].Function.Name),
		)

		tr, err := executeSingleTool(ctx, tracer, agent, toolCalls[i], descriptors[i].(Tool), onEvent, logger)
		if err != nil {
			if ie, ok := errors.AsType[*InterruptedError](err); ok {
				var completed []CompletedCall
				for j := range results {
					completed = append(
						completed,
						CompletedCall{
							ToolCallID: toolCalls[j].ID,
							Result:     results[j].Result,
							Refused:    isRefused(descriptors[j]),
						},
					)
				}

				// The stand-ins the batch has not reached keep their answer.
				for j := i + 1; j < handoffIdx; j++ {
					if preset, ok := descriptors[j].(*presetTool); ok {
						completed = append(
							completed,
							CompletedCall{
								ToolCallID: toolCalls[j].ID,
								Result:     preset.result,
								Refused:    preset.refused,
							},
						)
					}
				}

				return nil, nil, nil, &nestedInterruptionError{
					inner:          ie,
					toolCallID:     toolCalls[i].ID,
					allToolCalls:   toolCalls,
					completedCalls: completed,
				}
			}

			return nil, nil, msgs, err
		}

		recordRan(record, toolCalls[i], descriptors[i], tr)

		msgs = append(
			msgs,
			llm.Message{
				Role:       llm.RoleTool,
				ToolCallID: toolCalls[i].ID,
				Parts:      []llm.Part{llm.TextPart{Text: tr.Content}},
				IsError:    tr.IsError,
			},
		)

		results = append(
			results,
			ToolCallResult{
				ToolName:  toolCalls[i].Function.Name,
				Arguments: toolCalls[i].Function.Arguments,
				Result:    tr,
			},
		)
	}

	ht := descriptors[handoffIdx].(*handoffToolAdapter)
	if ht.handoff.OnHandoff != nil {
		if err := ht.handoff.OnHandoff(ctx); err != nil {
			return nil, nil, msgs, fmt.Errorf("cannot execute handoff callback for %q: %w", ht.handoff.Agent.name, err)
		}
	}

	msgs = append(
		msgs,
		llm.Message{
			Role:       llm.RoleTool,
			ToolCallID: toolCalls[handoffIdx].ID,
			Parts:      []llm.Part{llm.TextPart{Text: fmt.Sprintf("Transferred to %s", ht.handoff.Agent.name)}},
		},
	)

	for i := handoffIdx + 1; i < len(toolCalls); i++ {
		msgs = append(
			msgs,
			llm.Message{
				Role:       llm.RoleTool,
				ToolCallID: toolCalls[i].ID,
				Parts: []llm.Part{
					llm.TextPart{Text: handoffSkippedResult},
				},
			},
		)
	}

	return ht.handoff, results, msgs, nil
}

func executeParallel(
	ctx context.Context,
	tracer trace.Tracer,
	agent *Agent,
	toolCalls []llm.ToolCall,
	tools []Tool,
	record func(CompletedCall),
	onEvent func(context.Context, StreamEvent),
	logger *log.Logger,
) ([]ToolCallResult, []llm.Message, error) {
	entries := make([]parallelToolEntry, len(toolCalls))

	var wg sync.WaitGroup

	wg.Add(len(toolCalls))

	for i := range toolCalls {
		go func(idx int, tc llm.ToolCall, tool Tool) {
			defer wg.Done()

			tr, err := executeSingleTool(ctx, tracer, agent, tc, tool, onEvent, logger)
			if err != nil {
				entries[idx] = parallelToolEntry{err: err}
				return
			}

			recordRan(record, tc, tool, tr)

			entries[idx] = parallelToolEntry{result: tr}
		}(i, toolCalls[i], tools[i])
	}

	wg.Wait()

	// A fatal error ends the run, whatever the other calls did.
	for _, entry := range entries {
		if _, ok := errors.AsType[*AbortRunError](entry.err); ok {
			return nil, nil, entry.err
		}
	}

	for i, entry := range entries {
		ie, ok := errors.AsType[*InterruptedError](entry.err)
		if !ok {
			continue
		}

		var completed []CompletedCall

		for j, other := range entries {
			if j == i {
				continue
			}

			if other.err != nil {
				completed = append(
					completed,
					CompletedCall{
						ToolCallID: toolCalls[j].ID,
						Result: ToolResult{
							Content: fmt.Sprintf("Error: %s", other.err.Error()),
							IsError: true,
						},
					},
				)

				continue
			}

			completed = append(
				completed,
				CompletedCall{
					ToolCallID: toolCalls[j].ID,
					Result:     other.result,
					Refused:    isRefused(tools[j]),
				},
			)
		}

		return nil, nil, &nestedInterruptionError{
			inner:          ie,
			toolCallID:     toolCalls[i].ID,
			allToolCalls:   toolCalls,
			completedCalls: completed,
		}
	}

	// Check for suspended inner agents (stop signal propagated).
	for i, entry := range entries {
		if entry.err == nil {
			continue
		}

		se, ok := errors.AsType[*SuspendedError](entry.err)
		if ok && se.Checkpoint != nil {
			innerCheckpoints := make(map[string]*Checkpoint)

			var completed []CompletedCall

			for j, other := range entries {
				if j == i {
					continue
				}

				if other.err == nil {
					completed = append(
						completed,
						CompletedCall{
							ToolCallID: toolCalls[j].ID,
							Result:     other.result,
						},
					)

					continue
				}

				otherSE, ok := errors.AsType[*SuspendedError](other.err)
				if ok && otherSE.Checkpoint != nil {
					innerCheckpoints[toolCalls[j].ID] = otherSE.Checkpoint
				} else {
					completed = append(
						completed,
						CompletedCall{
							ToolCallID: toolCalls[j].ID,
							Result: ToolResult{
								Content: fmt.Sprintf("Error: %s", other.err.Error()),
								IsError: true,
							},
						},
					)
				}
			}

			innerCheckpoints[toolCalls[i].ID] = se.Checkpoint

			outerSE := &SuspendedError{
				Checkpoint: &Checkpoint{
					Status:           AgentStatusSuspended,
					AllToolCalls:     toolCalls,
					InnerCheckpoints: innerCheckpoints,
					CompletedCalls:   completed,
				},
			}

			return nil, nil, outerSE
		}
	}

	var (
		results []ToolCallResult
		msgs    []llm.Message
	)

	for i, tc := range toolCalls {
		result := entries[i].result

		// Only a suspension without a checkpoint is left to answer.
		if err := entries[i].err; err != nil {
			result = ToolResult{Content: fmt.Sprintf("Error: %s", err.Error()), IsError: true}
		}

		msgs = append(
			msgs,
			llm.Message{
				Role:       llm.RoleTool,
				ToolCallID: tc.ID,
				Parts:      []llm.Part{llm.TextPart{Text: result.Content}},
				IsError:    result.IsError,
			},
		)

		results = append(
			results,
			ToolCallResult{
				ToolName:  tc.Function.Name,
				Arguments: tc.Function.Arguments,
				Result:    result,
			},
		)
	}

	return results, msgs, nil
}

// recordRan gives record the result of a call that ran, which a stand-in
// did not answer.
func recordRan(record func(CompletedCall), tc llm.ToolCall, d ToolDescriptor, result ToolResult) {
	if _, preset := d.(*presetTool); record != nil && !preset {
		record(CompletedCall{ToolCallID: tc.ID, Result: result})
	}
}

func executeSingleTool(
	ctx context.Context,
	tracer trace.Tracer,
	agent *Agent,
	tc llm.ToolCall,
	tool Tool,
	onEvent func(context.Context, StreamEvent),
	logger *log.Logger,
) (ToolResult, error) {
	// A preset answer reports nothing: the call was denied, or already ran.
	if preset, ok := tool.(*presetTool); ok {
		return preset.result, nil
	}

	// Hooks and events see the call's ID too, to match an end to its start.
	ctx = WithToolCallID(ctx, tc.ID)

	onEvent(ctx, StreamEvent{Type: StreamEventToolStart, Agent: agent, Tool: tool})

	emitHook(ctx, agent, func(h RunHooks) { h.OnToolStart(ctx, agent, tool, tc.Function.Arguments) })
	emitAgentHook(agent, func(h AgentHooks) { h.OnToolStart(ctx, agent, tool) })

	toolCtx, toolSpan := tracer.Start(
		ctx,
		fmt.Sprintf("agent.tool %s", tool.Name()),
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.String("tool.name", tool.Name()),
		),
	)

	logger.InfoCtx(
		ctx,
		"executing tool",
		log.String("tool", tool.Name()),
	)

	execCtx, cleanupExecCtx := withSuspendableToolContext(toolCtx, tool)
	defer cleanupExecCtx()

	result, err := runTool(execCtx, tool, tc.Function.Arguments, logger)
	if err != nil {
		if _, ok := errors.AsType[*InterruptedError](err); ok {
			toolSpan.SetAttributes(attribute.Bool("tool.interrupted", true))
			toolSpan.End()

			onEvent(ctx, StreamEvent{Type: StreamEventToolEnd, Agent: agent, Tool: tool, Err: err})
			emitHook(ctx, agent, func(h RunHooks) { h.OnToolEnd(ctx, agent, tool, ToolResult{}, err) })
			emitAgentHook(agent, func(h AgentHooks) { h.OnToolEnd(ctx, agent, tool, ToolResult{}) })

			return ToolResult{}, err
		}

		if _, ok := errors.AsType[*SuspendedError](err); ok {
			toolSpan.SetAttributes(attribute.Bool("tool.suspended", true))
			toolSpan.End()

			onEvent(ctx, StreamEvent{Type: StreamEventToolEnd, Agent: agent, Tool: tool, Err: err})
			emitHook(ctx, agent, func(h RunHooks) { h.OnToolEnd(ctx, agent, tool, ToolResult{}, err) })
			emitAgentHook(agent, func(h AgentHooks) { h.OnToolEnd(ctx, agent, tool, ToolResult{}) })

			return ToolResult{}, err
		}

		llm.SetSpanError(ctx, toolSpan, err)
		toolSpan.End()

		onEvent(ctx, StreamEvent{Type: StreamEventToolEnd, Agent: agent, Tool: tool, Err: err})
		emitHook(ctx, agent, func(h RunHooks) { h.OnToolEnd(ctx, agent, tool, result, err) })
		emitAgentHook(agent, func(h AgentHooks) { h.OnToolEnd(ctx, agent, tool, result) })

		logger.ErrorCtx(
			ctx,
			"tool execution failed",
			log.String("tool", tool.Name()),
			llm.ErrorAttr(ctx, err),
		)

		err = fmt.Errorf("cannot execute tool %q: %w", tool.Name(), err)
		if _, ok := errors.AsType[*AbortRunError](err); ok {
			return ToolResult{}, err
		}

		// The model answers for the failure, as for any other result.
		return ToolResult{Content: "Error: " + err.Error(), IsError: true}, nil
	}

	toolSpan.SetAttributes(attribute.Bool("tool.is_error", result.IsError))
	toolSpan.End()

	onEvent(ctx, StreamEvent{Type: StreamEventToolEnd, Agent: agent, Tool: tool, ToolResult: &result})

	emitHook(ctx, agent, func(h RunHooks) { h.OnToolEnd(ctx, agent, tool, result, nil) })
	emitAgentHook(agent, func(h AgentHooks) { h.OnToolEnd(ctx, agent, tool, result) })

	if result.IsError {
		attrs := []log.Attr{log.String("tool", tool.Name())}

		if llm.ContentLogging(ctx) {
			content := result.Content
			if len(content) > 200 {
				content = content[:200] + "... (truncated)"
			}

			attrs = append(attrs, log.String("content", content))
		}

		logger.ErrorCtx(ctx, "tool returned error", attrs...)
	} else {
		logger.InfoCtx(
			ctx,
			"tool execution completed",
			log.String("tool", tool.Name()),
		)
	}

	return result, nil
}

// callers renders the stack from its caller down as functions and lines,
// without the argument words debug.Stack prints.
func callers() string {
	pcs := make([]uintptr, 64)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])

	var b strings.Builder

	for {
		f, more := frames.Next()
		fmt.Fprintf(&b, "%s\n\t%s:%d\n", f.Function, f.File, f.Line)

		if !more {
			return b.String()
		}
	}
}

// runTool runs the call, turning a panic into its error: one faulty tool
// must not crash every run in the process.
func runTool(ctx context.Context, tool Tool, arguments string, logger *log.Logger) (result ToolResult, err error) {
	defer func() {
		if r := recover(); r != nil {
			// The panic value can quote the call's arguments, and the stack
			// prints the words they were passed in.
			panicAttr, stack := log.Any("panic", r), string(debug.Stack())
			if !llm.ContentLogging(ctx) {
				panicAttr, stack = log.String("panic_type", fmt.Sprintf("%T", r)), callers()
			}

			logger.ErrorCtx(
				ctx,
				"tool panicked",
				log.String("tool", tool.Name()),
				panicAttr,
				log.String("stack", stack),
			)

			err = fmt.Errorf("tool panicked: %v", r)
		}
	}()

	return tool.Execute(ctx, arguments)
}

// unknownTool answers a call to a tool the agent does not have, naming the
// closest tools it has.
func unknownTool(name string, toolMap map[string]ToolDescriptor, toolSearch bool) ToolResult {
	names := slices.Sorted(maps.Keys(toolMap))
	slices.SortStableFunc(names, func(a, b string) int {
		return cmp.Compare(levenshtein.ComputeDistance(name, a), levenshtein.ComputeDistance(name, b))
	})

	content := fmt.Sprintf("Error: there is no tool named %q.", name)
	if len(names) > 0 {
		content += " Did you mean " + strings.Join(names[:min(3, len(names))], ", ") + "?"
	}

	if toolSearch {
		content += " Search the tools to find one by what it does."
	}

	return ToolResult{Content: content, IsError: true}
}

// checkApproval applies the approval policy to each call. It returns the
// refusal of each denied call, by tool call ID. When a call needs a
// person's approval, it returns a needsApprovalError that carries the
// refusals across the pause.
func checkApproval(
	ctx context.Context,
	a *Agent,
	toolCalls []llm.ToolCall,
	toolMap map[string]ToolDescriptor,
) (map[string]string, *needsApprovalError) {
	if a.approval == nil {
		return nil, nil
	}

	var (
		pending []llm.ToolCall
		denied  map[string]string
	)

	for _, tc := range toolCalls {
		// A call to no tool never runs, so nobody needs to decide on it.
		desc, ok := toolMap[tc.Function.Name]
		if !ok {
			continue
		}

		switch req := a.approval.requirement(ctx, desc.Definition(), tc); {
		case req.Deny != "":
			// A policy can word its refusal from the call's arguments.
			attrs := []log.Attr{log.String("tool", tc.Function.Name), log.String("tool_call_id", tc.ID)}
			if llm.ContentLogging(ctx) {
				attrs = append(attrs, log.String("reason", req.Deny))
			}

			a.logger.InfoCtx(ctx, "tool call denied by policy", attrs...)

			if denied == nil {
				denied = make(map[string]string)
			}

			denied[tc.ID] = req.Deny
		case req.Required:
			pending = append(pending, tc)
		}
	}

	if len(pending) > 0 {
		// Answer calls to no tool now: a tool added by the resume must not
		// run unjudged. shortcut: across the pause the answer loses IsError,
		// as refusals have none; carry the result if a provider needs it.
		for _, tc := range toolCalls {
			if _, ok := toolMap[tc.Function.Name]; !ok {
				if denied == nil {
					denied = make(map[string]string)
				}

				denied[tc.ID] = unknownTool(tc.Function.Name, toolMap, a.coreTools != nil).Content
			}
		}

		return nil, &needsApprovalError{
			allToolCalls:     toolCalls,
			pendingApprovals: pending,
			denied:           denied,
		}
	}

	return denied, nil
}

func runInputGuardrails(ctx context.Context, agent *Agent, messages []llm.Message) error {
	for _, g := range agent.inputGuardrails {
		result, err := g.Check(ctx, messages)
		if err != nil {
			return fmt.Errorf("cannot run input guardrail %q: %w", g.Name(), err)
		}

		if result != nil && result.Tripwire {
			emitHook(ctx, agent, func(h RunHooks) { h.OnGuardrailTripped(ctx, agent, g.Name(), result) })

			return &InputGuardrailTrippedError{
				Guardrail: g.Name(),
				Message:   result.Message,
			}
		}
	}

	return nil
}

func runOutputGuardrails(ctx context.Context, agent *Agent, message llm.Message) error {
	for _, g := range agent.outputGuardrails {
		result, err := g.Check(ctx, message)
		if err != nil {
			return fmt.Errorf("cannot run output guardrail %q: %w", g.Name(), err)
		}

		if result != nil && result.Tripwire {
			emitHook(ctx, agent, func(h RunHooks) { h.OnGuardrailTripped(ctx, agent, g.Name(), result) })

			return &OutputGuardrailTrippedError{
				Guardrail: g.Name(),
				Message:   result.Message,
			}
		}
	}

	return nil
}

// Resume continues an interrupted run after human approval decisions have
// been collected. It runs the interrupted turn's tool calls as Run would
// have, answering each denied call with its refusal instead, then
// re-enters the agent loop. input.Messages follow the batch's results;
// the input guardrails check them with the history, which Run checked
// before. ctx follows Run's graceful-suspend contract. The interrupted
// run's options are not kept: pass them again.
func Resume(ctx context.Context, interrupted *InterruptedError, input ResumeInput, opts ...RunOption) (*Result, error) {
	ro := newRunOpts(opts)

	return resumeWithOpts(ctx, interrupted, input, ro)
}

func resumeWithOpts(ctx context.Context, interrupted *InterruptedError, input ResumeInput, ro runOpts) (*Result, error) {
	if err := checkPersonMessages(input.Messages); err != nil {
		return nil, fmt.Errorf("cannot resume run: %w", err)
	}

	ro.restored = interrupted.state
	// They go to the run the caller resumes, never into a sub-agent's.
	ro.appended, input.Messages = input.Messages, nil

	if interrupted.outerState != nil {
		return resumeNested(ctx, interrupted, input, ro)
	}

	logCtx := context.WithoutCancel(ctx)
	logger := interrupted.Agent.logger

	logger.InfoCtx(
		logCtx,
		"resuming interrupted run",
		log.String("agent", interrupted.Agent.name),
		log.Int("pending_approvals", len(interrupted.PendingApprovals)),
		log.Int("total_tool_calls", len(interrupted.ToolCalls)),
	)

	substitutes := refusals(interrupted.ToolCalls, interrupted.Denied)

	for _, tc := range interrupted.PendingApprovals {
		approval, ok := input.Approvals[tc.ID]
		if ok && approval.Approved {
			logger.InfoCtx(
				logCtx,
				"tool call approved",
				log.String("tool", tc.Function.Name),
				log.String("tool_call_id", tc.ID),
			)

			continue
		}

		reason := "Tool call was denied by human review."
		if ok && approval.Message != "" {
			reason = approval.Message
		}

		attrs := []log.Attr{log.String("tool", tc.Function.Name), log.String("tool_call_id", tc.ID)}
		if llm.ContentLogging(logCtx) {
			attrs = append(attrs, log.String("reason", reason))
		}

		logger.InfoCtx(logCtx, "tool call denied", attrs...)

		substitutes[tc.ID] = &presetTool{name: tc.Function.Name, result: ToolResult{Content: reason}, refused: true}
	}

	// A call that ran in an earlier attempt to resume keeps its result.
	var done []CompletedCall
	if interrupted.state != nil {
		done = interrupted.state.CompletedCalls
	}

	for _, tc := range interrupted.ToolCalls {
		if i := slices.IndexFunc(done, func(cc CompletedCall) bool { return cc.ToolCallID == tc.ID }); i >= 0 {
			substitutes[tc.ID] = &presetTool{name: tc.Function.Name, result: done[i].Result}
		}
	}

	ro = ro.continued(interrupted.Usage, interrupted.Turns)
	ro.resumed = &resumeBatch{toolCalls: interrupted.ToolCalls, substitutes: substitutes, record: interrupted.record}

	return coreLoop(ctx, interrupted.Agent, interrupted.Messages, ro)
}

// resumeNested runs the outer turn whose sub-agent call paused again,
// as Run would have: the calls that completed answer with their result,
// and the paused call resumes its sub-agent. Run's handling of the batch
// then applies, so a sub-agent that pauses or suspends again leaves the
// outer run in its checkpoint.
func resumeNested(ctx context.Context, interrupted *InterruptedError, input ResumeInput, ro runOpts) (*Result, error) {
	logCtx := context.WithoutCancel(ctx)
	outer := interrupted.outerState

	outer.agent.logger.InfoCtx(
		logCtx,
		"resuming nested agent interruption",
		log.String("outer_agent", outer.agent.name),
		log.String("inner_agent", interrupted.Agent.name),
	)

	_, toolMap, err := outer.agent.resolveTools(logCtx)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve tools for resume: %w", err)
	}

	completed := make(map[string]CompletedCall, len(outer.completedCalls))
	for _, cc := range outer.completedCalls {
		completed[cc.ToolCallID] = cc
	}

	substitutes := make(map[string]Tool, len(outer.allToolCalls))

	for _, tc := range outer.allToolCalls {
		// A call that completed, before the pause or in an earlier attempt
		// to resume, keeps its result: a sub-agent that finished is not
		// resumed again.
		if cc, ok := completed[tc.ID]; ok {
			substitutes[tc.ID] = &presetTool{name: tc.Function.Name, result: cc.Result, refused: cc.Refused}

			continue
		}

		if tc.ID == outer.toolCallID {
			desc, ok := toolMap[tc.Function.Name]
			if !ok {
				// Gone since the pause: dispatch answers it as unknown.
				continue
			}

			tool, ok := desc.(Tool)
			if !ok {
				return nil, fmt.Errorf("cannot resume call to %q: not a tool", tc.Function.Name)
			}

			// The sub-agent's run saves nothing of its own: the outer run's
			// checkpoint holds it.
			substitutes[tc.ID] = &resumedTool{
				Tool:        tool,
				interrupted: outer.innerInterrupt,
				input:       input,
				ro:          runOpts{callLLM: ro.callLLM, onEvent: ro.onEvent},
			}
		}
	}

	ro = ro.continued(outer.usage, outer.turns)
	ro.resumed = &resumeBatch{toolCalls: outer.allToolCalls, substitutes: substitutes, record: outer.record}

	return coreLoop(ctx, outer.agent, outer.messages, ro)
}

// continued returns the caller's options for a run that goes on from saved
// state, whose input was already checked and loaded. Every other option,
// such as the run's hooks, carries over.
func (ro runOpts) continued(usage llm.Usage, turns int) runOpts {
	ro.skipInputGuardrails = true
	ro.skipSessionLoad = true
	ro.initialUsage = usage
	ro.initialTurns = turns

	return ro
}

func emitHook(ctx context.Context, agent *Agent, fn func(RunHooks)) {
	for _, h := range agent.hooks {
		fn(h)
	}

	hooks, _ := ctx.Value(runHooksKey{}).([]RunHooks)
	for _, h := range hooks {
		fn(h)
	}
}

func emitAgentHook(agent *Agent, fn func(AgentHooks)) {
	if agent.agentHooks != nil {
		fn(agent.agentHooks)
	}
}

// resolveStructuredFormat returns the structured output request the
// agent wants enforced on its final turn, or nil if none. An agent can
// declare structured output through either WithOutputType (typed
// sub-agents) or a directly-set responseFormat (the RunTyped
// convenience wrapper).
func resolveStructuredFormat(a *Agent) *llm.ResponseFormat {
	if a.responseFormat != nil {
		return a.responseFormat
	}

	if a.outputType != nil {
		return a.outputType.responseFormat()
	}

	return nil
}
