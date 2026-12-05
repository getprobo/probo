# Agent (`pkg/agent`)

LLM agent orchestration framework.

## Agent construction

```go
agent := agent.NewAgent(
    "agent-name",
    "System instructions here",
    agent.WithTools(tool1, tool2),
    agent.WithHandoffs(otherAgent),
    agent.WithModel(model),
)
```

Functional options: `WithTools`, `WithHandoffs`, `WithInstructions`, `WithModel`, `WithModelSettings`, `WithMCPServers`, `WithToolsets`, `WithToolSearch`, `WithToolResultLimit`, `WithInputGuardrails`, `WithOutputGuardrails`, `WithApproval`, `WithSession`.

## Execution

```go
result, err := agent.Run(ctx, messages)
result.FinalMessage().Text()  // final output
result.LastAgent              // agent that produced the result
```

Prefer `RunTyped[T]` over `Run` + manual unmarshalling when the agent declares a
structured output type via `WithOutputType`. `RunTyped` validates the response
against the JSON Schema and returns the typed value directly:

```go
result, err := agent.RunTyped[TrackerIdentification](ctx, ag, messages)
identification := result.Output  // already typed, no json.Unmarshal needed
```

Only fall back to `agent.Run` when the agent produces free-form text with no
output schema.

A checkpoint does not keep the type `RunTyped` adds, and `Restore` runs the
registry's agent as it is: restore a typed run with an agent that has its
type through `WithOutputType`.

`Run`, `RunStreamed`, `RunTyped`, `Resume` and `Restore` take run options
(`WithCheckpointer`, `WithRunHooks`). A checkpoint does not keep them: pass
them again to `Resume` and `Restore`. Hooks given with `WithRunHooks` see the
whole run, through handoffs, up to `OnRunEnd`, but not the runs of `AsTool`
sub-agents. Hooks given to an agent with `WithHooks` fire only while the run
is on that agent. The run waits for each hook, so a hook that calls a slow
service hands that work off. In `OnToolStart` and `OnToolEnd`,
`ToolCallIDFrom(ctx)` gives the call's ID. A run that waits on approvals ends
with `OnRunEnd` and an `*InterruptedError`, and is not logged or traced as a
failure.

## Append-only history

Claude binds each thinking block to the system prompt, the tools and every
message before it, and refuses the block once one of them changed. Keep a
conversation append-only:

- Store `Result.Messages` through the `llm.Message` JSON codec and pass them
  back as the next run's history, as `pkg/agentrunner` does.
- Never edit, reorder or drop an earlier message. Deliver a change as an
  appended message, such as a `llm.RoleSystem` message for a new instruction.
- Test with `llmtest.CheckAppendOnly(provider.Requests())`.

A deploy that changes the instructions or a loaded tool, an MCP catalog
change outside deferred tools, or a handoff still changes what earlier
thinking is bound to. A deferred tool that no search has loaded is not
bound: adding, changing or removing one keeps the thinking. When the provider
refuses it with `*llm.ErrThinkingBinding`, the run removes every thinking
block from its history, logs a warning with `stripped_thinking`, and retries
the call once. The earlier reasoning is lost; `Result.Messages`, later
checkpoints and the session keep the history without it. Hooks see
`OnLLMEnd` with the error, then `OnLLMStart` for the retry, and the turn and
usage counts leave out the refused call. A second refusal fails the run.

## Tool interface

```go
type Tool interface {
    Name() string
    Description() string
    Parameters() jsonschema.Schema
    Execute(ctx context.Context, input json.RawMessage) (string, error)
}
```

## Tool failures

A tool's error, or its panic, answers the call with an `Error: ...` result
marked `IsError`, and the run goes on. A call to a tool the agent does not
have gets the closest tool names. To end the run instead, a tool returns
`*AbortRunError`.

## Tool result limit

`WithToolResultLimit(ToolResultLimit{MaxChars, PerTool})` caps, in
characters, the tool results the model sees. A longer result keeps its start
and its end under a first line that gives its size and asks the model to
narrow the request. The cut happens once, when the result enters the history.
Hooks, stream events, the tool-use behavior and checkpointed calls keep the
whole result. A sub-agent with an output type always answers in full. The
limit is off by default and each agent sets its own.

## Agent-as-tool

`agent.AsTool(name, description)` wraps an agent as a tool for composition.

## Toolsets

`WithToolsets` adds groups of tools resolved at each run; `*MCPServer` is
one. `FilterToolset` hides tools by their definition, and `WrapTools` runs a
function around every call to a toolset's tools.

A wrapper runs when the call runs, once the approval policy and any person
have approved the model's arguments. A refusal that must come before a person
is asked belongs in `ApprovalConfig.ShouldApproveTool`'s `Deny`. A wrapper fills
in or narrows what was approved, and says so in the result when it changed
the arguments. It returns a `*InterruptedError`, `*SuspendedError` or
`*AbortRunError` from `next`, as is or wrapped with `%w`, so a sub-agent's
pause or a fatal error reaches the run; other errors may become a result. A
sub-agent call resumed after such a pause does not go through the wrapper
again. Wrappers run concurrently for the calls of one batch, as tools do.

`WithToolSearch(core...)` defers every other tool, except handoffs, behind the
provider's tool search, on Anthropic. Other providers send every tool.

`NewHTTPMCPServer(name, url, client)` reaches an MCP server over streamable
HTTP, at MCP 2026-07-28 or later: an older server is refused. Every run shares
its session and its tool list, which expires with the server's hint. Each
request carries the ctx given to `Run`, `Resume` or `Restore`, so the client's
transport sets that run's credentials. A request answered with HTTP 401 ends
the run with an `*MCPAuthError` inside an `*AbortRunError`.

## Content in logs and traces

By default the engine's logs and spans may quote content: error text, a
failing tool's answer, denial reasons and panic values. A caller whose
conversations must stay out of telemetry runs the agent under
`ctx = llm.WithoutContentLogging(ctx)`. Every log line and span under that
ctx, from the LLM client, sub-agents and guardrails included, then keeps only
names, IDs, counts, durations and error types (`error_type`, such as
`*llm.ErrServer: *apierror.Error`). Pass it to `Resume` and `Restore` as well.
Code that logs errors under it uses `llm.ErrorAttr(ctx, err)` and
`llm.SetSpanError(ctx, span, err)`. Errors returned to the caller, hooks and
stream events keep their full text. The Anthropic provider also keeps the
SDK's own spans to metadata under that ctx; telemetry a caller turns on in
another provider's SDK, such as body logging on an `aws.Config`, is outside
the switch.

## Cancellation semantics

`ctx.Done()` is a **graceful-suspend signal**, not a hard abort. When
the caller cancels `ctx`, `Run`/`RunStreamed`/`Resume`/`Restore` let
the in-flight LLM call and tool finish, persist a checkpoint via the
configured `Checkpointer`, and return `*SuspendedError`. If that save
fails, the run fails with the save error instead, so a worker never parks a
run it cannot restore; an approval pause does the same. A run without a
`Checkpointer` returns its checkpoint on `SuspendedError.Checkpoint`. Calls
before a handoff in the same batch do not see the stop request: they finish,
and the run suspends at its next turn. A
durable approval more than one `AsTool` sub-agent deep is not supported and
fails the run. A restored `AsTool` sub-agent that pauses for approval saves the
run awaiting that approval, as if the run had paused there. While `Restore`
runs the calls of a decided approval, it saves the checkpoint after each call
that completes, so a restore retried after a failure answers those calls with
their result instead of running them again. Those saves are best effort: one
that fails is logged and the run goes on. The framework
shields downstream calls (LLM, tools, hooks, guardrails, save) from
the cancellation so they complete naturally; the cancel is only
observed at the next safe boundary.

Use `agent.ErrSuspendForCheckpoint` as the cancel cause when the
intent is graceful suspend — workers that distinguish a
graceful-stop request from infrastructure-level causes (lease loss,
heartbeat failure) inspect `context.Cause(ctx)` to dispatch.

Implications:

- A `context.WithTimeout` becomes a "max wall-clock budget then
  suspend" — strictly better than the alternative where the deadline
  kills work outright.
- There is no in-process hard-abort path. Callers that genuinely need
  to kill a run terminate the process; stale recovery handles the row.
- Tools receive a non-cancellable ctx; if a tool needs a hard deadline
  it must derive its own with `context.WithTimeout(ctx, ...)` inside
  the tool body.

The agent execution worker (`pkg/agentrunner/handler.go`) maps a SIGTERM-driven
shutdown broadcast onto a per-run `cancelRun(agent.ErrSuspendForCheckpoint)`,
so the same contract drives both the public Go API and the worker
infrastructure path.

## Stored checkpoints

A `Checkpointer` may store checkpoints as JSON, as the agent execution worker
does, and runs parked there must restore after an upgrade. Checkpoint fields
keep their Go names, with no JSON tags, and a new field must keep the old
behavior at its zero value. `Version` numbers the format of the whole
stored checkpoint, its sub-agents' checkpoints included: raise
`checkpointVersion` only for a change an older engine would misread.
`Restore`, `MergeApprovalDecisions` and `SteerCheckpoint` refuse a newer
version. State of a feature outside the loop goes in `Extensions`, which a
restored run keeps, as does a run resumed with `Resume` from a pause it
reached.
`pkg/agent/testdata` holds checkpoints from before `Version`; they must keep
loading.

A person may write instead of deciding on an approval. `ResumeInput.Messages`
in process, or `SteerCheckpoint` on a stored checkpoint, adds their messages:
each pending call without a decision is denied, and the messages follow the
batch's results, or a suspended run's history, before the next model call.
When a sub-agent's call paused, the sub-agent gets only the decisions and the
outer run gets the messages, after that call returns. A pause before then keeps
them in `PendingMessages`, so a retried restore adds them once. Steer only a run
that is not going on. The input guardrails check the messages before anything
runs; if one trips, `Restore` saves nothing, and storing the checkpoint from
before `SteerCheckpoint` drops them. An engine from before `PendingMessages`
ignores them, so deploy this engine before any caller writes them.
For a run parked in `AWAITING_APPROVAL`, `agentexecution.Service.Steer` does
this with one of the run's queued inputs: in one transaction it marks the
input processed and requeues the run. It refuses the parked turn's own input,
which that turn commits when it resumes; an input whose identity is not the
parked turn's, or that has none, since the resumed turn runs as the parked
turn's identity; an input queued after another pending one that the parked
turn does not hold, so the messages keep their order; and a message that would
take the checkpoint past the runner's size limit. If the resumed turn fails, the failure is recorded on
the parked turn's input, not on the steering one.

`agentexecution.Service.Stop` asks the turn in flight to stop. The worker sees
the request at its next heartbeat and cancels the run, which ends at its next
turn boundary, as on shutdown: at most one heartbeat interval plus the model
call in flight and the tool calls it asks for, or the input guardrails of a
turn that has just started. The turn's input is marked processed and the run
goes idle, not failed, with what the turn did up to its last checkpoint; an
input the guardrails reject still fails the turn. A turn waiting to retry is
ended at once, without running again. The next queued input then runs as
usual. With `hold`, the inputs queued meanwhile wait for the next input
queued, then all run, oldest first. A run parked on approval goes back to a
worker, which denies each call still waiting for a decision and ends the run
with no model call; the calls of that batch that needed no approval, or were
approved before the stop, still run. A turn that finished before its boundary
commits as usual. A run with no turn in flight, or that failed for good, gives
`ErrNotRunning`.

## Prompt templates

Prompt files with placeholders use `.txt.tmpl` (see general template naming
convention in `.cursor/rules/template-files.mdc`).

Use `agent.WithInstructionsFunc` to build prompts dynamically at runtime:

```go
//go:embed prompts/tracker_identification.txt.tmpl
var trackerIdentificationPrompt string

func trackerMappingInstructions(_ context.Context, _ *agent.Agent) string {
    categories := coredata.ThirdPartyCategories()
    parts := make([]string, len(categories))
    for i, c := range categories {
        parts[i] = string(c)
    }
    return strings.Replace(trackerIdentificationPrompt, "{{.Categories}}", strings.Join(parts, ", "), 1)
}
```

## Limits

- Max turns: 10 (default). At the limit the run fails with
  `*MaxTurnsExceededError`, except an agent with tools and an output type,
  which gets one more turn without tools to produce it.
  `WithWrapUpAtMaxTurns(true)` gives every agent that extra turn: the model
  says what it did and what is left, and the run ends in success with
  `StopReasonMaxTurns`, or `StopReasonContextExceeded` if the answer filled
  the context window. Tool calls on that turn do not run. To go on, run again on `Result.Messages` (or the
  session): the count starts over.
- `WithRunMaxTurns(n)` sets one run's limit in place of each agent's, through
  handoffs. Pass it again to `Resume` and `Restore`. On `Restore` it can grant
  more turns, or end a suspended run: `Restore(..., WithRunMaxTurns(1))` on an
  agent that wraps up makes one more call for its answer, once approved calls
  have run and any suspended `AsTool` sub-agent has finished under its own
  limit. `AsTool` sub-agents keep their own limit.
- Max tool depth: 16 (default)
- Depth tracking prevents infinite recursion in handoffs
